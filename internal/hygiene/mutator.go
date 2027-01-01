package hygiene

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var reValidBundleName = regexp.MustCompile(`^[a-z0-9][a-z0-9\-_]{1,38}$`)

func newTxID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

// movePathNoClobber moves src to dst atomically without overwriting an existing destination.
func movePathNoClobber(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("destination path already exists: %s", dst)
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	lfi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if lfi.Mode()&os.ModeSymlink != 0 {
		target, rerr := os.Readlink(src)
		if rerr != nil {
			return rerr
		}
		if serr := os.Symlink(target, dst); serr != nil {
			return serr
		}
		return os.Remove(src)
	}
	if err := copyDirRecursive(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

// moveWithCollisionBackup backs up any pre-existing dst into backups/<txID>/ before moving src -> dst,
// appending reversible move_path ops so zero files are ever destroyed.
func moveWithCollisionBackup(paths EnvPaths, txID, src, dst string, ops *[]TxOperation) error {
	if filepath.Clean(src) == filepath.Clean(dst) {
		return nil
	}
	if _, err := os.Lstat(dst); err == nil {
		stash := filepath.Join(paths.DataDir, "backups", txID, fmt.Sprintf("stash_%d_%s", time.Now().UnixNano(), filepath.Base(dst)))
		if err := movePathNoClobber(dst, stash); err != nil {
			return err
		}
		*ops = append(*ops, TxOperation{Op: "move_path", SrcPath: dst, DstPath: stash})
	}
	if err := movePathNoClobber(src, dst); err != nil {
		return err
	}
	*ops = append(*ops, TxOperation{Op: "move_path", SrcPath: src, DstPath: dst})
	return nil
}

func copyDirRecursive(src, dst string) error {
	lfi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if lfi.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	if !lfi.IsDir() {
		return copySingleFile(src, dst, lfi.Mode().Perm())
	}
	if err := os.MkdirAll(dst, lfi.Mode().Perm()); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := copyDirRecursive(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copySingleFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, cerr := io.Copy(out, in)
	if err := out.Close(); cerr == nil {
		cerr = err
	}
	return cerr
}

func backupFilePreImage(paths EnvPaths, txID, label, targetFile string) (backupPath string, existed bool, err error) {
	bDir := filepath.Join(paths.DataDir, "backups", txID)
	if err := os.MkdirAll(bDir, 0o700); err != nil {
		return "", false, err
	}
	raw, rerr := os.ReadFile(targetFile)
	if rerr != nil {
		if os.IsNotExist(rerr) {
			return "", false, nil
		}
		return "", false, rerr
	}
	bp := filepath.Join(bDir, label)
	if err := AtomicWriteFile(bp, raw, 0o600); err != nil {
		return "", false, err
	}
	return bp, true, nil
}

// notifyLanguageServerRefreshMCP triggers Antigravity's local Connect RPC RefreshMcpServers over pure-Go net/http.
func notifyLanguageServerRefreshMCP(serverName string) {
	addr := strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	token := strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	if addr == "" || token == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 280*time.Millisecond)
	defer cancel()

	body := []byte(`{}`)
	if serverName != "" {
		body, _ = json.Marshal(map[string]string{"serverName": serverName})
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"http://"+addr+"/exa.language_server_pb.LanguageServerService/RefreshMcpServers",
		bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-codeium-csrf-token", token)
	resp, err := http.DefaultClient.Do(req)
	if err == nil && resp != nil {
		_ = resp.Body.Close()
	}
}

func selectAssetForArchiveFlag(assets []Asset, key string, archive bool) (Asset, bool) {
	var fallback *Asset
	for i := range assets {
		a := assets[i]
		if a.Key != key {
			continue
		}
		if archive && a.Enabled {
			return a, true
		}
		if !archive && !a.Enabled {
			return a, true
		}
		if fallback == nil {
			fallback = &a
		}
	}
	if fallback != nil {
		return *fallback, true
	}
	return Asset{}, false
}

func cleanBoundWorkspacesForSkill(paths EnvPaths, txID, skillID string, workspaces []string, backedUp map[string]bool, ops *[]TxOperation) error {
	for idx, wsPath := range workspaces {
		sjPath := filepath.Join(wsPath, ".agents", "skills.json")
		if _, err := os.Stat(sjPath); err != nil {
			continue
		}
		if !backedUp[sjPath] {
			bp, existed, berr := backupFilePreImage(paths, txID, fmt.Sprintf("ws_skills_%d_%d.json", idx, time.Now().UnixNano()), sjPath)
			if berr != nil {
				return berr
			}
			*ops = append(*ops, TxOperation{
				Op:         "write_file",
				DstPath:    sjPath,
				BackupFile: bp,
				Existed:    existed,
			})
			backedUp[sjPath] = true
		}
		if err := removeSkillsFromWorkspaceJSON(sjPath, []string{skillID}); err != nil {
			return err
		}
	}
	return nil
}

// protectExternalAgentSymlinks inspects sibling AI coding clients (~/.claude/skills, ~/.cursor/skills, ~/.codex/skills,
// ~/.windsurf/skills, ~/.cline/skills) before moving a shared skill out of ~/.agents/skills. If any sibling client
// holds a symlink pointing to skillPath, it materializes an independent directory copy for that client first so
// external tools keep working without broken symlinks.
func protectExternalAgentSymlinks(paths EnvPaths, skillPath string) {
	if paths.HomeDir == "" || filepath.Clean(filepath.Dir(skillPath)) != filepath.Clean(paths.GlobalSkillsDir) {
		return
	}
	realSkill, err := filepath.EvalSymlinks(skillPath)
	if err != nil {
		realSkill = filepath.Clean(skillPath)
	}
	siblingRoots := []string{
		filepath.Join(paths.HomeDir, ".claude", "skills"),
		filepath.Join(paths.HomeDir, ".cursor", "skills"),
		filepath.Join(paths.HomeDir, ".codex", "skills"),
		filepath.Join(paths.HomeDir, ".windsurf", "skills"),
		filepath.Join(paths.HomeDir, ".cline", "skills"),
	}
	for _, root := range siblingRoots {
		entries, rerr := os.ReadDir(root)
		if rerr != nil {
			continue
		}
		for _, e := range entries {
			cand := filepath.Join(root, e.Name())
			lfi, lerr := os.Lstat(cand)
			if lerr != nil || (lfi.Mode()&os.ModeSymlink == 0) {
				continue
			}
			target, terr := os.Readlink(cand)
			if terr != nil {
				continue
			}
			resolved := target
			if !filepath.IsAbs(resolved) {
				resolved = filepath.Join(root, resolved)
			}
			resolvedClean := filepath.Clean(resolved)
			resolvedEval, _ := filepath.EvalSymlinks(cand)
			if resolvedClean != filepath.Clean(skillPath) && resolvedEval != realSkill {
				continue
			}
			tmpCopy := filepath.Join(root, fmt.Sprintf(".hygiene-mat-%d-%s", time.Now().UnixNano(), e.Name()))
			if err := copyDereferencedDir(realSkill, tmpCopy); err == nil {
				_ = os.Remove(cand)
				if merr := os.Rename(tmpCopy, cand); merr != nil {
					_ = os.RemoveAll(tmpCopy)
				}
			} else {
				_ = os.RemoveAll(tmpCopy)
			}
		}
	}
}

func copyDereferencedDir(src, dst string) error {
	fi, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return copySingleFile(src, dst, fi.Mode().Perm())
	}
	if err := os.MkdirAll(dst, fi.Mode().Perm()); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := copyDereferencedDir(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func recordSkillOriginIfGlobal(paths EnvPaths, store *StateStore, a Asset) {
	parent := filepath.Clean(filepath.Dir(a.Path))
	if parent == filepath.Clean(paths.GlobalSkillsDir) || parent == filepath.Clean(paths.ConfigSkillsDir) {
		store.RecordSkillOrigin(a.ID, parent)
	}
}

func resolveSkillRestoreDir(paths EnvPaths, store *StateStore, skillID string) string {
	orig := filepath.Clean(store.GetSkillOrigin(skillID))
	if orig == filepath.Clean(paths.ConfigSkillsDir) {
		return paths.ConfigSkillsDir
	}
	return paths.GlobalSkillsDir
}

func archiveOrRestoreOps(paths EnvPaths, store *StateStore, txID string, assetKeys []string, archive bool) ([]TxOperation, []string, int, error) {
	if len(assetKeys) == 0 {
		return nil, nil, 0, fmt.Errorf("no assets specified")
	}
	telemetry := CollectTelemetry(paths, "")
	scan := ScanDiskAssets(paths, store, telemetry.Workspaces)

	var ops []TxOperation
	var touchedNames []string
	savedTok := 0
	backedUpWS := make(map[string]bool)

	for _, key := range assetKeys {
		a, ok := selectAssetForArchiveFlag(scan.Assets, key, archive)
		if !ok || a.Builtin {
			continue
		}
		switch a.Kind {
		case KindSkill:
			if archive {
				if a.Scope != ScopeGlobal || !a.Enabled {
					continue
				}
				recordSkillOriginIfGlobal(paths, store, a)
				protectExternalAgentSymlinks(paths, a.Path)
				if err := os.MkdirAll(paths.SkillArchiveDir, 0o755); err != nil {
					return nil, nil, 0, err
				}
				dst := filepath.Join(paths.SkillArchiveDir, a.ID)
				if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
					return nil, nil, 0, err
				}
				touchedNames = append(touchedNames, a.Name)
				savedTok += a.AlwaysOnTokens
			} else {
				if a.Scope != ScopeArchived && a.Scope != ScopeWorkspace {
					continue
				}
				if len(a.BoundWorkspaces) > 0 {
					if err := cleanBoundWorkspacesForSkill(paths, txID, a.ID, a.BoundWorkspaces, backedUpWS, &ops); err != nil {
						return nil, nil, 0, err
					}
				}
				restoreBase := resolveSkillRestoreDir(paths, store, a.ID)
				if err := os.MkdirAll(restoreBase, 0o755); err != nil {
					return nil, nil, 0, err
				}
				dst := filepath.Join(restoreBase, a.ID)
				if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
					return nil, nil, 0, err
				}
				touchedNames = append(touchedNames, a.Name)
			}

		case KindMCP:
			if archive && !a.Enabled {
				continue
			}
			if !archive && a.Enabled {
				continue
			}
			if err := mutateGlobalMCPConfig(paths, store, a.ID, archive); err != nil {
				return nil, nil, 0, err
			}
			// Entry-level lossless MCP undo (never clobbers concurrent or subsequent servers in mcp_config.json)
			ops = append(ops, TxOperation{
				Op:          "mcp_restore",
				MCPServerID: a.ID,
				WasArchived: !archive,
			})
			touchedNames = append(touchedNames, a.Name)
			if archive {
				savedTok += a.AlwaysOnTokens
			}
			notifyLanguageServerRefreshMCP(a.ID)

		case KindPlugin:
			if !a.ManagedBundle {
				continue
			}
			if archive {
				if !a.Enabled {
					continue
				}
				if err := os.MkdirAll(paths.PluginArchiveDir, 0o755); err != nil {
					return nil, nil, 0, err
				}
				dst := filepath.Join(paths.PluginArchiveDir, a.ID)
				if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
					return nil, nil, 0, err
				}
				_ = patchPluginDisabledFlag(filepath.Join(dst, "plugin.json"), true)
				touchedNames = append(touchedNames, a.Name)
				savedTok += a.AlwaysOnTokens
			} else {
				if a.Enabled {
					continue
				}
				if err := os.MkdirAll(paths.PluginsDir, 0o755); err != nil {
					return nil, nil, 0, err
				}
				dst := filepath.Join(paths.PluginsDir, a.ID)
				if filepath.Clean(a.Path) != filepath.Clean(dst) {
					if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
						return nil, nil, 0, err
					}
				} else {
					manifestPath := filepath.Join(dst, "plugin.json")
					if bp, existed, berr := backupFilePreImage(paths, txID, "plugin_"+a.ID+".json", manifestPath); berr == nil && existed {
						ops = append(ops, TxOperation{Op: "write_file", DstPath: manifestPath, BackupFile: bp, Existed: true})
					}
				}
				_ = patchPluginDisabledFlag(filepath.Join(dst, "plugin.json"), false)
				touchedNames = append(touchedNames, a.Name)
			}
		}
	}

	return ops, touchedNames, savedTok, nil
}

