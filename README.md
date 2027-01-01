<p align="center">
  <img src="./assets/logo.png" alt="Context Hygiene Logo" width="92" height="92" />
</p>

<h1 align="center">Context Hygiene</h1>

<p align="center">
  <b>See and clean up the hidden startup context weighing down every new AI chat in Google Antigravity — 1-click cleanup, project-only scoping, and reversible auto-sleep without deleting a single file.</b>
</p>

<p align="center">
  <b>English</b> · <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Antigravity-Startup%20Context%20Radar%20%2B%20UI-2563EB" alt="Antigravity Native Plugin"/>
  <img src="https://img.shields.io/badge/Turn%20Latency-0.00%20ms%20(Zero%20Hot--Path%20Hooks)-0EA5E9" alt="Zero Turn Overhead"/>
  <img src="https://img.shields.io/badge/Safety-Lossless%20Undo%20%26%200600%20Secrets-16A34A" alt="Lossless Undo"/>
  <img src="https://img.shields.io/badge/i18n-Auto%20Host%20Locale%20(EN%20%2F%20中文)-6366F1" alt="Automatic Host Locale"/>
  <img src="https://img.shields.io/badge/License-MIT-F59E0B" alt="MIT License"/>
  <a href="https://www.tensorblock.co/mcp/servers/github-threadshare-antigravity-context-hygiene-734daa58"><img src="https://mcp-index.tensorblock.co/v1/servers/github-threadshare-antigravity-context-hygiene-734daa58/badge.svg" alt="Indexed on TensorBlock MCP Index" /></a>
</p>

---

## 1. Why New Chats Gradually Start Bloated & Distracted

As you explore Google Antigravity over weeks of real work, you naturally install one-off skills, document/office helper suites, and external MCP servers for temporary tasks. Even after you move on to completely unrelated coding projects, **every global skill summary, rule block, and active tool listing continues loading into Turn 1 of every new conversation**. Over time, startup prompts swell, model focus drifts, and you have no white-box view of *what* is actually being sent to the AI.

<p align="center">
  <img src="./assets/concept-context-bloat.svg" alt="From Hidden Startup Baggage to Clean Everyday Baseline" width="96%" />
</p>

**Context Hygiene** turns black-box startup context into an interactive white-box radar — diagnosing **7 real sources of context bloat** in plain everyday language first, while keeping file paths and token math tucked behind an optional **`</> Technical Details`** toggle:

| What Piles Up Over Time | Why It Weighs Down New Chats | How Context Hygiene Fixes It | *(Technical Basis, On-Demand)* |
| :--- | :--- | :--- | :--- |
| **1. Multi-skill suites (`lark-*`, etc.) load into every unrelated coding chat** | Installing 5 related office/cloud skills injects 5 separate instruction blocks into every chat even when unused for weeks | **1-Switch Suite Bundling**: Combines related skills into one sleeping group; turn the whole group on or unbundle anytime | *Packages `~/.agents/skills/<prefix>-*` into a toggleable local suite* |
| **2. Project-specific skills stay active globally everywhere** | A skill you only use inside one repository keeps tagging along in every other project and quick chat | **Project-Only Scoping**: Limits the skill so it loads automatically **only inside that project folder**, zero cost elsewhere | *Moves to `skills-archive` & binds `<workspace>/.agents/skills.json` `include_only`* |
| **3. Temporary skills & heavy MCP servers sit idle after a task ends** | One-off experiment skills and 20-endpoint external MCP connections remain turned on indefinitely | **Lossless Sleep & Auto-Tidy**: Puts idle extras to sleep in 1 click (and optionally auto-sleeps temporary items unused for 14+ days) | *`0600` `state.db` `mcp_registry` with SHA-256 key sync + `RefreshMcpServers`* |
| **4. AI follows a mysterious old habit or global rules silently truncate** | Hidden instructions buried in `GEMINI.md` or verbose skill descriptions alter behavior — or hit Antigravity's rule budget cap | **What AI Sees & Capacity Guard**: Full-text keyword source finder with 1-click **`Open File`** + early rule capacity warnings | *Monitors `20,000`-token / `24 KB` rule caps & `<skills>` frontmatter bytes* |
| **5. Uninstalled MCP servers leave orphan schema folders on disk** | Removing an MCP entry leaves behind stale cached tool JSON folders under `~/.gemini/antigravity/mcp/` | **Leftover Cache Cleanup**: Sweeps orphaned cache directories cleanly with reversible backup | *Diffs `~/.gemini/antigravity/mcp/*` against live global & plugin MCPs* |

---

## 2. 30-Second Walkthrough (Live Radar Scan + 1-Click Clean)

