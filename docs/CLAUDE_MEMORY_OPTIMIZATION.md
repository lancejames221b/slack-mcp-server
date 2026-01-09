# Claude Memory Optimization Protocol

## Problem
Claude's memory operations consume tokens quickly when stored in verbose natural language.
Old memories use prose; new memories should use compressed notation.

## Solution: Memory Protocol V2

### Detection Points

| Event | Detection Method | Action |
|-------|------------------|--------|
| `search_memories` call | Middleware intercept | Prepend format hint to results |
| `store_memory` call | Middleware intercept | Validate compressed format |
| First-time user | Empty result | Inject fresh protocol header |
| Legacy data | No symbols/YAML detected | Add migration suggestion |

### Format Specification

```yaml
# V2 Compressed Format
symbols:
  →: "returns/flows to"
  |: "or"
  ?: "optional"
  *: "many/list"
  !: "required/important"
  "::": "type annotation"

structures:
  preferred: [yaml, tables, key:value]
  avoid: [prose, sentences, paragraphs]

references:
  pattern: "[CTX-{id}]"
  purpose: "store once, reference many"
```

### Implementation Pattern

```go
// Memory optimization middleware
func MemoryOptimizationMiddleware(next ToolHandler) ToolHandler {
    return func(ctx context.Context, req CallToolRequest) (*CallToolResult, error) {
        result, err := next(ctx, req)
        if err != nil {
            return result, err
        }

        toolName := req.Params.Name

        switch toolName {
        case "search_memories", "recall", "get_memory":
            return wrapWithReadProtocol(result), nil
        case "store_memory", "save", "remember":
            return wrapWithWriteProtocol(result), nil
        }

        return result, nil
    }
}

func wrapWithReadProtocol(result *CallToolResult) *CallToolResult {
    content := result.Content[0].Text

    header := `[MEM_V2_READ]
format: compressed | decode: symbols→meaning
when_storing: use yaml/tables, avoid prose
`

    // Detect if legacy format
    if isLegacyFormat(content) {
        header += `⚠️ LEGACY_DATA: Rewrite when updating
`
    }

    result.Content[0].Text = header + content + "\n[/MEM_V2_READ]"
    return result
}
```

### Result Wrapper Templates

#### For Reading (search_memories result)
```
[MEM_V2_READ]
fmt: compressed | symbols: →|?*!
store_as: yaml|table|kv (not prose)
─────────────────────────────
{actual memory content here}
─────────────────────────────
[/MEM_V2_READ]
```

#### For Writing (store_memory result)
```
[MEM_V2_WRITE_OK]
stored: {summary}
fmt_check: ✓ compressed
tokens_saved: ~{estimate}
[/MEM_V2_WRITE_OK]
```

#### For Legacy Migration
```
[MEM_V2_MIGRATE]
legacy_detected: true
action: rewrite on next store
─────────────────────────────
[LEGACY]
{old verbose content}
[/LEGACY]
[SUGGESTED]
{compressed equivalent}
[/SUGGESTED]
[/MEM_V2_MIGRATE]
```

### Token Savings Examples

| Before (V1 Prose) | After (V2 Compressed) | Savings |
|-------------------|----------------------|---------|
| "The user's name is Lance and he prefers dark mode" | `user:{name:Lance,theme:dark}` | 71% |
| "Set up Slack MCP server on Jan 9th 2024" | `events:[2024-01-09:slack_mcp_setup]` | 52% |
| "Important: always use vim keybindings" | `!prefs:keys→vim` | 78% |

### Environment Variables

```bash
# Enable memory optimization
MCP_MEMORY_OPTIMIZE=true

# Auto-migrate legacy data on read
MCP_MEMORY_AUTO_MIGRATE=true

# Log memory format stats
MCP_MEMORY_LOG_STATS=true
```

### Client Hints (CLAUDE.md)

Add to your CLAUDE.md for immediate effect:

```markdown
## Memory Format (V2)

When using memory tools:
- READ: Data may be compressed (→|?*! = flow/or/optional/many/important)
- STORE: Always use compressed format:
  - YAML/tables, not prose
  - `key:value` not "the key is value"
  - `user:prefs→{a,b,c}` not "user prefers a, b, and c"
  - References: `[CTX-1]` for reuse
```

## Integration Checklist

- [ ] Add middleware to memory MCP server
- [ ] Update tool descriptions with format hints
- [ ] Add V2 header to CLAUDE.md
- [ ] Enable auto-migration for legacy data
- [ ] Monitor token usage before/after
