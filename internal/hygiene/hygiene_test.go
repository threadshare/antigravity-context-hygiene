package hygiene

import (
	"database/sql"
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
)

func setupTestEnv(t *testing.T) (EnvPaths, *StateStore) {
	t.Helper()
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	dataDir := filepath.Join(tmp, "plugin_data")
	paths := PathsFromHome(home, dataDir)

	for _, d := range []string{
		paths.GlobalSkillsDir,
		paths.ConfigSkillsDir,
		paths.SkillArchiveDir,
		paths.PluginArchiveDir,
		paths.PluginsDir,
		paths.ConfigDir,
		paths.MCPCacheDir,
		filepath.Join(paths.BuiltinDir, "skills"),
		filepath.Join(tmp, "workspace-alpha"),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	store, err := OpenStateStore(paths)
	if err != nil {
		t.Fatalf("OpenStateStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return paths, store
}

func writeTestSkill(t *testing.T, rootDir, name, desc string) string {
	t.Helper()
	dir := filepath.Join(rootDir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir skill: %v", err)
	}
	md := "---\nname: " + name + "\ndescription: >-\n  " + desc + "\n---\n\n# " + name + "\nDetailed body instructions.\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(md), 0o644); err != nil {
		t.Fatalf("write SKILL.md: %v", err)
	}
	return dir
}

// 1. AST Guard: Enforce 0 os/exec imports across all production Go files (cmd/hygiene + internal/hygiene).
func TestZeroExecImportsInProductionCode(t *testing.T) {
	dirs := []string{".", "../../cmd/hygiene"}
	fset := token.NewFileSet()
	checked := 0
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			t.Fatalf("readdir %s: %v", d, err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			full := filepath.Join(d, name)
			f, err := parser.ParseFile(fset, full, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("parse %s: %v", full, err)
			}
			for _, imp := range f.Imports {
				val, _ := strconv.Unquote(imp.Path.Value)
				if val == "os/exec" {
					t.Fatalf("PROCESS LEAK VIOLATION: production file %s imports os/exec!", full)
				}
			}
			checked++
		}
	}
	if checked < 10 {
		t.Fatalf("expected >=10 production Go files checked, got %d", checked)
	}
}

// 2. UI & Notice Guard: Verify strictly zero emoji characters in UI source and backend code.
func TestZeroEmojisInUIAndBackend(t *testing.T) {
	checkFiles := []string{
		"../../ui/src/main.ts",
		"../../ui/build.mjs",
		"hook.go",
		"rules_builtin.go",
	}
	for _, rel := range checkFiles {
		b, err := os.ReadFile(rel)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		for _, r := range string(b) {
			if (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) {
				if unicode.IsSymbol(r) {
					t.Fatalf("EMOJI VIOLATION in %s: found prohibited emoji/pictograph U+%04X (%c)", rel, r, r)
				}
			}
		}
	}
}

// 3. Extensible Recommendation Rules + Prefix Bundling + Unbundling + Workspace Scoping + Clean Restore + LIFO Undo.
func TestRecommendationsBundlingScopingAndUndo(t *testing.T) {
	paths, store := setupTestEnv(t)

	writeTestSkill(t, paths.GlobalSkillsDir, "lark-doc", "Read and edit Feishu cloud documents and wiki pages.")
	writeTestSkill(t, paths.GlobalSkillsDir, "lark-sheets", "Create and manage Feishu spreadsheets, formulas, and charts.")
	writeTestSkill(t, paths.GlobalSkillsDir, "lark-base", "Operate Feishu Base multidimensional tables and records.")
	writeTestSkill(t, paths.GlobalSkillsDir, "temp-scraper", strings.Repeat("Temporary web scraping workflow helper description text. ", 6))

	snap1 := BuildSnapshot(paths, store, "")
	if snap1.Metrics.UnpinnedGlobalCount != 4 {
		t.Fatalf("expected 4 unpinned global skills, got %d", snap1.Metrics.UnpinnedGlobalCount)
	}

	hasBundle := false
	hasIdle := false
	for _, r := range snap1.Recommendations {
		if r.RuleID == "prefix_cluster_bundle" && len(r.AffectedKeys) == 3 {
			hasBundle = true
		}
		if r.RuleID == "idle_global_archive" {
			hasIdle = true
			for _, k := range r.AffectedKeys {
				if strings.HasPrefix(k, "skill:lark-") {
					t.Fatalf("idle_global_archive should not duplicate items already claimed by prefix_cluster_bundle: %s", k)
				}
			}
		}
	}
	if !hasBundle || !hasIdle {
		t.Fatalf("expected both bundle and idle recommendations, got bundle=%v idle=%v recs=%+v", hasBundle, hasIdle, snap1.Recommendations)
	}

	// Bundle the 3 lark-* skills into a sleeping Context Hygiene suite
	_, err := BundleSkillsAsPlugin(paths, store, []string{"skill:lark-doc", "skill:lark-sheets", "skill:lark-base"}, "lark-suite", true)
	if err != nil {
		t.Fatalf("BundleSkillsAsPlugin: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.PluginArchiveDir, "lark-suite", "plugin.json")); err != nil {
		t.Fatalf("expected sleeping lark-suite/plugin.json in PluginArchiveDir: %v", err)
	}

	// Turn the sleeping bundle ON -> moves to PluginsDir; then turn OFF -> moves back to PluginArchiveDir
	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"plugin:lark-suite"}, false); err != nil {
		t.Fatalf("restore managed bundle: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.PluginsDir, "lark-suite", "plugin.json")); err != nil {
		t.Fatalf("expected active lark-suite in PluginsDir: %v", err)
	}
	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"plugin:lark-suite"}, true); err != nil {
		t.Fatalf("archive managed bundle: %v", err)
	}

	// Pre-populate workspace skills.json with top-level "exclude" to verify lossless preservation
	wsPath := filepath.Join(filepath.Dir(paths.HomeDir), "workspace-alpha")
	sjFile := filepath.Join(wsPath, ".agents", "skills.json")
	_ = os.MkdirAll(filepath.Dir(sjFile), 0o755)
	_ = os.WriteFile(sjFile, []byte(`{"exclude":["legacy-skill"],"entries":[]}`), 0o644)

	_, err = ScopeSkillsToWorkspace(paths, store, []string{"skill:temp-scraper"}, wsPath, "archive_ref")
	if err != nil {
		t.Fatalf("ScopeSkillsToWorkspace: %v", err)
	}
	sjBytes, err := os.ReadFile(sjFile)
	if err != nil || !strings.Contains(string(sjBytes), `"temp-scraper"`) || !strings.Contains(string(sjBytes), `"legacy-skill"`) {
		t.Fatalf("expected workspace skills.json to contain temp-scraper and preserve top-level exclude, got: %s", string(sjBytes))
	}

	// Restore temp-scraper to global -> verify skills.json include_only is cleaned so no dangling badge remains!
	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"skill:temp-scraper"}, false); err != nil {
		t.Fatalf("restore scoped skill to global: %v", err)
	}
	sjAfterRestore, _ := os.ReadFile(sjFile)
	if strings.Contains(string(sjAfterRestore), `"temp-scraper"`) {
		t.Fatalf("expected temp-scraper removed from workspace skills.json upon global restore, got: %s", string(sjAfterRestore))
	}

	// Unbundle lark-suite -> all 4 skills back in GlobalSkillsDir!
	if _, err := UnbundlePlugin(paths, store, "plugin:lark-suite"); err != nil {
		t.Fatalf("UnbundlePlugin: %v", err)
	}
	snapRestored := BuildSnapshot(paths, store, "")
	if snapRestored.Metrics.UnpinnedGlobalCount != 4 {
		t.Fatalf("expected all 4 skills active after unbundle, got %d", snapRestored.Metrics.UnpinnedGlobalCount)
	}
}

