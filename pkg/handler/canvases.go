package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

type CanvasesHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewCanvasesHandler(provider *provider.ApiProvider, logger *zap.Logger) *CanvasesHandler {
	return &CanvasesHandler{
		provider: provider,
		logger:   logger,
	}
}

// slackAPICall makes a direct API call to Slack (for APIs not in slack-go)
func (h *CanvasesHandler) slackAPICall(ctx context.Context, method string, body map[string]interface{}) (map[string]interface{}, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://slack.com/api/"+method, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Get token from environment
	token := os.Getenv("SLACK_MCP_XOXP_TOKEN")
	if token == "" {
		token = os.Getenv("SLACK_MCP_XOXC_TOKEN")
	}

	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if ok, exists := result["ok"].(bool); exists && !ok {
		errMsg := "unknown error"
		if e, ok := result["error"].(string); ok {
			errMsg = e
		}
		return nil, fmt.Errorf("API error: %s", errMsg)
	}

	return result, nil
}

// CanvasesCreateHandler creates a new canvas
func (h *CanvasesHandler) CanvasesCreateHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	title := request.GetString("title", "")
	documentContent := request.GetString("document_content", "")

	body := map[string]interface{}{}
	if title != "" {
		body["title"] = title
	}
	if documentContent != "" {
		// Canvas document content uses a specific markdown format
		body["document_content"] = map[string]interface{}{
			"type":     "markdown",
			"markdown": documentContent,
		}
	}

	result, err := h.slackAPICall(ctx, "canvases.create", body)
	if err != nil {
		h.logger.Error("Failed to create canvas",
			zap.String("title", title),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create canvas: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// CanvasesEditHandler edits an existing canvas
func (h *CanvasesHandler) CanvasesEditHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	canvasID := request.GetString("canvas_id", "")
	documentContent := request.GetString("document_content", "")

	if canvasID == "" {
		return mcp.NewToolResultError("canvas_id is required"), nil
	}

	body := map[string]interface{}{
		"canvas_id": canvasID,
	}

	// Build changes array
	changes := []map[string]interface{}{}
	if documentContent != "" {
		changes = append(changes, map[string]interface{}{
			"operation": "replace",
			"document_content": map[string]interface{}{
				"type":     "markdown",
				"markdown": documentContent,
			},
		})
	}

	if len(changes) > 0 {
		body["changes"] = changes
	}

	result, err := h.slackAPICall(ctx, "canvases.edit", body)
	if err != nil {
		h.logger.Error("Failed to edit canvas",
			zap.String("canvas_id", canvasID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to edit canvas: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// CanvasesDeleteHandler deletes a canvas
func (h *CanvasesHandler) CanvasesDeleteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	canvasID := request.GetString("canvas_id", "")

	if canvasID == "" {
		return mcp.NewToolResultError("canvas_id is required"), nil
	}

	body := map[string]interface{}{
		"canvas_id": canvasID,
	}

	result, err := h.slackAPICall(ctx, "canvases.delete", body)
	if err != nil {
		h.logger.Error("Failed to delete canvas",
			zap.String("canvas_id", canvasID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to delete canvas: %v", err)), nil
	}

	// Add success info
	result["success"] = true
	result["canvas_id"] = canvasID

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// CanvasesAccessSetHandler sets access permissions for a canvas
func (h *CanvasesHandler) CanvasesAccessSetHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	canvasID := request.GetString("canvas_id", "")
	accessLevel := request.GetString("access_level", "")
	channelIDs := request.GetString("channel_ids", "")
	userIDs := request.GetString("user_ids", "")

	if canvasID == "" {
		return mcp.NewToolResultError("canvas_id is required"), nil
	}

	body := map[string]interface{}{
		"canvas_id": canvasID,
	}

	if accessLevel != "" {
		body["access_level"] = accessLevel
	}

	if channelIDs != "" {
		body["channel_ids"] = channelIDs
	}

	if userIDs != "" {
		body["user_ids"] = userIDs
	}

	result, err := h.slackAPICall(ctx, "canvases.access.set", body)
	if err != nil {
		h.logger.Error("Failed to set canvas access",
			zap.String("canvas_id", canvasID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to set canvas access: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
