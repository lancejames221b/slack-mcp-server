package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/slack-go/slack"
	"go.uber.org/zap"
)

type FilesHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewFilesHandler(provider *provider.ApiProvider, logger *zap.Logger) *FilesHandler {
	return &FilesHandler{
		provider: provider,
		logger:   logger,
	}
}

// isSlackURL validates that a URL is from Slack's domains (SSRF prevention)
func isSlackURL(urlStr string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Host)
	// Allow Slack's file hosting domains
	return strings.HasSuffix(host, ".slack.com") ||
		strings.HasSuffix(host, ".slack-edge.com") ||
		host == "slack.com" ||
		host == "files.slack.com"
}

// downloadImage fetches image data from a Slack URL with proper authentication
func (h *FilesHandler) downloadImage(ctx context.Context, imageURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", imageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication based on available tokens
	if token := os.Getenv("SLACK_MCP_XOXP_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else if xoxcToken := os.Getenv("SLACK_MCP_XOXC_TOKEN"); xoxcToken != "" {
		// For browser tokens, use cookie authentication
		xoxdToken := os.Getenv("SLACK_MCP_XOXD_TOKEN")
		if xoxdToken != "" {
			req.Header.Set("Cookie", "d="+xoxdToken)
		}
		req.Header.Set("Authorization", "Bearer "+xoxcToken)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}

// FilesUploadHandler uploads a file to a channel
func (h *FilesHandler) FilesUploadHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	channelID := request.GetString("channel_id", "")
	filepath := request.GetString("filepath", "")
	filename := request.GetString("filename", "")
	title := request.GetString("title", "")
	comment := request.GetString("comment", "")
	threadTS := request.GetString("thread_ts", "")

	if channelID == "" || filepath == "" {
		return mcp.NewToolResultError("channel_id and filepath are required"), nil
	}

	// Resolve channel name to ID if needed
	if channelID[0] == '#' || channelID[0] == '@' {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	// Check if file exists
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		return mcp.NewToolResultError(fmt.Sprintf("File not found: %s", filepath)), nil
	}

	// If no filename specified, use the base filename
	if filename == "" {
		filename = filepath
	}

	// Upload file using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	params := slack.FileUploadParameters{
		Filename:       filename,
		Title:          title,
		InitialComment: comment,
		Channels:       []string{channelID},
		File:           filepath,
	}

	// Add thread_ts if provided
	if threadTS != "" {
		params.ThreadTimestamp = threadTS
	}

	file, err := slackClient.UploadFileContext(ctx, params)
	if err != nil {
		h.logger.Error("Failed to upload file",
			zap.String("channel", channelID),
			zap.String("filepath", filepath),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to upload file: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"file_id":   file.ID,
		"file_name": file.Name,
		"file_url":  file.URLPrivate,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// FilesGetImageHandler fetches an image file from Slack and returns it as base64
// Supports two modes:
// 1. file_id mode: Uses Slack API (requires files:read scope)
// 2. image_url mode: Direct URL download (no scope required, uses URLs from message metadata)
func (h *FilesHandler) FilesGetImageHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	fileID := request.GetString("file_id", "")
	imageURL := request.GetString("image_url", "")
	mimetype := request.GetString("mimetype", "")
	filename := request.GetString("filename", "image")
	size := request.GetString("size", "thumb") // "thumb", "medium", "full"

	h.logger.Debug("FilesGetImageHandler called",
		zap.String("file_id", fileID),
		zap.String("image_url", imageURL),
		zap.String("mimetype", mimetype),
		zap.String("size", size),
	)

	// Validate we have at least one way to get the image
	if fileID == "" && imageURL == "" {
		return mcp.NewToolResultError("Either file_id or image_url is required"), nil
	}

	var finalURL string
	var finalMimetype string
	var finalFilename string

	// Try file_id first if provided
	if fileID != "" {
		slackClient := h.provider.Slack().Raw().Slack
		file, _, _, err := slackClient.GetFileInfoContext(ctx, fileID, 0, 0)
		if err != nil {
			errStr := err.Error()
			h.logger.Warn("Failed to get file info via API",
				zap.String("file_id", fileID),
				zap.Error(err),
			)
			// Check if it's a scope error and we have a fallback URL
			if strings.Contains(errStr, "missing_scope") && imageURL != "" {
				h.logger.Info("Falling back to direct URL due to missing_scope")
				// Fall through to use imageURL
			} else if imageURL != "" {
				h.logger.Info("Falling back to direct URL due to API error")
				// Fall through to use imageURL
			} else {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to get file info: %v. Try providing image_url from message metadata instead.", err)), nil
			}
		} else {
			// API call succeeded, use file info
			if !strings.HasPrefix(file.Mimetype, "image/") {
				return mcp.NewToolResultError(fmt.Sprintf("File is not an image (mimetype: %s)", file.Mimetype)), nil
			}

			finalMimetype = file.Mimetype
			finalFilename = file.Name

			// Select URL based on size preference
			switch size {
			case "thumb":
				if file.Thumb360 != "" {
					finalURL = file.Thumb360
				} else if file.Thumb480 != "" {
					finalURL = file.Thumb480
				} else if file.Thumb160 != "" {
					finalURL = file.Thumb160
				} else {
					finalURL = file.URLPrivateDownload
				}
			case "medium":
				if file.Thumb720 != "" {
					finalURL = file.Thumb720
				} else if file.Thumb960 != "" {
					finalURL = file.Thumb960
				} else if file.Thumb480 != "" {
					finalURL = file.Thumb480
				} else {
					finalURL = file.URLPrivateDownload
				}
			case "full":
				finalURL = file.URLPrivateDownload
			default:
				finalURL = file.Thumb360
				if finalURL == "" {
					finalURL = file.URLPrivateDownload
				}
			}
		}
	}

	// Use direct URL if we don't have a URL from file_id
	if finalURL == "" && imageURL != "" {
		// Validate URL is from Slack (SSRF prevention)
		if !isSlackURL(imageURL) {
			return mcp.NewToolResultError("image_url must be from a Slack domain (*.slack.com or *.slack-edge.com)"), nil
		}

		finalURL = imageURL
		finalMimetype = mimetype
		if finalMimetype == "" {
			// Default to common image type if not provided
			finalMimetype = "image/png"
		}
		if filename != "" {
			finalFilename = filename
		}
	}

	if finalURL == "" {
		return mcp.NewToolResultError("No image URL available"), nil
	}

	h.logger.Debug("Downloading image",
		zap.String("url", finalURL),
		zap.String("mimetype", finalMimetype),
	)

	// Download the image
	imageData, err := h.downloadImage(ctx, finalURL)
	if err != nil {
		h.logger.Error("Failed to download image", zap.Error(err))
		return mcp.NewToolResultError(fmt.Sprintf("Failed to download image: %v", err)), nil
	}

	h.logger.Debug("Image downloaded",
		zap.Int("bytes", len(imageData)),
		zap.String("file_name", finalFilename),
	)

	// Encode to base64
	base64Data := base64.StdEncoding.EncodeToString(imageData)

	// Create description
	description := fmt.Sprintf("Image: %s (%s, %d bytes)", finalFilename, finalMimetype, len(imageData))

	// Return as ImageContent
	return mcp.NewToolResultImage(description, base64Data, finalMimetype), nil
}

// FilesListHandler lists files accessible to the authenticated user
func (h *FilesHandler) FilesListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	userID := request.GetString("user_id", "")
	tsFrom := request.GetString("ts_from", "")
	tsTo := request.GetString("ts_to", "")
	types := request.GetString("types", "")
	count := int(request.GetInt("count", 100))

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	// Resolve username to ID if needed (starts with @)
	if len(userID) > 0 && userID[0] == '@' {
		usersCache := h.provider.ProvideUsersMap()
		if id, ok := usersCache.UsersInv[userID[1:]]; ok {
			userID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	params := slack.GetFilesParameters{
		Channel: channelID,
		User:    userID,
		Types:   types,
		Count:   count,
	}

	if tsFrom != "" {
		params.TimestampFrom = slack.JSONTime(0) // Will parse properly
	}
	if tsTo != "" {
		params.TimestampTo = slack.JSONTime(0)
	}

	files, paging, err := slackClient.GetFilesContext(ctx, params)
	if err != nil {
		h.logger.Error("Failed to list files",
			zap.String("channel", channelID),
			zap.String("user", userID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list files: %v", err)), nil
	}

	result := map[string]interface{}{
		"files": files,
		"paging": map[string]interface{}{
			"count": paging.Count,
			"total": paging.Total,
			"page":  paging.Page,
			"pages": paging.Pages,
		},
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// FilesDeleteHandler deletes a file
func (h *FilesHandler) FilesDeleteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	fileID := request.GetString("file_id", "")

	if fileID == "" {
		return mcp.NewToolResultError("file_id is required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.DeleteFileContext(ctx, fileID)
	if err != nil {
		h.logger.Error("Failed to delete file",
			zap.String("file_id", fileID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to delete file: %v", err)), nil
	}

	result := map[string]interface{}{
		"success": true,
		"file_id": fileID,
		"message": "File deleted successfully",
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// FilesInfoHandler gets detailed information about a file
func (h *FilesHandler) FilesInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	fileID := request.GetString("file_id", "")
	count := int(request.GetInt("count", 100))
	page := int(request.GetInt("page", 1))

	if fileID == "" {
		return mcp.NewToolResultError("file_id is required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack
	file, comments, paging, err := slackClient.GetFileInfoContext(ctx, fileID, count, page)
	if err != nil {
		h.logger.Error("Failed to get file info",
			zap.String("file_id", fileID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get file info: %v", err)), nil
	}

	result := map[string]interface{}{
		"file":     file,
		"comments": comments,
		"paging": map[string]interface{}{
			"count": paging.Count,
			"total": paging.Total,
			"page":  paging.Page,
			"pages": paging.Pages,
		},
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