// 4. OneClickSmartClean + Zero Phantom Sub-Transactions + Strict LIFO Undo & Lossless Multi-MCP Rollback.
func TestOneClickSmartCleanAndSafeLIFOMCPUndo(t *testing.T) {
	paths, store := setupTestEnv(t)

	writeTestSkill(t, paths.GlobalSkillsDir, "lark-a", "Feishu A")
	writeTestSkill(t, paths.GlobalSkillsDir, "lark-b", "Feishu B")
	writeTestSkill(t, paths.GlobalSkillsDir, "lark-c", "Feishu C")
	writeTestSkill(t, paths.GlobalSkillsDir, "misc-tool", "Misc temporary tool")

	rec, err := OneClickSmartClean(paths, store)
	if err != nil || rec == nil {
		t.Fatalf("OneClickSmartClean: rec=%v err=%v", rec, err)
	}
	snap := BuildSnapshot(paths, store, "")
	if snap.Metrics.UnpinnedGlobalCount != 0 || snap.Metrics.OptimizableTokens != 0 {
		t.Fatalf("expected 0 unpinned after OneClickSmartClean, got %d (%d tok)", snap.Metrics.UnpinnedGlobalCount, snap.Metrics.OptimizableTokens)
	}
	if snap.Policy.SessionNoticeMode != "auto" {
		t.Fatalf("expected SessionNoticeMode=auto, got %s", snap.Policy.SessionNoticeMode)
	}
	// Verify zero phantom "undone" transactions were emitted!
	if len(snap.History) != 1 || snap.History[0].Status != "committed" || !snap.History[0].CanUndoNow {
		t.Fatalf("expected exactly 1 clean committed history entry, got: %+v", snap.History)
	}

	// Single Undo restores both the bundled lark-* skills and misc-tool!
	if _, err := UndoTransaction(paths, store, ""); err != nil {
		t.Fatalf("Undo OneClickSmartClean: %v", err)
	}
	snapUndo := BuildSnapshot(paths, store, "")
	if snapUndo.Metrics.UnpinnedGlobalCount != 4 {
		t.Fatalf("expected 4 unpinned skills after single Undo of OneClickSmartClean, got %d", snapUndo.Metrics.UnpinnedGlobalCount)
	}

	// Test multi-MCP sequential archive + strict LIFO enforcement (zero credential data loss!)
	twoMCP := `{
  "mcpServers": {
    "srv-a": {"command": "npx", "env": {"KEY_A": "sec_a"}},
    "srv-b": {"command": "npx", "env": {"KEY_B": "sec_b"}}
  }
}`
	_ = os.WriteFile(paths.GlobalMCPFile, []byte(twoMCP), 0o600)
	_ = ScanDiskAssets(paths, store, nil)

	txA, err := ArchiveOrRestoreAssets(paths, store, []string{"mcp:srv-a"}, true)
	if err != nil {
		t.Fatalf("archive srv-a: %v", err)
	}
	txB, err := ArchiveOrRestoreAssets(paths, store, []string{"mcp:srv-b"}, true)
	if err != nil {
		t.Fatalf("archive srv-b: %v", err)
	}
	// Attempting out-of-order Undo on txA must be rejected safely
	if _, err := UndoTransaction(paths, store, txA.TxID); err == nil {
		t.Fatalf("expected out-of-order undo of txA to be rejected")
	}
	// LIFO Undo txB then txA -> both secrets preserved!
	if _, err := UndoTransaction(paths, store, txB.TxID); err != nil {
		t.Fatalf("undo txB: %v", err)
	}
	if _, err := UndoTransaction(paths, store, txA.TxID); err != nil {
		t.Fatalf("undo txA: %v", err)
	}
	rawMCP, _ := os.ReadFile(paths.GlobalMCPFile)
	if !strings.Contains(string(rawMCP), "sec_a") || !strings.Contains(string(rawMCP), "sec_b") {
		t.Fatalf("expected both MCP secrets preserved after LIFO undo, got: %s", string(rawMCP))
	}
}

