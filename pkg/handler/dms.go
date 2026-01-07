package handler

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/gocarina/gocsv"
	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/slack-go/slack"
	"go.uber.org/zap"
)

type DMActivity struct {
	ChannelID   string `json:"channelID" csv:"channelID"`
	ChannelName string `json:"channelName" csv:"channelName"`
	ChannelType string `json:"channelType" csv:"channelType"`
	IsGroupDM   bool   `json:"isGroupDM" csv:"isGroupDM"`
	MemberCount int    `json:"memberCount" csv:"memberCount"`
	UnreadCount int    `json:"unreadCount" csv:"unreadCount"`
	LastMessage string `json:"lastMessage" csv:"lastMessage"`
	LastTime    string `json:"lastTime" csv:"lastTime"`
	Cursor      string `json:"cursor" csv:"cursor"`
}

type DMsHandler struct {
	apiProvider *provider.ApiProvider
	logger      *zap.Logger
}

func NewDMsHandler(apiProvider *provider.ApiProvider, logger *zap.Logger) *DMsHandler {
	return &DMsHandler{
		apiProvider: apiProvider,
		logger:      logger,
	}
}

// CheckDMsHandler retrieves recent activity from all direct messages (1-on-1) and group DMs (MPIMs)
func (dh *DMsHandler) CheckDMsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dh.logger.Debug("CheckDMsHandler called")

	if ready, err := dh.apiProvider.IsReady(); !ready {
		dh.logger.Error("API provider not ready", zap.Error(err))
		return nil, err
	}

	// Get parameters
	limit := request.GetInt("limit", 10)
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}

	timeWindow := request.GetString("time_window", "1d")

	dh.logger.Debug("Request parameters",
		zap.Int("limit", limit),
		zap.String("time_window", timeWindow),
	)

	// Parse time window
	oldest, err := parseTimeWindow(timeWindow)
	if err != nil {
		dh.logger.Error("Invalid time_window", zap.Error(err))
		return nil, fmt.Errorf("invalid time_window: %v", err)
	}

	// Get all DMs and MPIMs from cache
	channels := dh.apiProvider.ProvideChannelsMaps().Channels
	dh.logger.Debug("Retrieved channels from provider", zap.Int("count", len(channels)))

	var dmChannels []provider.Channel
	for _, ch := range channels {
		if ch.IsIM || ch.IsMpIM {
			dmChannels = append(dmChannels, ch)
		}
	}

	dh.logger.Debug("Filtered DM channels", zap.Int("count", len(dmChannels)))

	// Fetch recent messages for each DM
	var activities []DMActivity
	for _, ch := range dmChannels {
		params := &slack.GetConversationHistoryParameters{
			ChannelID: ch.ID,
			Limit:     1, // Just need the latest message
			Oldest:    oldest,
		}

		history, err := dh.apiProvider.Slack().GetConversationHistoryContext(ctx, params)
		if err != nil {
			dh.logger.Debug("Failed to get history for channel",
				zap.String("channel_id", ch.ID),
				zap.String("channel_name", ch.Name),
				zap.Error(err),
			)
			continue
		}

		if len(history.Messages) == 0 {
			continue
		}

		latestMsg := history.Messages[0]
		channelType := "dm"
		if ch.IsMpIM {
			channelType = "group_dm"
		}

		activity := DMActivity{
			ChannelID:   ch.ID,
			ChannelName: ch.Name,
			ChannelType: channelType,
			IsGroupDM:   ch.IsMpIM,
			MemberCount: ch.MemberCount,
			LastMessage: latestMsg.Text,
			LastTime:    latestMsg.Timestamp,
		}

		activities = append(activities, activity)
	}

	// Sort by timestamp (most recent first)
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].LastTime > activities[j].LastTime
	})

	// Apply limit
	if len(activities) > limit {
		activities = activities[:limit]
	}

	dh.logger.Debug("Returning DM activities", zap.Int("count", len(activities)))

	csvBytes, err := gocsv.MarshalBytes(&activities)
	if err != nil {
		dh.logger.Error("Failed to marshal activities to CSV", zap.Error(err))
		return nil, err
	}

	return mcp.NewToolResultText(string(csvBytes)), nil
}

// parseTimeWindow converts time window strings like "1d", "2d", "1w" to Unix timestamp
func parseTimeWindow(window string) (string, error) {
	now := time.Now()
	var duration time.Duration

	switch window {
	case "1d":
		duration = 24 * time.Hour
	case "2d":
		duration = 48 * time.Hour
	case "1w", "7d":
		duration = 7 * 24 * time.Hour
	case "30d":
		duration = 30 * 24 * time.Hour
	case "90d":
		duration = 90 * 24 * time.Hour
	default:
		return "", fmt.Errorf("unsupported time window: %s", window)
	}

	oldest := now.Add(-duration)
	return fmt.Sprintf("%d.%d", oldest.Unix(), 0), nil
}