func ArchiveOrRestoreAssets(paths EnvPaths, store *StateStore, assetKeys []string, archive bool) (*TxRecord, error) {
	txID := newTxID("arch")
	ops, touchedNames, savedTok, err := archiveOrRestoreOps(paths, store, txID, assetKeys, archive)
	if err != nil {
		return nil, err
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("no eligible items to change")
	}

	actVerbZh, actVerbEn, actType := "暂时收起", "Turned off", string(ActionArchive)
	if !archive {
		actVerbZh, actVerbEn, actType = "重新开启", "Turned on", string(ActionRestore)
	}
	rec := TxRecord{
		TxID:        txID,
		ActionType:  actType,
		SummaryZh:   fmt.Sprintf("%s %d 项 (%s)", actVerbZh, len(touchedNames), summarizeNamesZh(touchedNames, 3)),
		SummaryEn:   fmt.Sprintf("%s %d items (%s)", actVerbEn, len(touchedNames), summarizeNamesEn(touchedNames, 3)),
		SavedTokens: savedTok,
		Status:      "committed",
		CreatedAt:   time.Now().Unix(),
		Ops:         ops,
	}
	_ = store.AppendTransaction(rec)
	return &rec, nil
}

func mutateGlobalMCPConfig(paths EnvPaths, store *StateStore, serverID string, archive bool) error {
	curMap := make(map[string]json.RawMessage)
	if raw, err := os.ReadFile(paths.GlobalMCPFile); err == nil {
		var parsed struct {
			MCPServers map[string]json.RawMessage `json:"mcpServers"`
		}
		if json.Unmarshal(StripJSONComments(raw), &parsed) == nil && parsed.MCPServers != nil {
			curMap = parsed.MCPServers
		}
	}
	if archive {
		rawEntry, ok := curMap[serverID]
		if !ok {
			if row, rok := store.GetMCPRegistryRow(serverID); rok && row.RawJSON != "" {
				return store.SetMCPArchived(serverID, row.RawJSON, true)
			}
			return fmt.Errorf("mcp server %s is not active in mcp_config.json", serverID)
		}
		if err := store.SetMCPArchived(serverID, string(rawEntry), true); err != nil {
			return err
		}
		delete(curMap, serverID)
	} else {
		row, ok := store.GetMCPRegistryRow(serverID)
		if !ok || row.RawJSON == "" {
			return fmt.Errorf("mcp server %s has no saved configuration in registry", serverID)
		}
		curMap[serverID] = json.RawMessage(row.RawJSON)
		if err := store.SetMCPArchived(serverID, row.RawJSON, false); err != nil {
			return err
		}
	}
	outObj := map[string]any{"mcpServers": curMap}
	formatted, err := json.MarshalIndent(outObj, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWriteFile(paths.GlobalMCPFile, append(formatted, '\n'), 0o600)
}

func patchPluginDisabledFlag(manifestPath string, disabled bool) error {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(StripJSONComments(raw), &m); err != nil {
		return err
	}
	if disabled {
		m["disabled"] = true
	} else {
		delete(m, "disabled")
	}
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWriteFile(manifestPath, append(out, '\n'), 0o644)
}

// ScopeSkillsToWorkspace moves global skills into ~/.gemini/config/archive/skills and registers them cleanly
// in <workspace>/.agents/skills.json using Antigravity's native include_only mechanism.
func scopeSkillsOps(paths EnvPaths, store *StateStore, txID string, assetKeys []string, workspacePath string, mode string) ([]TxOperation, []string, int, error) {
	workspacePath = strings.TrimSpace(workspacePath)
	if workspacePath == "" {
		return nil, nil, 0, fmt.Errorf("target workspace path is required")
	}
	if fi, err := os.Stat(workspacePath); err != nil || !fi.IsDir() {
		return nil, nil, 0, fmt.Errorf("workspace directory does not exist: %s", workspacePath)
	}
	store.RecordKnownWorkspace(workspacePath)

	telemetry := CollectTelemetry(paths, "")
	scan := ScanDiskAssets(paths, store, telemetry.Workspaces)

	var ops []TxOperation
	var skillIDs, names []string
	savedTok := 0
	backedUpWS := make(map[string]bool)

	for _, k := range assetKeys {
		a, ok := selectAssetForArchiveFlag(scan.Assets, k, true)
		if !ok {
			a, ok = selectAssetForArchiveFlag(scan.Assets, k, false)
		}
		if !ok || a.Kind != KindSkill || a.Builtin {
			continue
		}
		recordSkillOriginIfGlobal(paths, store, a)
		protectExternalAgentSymlinks(paths, a.Path)

		// If reassigning from an older workspace, clean old workspace bindings first
		if len(a.BoundWorkspaces) > 0 {
			var oldWS []string
			for _, ow := range a.BoundWorkspaces {
				if filepath.Clean(ow) != filepath.Clean(workspacePath) {
					oldWS = append(oldWS, ow)
				}
			}
			if len(oldWS) > 0 {
				if err := cleanBoundWorkspacesForSkill(paths, txID, a.ID, oldWS, backedUpWS, &ops); err != nil {
					return nil, nil, 0, err
				}
			}
		}

		if mode == "physical" {
			dst := filepath.Join(workspacePath, ".agents", "skills", a.ID)
			if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
				return nil, nil, 0, err
			}
		} else {
			if err := os.MkdirAll(paths.SkillArchiveDir, 0o755); err != nil {
				return nil, nil, 0, err
			}
			dst := filepath.Join(paths.SkillArchiveDir, a.ID)
			if filepath.Clean(a.Path) != filepath.Clean(dst) {
				if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
					return nil, nil, 0, err
				}
			}
			skillIDs = appendUniqueStr(skillIDs, a.ID)
		}
		names = append(names, a.Name)
		savedTok += a.AlwaysOnTokens
	}

	if len(names) == 0 {
		return nil, nil, 0, fmt.Errorf("no eligible skills found to scope")
	}

	if mode != "physical" && len(skillIDs) > 0 {
		sjPath := filepath.Join(workspacePath, ".agents", "skills.json")
		if !backedUpWS[sjPath] {
			bp, existed, berr := backupFilePreImage(paths, txID, fmt.Sprintf("workspace_skills_%d.json", time.Now().UnixNano()), sjPath)
			if berr != nil {
				return nil, nil, 0, berr
			}
			ops = append(ops, TxOperation{
				Op:         "write_file",
				DstPath:    sjPath,
				BackupFile: bp,
				Existed:    existed,
			})
			backedUpWS[sjPath] = true
		}
		if err := mergeWorkspaceSkillsJSON(sjPath, "~/.gemini/config/archive/skills", skillIDs); err != nil {
			return nil, nil, 0, err
		}
	}
	return ops, names, savedTok, nil
}