// 5. Lossless MCP External Edit SHA-256 Reconciliation.
func TestMCPLosslessRegistryAndExternalEditReconcile(t *testing.T) {
	paths, store := setupTestEnv(t)

	initialMCP := `{
  "mcpServers": {
    "github-temp": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"],
      "env": {
        "GITHUB_PERSONAL_ACCESS_TOKEN": "ghp_secret_v1"
      }
    }
  }
}`
	if err := os.WriteFile(paths.GlobalMCPFile, []byte(initialMCP), 0o600); err != nil {
		t.Fatalf("write mcp_config.json: %v", err)
	}

	_ = ScanDiskAssets(paths, store, nil)

	updatedMCP := strings.ReplaceAll(initialMCP, "ghp_secret_v1", "ghp_secret_v2_rotated")
	if err := os.WriteFile(paths.GlobalMCPFile, []byte(updatedMCP), 0o600); err != nil {
		t.Fatalf("update mcp_config.json: %v", err)
	}
	_ = ScanDiskAssets(paths, store, nil)

	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"mcp:github-temp"}, true); err != nil {
		t.Fatalf("archive mcp: %v", err)
	}
	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"mcp:github-temp"}, false); err != nil {
		t.Fatalf("restore mcp: %v", err)
	}
	afterRestore, _ := os.ReadFile(paths.GlobalMCPFile)
	if !strings.Contains(string(afterRestore), "ghp_secret_v2_rotated") {
		t.Fatalf("expected rotated secret ghp_secret_v2_rotated preserved on restore, got: %s", string(afterRestore))
	}
}

