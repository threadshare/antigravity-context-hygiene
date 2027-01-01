package hygiene

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func BuildSnapshot(paths EnvPaths, store *StateStore, selectedSessionID string) HygieneSnapshot {
	start := time.Now()
	nowUnix := start.Unix()

	telemetry := CollectTelemetry(paths, selectedSessionID)
	disk := ScanDiskAssets(paths, store, telemetry.Workspaces)

	assets := make([]Asset, 0, len(disk.Assets))
	activeKeySet := make(map[string]bool)

	for _, a := range disk.Assets {
		if a.Kind == KindSkill {
			if st, ok := telemetry.UsageBySkill[a.ID]; ok {
				a.Uses14d = st.Uses14d
				a.Uses30d = st.Uses30d
				a.LastUsedTs = st.LastUsedTs
				a.TopWorkspace = st.TopWorkspace
				a.TopWorkspacePct = st.TopWorkspacePct
			} else if st2, ok2 := telemetry.UsageBySkill[a.Name]; ok2 {
				a.Uses14d = st2.Uses14d
				a.Uses30d = st2.Uses30d
				a.LastUsedTs = st2.LastUsedTs
				a.TopWorkspace = st2.TopWorkspace
				a.TopWorkspacePct = st2.TopWorkspacePct
			}
		} else if a.Kind == KindMCP {
			if st, ok := telemetry.UsageByMCP[a.ID]; ok {
				a.Uses14d = st.Uses14d
				a.Uses30d = st.Uses30d
				a.LastUsedTs = st.LastUsedTs
				a.TopWorkspace = st.TopWorkspace
				a.TopWorkspacePct = st.TopWorkspacePct
			}
		}
		if selectedSessionID != "" && len(telemetry.SessionLoadedKeys) > 0 {
			if !telemetry.SessionLoadedKeys[a.Key] && !telemetry.SessionLoadedKeys["skill:"+a.Name] {
				if a.Enabled {
					a.Enabled = false
					a.AlwaysOnTokens = 0
				}
			}
		}
		if a.Enabled && !a.Builtin {
			activeKeySet[a.Key] = true
		}
		assets = append(assets, a)
	}

	sort.SliceStable(assets, func(i, j int) bool {
		ri, rj := assetSortRank(assets[i]), assetSortRank(assets[j])
		if ri != rj {
			return ri < rj
		}
		if assets[i].AlwaysOnTokens != assets[j].AlwaysOnTokens {
			return assets[i].AlwaysOnTokens > assets[j].AlwaysOnTokens
		}
		return assets[i].Name < assets[j].Name
	})

	var snap HygieneSnapshot
	snap.GeneratedAt = nowUnix
	snap.ViewMode = "global"
	if selectedSessionID != "" {
		snap.ViewMode = "session"
		snap.SelectedSessionID = selectedSessionID
	}
	snap.ActiveSessionRunning = telemetry.ActiveRunningCount
	snap.ActiveProfileID = store.GetActiveProfileID()
	snap.Policy = store.GetPolicy()
	snap.Metrics.RulesBudgetLimit = DefaultRulesBudgetTokens
	snap.Metrics.ObservedTurn1Tokens = telemetry.LatestTurn1Tokens

	var unpinnedNames []string
	for _, a := range assets {
		if a.Builtin {
			snap.Metrics.BuiltinTokens += a.AlwaysOnTokens
			continue
		}
		if a.Scope == ScopeOrphan {
			snap.Metrics.OrphanCacheCount++
			continue
		}
		if a.Scope == ScopeArchived {
			snap.Metrics.ArchivedCount++
			continue
		}
		if a.Scope == ScopeWorkspace && !a.Enabled {
			snap.Metrics.WorkspaceScopedCount++
			continue
		}
		if !a.Enabled {
			continue
		}
		snap.Metrics.AlwaysOnUserTokens += a.AlwaysOnTokens
		switch a.Kind {
		case KindRule:
			snap.Metrics.RulesTokens += a.AlwaysOnTokens
		case KindMCP:
			snap.Metrics.MCPTokens += a.AlwaysOnTokens
		case KindSkill:
			snap.Metrics.SkillTokens += a.AlwaysOnTokens
		}
		if a.Allowlisted || !isActionableUserAsset(a) {
			snap.Metrics.BaselineTargetTokens += a.AlwaysOnTokens
			snap.Metrics.AllowlistedCount++
		} else {
			snap.Metrics.OptimizableTokens += a.AlwaysOnTokens
			snap.Metrics.UnpinnedGlobalCount++
			unpinnedNames = append(unpinnedNames, a.Name)
		}
	}
	for _, sec := range disk.PromptSections {
		if sec.Category == "rules" && sec.ID != "rule:global-gemini" {
			snap.Metrics.RulesTokens += sec.Tokens
		}
	}

	memCheckID := selectedSessionID
	if memCheckID == "" && len(telemetry.RecentSessions) > 0 {
		memCheckID = telemetry.RecentSessions[0].ConversationID
	}
	if memKeys := store.GetSessionMemoryKeys(memCheckID); len(memKeys) > 0 {
		for _, mk := range memKeys {
			if !activeKeySet[mk] {
				snap.SessionMemoryMissing = append(snap.SessionMemoryMissing, mk)
			}
		}
	}

	promptSections := append([]PromptSectionView{}, disk.PromptSections...)
	if len(telemetry.SessionPromptTags) > 0 {
		tagLines := make([]string, 0, len(telemetry.SessionPromptTags))
		for idx, tag := range telemetry.SessionPromptTags {
			tagLines = append(tagLines, fmt.Sprintf("%2d. <%s>", idx+1, tag))
		}
		promptSections = append(promptSections, PromptSectionView{
			ID:          "system:pipeline",
			Category:    "system",
			TitleZh:     fmt.Sprintf("系统提示词段落装配顺序 (%d 段)", len(telemetry.SessionPromptTags)),
			TitleEn:     fmt.Sprintf("System Prompt Assembly Pipeline (%d blocks)", len(telemetry.SessionPromptTags)),
			Tokens:      snap.Metrics.BuiltinTokens,
			Bytes:       0,
			ReadOnly:    true,
			PreviewText: strings.Join(tagLines, "\n"),
		})
	}

	recs, ruleViews, customRules := EvaluateAllRecommendations(paths, store, assets, telemetry.Workspaces, snap.Metrics.RulesTokens, nowUnix)

	if recs == nil {
		recs = []Recommendation{}
	}
	if customRules == nil {
		customRules = []CustomAdvisorRule{}
	}
	snap.Recommendations = recs
	snap.Assets = assets
	snap.PromptSections = promptSections
	snap.BuiltinRules = ruleViews
	snap.CustomRules = customRules
	snap.Profiles = store.ListProfiles()
	if snap.Profiles == nil {
		snap.Profiles = []Profile{}
	}
	snap.Workspaces = telemetry.Workspaces
	if snap.Workspaces == nil {
		snap.Workspaces = []WorkspaceInfo{}
	}
	snap.RecentSessions = telemetry.RecentSessions
	if snap.RecentSessions == nil {
		snap.RecentSessions = []SessionOption{}
	}
	history := store.ListTransactions(20)
	if history == nil {
		history = []TxRecord{}
	}
	markedHead := false
	for i := range history {
		if history[i].Status == "committed" && !markedHead {
			history[i].CanUndoNow = true
			snap.CanUndo = true
			markedHead = true
		}
	}
	snap.History = history

	if snap.Metrics.OptimizableTokens == 0 && snap.Metrics.UnpinnedGlobalCount == 0 {
		snap.OverallTone = "ok"
		snap.StatusTextZh = "轻装满血"
		snap.StatusTextEn = "Clean & Light"
	} else if snap.Metrics.OptimizableTokens >= snap.Policy.WarnThresholdTok || len(recs) >= 2 {
		snap.OverallTone = "warn"
		snap.StatusTextZh = fmt.Sprintf("%d 项闲置可瘦身", snap.Metrics.UnpinnedGlobalCount)
		snap.StatusTextEn = fmt.Sprintf("Can save %d tok · %d tips", snap.Metrics.OptimizableTokens, len(recs))
	} else {
		snap.OverallTone = "ok"
		snap.StatusTextZh = fmt.Sprintf("%d 项临时扩展待确认", snap.Metrics.UnpinnedGlobalCount)
		snap.StatusTextEn = fmt.Sprintf("%d temporary items", snap.Metrics.UnpinnedGlobalCount)
	}

	if selectedSessionID == "" {
		SaveL0Fingerprint(paths, L0Fingerprint{
			Signature:           ComputeDirFingerprint(paths),
			UnpinnedGlobalCount: snap.Metrics.UnpinnedGlobalCount,
			OptimizableTokens:   snap.Metrics.OptimizableTokens,
			TopNames:            limitStrings(unpinnedNames, 4),
			Policy:              snap.Policy,
			UpdatedAt:           nowUnix,
		})
	}

	snap.ScanMs = float64(time.Since(start).Microseconds()) / 1000.0
	return snap
}