func ScopeSkillsToWorkspace(paths EnvPaths, store *StateStore, assetKeys []string, workspacePath string, mode string) (*TxRecord, error) {
	txID := newTxID("scope")
	ops, names, savedTok, err := scopeSkillsOps(paths, store, txID, assetKeys, workspacePath, mode)
	if err != nil {
		return nil, err
	}
	wsBase := filepath.Base(strings.TrimSpace(workspacePath))
	rec := TxRecord{
		TxID:        txID,
		ActionType:  string(ActionScopeToWorkspace),
		SummaryZh:   fmt.Sprintf("限定 %d 项仅在项目「%s」开启 (%s)", len(names), wsBase, summarizeNamesZh(names, 3)),
		SummaryEn:   fmt.Sprintf("Scoped %d skills to project %s (%s)", len(names), wsBase, summarizeNamesEn(names, 3)),
		SavedTokens: savedTok,
		Status:      "committed",
		CreatedAt:   time.Now().Unix(),
		Ops:         ops,
	}
	_ = store.AppendTransaction(rec)
	return &rec, nil
}

type wsSkillEntryObj struct {
	Path        string   `json:"path"`
	IncludeOnly []string `json:"include_only,omitempty"`
	Exclude     []string `json:"exclude,omitempty"`
}

func readWorkspaceSkillsMap(sjPath string) (map[string]any, []wsSkillEntryObj, error) {
	root := make(map[string]any)
	raw, err := os.ReadFile(sjPath)
	if err != nil {
		if os.IsNotExist(err) {
			return root, nil, nil
		}
		return nil, nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return root, nil, nil
	}
	cleaned := StripJSONComments(trimmed)
	if err := json.Unmarshal(cleaned, &root); err != nil {
		return nil, nil, fmt.Errorf("invalid %s: %w", sjPath, err)
	}
	var entries []wsSkillEntryObj
	if rawEntries, ok := root["entries"]; ok && rawEntries != nil {
		eb, _ := json.Marshal(rawEntries)
		if err := json.Unmarshal(eb, &entries); err != nil {
			return nil, nil, fmt.Errorf("invalid entries in %s: %w", sjPath, err)
		}
	}
	return root, entries, nil
}

