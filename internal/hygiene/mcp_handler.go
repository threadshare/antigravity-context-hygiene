package hygiene

import (
	"encoding/json"
	"fmt"
	"os"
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
		// ONLY ONE model-visible tool (<40 tokens schema footprint)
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
			AutoArchiveIdleDays int    `json:"autoArchiveIdleDays"`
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
			if args.AutoArchiveIdleDays > 0 {
				cur.AutoArchiveIdleDays = args.AutoArchiveIdleDays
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
