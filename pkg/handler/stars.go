package handler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/slack-go/slack"
	"go.uber.org/zap"
)

type StarsHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewStarsHandler(provider *provider.ApiProvider, logger *zap.Logger) *StarsHandler {
	return &StarsHandler{
		provider: provider,
		logger:   logger,
	}
}

// StarsAddHandler adds a star to an item (message, file, channel)
func (h *StarsHandler) StarsAddHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")
	fileID := request.GetString("file_id", "")

	if channelID == "" && fileID == "" {
		return mcp.NewToolResultError("Either channel_id (with optional timestamp) or file_id is required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack

	var ref slack.ItemRef
	if fileID != "" {
		ref = slack.ItemRef{File: fileID}
	} else {
		ref = slack.ItemRef{
			Channel:   channelID,
			Timestamp: timestamp,
		}
	}

	err := slackClient.AddStarContext(ctx, channelID, ref)
	if err != nil {
		h.logger.Error("Failed to add star",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.String("file_id", fileID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to add star: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
		"file_id":   fileID,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// StarsRemoveHandler removes a star from an item
func (h *StarsHandler) StarsRemoveHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")
	fileID := request.GetString("file_id", "")

	if channelID == "" && fileID == "" {
		return mcp.NewToolResultError("Either channel_id (with optional timestamp) or file_id is required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack

	var ref slack.ItemRef
	if fileID != "" {
		ref = slack.ItemRef{File: fileID}
	} else {
		ref = slack.ItemRef{
			Channel:   channelID,
			Timestamp: timestamp,
		}
	}

	err := slackClient.RemoveStarContext(ctx, channelID, ref)
	if err != nil {
		h.logger.Error("Failed to remove star",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.String("file_id", fileID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to remove star: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
		"file_id":   fileID,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// StarsListHandler lists starred items
func (h *StarsHandler) StarsListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	page := int(request.GetInt("page", 1))
	limit := int(request.GetInt("limit", 100))

	slackClient := h.provider.Slack().Raw().Slack
	params := slack.StarsParameters{
		Count: limit,
		Page:  page,
	}

	items, paging, err := slackClient.GetStarredContext(ctx, params)
	if err != nil {
		h.logger.Error("Failed to list stars",
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list stars: %v", err)), nil
	}

	result := map[string]interface{}{
		"items": items,
		"paging": map[string]interface{}{
			"page":  paging.Page,
			"pages": paging.Pages,
			"total": paging.Total,
		},
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