func isArchiveRefEntryPath(p string) bool {
	return p == "~/.gemini/config/archive/skills" ||
		p == "~/.agents/skills-archive" ||
		strings.HasSuffix(p, "/archive/skills") ||
		strings.HasSuffix(p, "/skills-archive")
}

func mergeWorkspaceSkillsJSON(sjPath, archiveRefPath string, addIDs []string) error {
	root, entries, err := readWorkspaceSkillsMap(sjPath)
	if err != nil {
		return err
	}
	foundIdx := -1
	for i, e := range entries {
		if e.Path == archiveRefPath || isArchiveRefEntryPath(e.Path) {
			foundIdx = i
			break
		}
	}
	if foundIdx < 0 {
		cp := append([]string{}, addIDs...)
		sort.Strings(cp)
		entries = append(entries, wsSkillEntryObj{
			Path:        archiveRefPath,
			IncludeOnly: cp,
		})
	} else {
		entries[foundIdx].Path = archiveRefPath
		cur := entries[foundIdx].IncludeOnly
		for _, id := range addIDs {
			cur = appendUniqueStr(cur, id)
		}
		sort.Strings(cur)
		entries[foundIdx].IncludeOnly = cur
	}
	root["entries"] = entries
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWriteFile(sjPath, append(out, '\n'), 0o644)
}

