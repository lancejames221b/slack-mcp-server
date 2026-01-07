package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/slack-go/slack"
	"go.uber.org/zap"
)

type UserGroupsHandler struct {
	provider *provider.ApiProvider
	logger   *zap.Logger
}

func NewUserGroupsHandler(provider *provider.ApiProvider, logger *zap.Logger) *UserGroupsHandler {
	return &UserGroupsHandler{
		provider: provider,
		logger:   logger,
	}
}

// UserGroupsListHandler lists all user groups
func (h *UserGroupsHandler) UserGroupsListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	includeDisabled := request.GetBool("include_disabled", false)
	includeCount := request.GetBool("include_count", false)
	includeUsers := request.GetBool("include_users", false)

	slackClient := h.provider.Slack().Raw().Slack

	options := []slack.GetUserGroupsOption{}
	if includeDisabled {
		options = append(options, slack.GetUserGroupsOptionIncludeDisabled(true))
	}
	if includeCount {
		options = append(options, slack.GetUserGroupsOptionIncludeCount(true))
	}
	if includeUsers {
		options = append(options, slack.GetUserGroupsOptionIncludeUsers(true))
	}

	groups, err := slackClient.GetUserGroupsContext(ctx, options...)
	if err != nil {
		h.logger.Error("Failed to list user groups",
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list user groups: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(groups, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// UserGroupsCreateHandler creates a new user group
func (h *UserGroupsHandler) UserGroupsCreateHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name := request.GetString("name", "")
	handle := request.GetString("handle", "")
	description := request.GetString("description", "")
	channels := request.GetString("channels", "")

	if name == "" {
		return mcp.NewToolResultError("name is required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack

	userGroup := slack.UserGroup{
		Name:        name,
		Handle:      handle,
		Description: description,
	}

	// Set channels on the userGroup directly if provided
	if channels != "" {
		channelList := strings.Split(channels, ",")
		for i, ch := range channelList {
			channelList[i] = strings.TrimSpace(ch)
		}
		userGroup.Prefs.Channels = channelList
	}

	group, err := slackClient.CreateUserGroupContext(ctx, userGroup)
	if err != nil {
		h.logger.Error("Failed to create user group",
			zap.String("name", name),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create user group: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(group, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// UserGroupsUpdateHandler updates an existing user group
func (h *UserGroupsHandler) UserGroupsUpdateHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	usergroupID := request.GetString("usergroup_id", "")
	name := request.GetString("name", "")
	handle := request.GetString("handle", "")
	description := request.GetString("description", "")
	channels := request.GetString("channels", "")

	if usergroupID == "" {
		return mcp.NewToolResultError("usergroup_id is required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack

	options := []slack.UpdateUserGroupsOption{}
	if name != "" {
		options = append(options, slack.UpdateUserGroupsOptionName(name))
	}
	if handle != "" {
		options = append(options, slack.UpdateUserGroupsOptionHandle(handle))
	}
	if description != "" {
		options = append(options, slack.UpdateUserGroupsOptionDescription(&description))
	}
	if channels != "" {
		channelList := strings.Split(channels, ",")
		for i, ch := range channelList {
			channelList[i] = strings.TrimSpace(ch)
		}
		options = append(options, slack.UpdateUserGroupsOptionChannels(channelList))
	}

	group, err := slackClient.UpdateUserGroupContext(ctx, usergroupID, options...)
	if err != nil {
		h.logger.Error("Failed to update user group",
			zap.String("usergroup_id", usergroupID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update user group: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(group, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// UserGroupsDisableHandler disables a user group
func (h *UserGroupsHandler) UserGroupsDisableHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	usergroupID := request.GetString("usergroup_id", "")

	if usergroupID == "" {
		return mcp.NewToolResultError("usergroup_id is required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack
	group, err := slackClient.DisableUserGroupContext(ctx, usergroupID)
	if err != nil {
		h.logger.Error("Failed to disable user group",
			zap.String("usergroup_id", usergroupID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to disable user group: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(group, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// UserGroupsUsersListHandler lists users in a user group
func (h *UserGroupsHandler) UserGroupsUsersListHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	usergroupID := request.GetString("usergroup_id", "")
	includeDisabled := request.GetBool("include_disabled", false)

	if usergroupID == "" {
		return mcp.NewToolResultError("usergroup_id is required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack

	options := []slack.GetUserGroupMembersOption{}
	if includeDisabled {
		options = append(options, slack.GetUserGroupMembersOptionIncludeDisabled(true))
	}

	users, err := slackClient.GetUserGroupMembersContext(ctx, usergroupID, options...)
	if err != nil {
		h.logger.Error("Failed to list user group members",
			zap.String("usergroup_id", usergroupID),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list user group members: %v", err)), nil
	}

	// Enrich with user names if possible
	usersCache := h.provider.ProvideUsersMap()
	enrichedUsers := make([]map[string]string, 0, len(users))
	for _, userID := range users {
		user := map[string]string{"id": userID}
		if userData, ok := usersCache.Users[userID]; ok {
			user["name"] = userData.Name
		}
		enrichedUsers = append(enrichedUsers, user)
	}

	result := map[string]interface{}{
		"usergroup_id": usergroupID,
		"users":        enrichedUsers,
		"count":        len(users),
	}

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}

// UserGroupsUsersUpdateHandler updates the users in a user group
func (h *UserGroupsHandler) UserGroupsUsersUpdateHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	usergroupID := request.GetString("usergroup_id", "")
	users := request.GetString("users", "")

	if usergroupID == "" || users == "" {
		return mcp.NewToolResultError("usergroup_id and users are required"), nil
	}

	slackClient := h.provider.Slack().Raw().Slack

	userList := strings.Split(users, ",")
	for i, u := range userList {
		userList[i] = strings.TrimSpace(u)
		// Resolve username to ID if needed (starts with @)
		if len(userList[i]) > 0 && userList[i][0] == '@' {
			usersCache := h.provider.ProvideUsersMap()
			if id, ok := usersCache.UsersInv[userList[i][1:]]; ok {
				userList[i] = id
			}
		}
	}

	group, err := slackClient.UpdateUserGroupMembersContext(ctx, usergroupID, strings.Join(userList, ","))
	if err != nil {
		h.logger.Error("Failed to update user group members",
			zap.String("usergroup_id", usergroupID),
			zap.String("users", users),
			zap.Error(err),
		)
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update user group members: %v", err)), nil
	}

	resultJSON, _ := json.MarshalIndent(group, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