func assetSortRank(a Asset) int {
	if a.Builtin {
		return 6
	}
	if a.Scope == ScopeOrphan {
		return 5
	}
	if a.Scope == ScopeArchived {
		return 4
	}
	if a.Scope == ScopeWorkspace && !a.Enabled {
		return 3
	}
	if !a.Enabled {
		return 4
	}
	if a.Allowlisted || !isActionableUserAsset(a) {
		return 2
	}
	return 1
}

func InspectAssetDetail(paths EnvPaths, store *StateStore, assetKey string) (*ItemInspection, error) {
	telemetry := CollectTelemetry(paths, "")
	scan := ScanDiskAssets(paths, store, telemetry.Workspaces)
	for _, a := range scan.Assets {
		if a.Key != assetKey {
			continue
		}
		out := &ItemInspection{
			Key:          a.Key,
			Name:         a.Name,
			Kind:         a.Kind,
			Path:         a.Path,
			InjectedText: a.InjectedPreview,
		}
		switch a.Kind {
		case KindSkill:
			mdPath := filepath.Join(a.Path, "SKILL.md")
			out.Path = mdPath
			if b, err := os.ReadFile(mdPath); err == nil {
				out.FullText = truncatePreview(string(b), 32000)
			}
		case KindRule:
			if b, err := os.ReadFile(a.Path); err == nil {
				out.FullText = truncatePreview(string(b), 32000)
			}
		case KindMCP:
			tools, _, _ := scanMCPCacheDir(paths.MCPCacheDir, a.ID)
			out.Tools = tools
			if row, ok := store.GetMCPRegistryRow(a.ID); ok {
				out.FullText = row.RawJSON
			}
		case KindPlugin:
			mp := filepath.Join(a.Path, "plugin.json")
			out.Path = mp
			if b, err := os.ReadFile(mp); err == nil {
				out.FullText = string(b)
			}
			out.Tools = a.TopTools
		}
		return out, nil
	}
	return nil, fmt.Errorf("asset %s not found", assetKey)
}