// 6. Custom Declarative Rule Engine (plain comma keywords + regex) + Bilingual Zero-Token SessionStart Hook.
func TestCustomRuleAndSessionStartZeroTokenHook(t *testing.T) {
	paths, store := setupTestEnv(t)
	writeTestSkill(t, paths.GlobalSkillsDir, "exp-alpha", strings.Repeat("Experimental alpha workflow skill description. ", 8))

	cr := CustomAdvisorRule{
		ID:            "custom_exp",
		Name:          "Turn off test/exp items",
		Enabled:       true,
		TargetKind:    "any",
		ScopeFilter:   "global",
		NamePattern:   "test, exp, demo",
		ExcludePinned: true,
		Metric:        "always_on_tokens",
		Operator:      ">=",
		Threshold:     10,
		Action:        ActionArchive,
	}
	if err := store.SaveCustomRule(cr); err != nil {
		t.Fatalf("SaveCustomRule: %v", err)
	}
	snap := BuildSnapshot(paths, store, "")
	testRes := TestDeclarativeRule(cr, snap.Assets, nil)
	if testRes.MatchedCount != 1 {
		t.Fatalf("expected comma-keyword custom rule to match 1 asset, got %d", testRes.MatchedCount)
	}

	// Verify English locale SessionStart notice
	t.Setenv("LANG", "en_US.UTF-8")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	_ = store.SavePolicy(PolicyConfig{SessionNoticeMode: "monitor", WarnThresholdTok: 20, Locale: "auto"})

	enOut := HandleHook(paths, HookPayload{ConversationID: "conv-en", HookEventName: "SessionStart"})
	enJSON, _ := json.Marshal(enOut)
	if !strings.Contains(string(enJSON), `"systemMessage":""`) || !strings.Contains(string(enJSON), "temporary extensions") {
		t.Fatalf("expected English 0-token SessionStart notice under en_US.UTF-8, got: %s", string(enJSON))
	}

	// Verify explicit Chinese locale override
	_ = store.SavePolicy(PolicyConfig{SessionNoticeMode: "monitor", WarnThresholdTok: 20, Locale: "zh"})
	_ = os.Remove(filepath.Join(paths.DataDir, "cache", "l0_fingerprint.json"))
	_ = store.Close()

	zhOut := HandleHook(paths, HookPayload{ConversationID: "conv-zh", HookEventName: "SessionStart"})
	zhJSON, _ := json.Marshal(zhOut)
	if !strings.Contains(string(zhJSON), "临时扩展") {
		t.Fatalf("expected Chinese 0-token SessionStart notice when Locale=zh, got: %s", string(zhJSON))
	}
}

