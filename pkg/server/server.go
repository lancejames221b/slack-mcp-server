package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/korotovsky/slack-mcp-server/pkg/handler"
	"github.com/korotovsky/slack-mcp-server/pkg/provider"
	"github.com/korotovsky/slack-mcp-server/pkg/server/auth"
	"github.com/korotovsky/slack-mcp-server/pkg/text"
	"github.com/korotovsky/slack-mcp-server/pkg/version"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"go.uber.org/zap"
)

type MCPServer struct {
	server *server.MCPServer
	logger *zap.Logger
}

func NewMCPServer(provider *provider.ApiProvider, logger *zap.Logger) *MCPServer {
	s := server.NewMCPServer(
		"Slack MCP Server",
		version.Version,
		server.WithLogging(),
		server.WithRecovery(),
		server.WithToolHandlerMiddleware(buildLoggerMiddleware(logger)),
		server.WithToolHandlerMiddleware(auth.BuildMiddleware(provider.ServerTransport(), logger)),
	)

	conversationsHandler := handler.NewConversationsHandler(provider, logger)

	s.AddTool(mcp.NewTool("conversations_history",
		mcp.WithDescription("Get messages from the channel (or DM) by channel_id, the last row/column in the response is used as 'cursor' parameter for pagination if not empty"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("    - `channel_id` (string): ID of the channel in format Cxxxxxxxxxx or its name starting with #... or @... aka #general or @username_dm."),
		),
		mcp.WithBoolean("include_activity_messages",
			mcp.Description("If true, the response will include activity messages such as 'channel_join' or 'channel_leave'. Default is boolean false."),
			mcp.DefaultBool(false),
		),
		mcp.WithString("cursor",
			mcp.Description("Cursor for pagination. Use the value of the last row and column in the response as next_cursor field returned from the previous request."),
		),
		mcp.WithString("limit",
			mcp.DefaultString("1d"),
			mcp.Description("Limit of messages to fetch in format of maximum ranges of time (e.g. 1d - 1 day, 1w - 1 week, 30d - 30 days, 90d - 90 days which is a default limit for free tier history) or number of messages (e.g. 50). Must be empty when 'cursor' is provided."),
		),
	), conversationsHandler.ConversationsHistoryHandler)

	s.AddTool(mcp.NewTool("conversations_replies",
		mcp.WithDescription("Get a thread of messages posted to a conversation by channelID and thread_ts, the last row/column in the response is used as 'cursor' parameter for pagination if not empty"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel in format Cxxxxxxxxxx or its name starting with #... or @... aka #general or @username_dm."),
		),
		mcp.WithString("thread_ts",
			mcp.Required(),
			mcp.Description("Unique identifier of either a thread's parent message or a message in the thread. ts must be the timestamp in format 1234567890.123456 of an existing message with 0 or more replies."),
		),
		mcp.WithBoolean("include_activity_messages",
			mcp.Description("If true, the response will include activity messages such as 'channel_join' or 'channel_leave'. Default is boolean false."),
			mcp.DefaultBool(false),
		),
		mcp.WithString("cursor",
			mcp.Description("Cursor for pagination. Use the value of the last row and column in the response as next_cursor field returned from the previous request."),
		),
		mcp.WithString("limit",
			mcp.DefaultString("1d"),
			mcp.Description("Limit of messages to fetch in format of maximum ranges of time (e.g. 1d - 1 day, 30d - 30 days, 90d - 90 days which is a default limit for free tier history) or number of messages (e.g. 50). Must be empty when 'cursor' is provided."),
		),
	), conversationsHandler.ConversationsRepliesHandler)

	s.AddTool(mcp.NewTool("conversations_add_message",
		mcp.WithDescription("Add a message to a public channel, private channel, or direct message (DM, or IM) conversation by channel_id and thread_ts."),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel in format Cxxxxxxxxxx or its name starting with #... or @... aka #general or @username_dm."),
		),
		mcp.WithString("thread_ts",
			mcp.Description("Unique identifier of either a thread's parent message or a message in the thread_ts must be the timestamp in format 1234567890.123456 of an existing message with 0 or more replies. Optional, if not provided the message will be added to the channel itself, otherwise it will be added to the thread."),
		),
		mcp.WithString("payload",
			mcp.Description("Message payload in specified content_type format. Example: 'Hello, world!' for text/plain or '# Hello, world!' for text/markdown."),
		),
		mcp.WithString("content_type",
			mcp.DefaultString("text/markdown"),
			mcp.Description("Content type of the message. Default is 'text/markdown'. Allowed values: 'text/markdown', 'text/plain'."),
		),
	), conversationsHandler.ConversationsAddMessageHandler)

	s.AddTool(mcp.NewTool("conversations_search_messages",
		mcp.WithDescription("Search messages in a public channel, private channel, or direct message (DM, or IM) conversation using filters. All filters are optional, if not provided then search_query is required."),
		mcp.WithString("search_query",
			mcp.Description("Search query to filter messages. Example: 'marketing report' or full URL of Slack message e.g. 'https://slack.com/archives/C1234567890/p1234567890123456', then the tool will return a single message matching given URL, herewith all other parameters will be ignored."),
		),
		mcp.WithString("filter_in_channel",
			mcp.Description("Filter messages in a specific channel by its ID or name. Example: 'C1234567890' or '#general'. If not provided, all channels will be searched."),
		),
		mcp.WithString("filter_in_im_or_mpim",
			mcp.Description("Filter messages in a direct message (DM) or multi-person direct message (MPIM) conversation by its ID or name. Example: 'D1234567890' or '@username_dm'. If not provided, all DMs and MPIMs will be searched."),
		),
		mcp.WithString("filter_users_with",
			mcp.Description("Filter messages with a specific user by their ID or display name in threads and DMs. Example: 'U1234567890' or '@username'. If not provided, all threads and DMs will be searched."),
		),
		mcp.WithString("filter_users_from",
			mcp.Description("Filter messages from a specific user by their ID or display name. Example: 'U1234567890' or '@username'. If not provided, all users will be searched."),
		),
		mcp.WithString("filter_date_before",
			mcp.Description("Filter messages sent before a specific date in format 'YYYY-MM-DD'. Example: '2023-10-01', 'July', 'Yesterday' or 'Today'. If not provided, all dates will be searched."),
		),
		mcp.WithString("filter_date_after",
			mcp.Description("Filter messages sent after a specific date in format 'YYYY-MM-DD'. Example: '2023-10-01', 'July', 'Yesterday' or 'Today'. If not provided, all dates will be searched."),
		),
		mcp.WithString("filter_date_on",
			mcp.Description("Filter messages sent on a specific date in format 'YYYY-MM-DD'. Example: '2023-10-01', 'July', 'Yesterday' or 'Today'. If not provided, all dates will be searched."),
		),
		mcp.WithString("filter_date_during",
			mcp.Description("Filter messages sent during a specific period in format 'YYYY-MM-DD'. Example: 'July', 'Yesterday' or 'Today'. If not provided, all dates will be searched."),
		),
		mcp.WithBoolean("filter_threads_only",
			mcp.Description("If true, the response will include only messages from threads. Default is boolean false."),
		),
		mcp.WithString("cursor",
			mcp.DefaultString(""),
			mcp.Description("Cursor for pagination. Use the value of the last row and column in the response as next_cursor field returned from the previous request."),
		),
		mcp.WithNumber("limit",
			mcp.DefaultNumber(20),
			mcp.Description("The maximum number of items to return. Must be an integer between 1 and 100."),
		),
	), conversationsHandler.ConversationsSearchHandler)

	remindersHandler := handler.NewRemindersHandler(provider, logger)

	s.AddTool(mcp.NewTool("reminders_add",
		mcp.WithDescription("Create a new reminder"),
		mcp.WithString("text",
			mcp.Required(),
			mcp.Description("The text of the reminder"),
		),
		mcp.WithString("time",
			mcp.Required(),
			mcp.Description("When to send the reminder (e.g., 'in 30 minutes', '2pm', 'tomorrow at 9am', '2025-01-15 14:00')"),
		),
		mcp.WithString("user_id",
			mcp.Description("Optional user ID or @username to set reminder for (defaults to yourself)"),
		),
	), remindersHandler.RemindersAddHandler)

	s.AddTool(mcp.NewTool("reminders_list",
		mcp.WithDescription("List all reminders"),
	), remindersHandler.RemindersListHandler)

	s.AddTool(mcp.NewTool("reminders_delete",
		mcp.WithDescription("Delete a reminder"),
		mcp.WithString("reminder_id",
			mcp.Required(),
			mcp.Description("ID of the reminder to delete"),
		),
	), remindersHandler.RemindersDeleteHandler)

	dmsHandler := handler.NewDMsHandler(provider, logger)

	s.AddTool(mcp.NewTool("check_dms",
		mcp.WithDescription("Check all direct messages (DMs) for recent activity. This retrieves recent messages from all 1-on-1 DMs and multi-person DMs (MPIMs), making it easy to see what messages you've received across all your direct conversations."),
		mcp.WithNumber("limit",
			mcp.DefaultNumber(10),
			mcp.Description("Maximum number of recent messages to retrieve per DM conversation. Must be between 1 and 100. Default is 10."),
		),
		mcp.WithString("time_window",
			mcp.DefaultString("1d"),
			mcp.Description("Time window to check for messages in duration format. Examples: '1d' (1 day), '2d' (2 days), '1w' (1 week), '30d' (30 days). Default is '1d'."),
		),
	), dmsHandler.CheckDMsHandler)

	usersHandler := handler.NewUsersHandler(provider, logger)

	s.AddTool(mcp.NewTool("users_get_presence",
		mcp.WithDescription("Get a user's presence status"),
		mcp.WithString("user_id",
			mcp.Required(),
			mcp.Description("User ID or @username to check presence for"),
		),
	), usersHandler.UsersGetPresenceHandler)

	s.AddTool(mcp.NewTool("users_set_presence",
		mcp.WithDescription("Set your own presence status"),
		mcp.WithString("presence",
			mcp.Required(),
			mcp.Description("Presence status: 'auto' (automatic presence) or 'away'"),
		),
	), usersHandler.UsersSetPresenceHandler)

	filesHandler := handler.NewFilesHandler(provider, logger)

	s.AddTool(mcp.NewTool("files_upload",
		mcp.WithDescription("Upload a file to a channel or DM"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("filepath",
			mcp.Required(),
			mcp.Description("Absolute path to the file to upload"),
		),
		mcp.WithString("filename",
			mcp.Description("Optional filename to display in Slack (defaults to file basename)"),
		),
		mcp.WithString("title",
			mcp.Description("Optional title for the file"),
		),
		mcp.WithString("comment",
			mcp.Description("Optional comment/message to accompany the file"),
		),
		mcp.WithString("thread_ts",
			mcp.Description("Optional thread timestamp to upload file to a thread"),
		),
	), filesHandler.FilesUploadHandler)

	s.AddTool(mcp.NewTool("files_get_image",
		mcp.WithDescription("Fetch an image file from Slack and return it as base64-encoded data for AI visual analysis. Use this after seeing image metadata in messages to actually view the image content."),
		mcp.WithString("file_id",
			mcp.Description("The Slack file ID (obtained from message file metadata). Optional if image_url provided."),
		),
		mcp.WithString("image_url",
			mcp.Description("Direct URL from message file metadata (thumbUrl). Use this if file_id fails with missing_scope."),
		),
		mcp.WithString("mimetype",
			mcp.Description("MIME type (e.g. 'image/png'). Required when using image_url."),
		),
		mcp.WithString("filename",
			mcp.Description("Original filename for display. Optional."),
		),
		mcp.WithString("size",
			mcp.DefaultString("thumb"),
			mcp.Description("Image size to fetch: 'thumb' (360px, default), 'medium' (720-960px), or 'full' (original resolution)"),
		),
	), filesHandler.FilesGetImageHandler)

	s.AddTool(mcp.NewTool("files_list",
		mcp.WithDescription("List files accessible to the authenticated user"),
		mcp.WithString("channel_id",
			mcp.Description("Filter by channel ID or name (e.g., #general or C1234567890)"),
		),
		mcp.WithString("user_id",
			mcp.Description("Filter by user ID or @username"),
		),
		mcp.WithString("ts_from",
			mcp.Description("Filter files created after this timestamp"),
		),
		mcp.WithString("ts_to",
			mcp.Description("Filter files created before this timestamp"),
		),
		mcp.WithString("types",
			mcp.Description("Filter by file types. Comma-separated: 'all', 'spaces', 'snippets', 'images', 'gdocs', 'zips', 'pdfs'"),
		),
		mcp.WithNumber("count",
			mcp.DefaultNumber(100),
			mcp.Description("Number of files to return (default 100, max 1000)"),
		),
	), filesHandler.FilesListHandler)

	s.AddTool(mcp.NewTool("files_delete",
		mcp.WithDescription("Delete a file"),
		mcp.WithString("file_id",
			mcp.Required(),
			mcp.Description("The ID of the file to delete"),
		),
	), filesHandler.FilesDeleteHandler)

	s.AddTool(mcp.NewTool("files_info",
		mcp.WithDescription("Get detailed information about a file including comments"),
		mcp.WithString("file_id",
			mcp.Required(),
			mcp.Description("The ID of the file to get info for"),
		),
		mcp.WithNumber("count",
			mcp.DefaultNumber(100),
			mcp.Description("Number of comments to return per page"),
		),
		mcp.WithNumber("page",
			mcp.DefaultNumber(1),
			mcp.Description("Page number for comment pagination"),
		),
	), filesHandler.FilesInfoHandler)

	// Pins handlers
	pinsHandler := handler.NewPinsHandler(provider, logger)

	s.AddTool(mcp.NewTool("pins_add",
		mcp.WithDescription("Pin a message to a channel"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message to pin in format 1234567890.123456"),
		),
	), pinsHandler.PinsAddHandler)

	s.AddTool(mcp.NewTool("pins_remove",
		mcp.WithDescription("Remove a pinned message from a channel"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message to unpin in format 1234567890.123456"),
		),
	), pinsHandler.PinsRemoveHandler)

	s.AddTool(mcp.NewTool("pins_list",
		mcp.WithDescription("List pinned messages in a channel"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
	), pinsHandler.PinsListHandler)

	// Stars handlers
	starsHandler := handler.NewStarsHandler(provider, logger)

	s.AddTool(mcp.NewTool("stars_add",
		mcp.WithDescription("Star a message, file, or channel"),
		mcp.WithString("channel_id",
			mcp.Description("Channel ID where the item is located (required for messages)"),
		),
		mcp.WithString("timestamp",
			mcp.Description("Timestamp of message to star in format 1234567890.123456"),
		),
		mcp.WithString("file_id",
			mcp.Description("File ID to star"),
		),
	), starsHandler.StarsAddHandler)

	s.AddTool(mcp.NewTool("stars_remove",
		mcp.WithDescription("Remove a star from an item"),
		mcp.WithString("channel_id",
			mcp.Description("Channel ID where the item is located (required for messages)"),
		),
		mcp.WithString("timestamp",
			mcp.Description("Timestamp of message to unstar in format 1234567890.123456"),
		),
		mcp.WithString("file_id",
			mcp.Description("File ID to unstar"),
		),
	), starsHandler.StarsRemoveHandler)

	s.AddTool(mcp.NewTool("stars_list",
		mcp.WithDescription("List starred items"),
		mcp.WithNumber("count",
			mcp.DefaultNumber(100),
			mcp.Description("Number of items to return (default 100)"),
		),
		mcp.WithNumber("page",
			mcp.DefaultNumber(1),
			mcp.Description("Page number for pagination"),
		),
		mcp.WithString("cursor",
			mcp.Description("Cursor for pagination from previous response"),
		),
	), starsHandler.StarsListHandler)

	// Bookmarks handlers
	bookmarksHandler := handler.NewBookmarksHandler(provider, logger)

	s.AddTool(mcp.NewTool("bookmarks_add",
		mcp.WithDescription("Add a bookmark to a channel"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("title",
			mcp.Required(),
			mcp.Description("Title for the bookmark"),
		),
		mcp.WithString("type",
			mcp.DefaultString("link"),
			mcp.Description("Type of bookmark: 'link' (default) or 'file'"),
		),
		mcp.WithString("link",
			mcp.Description("URL for link bookmarks (required if type is 'link')"),
		),
		mcp.WithString("emoji",
			mcp.Description("Emoji icon for the bookmark"),
		),
		mcp.WithString("entity_id",
			mcp.Description("Entity ID for file bookmarks"),
		),
		mcp.WithString("parent_id",
			mcp.Description("Parent folder ID for nested bookmarks"),
		),
	), bookmarksHandler.BookmarksAddHandler)

	s.AddTool(mcp.NewTool("bookmarks_remove",
		mcp.WithDescription("Remove a bookmark from a channel"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("bookmark_id",
			mcp.Required(),
			mcp.Description("ID of the bookmark to remove"),
		),
	), bookmarksHandler.BookmarksRemoveHandler)

	s.AddTool(mcp.NewTool("bookmarks_list",
		mcp.WithDescription("List bookmarks in a channel"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
	), bookmarksHandler.BookmarksListHandler)

	s.AddTool(mcp.NewTool("bookmarks_edit",
		mcp.WithDescription("Edit an existing bookmark"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("bookmark_id",
			mcp.Required(),
			mcp.Description("ID of the bookmark to edit"),
		),
		mcp.WithString("title",
			mcp.Description("New title for the bookmark"),
		),
		mcp.WithString("link",
			mcp.Description("New URL for link bookmarks"),
		),
		mcp.WithString("emoji",
			mcp.Description("New emoji icon"),
		),
	), bookmarksHandler.BookmarksEditHandler)

	// Canvases handlers
	canvasesHandler := handler.NewCanvasesHandler(provider, logger)

	s.AddTool(mcp.NewTool("canvases_create",
		mcp.WithDescription("Create a new canvas"),
		mcp.WithString("title",
			mcp.Description("Title for the canvas"),
		),
		mcp.WithString("document_content",
			mcp.Description("Initial markdown content for the canvas"),
		),
	), canvasesHandler.CanvasesCreateHandler)

	s.AddTool(mcp.NewTool("canvases_edit",
		mcp.WithDescription("Edit an existing canvas"),
		mcp.WithString("canvas_id",
			mcp.Required(),
			mcp.Description("ID of the canvas to edit"),
		),
		mcp.WithString("document_content",
			mcp.Description("New markdown content to replace existing content"),
		),
	), canvasesHandler.CanvasesEditHandler)

	s.AddTool(mcp.NewTool("canvases_delete",
		mcp.WithDescription("Delete a canvas"),
		mcp.WithString("canvas_id",
			mcp.Required(),
			mcp.Description("ID of the canvas to delete"),
		),
	), canvasesHandler.CanvasesDeleteHandler)

	s.AddTool(mcp.NewTool("canvases_access_set",
		mcp.WithDescription("Set access permissions for a canvas"),
		mcp.WithString("canvas_id",
			mcp.Required(),
			mcp.Description("ID of the canvas to set access for"),
		),
		mcp.WithString("access_level",
			mcp.Description("Access level: 'read', 'write', or 'owner'"),
		),
		mcp.WithString("channel_ids",
			mcp.Description("Comma-separated channel IDs to grant access"),
		),
		mcp.WithString("user_ids",
			mcp.Description("Comma-separated user IDs to grant access"),
		),
	), canvasesHandler.CanvasesAccessSetHandler)

	// DND handlers
	dndHandler := handler.NewDNDHandler(provider, logger)

	s.AddTool(mcp.NewTool("dnd_info",
		mcp.WithDescription("Get Do Not Disturb status for a user"),
		mcp.WithString("user_id",
			mcp.Description("User ID or @username to check DND status for (defaults to yourself)"),
		),
	), dndHandler.DNDInfoHandler)

	s.AddTool(mcp.NewTool("dnd_setSnooze",
		mcp.WithDescription("Enable snooze (Do Not Disturb) for a specified duration"),
		mcp.WithNumber("num_minutes",
			mcp.DefaultNumber(60),
			mcp.Description("Number of minutes to snooze notifications (default 60)"),
		),
	), dndHandler.DNDSetSnoozeHandler)

	s.AddTool(mcp.NewTool("dnd_endSnooze",
		mcp.WithDescription("End the current snooze session"),
	), dndHandler.DNDEndSnoozeHandler)

	s.AddTool(mcp.NewTool("dnd_endDnd",
		mcp.WithDescription("End the current Do Not Disturb session"),
	), dndHandler.DNDEndDNDHandler)

	// User Groups handlers
	userGroupsHandler := handler.NewUserGroupsHandler(provider, logger)

	s.AddTool(mcp.NewTool("usergroups_list",
		mcp.WithDescription("List all user groups in the workspace"),
		mcp.WithBoolean("include_disabled",
			mcp.DefaultBool(false),
			mcp.Description("Include disabled user groups in the list"),
		),
		mcp.WithBoolean("include_count",
			mcp.DefaultBool(false),
			mcp.Description("Include the number of users in each group"),
		),
		mcp.WithBoolean("include_users",
			mcp.DefaultBool(false),
			mcp.Description("Include the list of users in each group"),
		),
	), userGroupsHandler.UserGroupsListHandler)

	s.AddTool(mcp.NewTool("usergroups_create",
		mcp.WithDescription("Create a new user group"),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Name of the user group"),
		),
		mcp.WithString("handle",
			mcp.Description("Mention handle for the group (without @)"),
		),
		mcp.WithString("description",
			mcp.Description("Description of the user group"),
		),
		mcp.WithString("channels",
			mcp.Description("Comma-separated list of channel IDs to associate with the group"),
		),
	), userGroupsHandler.UserGroupsCreateHandler)

	s.AddTool(mcp.NewTool("usergroups_update",
		mcp.WithDescription("Update an existing user group"),
		mcp.WithString("usergroup_id",
			mcp.Required(),
			mcp.Description("ID of the user group to update"),
		),
		mcp.WithString("name",
			mcp.Description("New name for the user group"),
		),
		mcp.WithString("handle",
			mcp.Description("New mention handle for the group"),
		),
		mcp.WithString("description",
			mcp.Description("New description for the user group"),
		),
		mcp.WithString("channels",
			mcp.Description("Comma-separated list of channel IDs to associate"),
		),
	), userGroupsHandler.UserGroupsUpdateHandler)

	s.AddTool(mcp.NewTool("usergroups_disable",
		mcp.WithDescription("Disable a user group"),
		mcp.WithString("usergroup_id",
			mcp.Required(),
			mcp.Description("ID of the user group to disable"),
		),
	), userGroupsHandler.UserGroupsDisableHandler)

	s.AddTool(mcp.NewTool("usergroups_users_list",
		mcp.WithDescription("List users in a user group"),
		mcp.WithString("usergroup_id",
			mcp.Required(),
			mcp.Description("ID of the user group"),
		),
		mcp.WithBoolean("include_disabled",
			mcp.DefaultBool(false),
			mcp.Description("Include disabled group members"),
		),
	), userGroupsHandler.UserGroupsUsersListHandler)

	s.AddTool(mcp.NewTool("usergroups_users_update",
		mcp.WithDescription("Update the list of users in a user group"),
		mcp.WithString("usergroup_id",
			mcp.Required(),
			mcp.Description("ID of the user group"),
		),
		mcp.WithString("users",
			mcp.Required(),
			mcp.Description("Comma-separated list of user IDs or @usernames to set as members"),
		),
	), userGroupsHandler.UserGroupsUsersUpdateHandler)

	messagesHandler := handler.NewMessagesHandler(provider, logger)

	s.AddTool(mcp.NewTool("messages_update",
		mcp.WithDescription("Update an existing message"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message to update in format 1234567890.123456"),
		),
		mcp.WithString("text",
			mcp.Required(),
			mcp.Description("New text for the message"),
		),
	), messagesHandler.MessagesUpdateHandler)

	s.AddTool(mcp.NewTool("messages_delete",
		mcp.WithDescription("Delete a message"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message to delete in format 1234567890.123456"),
		),
	), messagesHandler.MessagesDeleteHandler)

	reactionsHandler := handler.NewReactionsHandler(provider, logger)

	s.AddTool(mcp.NewTool("reactions_add",
		mcp.WithDescription("Add a reaction to a message"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message in format 1234567890.123456"),
		),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Emoji name without colons (e.g., thumbsup, heart, eyes)"),
		),
	), reactionsHandler.ReactionsAddHandler)

	s.AddTool(mcp.NewTool("reactions_remove",
		mcp.WithDescription("Remove a reaction from a message"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message in format 1234567890.123456"),
		),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Emoji name without colons (e.g., thumbsup, heart, eyes)"),
		),
	), reactionsHandler.ReactionsRemoveHandler)

	s.AddTool(mcp.NewTool("reactions_get",
		mcp.WithDescription("Get all reactions for a message"),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("ID of the channel or its name starting with #... or @..."),
		),
		mcp.WithString("timestamp",
			mcp.Required(),
			mcp.Description("Timestamp of the message in format 1234567890.123456"),
		),
	), reactionsHandler.ReactionsGetHandler)

	channelsHandler := handler.NewChannelsHandler(provider, logger)

	s.AddTool(mcp.NewTool("channels_list",
		mcp.WithDescription("Get list of channels"),
		mcp.WithString("channel_types",
			mcp.Required(),
			mcp.Description("Comma-separated channel types. Allowed values: 'mpim', 'im', 'public_channel', 'private_channel'. Example: 'public_channel,private_channel,im'"),
		),
		mcp.WithString("sort",
			mcp.Description("Type of sorting. Allowed values: 'popularity' - sort by number of members/participants in each channel."),
		),
		mcp.WithNumber("limit",
			mcp.DefaultNumber(100),
			mcp.Description("The maximum number of items to return. Must be an integer between 1 and 1000 (maximum 999)."), // context fix for cursor: https://github.com/korotovsky/slack-mcp-server/issues/7
		),
		mcp.WithString("cursor",
			mcp.Description("Cursor for pagination. Use the value of the last row and column in the response as next_cursor field returned from the previous request."),
		),
	), channelsHandler.ChannelsHandler)

	logger.Info("Authenticating with Slack API...",
		zap.String("context", "console"),
	)
	ar, err := provider.Slack().AuthTest()
	if err != nil {
		logger.Fatal("Failed to authenticate with Slack",
			zap.String("context", "console"),
			zap.Error(err),
		)
	}

	logger.Info("Successfully authenticated with Slack",
		zap.String("context", "console"),
		zap.String("team", ar.Team),
		zap.String("user", ar.User),
		zap.String("enterprise", ar.EnterpriseID),
		zap.String("url", ar.URL),
	)

	ws, err := text.Workspace(ar.URL)
	if err != nil {
		logger.Fatal("Failed to parse workspace from URL",
			zap.String("context", "console"),
			zap.String("url", ar.URL),
			zap.Error(err),
		)
	}

	s.AddResource(mcp.NewResource(
		"slack://"+ws+"/channels",
		"Directory of Slack channels",
		mcp.WithResourceDescription("This resource provides a directory of Slack channels."),
		mcp.WithMIMEType("text/csv"),
	), channelsHandler.ChannelsResource)

	s.AddResource(mcp.NewResource(
		"slack://"+ws+"/users",
		"Directory of Slack users",
		mcp.WithResourceDescription("This resource provides a directory of Slack users."),
		mcp.WithMIMEType("text/csv"),
	), conversationsHandler.UsersResource)

	return &MCPServer{
		server: s,
		logger: logger,
	}
}

func (s *MCPServer) ServeSSE(addr string) *server.SSEServer {
	s.logger.Info("Creating SSE server",
		zap.String("context", "console"),
		zap.String("version", version.Version),
		zap.String("build_time", version.BuildTime),
		zap.String("commit_hash", version.CommitHash),
		zap.String("address", addr),
	)
	return server.NewSSEServer(s.server,
		server.WithBaseURL(fmt.Sprintf("http://%s", addr)),
		server.WithSSEContextFunc(func(ctx context.Context, r *http.Request) context.Context {
			ctx = auth.AuthFromRequest(s.logger)(ctx, r)

			return ctx
		}),
	)
}

func (s *MCPServer) ServeHTTP(addr string) *server.StreamableHTTPServer {
	s.logger.Info("Creating HTTP server",
		zap.String("context", "console"),
		zap.String("version", version.Version),
		zap.String("build_time", version.BuildTime),
		zap.String("commit_hash", version.CommitHash),
		zap.String("address", addr),
	)
	return server.NewStreamableHTTPServer(s.server,
		server.WithEndpointPath("/mcp"),
		server.WithHTTPContextFunc(func(ctx context.Context, r *http.Request) context.Context {
			ctx = auth.AuthFromRequest(s.logger)(ctx, r)

			return ctx
		}),
	)
}

func (s *MCPServer) ServeStdio() error {
	s.logger.Info("Starting STDIO server",
		zap.String("version", version.Version),
		zap.String("build_time", version.BuildTime),
		zap.String("commit_hash", version.CommitHash),
	)
	err := server.ServeStdio(s.server)
	if err != nil {
		s.logger.Error("STDIO server error", zap.Error(err))
	}
	return err
}

func buildLoggerMiddleware(logger *zap.Logger) server.ToolHandlerMiddleware {
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			logger.Info("Request received",
				zap.String("tool", req.Params.Name),
				zap.Any("params", req.Params),
			)

			startTime := time.Now()

			res, err := next(ctx, req)

			duration := time.Since(startTime)

			logger.Info("Request finished",
				zap.String("tool", req.Params.Name),
				zap.Duration("duration", duration),
			)

			return res, err
		}
	}
}
