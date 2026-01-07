# New Features Added to Slack MCP Server

This document describes the new features added to the Slack MCP server.

## Date: 2025-10-15

### Summary

Added 11 new MCP tools to enhance Slack functionality:

## 1. Reactions Management (3 tools)

### `reactions_add`
Add an emoji reaction to a message.
- **Parameters:**
  - `channel_id` (required): Channel ID or name (#channel or @user)
  - `timestamp` (required): Message timestamp (format: 1234567890.123456)
  - `name` (required): Emoji name without colons (e.g., thumbsup, heart, eyes)

### `reactions_remove`
Remove an emoji reaction from a message.
- **Parameters:**
  - `channel_id` (required): Channel ID or name (#channel or @user)
  - `timestamp` (required): Message timestamp
  - `name` (required): Emoji name without colons

### `reactions_get`
Get all reactions for a specific message.
- **Parameters:**
  - `channel_id` (required): Channel ID or name
  - `timestamp` (required): Message timestamp

## 2. Message Management (2 tools)

### `messages_update`
Edit an existing message.
- **Parameters:**
  - `channel_id` (required): Channel ID or name
  - `timestamp` (required): Message timestamp
  - `text` (required): New text for the message

### `messages_delete`
Delete a message.
- **Parameters:**
  - `channel_id` (required): Channel ID or name
  - `timestamp` (required): Message timestamp

## 3. File Operations (1 tool)

### `files_upload`
Upload a file to a channel or DM.
- **Parameters:**
  - `channel_id` (required): Channel ID or name
  - `filepath` (required): Absolute path to the file
  - `filename` (optional): Display filename in Slack
  - `title` (optional): File title
  - `comment` (optional): Message to accompany the file
  - `thread_ts` (optional): Upload to a specific thread

## 4. User Presence (2 tools)

### `users_get_presence`
Get a user's current presence status.
- **Parameters:**
  - `user_id` (required): User ID or @username

### `users_set_presence`
Set your own presence status.
- **Parameters:**
  - `presence` (required): 'auto' or 'away'

## 5. Reminders (3 tools)

### `reminders_add`
Create a new reminder.
- **Parameters:**
  - `text` (required): Reminder text
  - `time` (required): When to send (e.g., 'in 30 minutes', '2pm', 'tomorrow at 9am')
  - `user_id` (optional): User ID or @username (defaults to yourself)

### `reminders_list`
List all your reminders.
- **Parameters:** None

### `reminders_delete`
Delete a reminder.
- **Parameters:**
  - `reminder_id` (required): ID of the reminder to delete

## Implementation Details

### Files Modified
1. `/home/lj/slack-mcp/pkg/handler/reactions.go` - New handler for reactions
2. `/home/lj/slack-mcp/pkg/handler/messages.go` - New handler for message operations
3. `/home/lj/slack-mcp/pkg/handler/files.go` - New handler for file uploads
4. `/home/lj/slack-mcp/pkg/handler/users.go` - New handler for user operations
5. `/home/lj/slack-mcp/pkg/handler/reminders.go` - New handler for reminders
6. `/home/lj/slack-mcp/pkg/server/server.go` - Updated to register all new tools
7. `/home/lj/slack-mcp/pkg/provider/api.go` - Added Raw() method to SlackAPI interface

### Service Status
- **Service:** slack-mcp-server.service
- **Status:** Active and running on lance-dev
- **Endpoint:** http://lance-dev:13080/sse
- **Binary:** /home/lj/slack-mcp/build/slack-mcp-server

### Features
- All new tools support channel name resolution (@username and #channel formats)
- Automatic username-to-ID conversion for user parameters
- Comprehensive error handling and logging
- Consistent JSON response format
- Full integration with existing Slack MCP server architecture

## Usage Examples

### React to a message
```
reactions_add with channel_id: "#general", timestamp: "1234567890.123456", name: "thumbsup"
```

### Update a message
```
messages_update with channel_id: "@tony", timestamp: "1234567890.123456", text: "Updated message"
```

### Upload a file
```
files_upload with channel_id: "#general", filepath: "/path/to/file.txt", comment: "Here's the file"
```

### Check user presence
```
users_get_presence with user_id: "@tony"
```

### Set your presence to away
```
users_set_presence with presence: "away"
```

### Create a reminder
```
reminders_add with text: "Review PR", time: "in 2 hours"
```

## Testing

All features have been compiled and deployed. The service is running and ready for testing.

## Notes

- The Slack MCP server maintains compatibility with all existing tools
- All new features follow the same authentication and authorization patterns
- Channel and user name resolution (@username, #channel) works consistently across all new tools
