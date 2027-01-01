package hygiene

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type HookPayload struct {
	ConversationID        string `json:"conversationId"`
	TranscriptPath        string `json:"transcriptPath"`
	ArtifactDirectoryPath string `json:"artifactDirectoryPath"`
	ModelName             string `json:"modelName"`
	HookEventName         string `json:"hookEventName"`
	Cwd                   string `json:"cwd"`
}

func isChineseLocale(cfgLocale string) bool {
	switch strings.ToLower(strings.TrimSpace(cfgLocale)) {
	case "zh", "zh-cn", "zh_cn", "zh-tw", "zh-hk":
		return true
	case "en", "en-us", "en_us", "en-gb":
		return false
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
		if v == "" {
			continue
		}
		return strings.HasPrefix(v, "zh")
	}
	return false
}

func isActionableUserAsset(a Asset) bool {
	if a.Builtin || a.ParentPlugin != "" {
		return false
	}
	if a.Kind == KindSkill || a.Kind == KindMCP {
		return true
	}
	if a.Kind == KindPlugin && a.ManagedBundle {
		return true
	}
	return false
}

// HandleHook processes SessionStart in ~2.5ms via pure-stat L0 directory inode fingerprint short-circuiting.
// When Auto-Tidy ("auto") mode is enabled, long-unused temporary extensions are automatically put to sleep
// once per cooldown window with full Undo support so bloat never creeps back in over time.
func HandleHook(paths EnvPaths, payload HookPayload) map[string]any {
	if payload.HookEventName != "SessionStart" {
		return map[string]any{}
	}

	nowUnix := time.Now().Unix()
	sig := ComputeDirFingerprint(paths)
	fp, ok := LoadL0Fingerprint(paths)

	needRecompute := !ok || fp.Signature != sig || fp.Policy.WarnThresholdTok <= 0
	// In "auto" mode:
	// - When AutoArchiveIdleDays == 0 ("strict new-chat baseline"), tidy unpinned temporary items on every new chat!
	// - Otherwise re-evaluate idle expiry at most once every 6 hours if unpinned items exist.
	if !needRecompute && fp.Policy.SessionNoticeMode == "auto" && fp.UnpinnedGlobalCount > 0 {
		if fp.Policy.AutoArchiveIdleDays == 0 || (nowUnix-fp.UpdatedAt) > 21600 {
			needRecompute = true
		}
	}

	var autoArchivedSummary string

	if needRecompute {
		store, err := OpenStateStore(paths)
		if err != nil {
			return map[string]any{}
		}
		defer store.Close()

		policy := store.GetPolicy()
		disk := ScanDiskAssets(paths, store, nil)

		// Optional Auto-Tidy: archive unpinned global items idle past AutoArchiveIdleDays
		// (AutoArchiveIdleDays == 0 means strict new-chat clean: strip all unpinned temporary items immediately on new chat)
		if policy.SessionNoticeMode == "auto" && policy.AutoArchiveIdleDays >= 0 {
			recentlyUsed := make(map[string]bool)
			if policy.AutoArchiveIdleDays > 0 {
				l2 := loadL2UsageCache(paths)
				cutoff := nowUnix - int64(policy.AutoArchiveIdleDays)*86400
				for _, conv := range l2.Conversations {
					if conv.LastTs < cutoff {
						continue
					}
					for sk := range conv.SkillHits {
						recentlyUsed["skill:"+sk] = true
					}
					for mc := range conv.MCPHits {
						recentlyUsed["mcp:"+mc] = true
					}
				}
			}

			var autoKeys, autoNames []string
			for _, a := range disk.Assets {
				if !a.Enabled || a.Allowlisted || !isActionableUserAsset(a) {
					continue
				}
				if a.Scope == ScopeGlobal {
					if policy.AutoArchiveIdleDays == 0 || (a.AgeDays >= policy.AutoArchiveIdleDays && !recentlyUsed[a.Key] && !recentlyUsed["skill:"+a.Name]) {
						autoKeys = append(autoKeys, a.Key)
						autoNames = append(autoNames, a.Name)
					}
				}
			}
			if len(autoKeys) > 0 {
				if rec, aerr := ArchiveOrRestoreAssets(paths, store, autoKeys, true); aerr == nil && rec != nil {
					if policy.AutoArchiveIdleDays == 0 {
						if isChineseLocale(policy.Locale) {
							autoArchivedSummary = fmt.Sprintf("**Context Hygiene** · 已按「每次新对话仅保留常用项」策略自动收起 **%d 个临时扩展**（%s），当前需要用时直接说即可按需唤醒，或点「撤回」恢复。",
								len(autoNames), summarizeNamesZh(autoNames, 3))
						} else {
							autoArchivedSummary = fmt.Sprintf("**Context Hygiene** · Automatically parked **%d temporary extensions** (%s) for a clean new chat. They can still be recalled on demand or undone anytime.",
								len(autoNames), summarizeNamesEn(autoNames, 3))
						}
					} else if isChineseLocale(policy.Locale) {
						autoArchivedSummary = fmt.Sprintf("**Context Hygiene** · 已自动为你收起 **%d 个超过 %d 天未使用的临时扩展**（%s），让新对话保持轻盈。如需找回，随时可在右侧 **Context Hygiene** 点「撤回」恢复。",
							len(autoNames), policy.AutoArchiveIdleDays, summarizeNamesZh(autoNames, 3))
					} else {
						autoArchivedSummary = fmt.Sprintf("**Context Hygiene** · Automatically turned off **%d extensions unused for %d+ days** (%s) to keep new chats light. Undo anytime in **Context Hygiene**.",
							len(autoNames), policy.AutoArchiveIdleDays, summarizeNamesEn(autoNames, 3))
					}
					disk = ScanDiskAssets(paths, store, nil)
				}
			}
		}

		unpinned := 0
		optTok := 0
		var names []string
		var activeNonBaseline []string
		for _, a := range disk.Assets {
			if !a.Enabled || !isActionableUserAsset(a) {
				continue
			}
			if !a.Allowlisted {
				unpinned++
				optTok += a.AlwaysOnTokens
				names = append(names, a.Name)
				activeNonBaseline = append(activeNonBaseline, a.Key)
			}
		}
		if payload.ConversationID != "" && len(activeNonBaseline) > 0 {
			store.RecordSessionActiveKeys(payload.ConversationID, activeNonBaseline)
		}
		sig = ComputeDirFingerprint(paths)
		fp = L0Fingerprint{
			Signature:           sig,
			UnpinnedGlobalCount: unpinned,
			OptimizableTokens:   optTok,
			TopNames:            limitStrings(names, 4),
			Policy:              policy,
			UpdatedAt:           nowUnix,
		}
		SaveL0Fingerprint(paths, fp)
	}

	if autoArchivedSummary != "" {
		return userOnlyNoticeStep(autoArchivedSummary)
	}

	if fp.Policy.SessionNoticeMode == "off" || fp.UnpinnedGlobalCount == 0 || fp.OptimizableTokens < fp.Policy.WarnThresholdTok {
		return map[string]any{}
	}

	approxWords := maxInt(100, (fp.OptimizableTokens*3)/2)
	var notice string
	if isChineseLocale(fp.Policy.Locale) {
		notice = fmt.Sprintf("**Context Hygiene** · 当前有 **%d 个临时扩展**默认跟进了新对话（%s，每次聊天多附带约 `%d 字` 说明）。可在右侧打开 **Context Hygiene** 一键收起不常用的项。",
			fp.UnpinnedGlobalCount, strings.Join(fp.TopNames, ", "), approxWords)
	} else {
		notice = fmt.Sprintf("**Context Hygiene** · **%d temporary extensions** are loading into every new chat (%s). Open **Context Hygiene** in the side pane to clean up unused items in one click.",
			fp.UnpinnedGlobalCount, strings.Join(fp.TopNames, ", "))
	}

	return userOnlyNoticeStep(notice)
}

func userOnlyNoticeStep(markdown string) map[string]any {
	return map[string]any{
		"injectSteps": []any{
			map[string]any{
				"systemMessage": map[string]any{
					"systemMessage": "",
					"metadata": map[string]any{
						"user_markdown": markdown,
					},
				},
			},
		},
	}
}
