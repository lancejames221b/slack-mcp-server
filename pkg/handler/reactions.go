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

type ReactionsHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewReactionsHandler(provider *provider.ApiProvider, logger *zap.Logger) *ReactionsHandler {
	return &ReactionsHandler{
		provider: provider,
		logger:   logger,
	}
}

// ReactionsAddHandler adds a reaction to a message
func (h *ReactionsHandler) ReactionsAddHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")
	name := request.GetString("name", "")

	if channelID == "" || timestamp == "" || name == "" {
		return mcp.NewToolResultError("channel_id, timestamp, and name are required"), nil
	}

	// Resolve channel name to ID if needed
	if channelID[0] == '#' || channelID[0] == '@' {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	// Add reaction using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	itemRef := slack.ItemRef{
		Channel:   channelID,
		Timestamp: timestamp,
	}

	err := slackClient.AddReactionContext(ctx, name, itemRef)
	if err != nil {
		h.logger.Error("Failed to add reaction",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.String("name", name),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to add reaction: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
		"reaction":  name,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// ReactionsRemoveHandler removes a reaction from a message
func (h *ReactionsHandler) ReactionsRemoveHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")
	name := request.GetString("name", "")

	if channelID == "" || timestamp == "" || name == "" {
		return mcp.NewToolResultError("channel_id, timestamp, and name are required"), nil
	}

	// Resolve channel name to ID if needed
	if channelID[0] == '#' || channelID[0] == '@' {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	// Remove reaction using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	itemRef := slack.ItemRef{
		Channel:   channelID,
		Timestamp: timestamp,
	}

	err := slackClient.RemoveReactionContext(ctx, name, itemRef)
	if err != nil {
		h.logger.Error("Failed to remove reaction",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.String("name", name),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to remove reaction: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
		"reaction":  name,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// ReactionsGetHandler gets reactions for a message
func (h *ReactionsHandler) ReactionsGetHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	// Get reactions using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	itemRef := slack.ItemRef{
		Channel:   channelID,
		Timestamp: timestamp,
	}

	reactions, err := slackClient.GetReactionsContext(ctx, itemRef, slack.GetReactionsParameters{})
	if err != nil {
		h.logger.Error("Failed to get reactions",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get reactions: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(reactions, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