func removeSkillsFromWorkspaceJSON(sjPath string, removeIDs []string) error {
	root, entries, err := readWorkspaceSkillsMap(sjPath)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	rmSet := make(map[string]bool, len(removeIDs))
	for _, id := range removeIDs {
		rmSet[id] = true
	}
	var nextEntries []wsSkillEntryObj
	for _, e := range entries {
		if isArchiveRefEntryPath(e.Path) {
			var kept []string
			for _, id := range e.IncludeOnly {
				if !rmSet[id] {
					kept = append(kept, id)
				}
			}
			if len(kept) == 0 && len(e.Exclude) == 0 {
				continue
			}
			e.IncludeOnly = kept
		}
		nextEntries = append(nextEntries, e)
	}
	if len(nextEntries) == 0 && len(root) <= 1 {
		_ = os.Remove(sjPath)
		return nil
	}
	root["entries"] = nextEntries
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWriteFile(sjPath, append(out, '\n'), 0o644)
}

func bundleSkillsOps(paths EnvPaths, store *StateStore, txID string, assetKeys []string, bundleName string, defaultDisabled bool) ([]TxOperation, []string, int, error) {
	bundleName = strings.ToLower(strings.TrimSpace(bundleName))
	if !reValidBundleName.MatchString(bundleName) {
		return nil, nil, 0, fmt.Errorf("invalid bundle name %q (use lowercase letters, numbers, and hyphens)", bundleName)
	}
	activeDir := filepath.Join(paths.PluginsDir, bundleName)
	archiveDir := filepath.Join(paths.PluginArchiveDir, bundleName)
	if _, err := os.Stat(activeDir); err == nil {
		return nil, nil, 0, fmt.Errorf("bundle %s already exists", bundleName)
	}
	if _, err := os.Stat(archiveDir); err == nil {
		return nil, nil, 0, fmt.Errorf("bundle %s already exists in archive", bundleName)
	}

	targetBase := activeDir
	if defaultDisabled {
		targetBase = archiveDir
	}

	telemetry := CollectTelemetry(paths, "")
	scan := ScanDiskAssets(paths, store, telemetry.Workspaces)

	var targets []Asset
	for _, k := range assetKeys {
		a, ok := selectAssetForArchiveFlag(scan.Assets, k, true)
		if !ok {
			a, ok = selectAssetForArchiveFlag(scan.Assets, k, false)
		}
		if ok && a.Kind == KindSkill && !a.Builtin {
			targets = append(targets, a)
		}
	}
	if len(targets) == 0 {
		return nil, nil, 0, fmt.Errorf("no eligible loose skills selected to bundle")
	}

	skillsSub := filepath.Join(targetBase, "skills")
	if err := os.MkdirAll(skillsSub, 0o755); err != nil {
		return nil, nil, 0, err
	}

	ops := []TxOperation{
		{Op: "remove_path", DstPath: targetBase},
	}
	backedUpWS := make(map[string]bool)

	var names []string
	savedTok := 0
	for _, a := range targets {
		recordSkillOriginIfGlobal(paths, store, a)
		protectExternalAgentSymlinks(paths, a.Path)
		if len(a.BoundWorkspaces) > 0 {
			if err := cleanBoundWorkspacesForSkill(paths, txID, a.ID, a.BoundWorkspaces, backedUpWS, &ops); err != nil {
				return nil, nil, 0, err
			}
		}
		dst := filepath.Join(skillsSub, a.ID)
		if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
			return nil, nil, 0, err
		}
		names = append(names, a.Name)
		if defaultDisabled {
			savedTok += a.AlwaysOnTokens
		}
	}

	manifest := map[string]any{
		"name":        bundleName,
		"displayName": formatDisplayName(bundleName),
		"description": fmt.Sprintf("Skill bundle (%s) created by Context Hygiene for single-switch toggling.", summarizeNamesEn(names, 5)),
		"author":      "context-hygiene",
		"version":     "1.0.0",
	}
	if defaultDisabled {
		manifest["disabled"] = true
	}
	mBytes, _ := json.MarshalIndent(manifest, "", "  ")
	if err := AtomicWriteFile(filepath.Join(targetBase, "plugin.json"), append(mBytes, '\n'), 0o644); err != nil {
		return nil, nil, 0, err
	}
	return ops, names, savedTok, nil
}

