package hygiene

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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
