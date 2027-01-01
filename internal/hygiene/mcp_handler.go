package hygiene

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const AppResourceURI = "ui://context-hygiene/app.html"

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MCPHandler struct {
	mu      sync.Mutex
	paths   EnvPaths
	appHTML string
}

func NewMCPHandler(paths EnvPaths, embeddedHTML string) *MCPHandler {
	return &MCPHandler{
		paths:   paths,
		appHTML: embeddedHTML,
	}
}

func (h *MCPHandler) HandleMethod(method string, rawParams json.RawMessage) (any, *JSONRPCError) {
	switch method {
	case "ping":
		return map[string]any{}, nil

	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(rawParams, &p)
		pv := "2024-11-05"
		if p.ProtocolVersion == "2025-03-26" || p.ProtocolVersion == "2025-06-18" {
			pv = p.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": pv,
			"capabilities": map[string]any{
				"tools":     map[string]any{},
				"resources": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    "context-hygiene",
				"version": Version,
			},
		}, nil

	case "resources/list":
		return map[string]any{
			"resources": []any{
				map[string]any{
					"uri":         AppResourceURI,
					"name":        "Context Hygiene",
					"description": "System Prompt & Customization Overhead Inspector and Scope Manager",
					"mimeType":    "text/html;profile=mcp-app",
					"_meta": map[string]any{
						"ui":                        map[string]any{"prefersBorder": false},
						"com.google.antigravity/ui": map[string]any{"scrollable": true},
					},
				},
			},
		}, nil

	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		_ = json.Unmarshal(rawParams, &p)
		if p.URI != AppResourceURI {
			return nil, &JSONRPCError{Code: -32602, Message: "Unknown resource URI: " + p.URI}
		}
		html := h.appHTML
		if devPath := os.Getenv("HYGIENE_APP_HTML"); devPath != "" {
			if b, err := os.ReadFile(devPath); err == nil && len(b) > 0 {
				html = string(b)
			}
		}
		return map[string]any{
			"contents": []any{
				map[string]any{
					"uri":      AppResourceURI,
					"mimeType": "text/html;profile=mcp-app",
					"text":     html,
					"_meta": map[string]any{
						"ui":                        map[string]any{"prefersBorder": false},
						"com.google.antigravity/ui": map[string]any{"scrollable": true},
					},
				},
			},
		}, nil

	case "tools/list":
		return map[string]any{"tools": h.toolDefinitions()}, nil

	case "tools/call":
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(rawParams, &call); err != nil {
			return nil, &JSONRPCError{Code: -32602, Message: "Invalid tools/call params"}
		}
		return h.dispatchTool(call.Name, call.Arguments)

	default:
		return nil, &JSONRPCError{Code: -32601, Message: "Method not found: " + method}
	}
}

