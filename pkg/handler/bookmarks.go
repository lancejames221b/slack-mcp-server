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

type BookmarksHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewBookmarksHandler(provider *provider.ApiProvider, logger *zap.Logger) *BookmarksHandler {
	return &BookmarksHandler{
		provider: provider,
		logger:   logger,
	}
}

// BookmarksAddHandler adds a bookmark to a channel
func (h *BookmarksHandler) BookmarksAddHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	title := request.GetString("title", "")
	bookmarkType := request.GetString("type", "link")
	link := request.GetString("link", "")
	emoji := request.GetString("emoji", "")
	entityID := request.GetString("entity_id", "")
	parentID := request.GetString("parent_id", "")

	if channelID == "" || title == "" {
		return mcp.NewToolResultError("channel_id and title are required"), nil
	}

	if bookmarkType == "link" && link == "" {
		return mcp.NewToolResultError("link is required for bookmark type 'link'"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	params := slack.AddBookmarkParameters{
		Title:    title,
		Type:     bookmarkType,
		Link:     link,
		Emoji:    emoji,
		EntityID: entityID,
		ParentID: parentID,
	}

	bookmark, err := slackClient.AddBookmarkContext(ctx, channelID, params)
	if err != nil {
		h.logger.Error("Failed to add bookmark",
			zap.String("channel", channelID),
			zap.String("title", title),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to add bookmark: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(bookmark, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// BookmarksRemoveHandler removes a bookmark from a channel
func (h *BookmarksHandler) BookmarksRemoveHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	bookmarkID := request.GetString("bookmark_id", "")

	if channelID == "" || bookmarkID == "" {
		return mcp.NewToolResultError("channel_id and bookmark_id are required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.RemoveBookmarkContext(ctx, channelID, bookmarkID)
	if err != nil {
		h.logger.Error("Failed to remove bookmark",
			zap.String("channel", channelID),
			zap.String("bookmark_id", bookmarkID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to remove bookmark: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":     true,
		"channel":     channelID,
		"bookmark_id": bookmarkID,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// BookmarksListHandler lists bookmarks in a channel
func (h *BookmarksHandler) BookmarksListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	bookmarks, err := slackClient.ListBookmarksContext(ctx, channelID)
	if err != nil {
		h.logger.Error("Failed to list bookmarks",
			zap.String("channel", channelID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list bookmarks: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(bookmarks, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// BookmarksEditHandler edits an existing bookmark
func (h *BookmarksHandler) BookmarksEditHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	bookmarkID := request.GetString("bookmark_id", "")
	title := request.GetString("title", "")
	link := request.GetString("link", "")
	emoji := request.GetString("emoji", "")

	if channelID == "" || bookmarkID == "" {
		return mcp.NewToolResultError("channel_id and bookmark_id are required"), nil
	}

	// Resolve channel name to ID if needed
	if len(channelID) > 0 && (channelID[0] == '#' || channelID[0] == '@') {
		channelsCache := h.provider.ProvideChannelsMaps()
		if id, ok := channelsCache.ChannelsInv[channelID[1:]]; ok {
			channelID = id
		}
	}

	slackClient := h.provider.Slack().Raw().Slack
	params := slack.EditBookmarkParameters{}
	if title != "" {
		params.Title = &title
	}
	if link != "" {
		params.Link = link
	}
	if emoji != "" {
		params.Emoji = &emoji
	}

	bookmark, err := slackClient.EditBookmarkContext(ctx, channelID, bookmarkID, params)
	if err != nil {
		h.logger.Error("Failed to edit bookmark",
			zap.String("channel", channelID),
			zap.String("bookmark_id", bookmarkID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to edit bookmark: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(bookmark, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