<p align="center">
  <img src="./assets/demo-en.gif" alt="Context Hygiene Live Radar Scan & 1-Click Clean Walkthrough" width="96%" />
</p>

### Step 1: 1-Line Install (No Go Toolchain Needed)

**macOS & Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.sh | bash
```

**Windows PowerShell:**
```powershell
irm https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.ps1 | iex
```

*(On macOS & Linux you can also install via the Antigravity CLI: `agy plugin install https://github.com/threadshare/antigravity-context-hygiene`; on native Windows use the PowerShell command above.)*

### Step 2: Open the Startup Radar — Clean & Auto-Guard in 1 Click

Open **Context Hygiene** from either entrypoint in the Google Antigravity App:
- **Left Global Sidebar**: Click **Context Hygiene** — the radar sweeps your installed skills, MCP servers, plugins, and custom rules, lighting up 5 signal blips sequentially.
- **Chat Side Pane (`+` menu)**: Click **`+` → Context Hygiene** beside any conversation.
- **1-Click Clean & Auto-Guard**: Click **`1-Click Clean & Auto-Guard`** to combine loose multi-skill sets, turn off unused temporary items (keeping your pinned **`Essentials`** untouched), and enable 14-day **`Auto-Sleep`** so bloat never creeps back in. No files are ever deleted, and **`Undo`** restores everything in one click.
- **Automatic Language & Theme Sync**: Reads Antigravity's `hostContext.locale` and `theme` automatically (`English` / `简体中文`, Dark / Light), with a manual language selector in the header.

### Step 3: 5-Tab Power-User Control (`Extensions`, `What AI Sees`, `Advanced`, `Log`)

- **`Extensions`**: Pin everyday tools as **`Essentials`**, scope skills to a single project folder (**`Project-Only`**), turn combined suites on/off or **`Unbundle`** them, and save custom **Work Modes** (e.g., *Everyday Clean* vs. *Feishu Docs Mode*).
- **`What AI Sees`**: Read the exact text blocks injected into new chats (`GEMINI.md` rules, `<skills>` directory lines, MCP tool listings, system prompt assembly order) and search any keyword to pinpoint which file injected it.
- **`Advanced`**: Configure `Off | Alert Only | Auto-Sleep` (`7 / 14 / 30 days`), tune thresholds on all 7 built-in diagnosis rules, toggle **`</> Technical Details`**, or create custom keyword/size rules with live match preview (plus declarative `rules.d/*.json` support).
- **`Log`**: Inspect every cleanup, bundle, or project-scoping transaction and revert step-by-step in strict LIFO order.

---

## 3. Privacy, Safety & Zero-Lag Architecture

<p align="center">
  <img src="./assets/architecture-en.svg" alt="Context Hygiene Advisor Rules and Zero-Lag Pure-Go Architecture" width="96%" />
</p>

1. **0.00 ms Turn Latency & Zero Prompt-Token Pollution**:
   - Registers **zero** hot-path inference or tool hooks (`PreInvocation`, `PostInvocation`, and `PreToolUse` are completely untouched).
   - `SessionStart` uses a pure-`stat` L0 directory & manifest fingerprint (`~2.5 ms`); startup notices render via `metadata.user_markdown` with `systemMessage: ""` (**0 LLM tokens consumed**), and all 12 UI management RPCs declare `visibility: ["app"]`.
2. **Lossless File Moves, `0600` Credential Safety & External-Edit Reconciliation**:
   - **Zero File Deletion**: Sleeping skills move atomically to `~/.agents/skills-archive` (symlinks preserved as symlinks); sleeping suites move to `~/.agents/plugins-archive`.
   - **Secret-Safe MCP Archiving**: Standalone `mcp_config.json` entries (including `env` API keys and tokens) are stored locally in `${PLUGIN_DATA}/state.db` (`0600` permissions) with SHA-256 reconciliation so manual key edits made outside the plugin are never overwritten.
   - **100% Local & Zero Process Leaks**: Static pure-Go binary (`CGO_ENABLED=0`, in-process `modernc.org/sqlite`), AST-verified to forbid `"os/exec"`, paired with POSIX `exec` and OS-native parent-exit watchdogs on macOS, Linux, and Windows.

```bash
# CLI status summary, actionable recommendations, dry-run baseline reset, and 1-click undo
~/.gemini/config/plugins/context-hygiene/bin/hygiene status
~/.gemini/config/plugins/context-hygiene/bin/hygiene advise
~/.gemini/config/plugins/context-hygiene/bin/hygiene reset --dry-run
~/.gemini/config/plugins/context-hygiene/bin/hygiene undo

# Official Antigravity Marketplace strict validation (0 errors, 0 warnings)
agy plugin validate --strict .
```

---

## License

[MIT](./LICENSE)