// BundleSkillsAsPlugin packages multiple loose skills into a clean, strict-compliant local Antigravity plugin
// (stored in PluginArchiveDir when defaultDisabled is true so it takes 0 tokens and toggles deterministically).
func BundleSkillsAsPlugin(paths EnvPaths, store *StateStore, assetKeys []string, bundleName string, defaultDisabled bool) (*TxRecord, error) {
	txID := newTxID("bundle")
	ops, names, savedTok, err := bundleSkillsOps(paths, store, txID, assetKeys, bundleName, defaultDisabled)
	if err != nil {
		return nil, err
	}
	_, titleZh := localizedBundleTitles(bundleName, len(names))
	rec := TxRecord{
		TxID:        txID,
		ActionType:  string(ActionBundlePlugin),
		SummaryZh:   fmt.Sprintf("将 %d 个扩展合并为「%s」并先收起", len(names), titleZh),
		SummaryEn:   fmt.Sprintf("Combined %d skills into %s (%s)", len(names), formatDisplayName(bundleName), summarizeNamesEn(names, 3)),
		SavedTokens: savedTok,
		Status:      "committed",
		CreatedAt:   time.Now().Unix(),
		Ops:         ops,
	}
	_ = store.AppendTransaction(rec)
	return &rec, nil
}

// UnbundlePlugin splits a Context Hygiene skill bundle back into individual skills under GlobalSkillsDir.
func UnbundlePlugin(paths EnvPaths, store *StateStore, pluginKey string) (*TxRecord, error) {
	scan := ScanDiskAssets(paths, store, nil)
	var target *Asset
	for i := range scan.Assets {
		a := scan.Assets[i]
		if a.Key == pluginKey && a.Kind == KindPlugin && a.ManagedBundle {
			target = &a
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("managed skill bundle %s not found", pluginKey)
	}

	skillsDir := filepath.Join(target.Path, "skills")
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return nil, fmt.Errorf("bundle skills directory missing: %w", err)
	}

	txID := newTxID("unbundle")
	var ops []TxOperation
	manifestPath := filepath.Join(target.Path, "plugin.json")
	if bp, existed, berr := backupFilePreImage(paths, txID, "unbundle_"+target.ID+".json", manifestPath); berr == nil && existed {
		ops = append(ops, TxOperation{
			Op:         "write_file",
			DstPath:    manifestPath,
			BackupFile: bp,
			Existed:    true,
		})
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		src := filepath.Join(skillsDir, e.Name())
		restoreBase := resolveSkillRestoreDir(paths, store, e.Name())
		if err := os.MkdirAll(restoreBase, 0o755); err != nil {
			return nil, err
		}
		dst := filepath.Join(restoreBase, e.Name())
		if err := moveWithCollisionBackup(paths, txID, src, dst, &ops); err != nil {
			return nil, err
		}
		names = append(names, e.Name())
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("bundle contained no skills")
	}
	_ = os.RemoveAll(target.Path)

	rec := TxRecord{
		TxID:       txID,
		ActionType: string(ActionUnbundlePlugin),
		SummaryZh:  fmt.Sprintf("将「%s」拆回 %d 个独立扩展 (%s)", target.NameZh, len(names), summarizeNamesZh(names, 3)),
		SummaryEn:  fmt.Sprintf("Unbundled %s into %d individual skills (%s)", target.Name, len(names), summarizeNamesEn(names, 3)),
		Status:     "committed",
		CreatedAt:  time.Now().Unix(),
		Ops:        ops,
	}
	_ = store.AppendTransaction(rec)
	return &rec, nil
}

