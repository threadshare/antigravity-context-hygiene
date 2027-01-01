<div align="center">

<img src="./assets/logo.png" width="84" alt="Context Hygiene Logo" />

# Context Hygiene for Google Antigravity

**Stop Invisible Startup Context Bloat — See What Loads Into Every New Chat, Slim Down in 1 Click, and Recall Sleeping Skills On Demand**

[![Version](https://img.shields.io/badge/version-1.1.0-2563eb.svg)](https://github.com/threadshare/antigravity-context-hygiene/releases)
[![Antigravity Plugin](https://img.shields.io/badge/Google_Antigravity-Strict_Validated-38bdf8.svg)](./plugin.json)
[![Zero Leak](https://img.shields.io/badge/process_leak-0_os%2Fexec_subprocesses-10b981.svg)](#3-under-the-hood-performance--zero-loss-architecture)
[![Platform](https://img.shields.io/badge/platform-macOS_%7C_Linux_%7C_Windows-475569.svg)](./install.sh)
[![License](https://img.shields.io/badge/license-MIT-059669.svg)](./LICENSE)

**English** · [简体中文](./README.zh-CN.md)

</div>

---

## 1. Why Every New Chat Quietly Slows Down Over Time

As you explore **Google Antigravity**, it is effortless to install a 5-skill Feishu/Lark suite for one doc, connect a 20-tool staging Postgres MCP server for one bug, or add long paragraphs to `GEMINI.md` — and forget about them.

Because global extensions inject their descriptions, rule files, and tool directories into **Turn 1 of every new conversation**, your AI quietly pays a permanent tax in diluted attention, slower first-token response, and faster context exhaustion — even in unrelated everyday chats:

<p align="center">
  <img src="./assets/concept-hygiene.jpg" width="880" alt="How Forgotten Temporary Skills, Heavy MCPs, and Rules Bloat Every New Chat vs. Context Hygiene Radar" />
</p>

| Hidden Startup Baggage | What Quietly Happens Behind the Scenes | How Context Hygiene Solves It |
| :--- | :--- | :--- |
| **Forgotten One-Off Skills & Suites** | Installing 5–15 specialized skills injects thousands of words into `<skills>` on every single chat turn — even if you haven't touched them in weeks. | **Combine & Sleep + Zero-Toggle Recall**: Groups related series into one sleeping switch (`~/.gemini/config/archive/bundles`), yet AI can still recall any sleeping skill **for a single turn on demand** via `use_sleeping_skill` without flipping switches! |
| **Single-Project Tools Loaded Globally** | A GUI automation or mobile testing skill used 100% inside one repo still loads into every other backend or writing chat. | **Workspace Affinity Scoping**: Detects `>=80%` single-project usage from local logs and scopes the skill via `<workspace>/.agents/skills.json` (`include_only`) — automatic inside that repo, **0 tokens everywhere else**. |
| **Idle Heavy External MCP Services** | Temporary database, cloud, or browser MCP connections stay mounted in `mcp_config.json`; deleting them manually risks losing API keys and `env` args. | **Lossless `0600` Credential Vault**: Parks idle MCP entries into `state.db` (`mcp_registry` with SHA-256 external-edit sync) and hot-refreshes via `RefreshMcpServers` — **1-click restore, zero lost keys**. |
| **Black-Box System Prompt & Rule Overflow** | You cannot easily see the exact text sent to AI at startup, which file injected a stale instruction, or how close `GEMINI.md` is to the `20,000 tok` truncation cap. | **White-Box Prompt X-Ray & Source Search**: Inspects exact injected text blocks, tracks rule capacity %, and searches any keyword back to its exact file and line number. |
| **Bloat Creeping Back Next Week** | Even after a manual cleanup, installing two temporary skills next Tuesday bloats every future chat all over again. | **Anti-Rebloat Auto-Sleep Guard**: Supports **Clean Every New Chat (`0d` strict baseline)** or **`7 / 14 / 30 days`** idle auto-sleep with 100% lossless LIFO **Undo**. |

> **Part of the Watchdog Ecosystem**: Context Hygiene pairs naturally with **[Model Watchdog](https://github.com/threadshare/antigravity-model-watchdog)** (which guards against mid-session AI reasoning drops, silent `-s` model downgrades, and cold `/compact` fatigue) while shipping as a standalone, zero-dependency plugin.

---

## 2. Two-Stage Interactive Radar UI (Simple First, Granular When Needed)

Context Hygiene renders natively inside the Antigravity side pane via `@modelcontextprotocol/ext-apps`, automatically matching **Dark / Light themes** and **Host Language (`English` / `简体中文`)**.

- **Stage 1 — Open to a Live Radar Scan & 4-Way Smart Triage**: No token jargon or endless checklists on launch. A sweeping 5-signal radar pinpoints optimizable bloat and offers **`1-Click Clean & Auto-Guard`**, which intelligently:
  1. **Protects active daily drivers** (auto-pins unpinned skills used across multiple projects in the last 14 days so active tools never break),
  2. **Project-scopes single-repo skills** (`>=80%` usage in one workspace) to `<workspace>/.agents/skills.json`,
  3. **Combines idle multi-skill series** (e.g., `lark-*`) into a single sleeping switch, and
  4. **Sleeps remaining unused items** while arming Auto-Sleep Guard — all in **one atomic, 1-click-reversible transaction**.
- **Stage 2 — Effortless On-Demand Recall & Power-User Control**: Whenever you casually ask for a sleeping skill in chat (e.g., pasting a Feishu link), AI can invoke `use_sleeping_skill` to read its `SKILL.md` **for that turn only** while future chats stay clean. Power users can also drill into **Extensions**, **What AI Sees**, **Advanced Rules (`</> Technical Details` + Custom Rule Builder)**, and **Undo Log**:

<p align="center">
  <img src="./assets/demo-en.gif" width="880" alt="Context Hygiene Interactive Radar Walkthrough (5-Signal Sweep, 1-Click Smart Triage, Private Archive, Prompt X-Ray & Auto-Sleep)" />
</p>

### How to Open Context Hygiene

- **From the Side Pane**: Click **Context Hygiene** in the Antigravity auxiliary side panel (`aux_pane` / `global` entrypoint).
- **From Any Chat**: Ask *"Open Context Hygiene to check my startup context overhead"* (triggers `open_context_hygiene`).
- **From the Terminal**:
  ```bash
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene status
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene advise
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene reset --dry-run
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene undo
  ```

---

## 3. Under the Hood: Performance & Zero-Loss Architecture

Context Hygiene is engineered so the hygiene tool itself **never becomes overhead, never pollutes shared agent folders, and never leaks background processes**.

<p align="center">
  <img src="./assets/architecture-en.svg" width="880" alt="Context Hygiene 4-Way Smart Triage, On-Demand Recall, and L0-L2 Cache Pipeline" />
</p>

1. **Zero Inference Hot-Path Latency**: Binds **only** to `SessionStart` (0 hooks on `UserPromptSubmit`, `PreToolUse`, or `PostToolUse`). An `L0` directory & child-manifest `os.Stat` fingerprint short-circuits unchanged startups in **`~2.5 ms`** without even opening SQLite.
2. **Near-Zero Prompt Footprint (`<10 tokens`)**: All 11 UI management endpoints (`app_get_snapshot`, `app_execute_action`, `app_search_prompt`, etc.) declare `_meta.ui.visibility: ["app"]`, keeping them **100% invisible to the LLM**. Only two tiny read-only lazy endpoints (`open_context_hygiene` and `use_sleeping_skill`) appear under `<mcp_servers> Lazy:`.
3. **Zero-Token Startup Notices**: `SessionStart` reminders emit via `systemMessage: ""` + `metadata.user_markdown`, rendering cleanly for you in the chat UI while injecting **0 tokens** into model history.
4. **4-Layer Isolation, Symlink Protection & Zero Process Leaks**:

<p align="center">
  <img src="./assets/anti-leak-en.svg" width="880" alt="Context Hygiene 4-Layer Zero-Loss Isolation & Zero-Leak Architecture" />
</p>

- **Antigravity-Private Archive Vault (`~/.gemini/config/archive/{skills,bundles}`)**: Sleeping skills and combined suites live inside Antigravity's own config tree rather than creating non-standard sibling folders inside shared `~/.agents/` (`npx skills`). Original parent directories (`~/.agents/skills` vs. `~/.gemini/config/skills`) are remembered in `skill_origins` for exact round-trip restoration.
- **Cross-Agent Symlink Materialization**: Before moving a shared skill out of `~/.agents/skills`, Context Hygiene inspects `~/.claude/skills`, `~/.cursor/skills`, `~/.codex/skills`, `~/.windsurf/skills`, and `~/.cline/skills`; if another AI coding client symlinks to that skill, an independent directory copy is materialized for that client automatically so **external tools never suffer broken symlinks**.
- **Zero `config.json` Mutations & Lossless `0600` MCP Registry**: Live plugin enablement is queried read-only via Antigravity's `GetAllPlugins` Connect RPC (`~/.gemini/config/config.json` is never read or modified). Archived MCP servers preserve full commands, arguments, and `env` secrets in `0600`-permissioned `state.db` with SHA-256 external-edit reconciliation and strict LIFO entry-level rollback.
- **AST-Enforced Zero `os/exec`**: Pure-Go `CGO_ENABLED=0` static binary (`modernc.org/sqlite`); unit tests parse the Go AST across every production file to guarantee **0 subprocess invocations**.

### Extensible Two-Track Recommendation Engine

| Extension Track | How It Works | Rebuild Needed? |
| :--- | :--- | :---: |
| **1. Declarative Rules (`UI Builder` / `rules.d/*.json`)** | Create rules directly in **Advanced → Custom Cleanup Rule Builder** (with instant local match preview) or drop `.json` files into `~/.gemini/antigravity/plugin_data/context-hygiene/rules.d/` (supports comma keywords or `/regex/` + metrics like `uses_14d`, `uses_30d`, `always_on_tokens`, `top_workspace_pct`, `tool_count`, `age_days`). | **No** |
| **2. Compiled Go Heuristics (`internal/hygiene/rules_builtin.go`)** | Implement an `AdvisorRuleDef` and register it in `BuiltinAdvisorRules` (`rules_registry.go`). Persistence, threshold dropdowns, hit badges, and UI action cards render automatically. | `go build` only (0 UI edits) |

---

## 4. Installation (macOS / Linux / Windows)

### Option A: Native Antigravity Plugin Manager / CLI

Once listed in the Antigravity Extensions panel, search **"Context Hygiene"** and click **Install**, or install directly from GitHub:

```bash
agy plugin install https://github.com/threadshare/antigravity-context-hygiene
```

*(On first launch without a pre-bundled binary, `scripts/run-hygiene.sh` / `run-hygiene.ps1` automatically downloads the matching GitHub Release archive, verifies `SHA256SUMS`, caches the binary in `${PLUGIN_DATA}/bin/`, and `exec`s in-place with zero wrapper overhead.)*

### Option B: 1-Line Prebuilt Release Installer (No Go / Node Required)

**macOS & Linux:**

```bash
curl -fsSL https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.sh | bash -s -- --prebuilt
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.ps1 | iex
```

### Option C: Build From Source & Strict Validation

Requires Go `1.23+` (and Bun/Node only if rebuilding `ui/`):

```bash
git clone https://github.com/threadshare/antigravity-context-hygiene.git
cd antigravity-context-hygiene
bash ./install.sh --from-source

# Run AST zero-exec guard, zero-emoji guard, symlink safety, smart triage & undo test suites
CGO_ENABLED=0 go test -v ./...

# Validate strict Antigravity plugin specification compliance (0 warnings, 0 errors)
rm -rf bin && agy plugin validate . --strict
```

### Uninstall

```bash
curl -fsSL https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.sh | bash -s -- --uninstall
```

*(To also remove `${PLUGIN_DATA}` transaction history and backups, pass `--purge-data`.)*

---

## License

Released under the [MIT License](./LICENSE).