// 7. Multi-surface app_data_dir telemetry (antigravity-cli) + MCP v2.43 read-only tool annotations.
func TestMultiSurfaceAppDataDirTelemetryAndMCPAnnotations(t *testing.T) {
	paths, _ := setupTestEnv(t)

	if err := os.MkdirAll(filepath.Dir(paths.ConvSummariesDB), 0o755); err != nil {
		t.Fatalf("mkdir summaries dir: %v", err)
	}
	db, err := sql.Open("sqlite", FormatSQLiteURI(paths.ConvSummariesDB, false, 1000, false))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE conversation_summaries (
		conversation_id TEXT PRIMARY KEY,
		title TEXT NOT NULL DEFAULT '',
		workspace_uris TEXT NOT NULL DEFAULT '',
		last_modified_time TEXT NOT NULL,
		parent_conversation_id TEXT NOT NULL DEFAULT '',
		not_fully_idle INTEGER NOT NULL DEFAULT 0,
		app_data_dir TEXT NOT NULL DEFAULT ''
	)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	cid := "cli-session-2431"
	nowRFC := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = db.Exec(`INSERT INTO conversation_summaries(conversation_id, title, workspace_uris, last_modified_time, parent_conversation_id, not_fully_idle, app_data_dir)
		VALUES(?, 'CLI Audit', '', ?, '', 0, 'antigravity-cli')`, cid, nowRFC)
	if err != nil {
		t.Fatalf("insert summary: %v", err)
	}
	_ = db.Close()

	cliLogDir := filepath.Join(paths.GeminiDir, "antigravity-cli", "brain", cid, ".system_generated", "logs")
	if err := os.MkdirAll(cliLogDir, 0o755); err != nil {
		t.Fatalf("mkdir cli log dir: %v", err)
	}
	trLine := `{"step_index":2,"type":"PLANNER_RESPONSE","model":"gemini-4-neon-high","input_tokens":14793,"cache_read_tokens":0,"tool_calls":[{"name":"read_file","args":{"Path":"/Users/test/.agents/skills/cli-skill/SKILL.md"}}]}` + "\n"
	if err := os.WriteFile(filepath.Join(cliLogDir, "transcript.jsonl"), []byte(trLine), 0o644); err != nil {
		t.Fatalf("write cli transcript: %v", err)
	}

	tel := CollectTelemetry(paths, "")
	if tel.LatestTurn1Tokens != 14793 {
		t.Fatalf("expected Turn-1 tokens 14793 from antigravity-cli app_data_dir, got %d", tel.LatestTurn1Tokens)
	}
	if st := tel.UsageBySkill["cli-skill"]; st.Uses14d != 1 {
		t.Fatalf("expected cli-skill Uses14d=1 from antigravity-cli transcript, got %+v", st)
	}

	handler := NewMCPHandler(paths, "<html></html>")
	res, rpcErr := handler.HandleMethod("tools/list", nil)
	if rpcErr != nil {
		t.Fatalf("tools/list error: %+v", rpcErr)
	}
	raw, _ := json.Marshal(res)
	if !strings.Contains(string(raw), `"readOnlyHint":true`) || !strings.Contains(string(raw), `"destructiveHint":false`) {
		t.Fatalf("expected readOnlyHint/destructiveHint annotations on open_context_hygiene, got: %s", string(raw))
	}
}