func formatDisplayName(kebab string) string {
	parts := strings.FieldsFunc(kebab, func(r rune) bool { return r == '-' || r == '_' })
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func CleanOrphanMCPCaches(paths EnvPaths, store *StateStore, assetKeys []string) (*TxRecord, error) {
	scan := ScanDiskAssets(paths, store, nil)
	want := make(map[string]bool, len(assetKeys))
	for _, k := range assetKeys {
		want[k] = true
	}

	txID := newTxID("orphan")
	backupRoot := filepath.Join(paths.DataDir, "backups", txID, "mcp_cache")
	var ops []TxOperation
	var names []string

	for _, a := range scan.Assets {
		if a.Scope != ScopeOrphan {
			continue
		}
		if len(want) > 0 && !want[a.Key] {
			continue
		}
		dst := filepath.Join(backupRoot, a.ID)
		if err := moveWithCollisionBackup(paths, txID, a.Path, dst, &ops); err != nil {
			return nil, err
		}
		names = append(names, a.Name)
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("no orphan MCP caches found")
	}

	rec := TxRecord{
		TxID:        txID,
		ActionType:  string(ActionCleanOrphanCache),
		SummaryZh:   fmt.Sprintf("清理 %d 个已卸载工具的旧缓存文件夹 (%s)", len(names), summarizeNamesZh(names, 3)),
		SummaryEn:   fmt.Sprintf("Cleaned %d leftover cache folders (%s)", len(names), summarizeNamesEn(names, 3)),
		SavedTokens: 0,
		Status:      "committed",
		CreatedAt:   time.Now().Unix(),
		Ops:         ops,
	}
	_ = store.AppendTransaction(rec)
	return &rec, nil
}

// ApplyTargetActiveSet converges actionable user items (skills, standalone MCPs, and Context Hygiene bundles)
// to match targetActiveKeys in a single clean transaction without phantom sub-entries.
func ApplyTargetActiveSet(paths EnvPaths, store *StateStore, targetActiveKeys map[string]bool, labelZh, labelEn string) (*TxRecord, error) {
	telemetry := CollectTelemetry(paths, "")
	scan := ScanDiskAssets(paths, store, telemetry.Workspaces)
	var toArchive, toRestore []string

	for _, a := range scan.Assets {
		if !isActionableUserAsset(a) || a.Scope == ScopeOrphan {
			continue
		}
		shouldBeActive := targetActiveKeys[a.Key]
		if a.Enabled && !shouldBeActive {
			toArchive = append(toArchive, a.Key)
		} else if !a.Enabled && shouldBeActive && (a.Scope == ScopeArchived || a.Scope == ScopeWorkspace) {
			toRestore = append(toRestore, a.Key)
		}
	}

	if len(toArchive) == 0 && len(toRestore) == 0 {
		return nil, nil
	}

	txID := newTxID("profile")
	var allOps []TxOperation
	saved := 0
	archivedCount := 0
	restoredCount := 0

	if len(toArchive) > 0 {
		ops, names, sv, err := archiveOrRestoreOps(paths, store, txID, toArchive, true)
		if err != nil {
			return nil, err
		}
		allOps = append(allOps, ops...)
		saved += sv
		archivedCount = len(names)
	}
	if len(toRestore) > 0 {
		ops, names, _, err := archiveOrRestoreOps(paths, store, txID, toRestore, false)
		if err != nil {
			return nil, err
		}
		allOps = append(allOps, ops...)
		restoredCount = len(names)
	}

	if len(allOps) == 0 {
		return nil, nil
	}

	comp := TxRecord{
		TxID:        txID,
		ActionType:  string(ActionResetBaseline),
		SummaryZh:   fmt.Sprintf("切换至「%s」（收起 %d 项，开启 %d 项）", labelZh, archivedCount, restoredCount),
		SummaryEn:   fmt.Sprintf("Switched to %s (turned off %d, turned on %d)", labelEn, archivedCount, restoredCount),
		SavedTokens: saved,
		Status:      "committed",
		CreatedAt:   time.Now().Unix(),
		Ops:         allOps,
	}
	_ = store.AppendTransaction(comp)
	return &comp, nil
}

// OneClickSmartClean executes the Radar Hero 4-way intelligent triage:
// 1. Auto-pins items actively used across multiple projects in the last 14 days so active daily tools are never disrupted,
// 2. Auto-scopes single-project skills (>=80% usage in one existing workspace) via <workspace>/.agents/skills.json,
// 3. Combines >=min_group_size idle prefix clusters into sleeping single-switch suites under ~/.gemini/config/archive/bundles,
// 4. Moves remaining unused items into ~/.gemini/config/archive/skills (still recallable on demand via use_sleeping_skill)
//    and arms Auto-Sleep Guard — all folded into one atomic 1-click-reversible transaction.
func OneClickSmartClean(paths EnvPaths, store *StateStore) (*TxRecord, error) {
	txID := newTxID("smart")
	var allOps []TxOperation
	totalSaved := 0
	bundledGroups := 0
	scopedItems := 0
	pinnedItems := 0
	totalItems := 0

	// Build telemetry-enriched snapshot so triage respects real 14d/30d usage and workspace affinity!
	snapBefore := BuildSnapshot(paths, store, "")
	scopeEnabled, scopeParams := store.GetRuleConfigWithDefault("workspace_affinity_scope", true)
	minSharePct := 80
	if v, ok := scopeParams["min_share_pct"]; ok && v > 0 {
		minSharePct = int(v)
	}
	minUses30d := 2
	if v, ok := scopeParams["min_uses_30d"]; ok && v > 0 {
		minUses30d = int(v)
	}

	wsToKeys := make(map[string][]string)
	for _, a := range snapBefore.Assets {
		if !isActionableUserAsset(a) || !a.Enabled || a.Allowlisted || a.Scope != ScopeGlobal {
			continue
		}
		// 1) Single-project affinity -> scope to that workspace if directory exists
		if scopeEnabled && a.Kind == KindSkill && a.Uses30d >= minUses30d && a.TopWorkspace != "" && a.TopWorkspacePct >= minSharePct {
			if fi, err := os.Stat(a.TopWorkspace); err == nil && fi.IsDir() {
				wsToKeys[a.TopWorkspace] = append(wsToKeys[a.TopWorkspace], a.Key)
				continue
			}
		}
		// 2) Actively used in the last 14 days across general chats -> protect as Essential!
		if a.Uses14d > 0 {
			if err := store.SetAllowlisted(a.Key, true); err == nil {
				allOps = append(allOps, TxOperation{
					Op:        "allowlist_restore",
					AssetKey:  a.Key,
					WasPinned: false,
				})
				pinnedItems++
			}
		}
	}

	var wsList []string
	for ws := range wsToKeys {
		wsList = append(wsList, ws)
	}
	sort.Strings(wsList)
	for _, ws := range wsList {
		ops, names, sv, err := scopeSkillsOps(paths, store, txID, wsToKeys[ws], ws, "archive_ref")
		if err != nil {
			return nil, err
		}
		allOps = append(allOps, ops...)
		totalSaved += sv
		scopedItems += len(names)
		totalItems += len(names)
	}

	// 3) Combine remaining idle prefix skill clusters into sleeping single-switch suites
	bundleEnabled, bundleParams := store.GetRuleConfigWithDefault("prefix_cluster_bundle", true)
	minGroupSize := 3
	if v, ok := bundleParams["min_group_size"]; ok && v >= 2 {
		minGroupSize = int(v)
	}

	if bundleEnabled {
		scan := ScanDiskAssets(paths, store, nil)
		groups := make(map[string][]string)
		for _, a := range scan.Assets {
			if a.Kind == KindSkill && a.Scope == ScopeGlobal && a.Enabled && !a.Allowlisted && a.PrefixGroup != "" {
				groups[a.PrefixGroup] = append(groups[a.PrefixGroup], a.Key)
			}
		}
		var prefixes []string
		for p, keys := range groups {
			if len(keys) >= minGroupSize {
				prefixes = append(prefixes, p)
			}
		}
		sort.Strings(prefixes)
		for _, p := range prefixes {
			bName := p + "-suite"
			if _, err := os.Stat(filepath.Join(paths.PluginsDir, bName)); err == nil {
				continue
			}
			if _, err := os.Stat(filepath.Join(paths.PluginArchiveDir, bName)); err == nil {
				continue
			}
			ops, names, sv, err := bundleSkillsOps(paths, store, txID, groups[p], bName, true)
			if err != nil {
				return nil, err
			}
			allOps = append(allOps, ops...)
			totalSaved += sv
			totalItems += len(names)
			bundledGroups++
		}
	}

	// 4) Move remaining idle unpinned actionable items into sleeping archive
	allow := store.GetAllowlistMap()
	scanAfter := ScanDiskAssets(paths, store, nil)
	var remToArchive []string
	for _, a := range scanAfter.Assets {
		if !isActionableUserAsset(a) || !a.Enabled || allow[a.Key] {
			continue
		}
		remToArchive = append(remToArchive, a.Key)
	}
	if len(remToArchive) > 0 {
		ops, names, sv, err := archiveOrRestoreOps(paths, store, txID, remToArchive, true)
		if err != nil {
			return nil, err
		}
		allOps = append(allOps, ops...)
		totalSaved += sv
		totalItems += len(names)
	}

	store.SetActiveProfileID("baseline")
	cur := store.GetPolicy()
	cur.SessionNoticeMode = "auto"
	if cur.AutoArchiveIdleDays < 0 {
		cur.AutoArchiveIdleDays = 14
	}
	if err := store.SavePolicy(cur); err != nil {
		return nil, err
	}

	if len(allOps) == 0 {
		return nil, nil
	}

	var detailsZh, detailsEn []string
	if pinnedItems > 0 {
		detailsZh = append(detailsZh, fmt.Sprintf("自动保留 %d 项近期常用", pinnedItems))
		detailsEn = append(detailsEn, fmt.Sprintf("pinned %d active", pinnedItems))
	}
	if scopedItems > 0 {
		detailsZh = append(detailsZh, fmt.Sprintf("项目专用 %d 项", scopedItems))
		detailsEn = append(detailsEn, fmt.Sprintf("scoped %d to project", scopedItems))
	}
	if bundledGroups > 0 {
		detailsZh = append(detailsZh, fmt.Sprintf("合并 %d 组套件", bundledGroups))
		detailsEn = append(detailsEn, fmt.Sprintf("combined %d suite", bundledGroups))
	}

	var sumZh, sumEn string
	if len(detailsZh) > 0 {
		sumZh = fmt.Sprintf("一键智能瘦身整理 %d 项（%s）", totalItems+pinnedItems, strings.Join(detailsZh, "，"))
		sumEn = fmt.Sprintf("1-Click Smart Triage (%d items: %s)", totalItems+pinnedItems, strings.Join(detailsEn, ", "))
	} else {
		sumZh = fmt.Sprintf("一键瘦身收起 %d 个闲置扩展", totalItems)
		sumEn = fmt.Sprintf("1-Click Clean (turned off %d unused extensions)", totalItems)
	}

	rec := TxRecord{
		TxID:        txID,
		ActionType:  string(ActionResetBaseline),
		SummaryZh:   sumZh,
		SummaryEn:   sumEn,
		SavedTokens: totalSaved,
		Status:      "committed",
		CreatedAt:   time.Now().Unix(),
		Ops:         allOps,
	}
	_ = store.AppendTransaction(rec)
	return &rec, nil
}

func UndoTransaction(paths EnvPaths, store *StateStore, txID string) (*TxRecord, error) {
	latest, err := store.LatestUndoableTransaction()
	if err != nil || latest == nil {
		return nil, fmt.Errorf("no undoable change found")
	}
	if txID != "" && txID != latest.TxID {
		return nil, fmt.Errorf("changes must be undone in reverse chronological order (undo latest change first)")
	}
	rec := latest

	for i := len(rec.Ops) - 1; i >= 0; i-- {
		op := rec.Ops[i]
		switch op.Op {
		case "move_path":
			if _, statErr := os.Lstat(op.DstPath); statErr == nil {
				if _, existsAtSrc := os.Lstat(op.SrcPath); existsAtSrc == nil {
					stash := filepath.Join(paths.DataDir, "backups", rec.TxID, fmt.Sprintf("undo_collision_%d_%s", i, filepath.Base(op.SrcPath)))
					_ = movePathNoClobber(op.SrcPath, stash)
				}
				if merr := movePathNoClobber(op.DstPath, op.SrcPath); merr != nil {
					return nil, merr
				}
			}
		case "write_file":
			if op.Existed && op.BackupFile != "" {
				raw, rerr := os.ReadFile(op.BackupFile)
				if rerr != nil {
					return nil, rerr
				}
				if werr := AtomicWriteFile(op.DstPath, raw, 0o600); werr != nil {
					return nil, werr
				}
			} else if !op.Existed {
				_ = os.Remove(op.DstPath)
			}
		case "remove_path":
			_ = os.RemoveAll(op.DstPath)
		case "mcp_restore":
			if merr := mutateGlobalMCPConfig(paths, store, op.MCPServerID, op.WasArchived); merr != nil {
				return nil, merr
			}
			notifyLanguageServerRefreshMCP(op.MCPServerID)
		case "allowlist_restore":
			if op.AssetKey != "" {
				_ = store.SetAllowlisted(op.AssetKey, op.WasPinned)
			}
		}
	}

	if err := store.MarkTransactionUndone(rec.TxID); err != nil {
		return nil, err
	}
	rec.Status = "undone"
	return rec, nil
}
