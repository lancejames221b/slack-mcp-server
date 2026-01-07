package handler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

type DNDHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewDNDHandler(provider *provider.ApiProvider, logger *zap.Logger) *DNDHandler {
	return &DNDHandler{
		provider: provider,
		logger:   logger,
	}
}

// DNDInfoHandler gets DND status for a user
func (h *DNDHandler) DNDInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	userID := request.GetString("user_id", "")

	// Resolve username to ID if needed (starts with @)
	if len(userID) > 0 && userID[0] == '@' {
		usersCache := h.provider.ProvideUsersMap()
		if id, ok := usersCache.UsersInv[userID[1:]]; ok {
			userID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack

	var dndStatus interface{}
	var err error

	if userID != "" {
		dndStatus, err = slackClient.GetDNDInfoContext(ctx, &userID)
	} else {
		dndStatus, err = slackClient.GetDNDInfoContext(ctx, nil)
	}

	if err != nil {
		h.logger.Error("Failed to get DND info",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get DND info: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(dndStatus, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// DNDSetSnoozeHandler sets snooze (DND) for a duration
func (h *DNDHandler) DNDSetSnoozeHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	minutes := int(request.GetInt("num_minutes", 60))

	slackClient := h.provider.Slack().Raw().Slack
	snoozeStatus, err := slackClient.SetSnoozeContext(ctx, minutes)
	if err != nil {
		h.logger.Error("Failed to set snooze",
			zap.Int("minutes", minutes),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to set snooze: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(snoozeStatus, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// DNDEndSnoozeHandler ends the current snooze
func (h *DNDHandler) DNDEndSnoozeHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	slackClient := h.provider.Slack().Raw().Slack
	snoozeStatus, err := slackClient.EndSnoozeContext(ctx)
	if err != nil {
		h.logger.Error("Failed to end snooze",
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to end snooze: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(snoozeStatus, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// DNDEndDNDHandler ends the current DND session
func (h *DNDHandler) DNDEndDNDHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.EndDNDContext(ctx)
	if err != nil {
		h.logger.Error("Failed to end DND",
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to end DND: %v", err)), nil
	}

	result := map[string]interface{}{
		"success": true,
		"message": "DND ended successfully",
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