func (h *MCPHandler) toolDefinitions() []any {
	appOnly := map[string]any{
		"ui": map[string]any{"visibility": []string{"app"}},
	}
	readOnlyAnnotations := map[string]any{
		"readOnlyHint":    true,
		"destructiveHint": false,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}
	emptyObjSchema := map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}

	return []any{
		// Two tiny model-visible lazy tools (~8 tokens total in <mcp_servers> Lazy: listing):
		// 1) open_context_hygiene — launches the interactive Radar UI
		// 2) use_sleeping_skill — zero-toggle on-demand recall of any archived/bundled skill for the current turn only!
		map[string]any{
			"name":        "open_context_hygiene",
			"title":       "Context Hygiene",
			"description": "Open Context Hygiene to inspect always-on system prompt overhead (skills, MCP servers, rules, memory), review actionable optimization recommendations, and scope or archive temporary items.",
			"inputSchema": emptyObjSchema,
			"annotations": readOnlyAnnotations,
			"_meta": map[string]any{
				"ui": map[string]any{
					"resourceUri": AppResourceURI,
					"visibility":  []string{"model", "app"},
				},
				"com.google.antigravity/ui": map[string]any{
					"entrypoints": []any{
						map[string]any{"type": "aux_pane", "title": "Context Hygiene", "hideFloatingComposer": true},
						map[string]any{"type": "global", "title": "Context Hygiene"},
					},
				},
			},
		},
		map[string]any{
			"name":        "use_sleeping_skill",
			"title":       "Recall Sleeping Skill",
			"description": "Search or load a sleeping (archived or suite-bundled) skill on demand for the current conversation turn without permanently re-enabling it globally. Call with empty arguments or a keyword `query` to list sleeping skills, or pass `name` to read its full SKILL.md instructions.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Exact skill name or directory ID to load (e.g. 'lark-doc', 'documd-visuals'). Omit to search or list all sleeping skills.",
					},
					"query": map[string]any{
						"type":        "string",
						"description": "Optional keyword to filter sleeping skills by name or description (e.g. 'feishu', 'lark', 'diagram', 'gui').",
					},
				},
			},
			"annotations": readOnlyAnnotations,
		},
		// All management & inspection endpoints are 100% hidden from the LLM (visibility: ["app"])
		map[string]any{"name": "app_get_snapshot", "description": "Load full context snapshot", "inputSchema": emptyObjSchema, "annotations": readOnlyAnnotations, "_meta": appOnly},
		map[string]any{"name": "app_inspect_item", "description": "Inspect raw injected text and schemas of an asset", "inputSchema": emptyObjSchema, "annotations": readOnlyAnnotations, "_meta": appOnly},
		map[string]any{"name": "app_search_prompt", "description": "Search across active rules, skills, and MCP schemas", "inputSchema": emptyObjSchema, "annotations": readOnlyAnnotations, "_meta": appOnly},
		map[string]any{"name": "app_execute_action", "description": "Execute archive, restore, workspace scope, plugin bundle, or orphan cleanup", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_set_allowlist", "description": "Add or remove items from baseline allowlist", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_snooze_rec", "description": "Snooze a recommendation for N days", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_update_rule", "description": "Toggle built-in rule or update rule option", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_save_custom_rule", "description": "Save declarative custom advisor rule", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_delete_custom_rule", "description": "Delete declarative custom advisor rule", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_test_custom_rule", "description": "Evaluate draft custom rule against current assets", "inputSchema": emptyObjSchema, "annotations": readOnlyAnnotations, "_meta": appOnly},
		map[string]any{"name": "app_manage_profile", "description": "Apply, save, or delete a context profile", "inputSchema": emptyObjSchema, "_meta": appOnly},
		map[string]any{"name": "app_policy_or_undo", "description": "Update session notice policy or undo transaction", "inputSchema": emptyObjSchema, "_meta": appOnly},
	}
}

func makeMCPResult(text string, structured any) map[string]any {
	return map[string]any{
		"content":          []any{map[string]any{"type": "text", "text": text}},
		"structuredContent": structured,
	}
}

func makeMCPErrorResult(msg string) map[string]any {
	return map[string]any{
		"isError": true,
		"content": []any{map[string]any{"type": "text", "text": msg}},
	}
}