// 8. v1.1.0 Archive Isolation (~/.gemini/config/archive), Origin-Root Restore, Cross-Agent Symlink Protection,
// 4-Way Smart Triage, 0-Day Strict New-Chat Guard, and Zero-Toggle On-Demand Recall (use_sleeping_skill).
func TestArchiveIsolationSymlinkSafetySmartTriageAndOnDemandRecall(t *testing.T) {
	paths, store := setupTestEnv(t)

	// Verify archive directories live cleanly under ~/.gemini/config/archive/{skills,bundles}, NOT ~/.agents/
	if !strings.Contains(filepath.ToSlash(paths.SkillArchiveDir), ".gemini/config/archive/skills") {
		t.Fatalf("expected SkillArchiveDir under .gemini/config/archive/skills, got %s", paths.SkillArchiveDir)
	}
	if !strings.Contains(filepath.ToSlash(paths.PluginArchiveDir), ".gemini/config/archive/bundles") {
		t.Fatalf("expected PluginArchiveDir under .gemini/config/archive/bundles, got %s", paths.PluginArchiveDir)
	}

	// A) Cross-agent symlink protection: create a skill in ~/.agents/skills/shared-skill and symlink ~/.claude/skills/shared-skill -> it
	sharedDir := writeTestSkill(t, paths.GlobalSkillsDir, "shared-skill", "Shared cross-agent skill for diagrams and charts.")
	claudeSkills := filepath.Join(paths.HomeDir, ".claude", "skills")
	if err := os.MkdirAll(claudeSkills, 0o755); err != nil {
		t.Fatalf("mkdir claude skills: %v", err)
	}
	claudeLink := filepath.Join(claudeSkills, "shared-skill")
	if err := os.Symlink(sharedDir, claudeLink); err != nil {
		t.Fatalf("symlink claude skill: %v", err)
	}

	// B) Origin-root memory: create a skill in ~/.gemini/config/skills/cfg-only-skill
	writeTestSkill(t, paths.ConfigSkillsDir, "cfg-only-skill", "Antigravity config-scoped skill.")

	// Archive both -> verify Claude's skill was materialized (no broken symlink!) and cfg-only-skill restores back to ConfigSkillsDir!
	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"skill:shared-skill", "skill:cfg-only-skill"}, true); err != nil {
		t.Fatalf("archive skills: %v", err)
	}
	if _, err := os.Stat(filepath.Join(claudeLink, "SKILL.md")); err != nil {
		t.Fatalf("expected sibling client ~/.claude/skills/shared-skill/SKILL.md to remain intact after Antigravity archive: %v", err)
	}
	lfi, err := os.Lstat(claudeLink)
	if err != nil || (lfi.Mode()&os.ModeSymlink != 0) {
		t.Fatalf("expected ~/.claude/skills/shared-skill materialized as real directory, got mode=%v err=%v", lfi.Mode(), err)
	}

	// C) On-demand recall via use_sleeping_skill without re-enabling globally!
	handler := NewMCPHandler(paths, "<html></html>")
	listRes, rpcErr := handler.HandleMethod("tools/call", json.RawMessage(`{"name":"use_sleeping_skill","arguments":{"query":"diagram"}}`))
	if rpcErr != nil {
		t.Fatalf("use_sleeping_skill search error: %+v", rpcErr)
	}
	listJSON, _ := json.Marshal(listRes)
	if !strings.Contains(string(listJSON), "shared-skill") {
		t.Fatalf("expected use_sleeping_skill query=diagram to find shared-skill, got: %s", string(listJSON))
	}

	loadRes, rpcErr := handler.HandleMethod("tools/call", json.RawMessage(`{"name":"use_sleeping_skill","arguments":{"name":"shared-skill"}}`))
	if rpcErr != nil {
		t.Fatalf("use_sleeping_skill load error: %+v", rpcErr)
	}
	loadJSON, _ := json.Marshal(loadRes)
	if !strings.Contains(string(loadJSON), "Detailed body instructions.") {
		t.Fatalf("expected full SKILL.md returned by use_sleeping_skill, got: %s", string(loadJSON))
	}

	// Restore cfg-only-skill -> must return to ConfigSkillsDir (~/.gemini/config/skills), NOT GlobalSkillsDir!
	if _, err := ArchiveOrRestoreAssets(paths, store, []string{"skill:cfg-only-skill"}, false); err != nil {
		t.Fatalf("restore cfg-only-skill: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.ConfigSkillsDir, "cfg-only-skill", "SKILL.md")); err != nil {
		t.Fatalf("expected cfg-only-skill restored to original ConfigSkillsDir: %v", err)
	}

	// D) 4-Way Smart Triage: active 14d multi-project skill auto-pinned, single-project skill auto-scoped, idle skill archived!
	wsAlpha := filepath.Join(filepath.Dir(paths.HomeDir), "workspace-alpha")
	wsBeta := filepath.Join(filepath.Dir(paths.HomeDir), "workspace-beta")
	_ = os.MkdirAll(wsBeta, 0o755)
	writeTestSkill(t, paths.GlobalSkillsDir, "daily-driver", "Used across multiple workspaces every week.")
	writeTestSkill(t, paths.GlobalSkillsDir, "alpha-only", "Used exclusively inside workspace-alpha.")
	writeTestSkill(t, paths.GlobalSkillsDir, "forgotten-tmp", "Never used temporary skill.")

	// Seed L2 usage cache directly so telemetry sees real multi-workspace vs single-workspace hits
	nowUnix := time.Now().Unix()
	l2 := l2UsageCache{
		Conversations: map[string]convRollupEntry{
			"c1": {Workspace: wsAlpha, LastTs: nowUnix - 3600, SkillHits: map[string]int{"daily-driver": 1, "alpha-only": 1}},
			"c2": {Workspace: wsBeta, LastTs: nowUnix - 7200, SkillHits: map[string]int{"daily-driver": 1}},
			"c3": {Workspace: wsAlpha, LastTs: nowUnix - 10800, SkillHits: map[string]int{"alpha-only": 1}},
		},
	}

	// Also seed conversation_summaries.db so CollectTelemetry scans c1, c2, c3
	_ = os.MkdirAll(filepath.Dir(paths.ConvSummariesDB), 0o755)
	sdb, err := sql.Open("sqlite", FormatSQLiteURI(paths.ConvSummariesDB, false, 1000, false))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	_, _ = sdb.Exec(`CREATE TABLE IF NOT EXISTS conversation_summaries (
		conversation_id TEXT PRIMARY KEY,
		title TEXT NOT NULL DEFAULT '',
		workspace_uris TEXT NOT NULL DEFAULT '',
		last_modified_time TEXT NOT NULL,
		parent_conversation_id TEXT NOT NULL DEFAULT '',
		not_fully_idle INTEGER NOT NULL DEFAULT 0,
		app_data_dir TEXT NOT NULL DEFAULT ''
	)`)
	nowRFC := time.Now().UTC().Format(time.RFC3339Nano)
	for _, row := range []struct{ id, ws string }{
		{"c1", "file://" + wsAlpha},
		{"c2", "file://" + wsBeta},
		{"c3", "file://" + wsAlpha},
	} {
		logDir := filepath.Join(paths.BrainDir, row.id, ".system_generated", "logs")
		_ = os.MkdirAll(logDir, 0o755)
		tr := filepath.Join(logDir, "transcript.jsonl")
		_ = os.WriteFile(tr, []byte("{}\n"), 0o644)
		fi, _ := os.Stat(tr)
		cv := l2.Conversations[row.id]
		cv.Size = fi.Size()
		cv.MtimeUnix = fi.ModTime().Unix()
		l2.Conversations[row.id] = cv
		_, _ = sdb.Exec(`INSERT OR REPLACE INTO conversation_summaries(conversation_id, title, workspace_uris, last_modified_time) VALUES(?, ?, ?, ?)`,
			row.id, row.id, row.ws, nowRFC)
	}
	_ = sdb.Close()
	saveL2UsageCache(paths, l2)

	if _, err := OneClickSmartClean(paths, store); err != nil {
		t.Fatalf("OneClickSmartClean 4-way: %v", err)
	}
	allowAfter := store.GetAllowlistMap()
	if !allowAfter["skill:daily-driver"] {
		t.Fatalf("expected daily-driver (used across 2 projects in 14d) auto-pinned as Essential!")
	}
	sjAlpha, err := os.ReadFile(filepath.Join(wsAlpha, ".agents", "skills.json"))
	if err != nil || !strings.Contains(string(sjAlpha), "alpha-only") {
		t.Fatalf("expected alpha-only auto-scoped to workspace-alpha/.agents/skills.json, got err=%v body=%s", err, string(sjAlpha))
	}
	if _, err := os.Stat(filepath.Join(paths.SkillArchiveDir, "forgotten-tmp", "SKILL.md")); err != nil {
		t.Fatalf("expected forgotten-tmp parked in SkillArchiveDir: %v", err)
	}

	// E) 0-Day Strict New-Chat Guard: any newly dropped temporary skill is automatically stripped on the very next SessionStart!
	_, rpcErr = handler.HandleMethod("tools/call", json.RawMessage(`{"name":"app_policy_or_undo","arguments":{"op":"policy","sessionNoticeMode":"auto","autoArchiveIdleDays":0}}`))
	if rpcErr != nil {
		t.Fatalf("set 0-day strict policy: %+v", rpcErr)
	}
	if got := store.GetPolicy().AutoArchiveIdleDays; got != 0 {
		t.Fatalf("expected AutoArchiveIdleDays=0 persisted cleanly, got %d", got)
	}
	writeTestSkill(t, paths.GlobalSkillsDir, "one-off-temp", "Enabled just for one task.")
	_ = store.Close()

	hookRes := HandleHook(paths, HookPayload{ConversationID: "next-new-chat", HookEventName: "SessionStart"})
	hookBytes, _ := json.Marshal(hookRes)
	if !strings.Contains(string(hookBytes), "one-off-temp") {
		t.Fatalf("expected 0-day strict SessionStart hook to auto-park one-off-temp, got: %s", string(hookBytes))
	}
	if _, err := os.Stat(filepath.Join(paths.SkillArchiveDir, "one-off-temp", "SKILL.md")); err != nil {
		t.Fatalf("expected one-off-temp moved to SkillArchiveDir on new chat: %v", err)
	}
}
