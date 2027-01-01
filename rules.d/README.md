# Declarative Custom Cleanup Rules (`rules.d`)

Place `.json` files in `${PLUGIN_DATA}/rules.d/` (default `~/.gemini/antigravity/plugin_data/context-hygiene/rules.d/`) or `<plugin-root>/rules.d/` to add custom startup context recommendations without recompiling.

## Example (`temp-skills.json`)

```json
{
  "id": "tidy-temp-skills",
  "name": "Turn off temporary test/demo extensions",
  "enabled": true,
  "targetKind": "any",
  "scopeFilter": "global",
  "namePattern": "test, tmp, demo, scratch",
  "excludePinned": true,
  "metric": "uses_14d",
  "operator": "==",
  "threshold": 0,
  "action": "archive"
}
```

- **`targetKind`**: `"any"` | `"skill"` | `"mcp"`
- **`namePattern`**: Comma-separated keywords (`"test, tmp"`) or `/regex/` (`"/^(test|tmp)-/"`)
- **`metric`**: `"uses_14d"` | `"uses_30d"` | `"always_on_tokens"` | `"description_bytes"` | `"top_workspace_pct"` | `"tool_count"` | `"age_days"`
- **`operator`**: `"=="` | `">="` | `">"` | `"<="` | `"<"`
- **`action`**: `"archive"` | `"scope_to_workspace"` | `"bundle_plugin"` | `"open_file"`
