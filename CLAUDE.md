# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Slack MCP Server** - A Model Context Protocol (MCP) server providing comprehensive access to Slack workspaces. Supports multiple authentication modes (stealth browser tokens and OAuth), multiple transports (Stdio, SSE, HTTP), and advanced features like smart history fetch, message search, DMs, group DMs (MPIMs), and safe message posting.

Written in Go, this server exposes Slack's capabilities via MCP tools and resources for AI agents to interact with Slack workspaces.

## Build and Run

```bash
# Build the binary
go build -o build/slack-mcp-server cmd/slack-mcp-server/main.go

# Run directly with Go
go run cmd/slack-mcp-server/main.go --transport stdio

# Available transports
go run cmd/slack-mcp-server/main.go --transport stdio   # Standard input/output
go run cmd/slack-mcp-server/main.go --transport sse     # Server-Sent Events
go run cmd/slack-mcp-server/main.go --transport http    # HTTP REST API
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./pkg/handler/...
go test ./pkg/provider/...

# Run specific test
go test -v -run TestConversationsHandler ./pkg/handler/

# Debug with MCP inspector (requires npx)
npx @modelcontextprotocol/inspector go run cmd/slack-mcp-server/main.go --transport stdio
```

## Architecture

### High-Level Structure

```
cmd/slack-mcp-server/     # Main application entry point
pkg/
  ├── handler/            # MCP tool handlers (conversations, channels, messages, etc.)
  ├── provider/           # Slack API client abstraction and caching
  │   └── edge/          # Edge API client for stealth mode
  ├── server/            # MCP server setup and middleware
  │   └── auth/         # Authentication middleware for SSE/HTTP transports
  ├── transport/         # Transport layer abstraction
  ├── limiter/          # Rate limiting for Slack API calls
  └── text/             # Text processing utilities
```

### Key Components

**Provider Layer** (`pkg/provider/api.go`):
- Abstracts Slack API access via `SlackAPI` interface
- Manages two client modes:
  - Standard OAuth client (`slack.Client` from slack-go/slack)
  - Edge/stealth client (`edge.Client` for browser token authentication)
- Handles caching of users and channels to minimize API calls
- Provides rate limiting for API requests

**Handler Layer** (`pkg/handler/`):
- Implements MCP tool handlers for each Slack operation
- `ConversationsHandler`: Message history, replies, search, posting
- `ChannelsHandler`: Channel listing and filtering (includes MPIMs/group DMs)
- `MessagesHandler`: Message operations and reactions
- `FilesHandler`: File uploads
- `RemindersHandler`: Reminder management
- `UsersHandler`: User presence and info

**Edge Client** (`pkg/provider/edge/`):
- Enables "stealth mode" operation using browser tokens (xoxc/xoxd)
- Bypasses OAuth requirements for workspaces without bot installation
- Implements custom HTTP client with TLS fingerprinting
- Provides access to undocumented Slack Edge APIs

**Server Setup** (`pkg/server/server.go`):
- Registers all MCP tools with descriptions and parameters
- Applies authentication middleware for SSE/HTTP transports
- Defines two MCP resources: `slack://<workspace>/channels` and `slack://<workspace>/users`

### Channel Types

The system supports four channel types (defined in `pkg/provider/api.go`):
- `public_channel`: Public channels
- `private_channel`: Private channels
- `im`: Direct messages (1-on-1)
- `mpim`: Multi-person instant messages (group DMs)

**IMPORTANT**: MPIMs (group DMs like "Ben Ommen, Junho Kim, 2 others") are already fully supported. When using `channels_list`, include `"mpim"` in the `channel_types` parameter:

```
channels_list(channel_types="mpim,im")  # Get all DMs and group DMs
```

The filtering logic in `filterChannelsByTypes()` (`pkg/handler/channels.go:212-256`) correctly identifies MPIMs using the `ch.IsMpIM` flag.

### Authentication Modes

**Stealth Mode** (xoxc + xoxd tokens):
- Requires `SLACK_MCP_XOXC_TOKEN` and `SLACK_MCP_XOXD_TOKEN`
- Uses browser session tokens extracted from web client
- No bot installation or OAuth flow needed
- Full access to workspace as authenticated user

