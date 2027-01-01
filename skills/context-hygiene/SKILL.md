---
name: context-hygiene
description: >-
  Open Context Hygiene (`open_context_hygiene`) to run a startup context radar
  scan, inspect exact rules/skills/MCP schemas sent to AI, combine or
  project-scope temporary extensions, or recall any sleeping archived skill on
  demand for the current turn via `use_sleeping_skill`.
---

# Context Hygiene

Use this skill when:
1. The user wants to inspect or reduce startup system prompt overhead (temporary skills, heavy MCP servers, custom rules, or leftover schema caches), check what text is injected into new conversations, scope skills to a specific project workspace, or extend Context Hygiene's recommendation rules.
2. The user asks for a specialized workflow (such as Feishu/Lark docs/sheets/base, diagrams, GUI automation, or custom project runbooks) whose skill was parked into Context Hygiene's sleeping vault (`~/.gemini/config/archive/{skills,bundles}`) — call `use_sleeping_skill` on `context-hygiene_hygiene` to search and load that skill's `SKILL.md` for this session **without** flipping global switches or causing future bloat.

## 1. Zero-Toggle On-Demand Recall (`use_sleeping_skill`)

- Search or list sleeping skills: call `use_sleeping_skill` with `{}` or `{"query": "lark"}`.
- Load a sleeping skill's full instructions for the current turn: call `use_sleeping_skill` with `{"name": "lark-doc"}` and follow its returned `SKILL.md` (using the returned `skillDir` for any relative `scripts/` or `references/` files).

## 2. Opening the Interactive Radar UI (`open_context_hygiene`)

Call `open_context_hygiene` (`context-hygiene_hygiene` server) with `{}` to open or refresh the Context Hygiene side pane:
- **Tab 1 (`Radar Scan` / `雷达体检`)**: Live 5-signal startup context radar, plain-language diagnosis, and **4-way intelligent `1-Click Clean & Auto-Guard`** (auto-protects active 14d tools, auto-scopes single-project skills, combines idle prefix suites, parks remaining unused extras into `~/.gemini/config/archive/`, and arms Auto-Sleep).
- **Tab 2 (`Extensions` / `扩展瘦身`)**: Per-item **`Pin Essential` (`设为常用`)**, **`Project-Only` (`只给某项目用` via `<workspace>/.agents/skills.json`)**, **`Turn Off` (`暂时收起`)**, **`Unbundle` (`拆回单条`)**, and saved **Work Modes (Profiles)**.
- **Tab 3 (`What AI Sees` / `AI 看到的内容`)**: Transparent viewer and keyword source finder across `GEMINI.md` rules, injected `<skills>` directory lines, MCP tool schemas, and prompt assembly blocks.
- **Tab 4 (`Advanced` / `高级细项`)**: `Off | Alert Only | Auto-Sleep` (`Every new chat (0d) / 7 / 14 / 30 days`), sensitivity controls for all 7 built-in diagnosis rules, **`</> Technical Details`** toggle, and the **Custom Cleanup Rule Builder**.
- **Tab 5 (`Log` / `记录`)**: Transaction journal (`tx_journal`) with strict LIFO lossless **Undo**.

## 2. CLI Commands

```bash
# Inspect current startup context token footprint & recommendations
~/.gemini/config/plugins/context-hygiene/bin/hygiene status [--json]
~/.gemini/config/plugins/context-hygiene/bin/hygiene advise [--json]

# Preview or execute convergence back to pinned Essentials allowlist
~/.gemini/config/plugins/context-hygiene/bin/hygiene reset --dry-run
~/.gemini/config/plugins/context-hygiene/bin/hygiene reset

# Undo the latest cleanup / bundle / workspace-scoping transaction
~/.gemini/config/plugins/context-hygiene/bin/hygiene undo
```

## 3. Extending Recommendation Rules (Two-Track Architecture)

1. **Declarative JSON (`rules.d/*.json` or UI Builder — Zero Compile)**:
   Drop `.json` rule files into `${PLUGIN_DATA}/rules.d/` (see `rules.d/README.md`) matching on `namePattern` (comma keywords or `/regex/`) and metrics (`uses_14d`, `uses_30d`, `always_on_tokens`, `description_bytes`, `top_workspace_pct`, `tool_count`, `age_days`).
2. **Compiled Go Heuristics (`internal/hygiene/rules_builtin.go` — Zero Frontend Edits)**:
   Add an `AdvisorRuleDef` and append it to `BuiltinAdvisorRules` in `internal/hygiene/rules_registry.go`. Persistence, parameter dropdowns, hit badges, and UI action cards render automatically. Keep production Go code strictly free of `"os/exec"` imports (`CGO_ENABLED=0 go test ./...`).