func (h *MCPHandler) dispatchTool(name string, rawArgs json.RawMessage) (any, *JSONRPCError) {
	h.mu.Lock()
	defer h.mu.Unlock()

	store, err := OpenStateStore(h.paths)
	if err != nil {
		return makeMCPErrorResult("Failed to open state store: " + err.Error()), nil
	}
	defer store.Close()

	switch name {
	case "open_context_hygiene":
		snap := BuildSnapshot(h.paths, store, "")
		summary := fmt.Sprintf("Context Hygiene opened: user always-on=%d tok, optimizable=%d tok (%d unpinned items, %d recommendations).",
			snap.Metrics.AlwaysOnUserTokens, snap.Metrics.OptimizableTokens, snap.Metrics.UnpinnedGlobalCount, len(snap.Recommendations))
		return makeMCPResult(summary, map[string]any{"lazyLoad": true}), nil

	case "use_sleeping_skill":
		var args struct {
			Name  string `json:"name"`
			Query string `json:"query"`
		}
		if len(rawArgs) > 0 {
			_ = json.Unmarshal(rawArgs, &args)
		}
		txt, payload := recallSleepingSkill(h.paths, args.Name, args.Query)
		return makeMCPResult(txt, payload), nil

	case "app_get_snapshot":
		var args struct {
			SessionID string `json:"sessionId"`
		}
		if len(rawArgs) > 0 {
			_ = json.Unmarshal(rawArgs, &args)
		}
		snap := BuildSnapshot(h.paths, store, args.SessionID)
		return makeMCPResult("ok", snap), nil

	case "app_inspect_item":
		var args struct {
			Key string `json:"key"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		detail, ierr := InspectAssetDetail(h.paths, store, args.Key)
		if ierr != nil {
			return makeMCPErrorResult(ierr.Error()), nil
		}
		return makeMCPResult("ok", detail), nil

	case "app_search_prompt":
		var args struct {
			Query string `json:"query"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		hits := SearchPromptSources(h.paths, store, args.Query)
		return makeMCPResult("ok", map[string]any{"hits": hits}), nil

	case "app_execute_action":
		var args struct {
			Type            ActionType `json:"type"`
			AssetKeys       []string   `json:"assetKeys"`
			TargetWorkspace string     `json:"targetWorkspace"`
			BundleName      string     `json:"bundleName"`
			Mode            string     `json:"mode"`
			SessionID       string     `json:"sessionId"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return makeMCPErrorResult("Invalid arguments"), nil
		}
		var aerr error
		switch args.Type {
		case ActionArchive:
			_, aerr = ArchiveOrRestoreAssets(h.paths, store, args.AssetKeys, true)
		case ActionRestore:
			_, aerr = ArchiveOrRestoreAssets(h.paths, store, args.AssetKeys, false)
		case ActionScopeToWorkspace:
			_, aerr = ScopeSkillsToWorkspace(h.paths, store, args.AssetKeys, args.TargetWorkspace, args.Mode)
		case ActionBundlePlugin:
			_, aerr = BundleSkillsAsPlugin(h.paths, store, args.AssetKeys, args.BundleName, true)
		case ActionUnbundlePlugin:
			if len(args.AssetKeys) == 0 {
				aerr = fmt.Errorf("missing bundle key")
			} else {
				_, aerr = UnbundlePlugin(h.paths, store, args.AssetKeys[0])
			}
		case ActionCleanOrphanCache:
			_, aerr = CleanOrphanMCPCaches(h.paths, store, args.AssetKeys)
		case ActionAllowlist:
			for _, k := range args.AssetKeys {
				_ = store.SetAllowlisted(k, true)
			}
		case ActionResetBaseline:
			allow := store.GetAllowlistMap()
			_, aerr = ApplyTargetActiveSet(h.paths, store, allow, "常驻纯净基线", "Clean Baseline")
			store.SetActiveProfileID("baseline")
		default:
			aerr = fmt.Errorf("unsupported action type: %s", args.Type)
		}
		if aerr != nil {
			return makeMCPErrorResult(aerr.Error()), nil
		}
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_set_allowlist":
		var args struct {
			AssetKeys []string `json:"assetKeys"`
			Pinned    bool     `json:"pinned"`
			SessionID string   `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		for _, k := range args.AssetKeys {
			_ = store.SetAllowlisted(k, args.Pinned)
		}
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_snooze_rec":
		var args struct {
			ID        string `json:"id"`
			Days      int    `json:"days"`
			SessionID string `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		_ = store.SnoozeRecommendation(args.ID, args.Days)
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_update_rule":
		var args struct {
			RuleID     string  `json:"ruleId"`
			Enabled    *bool   `json:"enabled"`
			ParamKey   string  `json:"paramKey"`
			ParamValue *int64  `json:"paramValue"`
			SessionID  string  `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		var patch map[string]int64
		if args.ParamKey != "" && args.ParamValue != nil {
			patch = map[string]int64{args.ParamKey: *args.ParamValue}
		}
		_ = store.SetRuleConfig(args.RuleID, args.Enabled, patch)
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_save_custom_rule":
		var args struct {
			Rule      CustomAdvisorRule `json:"rule"`
			SessionID string            `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		if err := store.SaveCustomRule(args.Rule); err != nil {
			return makeMCPErrorResult(err.Error()), nil
		}
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_delete_custom_rule":
		var args struct {
			ID        string `json:"id"`
			Source    string `json:"source"`
			SessionID string `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		if args.Source == "file" {
			f := false
			_ = store.SetRuleConfig("custom:"+args.ID, &f, nil)
		} else {
			_ = store.DeleteCustomRule(args.ID)
		}
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_test_custom_rule":
		var args struct {
			Rule CustomAdvisorRule `json:"rule"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		snap := BuildSnapshot(h.paths, store, "")
		res := TestDeclarativeRule(args.Rule, snap.Assets, snap.Workspaces)
		return makeMCPResult("ok", res), nil

	case "app_manage_profile":
		var args struct {
			Op        string `json:"op"` // "apply" | "save" | "delete"
			ProfileID string `json:"profileId"`
			NameZh    string `json:"nameZh"`
			NameEn    string `json:"nameEn"`
			SessionID string `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		switch args.Op {
		case "save":
			scan := ScanDiskAssets(h.paths, store, nil)
			var active []string
			for _, a := range scan.Assets {
				if a.Enabled && isActionableUserAsset(a) {
					active = append(active, a.Key)
				}
			}
			profID := args.ProfileID
			if profID == "" {
				profID = newTxID("prof")
			}
			p := Profile{
				ID:         profID,
				NameZh:     args.NameZh,
				NameEn:     args.NameEn,
				ActiveKeys: active,
			}
			if err := store.SaveProfile(p); err != nil {
				return makeMCPErrorResult(err.Error()), nil
			}
			store.SetActiveProfileID(profID)
		case "delete":
			if err := store.DeleteProfile(args.ProfileID); err != nil {
				return makeMCPErrorResult(err.Error()), nil
			}
			if store.GetActiveProfileID() == args.ProfileID {
				store.SetActiveProfileID("baseline")
			}
		case "apply":
			if args.ProfileID == "baseline" {
				allow := store.GetAllowlistMap()
				if _, err := ApplyTargetActiveSet(h.paths, store, allow, "日常精简模式", "Everyday Clean"); err != nil {
					return makeMCPErrorResult(err.Error()), nil
				}
				store.SetActiveProfileID("baseline")
			} else {
				profs := store.ListProfiles()
				var target *Profile
				for i := range profs {
					if profs[i].ID == args.ProfileID {
						target = &profs[i]
						break
					}
				}
				if target == nil {
					return makeMCPErrorResult("Profile not found"), nil
				}
				keyMap := make(map[string]bool, len(target.ActiveKeys))
				for _, k := range target.ActiveKeys {
					keyMap[k] = true
				}
				if _, err := ApplyTargetActiveSet(h.paths, store, keyMap, target.NameZh, target.NameEn); err != nil {
					return makeMCPErrorResult(err.Error()), nil
				}
				store.SetActiveProfileID(target.ID)
			}
		}
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	case "app_policy_or_undo":
		var args struct {
			Op                  string `json:"op"` // "policy" | "undo" | "oneclick_smart"
			SessionNoticeMode   string `json:"sessionNoticeMode"`
			WarnThresholdTok    int    `json:"warnThresholdTok"`
			AutoArchiveIdleDays *int   `json:"autoArchiveIdleDays"`
			Locale              string `json:"locale"`
			TxID                string `json:"txId"`
			SessionID           string `json:"sessionId"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		switch args.Op {
		case "undo":
			if _, uerr := UndoTransaction(h.paths, store, args.TxID); uerr != nil {
				return makeMCPErrorResult(uerr.Error()), nil
			}
		case "oneclick_smart":
			if _, serr := OneClickSmartClean(h.paths, store); serr != nil {
				return makeMCPErrorResult(serr.Error()), nil
			}
		case "policy":
			cur := store.GetPolicy()
			if args.SessionNoticeMode != "" {
				cur.SessionNoticeMode = args.SessionNoticeMode
			}
			if args.WarnThresholdTok > 0 {
				cur.WarnThresholdTok = args.WarnThresholdTok
			}
			if args.AutoArchiveIdleDays != nil && *args.AutoArchiveIdleDays >= 0 {
				cur.AutoArchiveIdleDays = *args.AutoArchiveIdleDays
			}
			if args.Locale != "" {
				cur.Locale = args.Locale
			}
			_ = store.SavePolicy(cur)
		}
		return makeMCPResult("ok", BuildSnapshot(h.paths, store, args.SessionID)), nil

	default:
		return nil, &JSONRPCError{Code: -32601, Message: "Unknown tool: " + name}
	}
}

type sleepingSkillEntry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Suite       string `json:"suite,omitempty"`
	Description string `json:"description"`
	SkillDir    string `json:"skillDir"`
	SkillMDPath string `json:"skillMdPath"`
}

func collectSleepingSkills(paths EnvPaths) []sleepingSkillEntry {
	var out []sleepingSkillEntry
	seen := make(map[string]bool)

	// 1. Standalone sleeping / project-scoped skills in ~/.gemini/config/archive/skills
	if entries, err := os.ReadDir(paths.SkillArchiveDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			sDir := filepath.Join(paths.SkillArchiveDir, e.Name())
			mdPath := filepath.Join(sDir, "SKILL.md")
			raw, rerr := os.ReadFile(mdPath)
			if rerr != nil {
				continue
			}
			nm, ds := ParseSkillFrontmatter(raw, e.Name())
			seen[e.Name()] = true
			out = append(out, sleepingSkillEntry{
				ID:          e.Name(),
				Name:        nm,
				Description: ds,
				SkillDir:    sDir,
				SkillMDPath: mdPath,
			})
		}
	}

	// 2. Skills inside sleeping Context Hygiene suites (~/.gemini/config/archive/bundles/*/skills/*)
	if bEntries, err := os.ReadDir(paths.PluginArchiveDir); err == nil {
		for _, be := range bEntries {
			if !be.IsDir() || strings.HasPrefix(be.Name(), ".") {
				continue
			}
			skRoot := filepath.Join(paths.PluginArchiveDir, be.Name(), "skills")
			sEntries, serr := os.ReadDir(skRoot)
			if serr != nil {
				continue
			}
			for _, se := range sEntries {
				if !se.IsDir() || strings.HasPrefix(se.Name(), ".") || seen[se.Name()] {
					continue
				}
				sDir := filepath.Join(skRoot, se.Name())
				mdPath := filepath.Join(sDir, "SKILL.md")
				raw, rerr := os.ReadFile(mdPath)
				if rerr != nil {
					continue
				}
				nm, ds := ParseSkillFrontmatter(raw, se.Name())
				seen[se.Name()] = true
				out = append(out, sleepingSkillEntry{
					ID:          se.Name(),
					Name:        nm,
					Suite:       be.Name(),
					Description: ds,
					SkillDir:    sDir,
					SkillMDPath: mdPath,
				})
			}
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func recallSleepingSkill(paths EnvPaths, wantName, query string) (string, map[string]any) {
	all := collectSleepingSkills(paths)
	want := strings.ToLower(strings.TrimSpace(wantName))
	q := strings.ToLower(strings.TrimSpace(query))

	if want != "" {
		for _, sk := range all {
			if strings.ToLower(sk.ID) == want || strings.ToLower(sk.Name) == want {
				raw, err := os.ReadFile(sk.SkillMDPath)
				if err != nil {
					return "Failed to read sleeping skill: " + err.Error(), map[string]any{"found": false}
				}
				header := fmt.Sprintf("# Sleeping Skill Recalled On-Demand: %s\n- Skill Directory: `%s`\n- SKILL.md Path: `%s`\n- Note: Loaded for this session only (remains sleeping globally so future new chats stay clean).\n\n",
					sk.Name, sk.SkillDir, sk.SkillMDPath)
				return header + string(raw), map[string]any{
					"found":       true,
					"id":          sk.ID,
					"name":        sk.Name,
					"suite":       sk.Suite,
					"skillDir":    sk.SkillDir,
					"skillMdPath": sk.SkillMDPath,
				}
			}
		}
		if q == "" {
			q = want
		}
	}

	var matched []sleepingSkillEntry
	for _, sk := range all {
		if q == "" ||
			strings.Contains(strings.ToLower(sk.ID), q) ||
			strings.Contains(strings.ToLower(sk.Name), q) ||
			strings.Contains(strings.ToLower(sk.Suite), q) ||
			strings.Contains(strings.ToLower(sk.Description), q) {
			matched = append(matched, sk)
		}
	}

	if len(matched) == 0 {
		if len(all) == 0 {
			return "No sleeping skills are currently stored in the Context Hygiene archive.", map[string]any{"skills": []sleepingSkillEntry{}}
		}
		return fmt.Sprintf("No sleeping skills matched %q (%d total sleeping skills available; call use_sleeping_skill with empty arguments to list all).", q, len(all)), map[string]any{"skills": []sleepingSkillEntry{}}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Found %d sleeping skill(s) in Context Hygiene archive (call `use_sleeping_skill` with `{\"name\": \"<id>\"}` to load full instructions for this turn without permanently re-enabling globally):\n", len(matched))
	for _, sk := range matched {
		suiteTag := ""
		if sk.Suite != "" {
			suiteTag = fmt.Sprintf(" [suite: %s]", sk.Suite)
		}
		fmt.Fprintf(&sb, "- `%s`%s (%s): %s\n", sk.ID, suiteTag, sk.SkillMDPath, sk.Description)
	}
	return sb.String(), map[string]any{"skills": matched}
}