**OAuth Mode** (xoxp token):
- Requires `SLACK_MCP_XOXP_TOKEN`
- Standard user OAuth token
- More stable but requires OAuth app setup
- See `docs/01-authentication-setup.md`

### Caching System

Two cache files maintain workspace state:
- **Users Cache** (`.users_cache.json`): User ID→profile mappings
- **Channels Cache** (`.channels_cache_v2.json`): Channel metadata including MPIMs

Both caches are loaded at startup via `ClientUserBoot` API call. Without caches, many features degrade (see Limitations Matrix in README).

### Rate Limiting

The `pkg/limiter/` package provides tiered rate limiting:
- Slack API has strict rate limits per method
- Different tiers (Tier2, Tier3, etc.) for different API endpoint groups
- Prevents 429 (Too Many Requests) errors

## Image Support Architecture

The server provides a **hybrid approach** for AI image visibility:

1. **Automatic File Metadata** (Zero Extra Cost)
   - All messages from `conversations_history`, `conversations_replies`, and `check_dms` include file metadata
   - CSV-compatible JSON encoding in the `files` field
   - Metadata includes: `id`, `name`, `mimetype`, `size`, `isImage`, `thumbUrl`, `width`, `height`
   - No additional API calls required - data is in the message response

2. **On-Demand Image Retrieval** (When Needed)
   - Use `files_get_image` tool with a file ID from metadata
   - Downloads image from Slack's private URLs (with authentication)
   - Returns base64-encoded image via MCP ImageContent
   - Three size options for performance/quality trade-off

**Example Workflow:**
```
1. User: "Check my DMs"
   → check_dms returns messages with fileCount=1, files='[{"id":"F123","name":"screenshot.png","isImage":true}]'

2. AI sees image exists: "I see you received a screenshot. Let me look at it."
   → files_get_image(file_id="F123", size="thumb")
   → Returns base64 PNG for visual analysis

3. AI analyzes image content and responds based on what it sees
```

**Key Design Decision:**
- Metadata is always available (AI knows images exist)
- Content is fetched only when needed (performance-conscious)
- Configuration via environment variables (future enhancement)

## Common Development Tasks

### Adding a New MCP Tool

1. Create handler method in appropriate `pkg/handler/*_handler.go` file
2. Register tool in `pkg/server/server.go` using `s.AddTool(mcp.NewTool(...))`
3. Define tool parameters with `mcp.With*` functions
4. Implement handler following signature: `func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)`

### Working with Slack API Clients

Both clients (OAuth and Edge) are accessed via `SlackAPI` interface:

```go
// Get the appropriate client
slackClient := provider.Slack()

// Standard slack-go methods
response, err := slackClient.GetConversationHistoryContext(ctx, params)

// Edge API methods (only available with stealth auth)
bootResp, err := slackClient.ClientUserBoot(ctx)
```

### Cache Management

Caches are automatically synced at startup. Force refresh by:
1. Deleting cache files (`.users_cache.json`, `.channels_cache_v2.json`)
2. Restarting server (will fetch fresh data from Slack)

## Environment Variables

Critical variables for development:
- `SLACK_MCP_LOG_LEVEL`: Set to `debug` for detailed logging
- `SLACK_MCP_USERS_CACHE`: Path to users cache file
- `SLACK_MCP_CHANNELS_CACHE`: Path to channels cache file
- `SLACK_MCP_ADD_MESSAGE_TOOL`: Enable message posting (default: disabled for safety)

See README.md for complete environment variable reference.

## Security Notes

- Message posting is **disabled by default** - requires explicit environment variable
- Browser tokens (xoxc/xoxd) provide full user access - handle with care
- HTTP/SSE transports support bearer token authentication via `SLACK_MCP_API_KEY`
- TLS fingerprinting in edge client for enterprise Slack compatibility

## Dependencies

Key external packages:
- `github.com/mark3labs/mcp-go`: MCP protocol implementation
- `github.com/slack-go/slack`: Official Slack Go SDK
- `github.com/rusq/slackdump/v3`: Slack authentication utilities
- `github.com/refraction-networking/utls`: Custom TLS fingerprinting
- `go.uber.org/zap`: Structured logging