func SearchPromptSources(paths EnvPaths, store *StateStore, query string) []PromptSearchHit {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	lowQ := strings.ToLower(q)
	scan := ScanDiskAssets(paths, store, nil)
	var hits []PromptSearchHit

	for _, sec := range scan.PromptSections {
		lines := strings.Split(sec.PreviewText, "\n")
		for idx, line := range lines {
			if strings.Contains(strings.ToLower(line), lowQ) {
				hits = append(hits, PromptSearchHit{
					SectionID:  sec.ID,
					TitleZh:    sec.TitleZh,
					TitleEn:    sec.TitleEn,
					SourcePath: sec.SourcePath,
					LineNum:    idx + 1,
					Snippet:    truncatePreview(strings.TrimSpace(line), 220),
				})
				if len(hits) >= 40 {
					return hits
				}
			}
		}
	}

	for _, a := range scan.Assets {
		if (a.Kind == KindMCP || a.Kind == KindPlugin) && a.Enabled {
			for _, t := range a.TopTools {
				if t.SchemaPath == "" {
					continue
				}
				b, err := os.ReadFile(t.SchemaPath)
				if err != nil {
					continue
				}
				lines := strings.Split(string(b), "\n")
				for idx, line := range lines {
					if strings.Contains(strings.ToLower(line), lowQ) {
						hits = append(hits, PromptSearchHit{
							SectionID:  a.Key,
							TitleZh:    fmt.Sprintf("外部工具定义 · %s", t.Name),
							TitleEn:    fmt.Sprintf("Tool Schema · %s", t.Name),
							SourcePath: t.SchemaPath,
							LineNum:    idx + 1,
							Snippet:    truncatePreview(strings.TrimSpace(line), 220),
						})
						break
					}
				}
				if len(hits) >= 40 {
					return hits
				}
			}
		}
	}

	return hits
}

func limitStrings(in []string, max int) []string {
	if len(in) <= max {
		return in
	}
	return in[:max]
}
