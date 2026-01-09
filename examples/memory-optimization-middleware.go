// Memory Optimization Middleware for MCP Servers
// Copy this pattern to your memory MCP server (HaiveMind, etc.)

package middleware

import (
	"context"
	"regexp"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Memory tool names to intercept
var memoryReadTools = map[string]bool{
	"search_memories": true,
	"recall":          true,
	"get_memory":      true,
	"read_context":    true,
}

var memoryWriteTools = map[string]bool{
	"store_memory":  true,
	"save":          true,
	"remember":      true,
	"write_context": true,
}

// V2 format indicators
var v2Indicators = regexp.MustCompile(`[→|]|^\s*\w+:\s*\{|^\s*-\s+\w+:`)

// BuildMemoryOptimizationMiddleware creates middleware that:
// 1. Detects memory tool calls
// 2. Injects format hints into results
// 3. Identifies legacy data needing migration
func BuildMemoryOptimizationMiddleware() server.ToolHandlerMiddleware {
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			toolName := req.Params.Name

			// Execute the actual tool
			result, err := next(ctx, req)
			if err != nil {
				return result, err
			}

			// Wrap memory read results with protocol hints
			if memoryReadTools[toolName] {
				return wrapReadResult(result), nil
			}

			// Wrap memory write results with confirmation
			if memoryWriteTools[toolName] {
				return wrapWriteResult(result), nil
			}

			return result, nil
		}
	}
}

// wrapReadResult adds format hints to memory read results
func wrapReadResult(result *mcp.CallToolResult) *mcp.CallToolResult {
	if len(result.Content) == 0 {
		return result
	}

	textContent, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		return result
	}

	content := textContent.Text
	formatState := detectFormat(content)

	var header string
	switch formatState {
	case "empty":
		header = `[MEM_V2_NEW_USER]
first_access: true
store_format: yaml|table|kv (not prose)
symbols: →(flow) |(or) ?(opt) *(many) !(important)
example: user:{name:X,prefs:{theme:dark}}
[/MEM_V2_NEW_USER]
`
	case "v2":
		header = `[MEM_V2]
fmt: compressed | symbols: →|?*!
[CONTENT]
`
	case "legacy":
		header = `[MEM_V2_MIGRATE]
⚠️ LEGACY_FORMAT_DETECTED
action: when updating, rewrite as compressed
target_fmt: yaml|table|kv
avoid: prose/sentences
[LEGACY_CONTENT]
`
	}

	footer := "\n[/MEM_V2]"
	if formatState == "legacy" {
		footer = "\n[/LEGACY_CONTENT]\n[/MEM_V2_MIGRATE]"
	}

	return mcp.NewToolResultText(header + content + footer)
}

// wrapWriteResult adds confirmation and format check to write results
func wrapWriteResult(result *mcp.CallToolResult) *mcp.CallToolResult {
	if len(result.Content) == 0 {
		return result
	}

	textContent, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		return result
	}

	content := textContent.Text

	wrapper := `[MEM_V2_STORED]
status: ok
reminder: future stores→use compressed fmt
` + content + `
[/MEM_V2_STORED]`

	return mcp.NewToolResultText(wrapper)
}

// detectFormat determines if content is V2 compressed, legacy, or empty
func detectFormat(content string) string {
	trimmed := strings.TrimSpace(content)

	// Empty or first-time
	if len(trimmed) == 0 || trimmed == "null" || trimmed == "[]" || trimmed == "{}" {
		return "empty"
	}

	// Check for V2 indicators
	if v2Indicators.MatchString(content) {
		return "v2"
	}

	// Check for YAML structure
	if strings.HasPrefix(trimmed, "---") || strings.Contains(content, ":\n  ") {
		return "v2"
	}

	// Long prose without structure = legacy
	if len(trimmed) > 100 && !strings.Contains(content, "|") && !strings.Contains(content, "→") {
		return "legacy"
	}

	// Default to v2 for short content
	return "v2"
}

// ============================================================
// ALTERNATIVE: Simpler tool description approach
// Add this to your tool registration instead of middleware
// ============================================================

const MemoryToolDescription = `Store information to memory.

⚠️ FORMAT REQUIRED (saves 70%+ tokens):
- Use YAML/tables, NOT prose
- Symbols: →(flow) |(or) ?(opt) *(many) !(req)
- Pattern: key:{nested:val} not "the key has nested value"

Examples:
✓ user:{name:Lance,prefs:{theme:dark,keys:vim}}
✓ history:[2024-01-09:mcp_setup,2024-01-10:first_query]
✓ context:[CTX-1]:project_info | ref:[CTX-1]

✗ "The user Lance prefers dark mode and vim keybindings"
✗ "On January 9th 2024, the user set up MCP"`

const SearchMemoryDescription = `Search stored memories.

Results may contain:
- V2 format: symbols (→|?*!) and YAML structure
- Legacy format: prose (rewrite when updating)

When storing updates, always use compressed V2 format.`
