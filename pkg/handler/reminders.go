package handler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"
)

type RemindersHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewRemindersHandler(provider *provider.ApiProvider, logger *zap.Logger) *RemindersHandler {
	return &RemindersHandler{
		provider: provider,
		logger:   logger,
	}
}

// RemindersAddHandler creates a new reminder
func (h *RemindersHandler) RemindersAddHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	text := request.GetString("text", "")
	time := request.GetString("time", "")
	userID := request.GetString("user_id", "")

	if text == "" || time == "" {
		return mcp.NewToolResultError("text and time are required"), nil
	}

	// Resolve username to ID if needed (starts with @)
	if userID != "" && userID[0] == '@' {
		usersCache := h.provider.ProvideUsersMap()
		if id, ok := usersCache.UsersInv[userID[1:]]; ok {
			userID = id
		}
	}

	// If no user specified, use the authenticated user ID
	if userID == "" {
		authResp := h.provider.Slack().AuthResponse()
		if authResp != nil && authResp.UserID != "" {
			userID = authResp.UserID
		} else {
			return mcp.NewToolResultError("Could not determine authenticated user ID"), nil
		}
	}

	// Add reminder using slack-go API - use AddUserReminder for user reminders
	slackClient := h.provider.Slack().Raw().Slack
	reminder, err := slackClient.AddUserReminderContext(ctx, userID, text, time)
	if err != nil {
		h.logger.Error("Failed to add reminder",
			zap.String("text", text),
			zap.String("time", time),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to add reminder: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":      true,
		"reminder_id":  reminder.ID,
		"text":         reminder.Text,
		"time":         reminder.Time,
		"complete_ts":  reminder.CompleteTS,
		"recurring":    reminder.Recurring,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// RemindersListHandler lists all reminders
func (h *RemindersHandler) RemindersListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// List reminders using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	reminders, err := slackClient.ListRemindersContext(ctx)
	if err != nil {
		h.logger.Error("Failed to list reminders",
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list reminders: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(reminders, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// RemindersDeleteHandler deletes a reminder
func (h *RemindersHandler) RemindersDeleteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	reminderID := request.GetString("reminder_id", "")

	if reminderID == "" {
		return mcp.NewToolResultError("reminder_id is required"), nil
	}

	// Delete reminder using slack-go API
	slackClient := h.provider.Slack().Raw().Slack
	err := slackClient.DeleteReminderContext(ctx, reminderID)
	if err != nil {
		h.logger.Error("Failed to delete reminder",
			zap.String("reminder_id", reminderID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to delete reminder: %v", err)), nil
	}

	result := map[string]interface{}{
		"success":     true,
		"reminder_id": reminderID,
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
