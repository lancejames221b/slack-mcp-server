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

type MessagesHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewMessagesHandler(provider *provider.ApiProvider, logger *zap.Logger) *MessagesHandler {
	return &MessagesHandler{
		provider: provider,
		logger:   logger,
	}
}

// MessagesUpdateHandler updates an existing message
func (h *MessagesHandler) MessagesUpdateHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")
	text := request.GetString("text", "")

	if channelID == "" || timestamp == "" || text == "" {
		return mcp.NewToolResultError("channel_id, timestamp, and text are required"), nil
	}

	// Resolve channel name to ID if needed
	if channelID[0] == '#' || channelID[0] == '@' {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	// Update message using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	_, _, _, err := slackClient.UpdateMessageContext(ctx, channelID, timestamp, slack.MsgOptionText(text, false))
	if err != nil {
		h.logger.Error("Failed to update message",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update message: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
		"text":      text,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// MessagesDeleteHandler deletes a message
func (h *MessagesHandler) MessagesDeleteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")

	if channelID == "" || timestamp == "" {
		return mcp.NewToolResultError("channel_id and timestamp are required"), nil
	}

	// Resolve channel name to ID if needed
	if channelID[0] == '#' || channelID[0] == '@' {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	// Delete message using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	_, _, err := slackClient.DeleteMessageContext(ctx, channelID, timestamp)
	if err != nil {
		h.logger.Error("Failed to delete message",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to delete message: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
