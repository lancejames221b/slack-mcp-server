package handler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

type UsersHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewUsersHandler(provider *provider.ApiProvider, logger *zap.Logger) *UsersHandler {
	return &UsersHandler{
		provider: provider,
		logger:   logger,
	}
}

// UsersGetPresenceHandler gets a user's presence status
func (h *UsersHandler) UsersGetPresenceHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	userID := request.GetString("user_id", "")

	if userID == "" {
		return mcp.NewToolResultError("user_id is required"), nil
	}

	// Resolve username to ID if needed (starts with @)
	if userID[0] == '@' {
		usersCache := h.provider.ProvideUsersMap()
		if id, ok := usersCache.UsersInv[userID[1:]]; ok {
			userID = id
		}
	}

	// Get presence using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	presence, err := slackClient.GetUserPresenceContext(ctx, userID)
	if err != nil {
		h.logger.Error("Failed to get user presence",
			zap.String("user", userID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get user presence: %v", err)), nil
	}

	result := map[string]interface{}{
		"user_id":        userID,
		"presence":       presence.Presence,
		"online":         presence.Online,
		"auto_away":      presence.AutoAway,
		"manual_away":    presence.ManualAway,
		"connection_count": presence.ConnectionCount,
		"last_activity":  presence.LastActivity,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// UsersSetPresenceHandler sets the user's presence status
func (h *UsersHandler) UsersSetPresenceHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	presence := request.GetString("presence", "")

	if presence == "" {
		return mcp.NewToolResultError("presence is required (auto or away)"), nil
	}

	if presence != "auto" && presence != "away" {
		return mcp.NewToolResultError("presence must be 'auto' or 'away'"), nil
	}

	// Set presence using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.SetUserPresenceContext(ctx, presence)
	if err != nil {
		h.logger.Error("Failed to set user presence",
			zap.String("presence", presence),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to set user presence: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":  true,
		"presence": presence,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
