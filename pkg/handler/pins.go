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

type PinsHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewPinsHandler(provider *provider.ApiProvider, logger *zap.Logger) *PinsHandler {
	return &PinsHandler{
		provider: provider,
		logger:   logger,
	}
}

// PinsAddHandler pins a message to a channel
func (h *PinsHandler) PinsAddHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")

	if channelID == "" || timestamp == "" {
		return mcp.NewToolResultError("channel_id and timestamp are required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.AddPinContext(ctx, channelID, slack.ItemRef{
		Channel:   channelID,
		Timestamp: timestamp,
	})
	if err != nil {
		h.logger.Error("Failed to pin message",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to pin message: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// PinsRemoveHandler removes a pin from a message
func (h *PinsHandler) PinsRemoveHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	timestamp := request.GetString("timestamp", "")

	if channelID == "" || timestamp == "" {
		return mcp.NewToolResultError("channel_id and timestamp are required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.RemovePinContext(ctx, channelID, slack.ItemRef{
		Channel:   channelID,
		Timestamp: timestamp,
	})
	if err != nil {
		h.logger.Error("Failed to remove pin",
			zap.String("channel", channelID),
			zap.String("timestamp", timestamp),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to remove pin: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":   true,
		"channel":   channelID,
		"timestamp": timestamp,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// PinsListHandler lists all pinned items in a channel
func (h *PinsHandler) PinsListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")

	if channelID == "" {
		return mcp.NewToolResultError("channel_id is required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	pins, _, err := slackClient.ListPinsContext(ctx, channelID)
	if err != nil {
		h.logger.Error("Failed to list pins",
			zap.String("channel", channelID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list pins: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(pins, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
