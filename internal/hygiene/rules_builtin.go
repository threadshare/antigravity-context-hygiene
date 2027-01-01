package hygiene

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

var rulePrefixClusterBundle = AdvisorRuleDef{
	ID:        "prefix_cluster_bundle",
	Category:  "bundle",
	DefaultOn: true,
	Priority:  95,
	TitleZh:   "成套同系列扩展合并为一个总开关",
	TitleEn:   "Combine Related Extensions Under One Switch",
	DescZh:    "当你装了同一系列的多个扩展（例如整套飞书办公组件）时，把它们合成一个平时默认收起的开关组，需要时在本面板一键整组开启。",
	DescEn:    "Combines multiple related skills into one sleeping group so you can turn the whole set on in this panel whenever needed.",
	Options: []RuleOptionSpec{
		{
			Key:     "min_group_size",
			LabelZh: "至少几个同系列扩展时提醒",
			LabelEn: "Minimum Related Items",
			Default: 3,
			Choices: []RuleOptionChoice{
				{Value: 2, LabelZh: "2 个及以上", LabelEn: "2 or more"},
				{Value: 3, LabelZh: "3 个及以上", LabelEn: "3 or more"},
				{Value: 4, LabelZh: "4 个及以上", LabelEn: "4 or more"},
			},
		},
	},
	Evaluate: func(ctx *EvalContext) []Recommendation {
		minSize := int(ctx.Param("min_group_size", 3))
		groups := make(map[string][]Asset)
		for _, a := range ctx.Assets {
			if a.Kind == KindSkill && a.Scope == ScopeGlobal && a.Enabled && !a.Allowlisted && a.PrefixGroup != "" {
				groups[a.PrefixGroup] = append(groups[a.PrefixGroup], a)
			}
		}
		var prefixes []string
		for p, list := range groups {
			if len(list) >= minSize {
				prefixes = append(prefixes, p)
			}
		}
		sort.Strings(prefixes)

		var recs []Recommendation
		for _, p := range prefixes {
			list := groups[p]
			var keys, names []string
			totalTok := 0
			uses14 := 0
			topWS := ""
			for _, a := range list {
				keys = append(keys, a.Key)
				names = append(names, a.Name)
				totalTok += a.AlwaysOnTokens
				uses14 += a.Uses14d
				if topWS == "" && a.TopWorkspace != "" {
					topWS = a.TopWorkspace
				}
			}
			bundleName := p + "-suite"
			seriesLabelZh := friendlySeriesNameZh(p)
			seriesLabelEn := friendlySeriesNameEn(p)
			actions := []ActionSpec{
				{
					Type:       ActionBundlePlugin,
					LabelZh:    "合并并先收起",
					LabelEn:    "Combine & Turn Off",
					AssetKeys:  keys,
					BundleName: bundleName,
					Primary:    true,
				},
			}
			if topWS != "" {
				wsBase := filepath.Base(topWS)
				actions = append(actions, ActionSpec{
					Type:            ActionScopeToWorkspace,
					LabelZh:         fmt.Sprintf("只给「%s」项目用", wsBase),
					LabelEn:         fmt.Sprintf("Only in \"%s\"", wsBase),
					AssetKeys:       keys,
					TargetWorkspace: topWS,
				})
			} else {
				actions = append(actions, ActionSpec{
					Type:      ActionAllowlist,
					LabelZh:   "设为常用",
					LabelEn:   "Pin Essential",
					AssetKeys: keys,
				})
			}

			useTextZh := fmt.Sprintf("近两周用过 %d 次", uses14)
			if uses14 == 0 {
				useTextZh = "近两周没用过"
			}
			useTextEn := fmt.Sprintf("used %d times in 2w", uses14)
			if uses14 == 0 {
				useTextEn = "unused in 2 weeks"
			}

			recs = append(recs, Recommendation{
				ID:            "bundle:" + p,
				Category:      "bundle",
				Severity:      "high",
				Priority:      95,
				TitleZh:       fmt.Sprintf("将 %d 个%s合并为一个总开关并先收起", len(list), seriesLabelZh),
				TitleEn:       fmt.Sprintf("Combine %d %s extensions under one switch", len(list), seriesLabelEn),
				ReasonZh:      fmt.Sprintf("平时新对话不再默认带上它们；需要时直接在本面板「已收起」列表里一键整组开启（%s）。", useTextZh),
				ReasonEn:      fmt.Sprintf("Keeps everyday chats light (%s); turn the whole group back on anytime under 'Sleeping' in this panel.", useTextEn),
				EvidenceZh:    fmt.Sprintf("包含：%s", summarizeNamesZh(names, 5)),
				EvidenceEn:    fmt.Sprintf("Includes: %s", summarizeNamesEn(names, 5)),
				EstimatedSave: totalTok,
				AffectedKeys:  keys,
				AffectedNames: names,
				Actions:       actions,
			})
		}
		return recs
	},
}

func friendlySeriesNameZh(prefix string) string {
	switch strings.ToLower(prefix) {
	case "lark", "feishu":
		return "飞书办公扩展"
	default:
		return fmt.Sprintf("「%s」系列扩展", prefix)
	}
}

func friendlySeriesNameEn(prefix string) string {
	switch strings.ToLower(prefix) {
	case "lark", "feishu":
		return "Lark"
	default:
		return fmt.Sprintf("\"%s\"", prefix)
	}
}

var ruleWorkspaceAffinityScope = AdvisorRuleDef{
	ID:        "workspace_affinity_scope",
	Category:  "scope",
	DefaultOn: true,
	Priority:  90,
	TitleZh:   "只在单个项目用过的扩展改为项目专用",
	TitleEn:   "Make Single-Project Extensions Project-Only",
	DescZh:    "如果某个扩展平时只在一个特定项目文件夹里才会用到，将它改成只在该项目打开时生效，其他日常聊天不再受影响。",
	DescEn:    "Limits extensions used almost exclusively in one project folder so other everyday chats stay clean.",
	Options: []RuleOptionSpec{
		{
			Key:     "min_share_pct",
			LabelZh: "单一项目使用占比",
			LabelEn: "Single-Project Share",
			Default: 80,
			Choices: []RuleOptionChoice{
				{Value: 70, LabelZh: "超过 70%", LabelEn: "Over 70%"},
				{Value: 80, LabelZh: "超过 80%", LabelEn: "Over 80%"},
				{Value: 95, LabelZh: "超过 95%", LabelEn: "Over 95%"},
			},
		},
		{
			Key:     "min_uses_30d",
			LabelZh: "近 30 天最少用过",
			LabelEn: "Min Uses in 30 Days",
			Default: 2,
			Choices: []RuleOptionChoice{
				{Value: 1, LabelZh: "1 次", LabelEn: "1 time"},
				{Value: 2, LabelZh: "2 次", LabelEn: "2 times"},
				{Value: 4, LabelZh: "4 次", LabelEn: "4 times"},
			},
		},
	},
	Evaluate: func(ctx *EvalContext) []Recommendation {
		minShare := int(ctx.Param("min_share_pct", 80))
		minUses := int(ctx.Param("min_uses_30d", 2))

		var recs []Recommendation
		for _, a := range ctx.Assets {
			if a.Kind != KindSkill || a.Scope != ScopeGlobal || !a.Enabled || a.Allowlisted {
				continue
			}
			if a.Uses30d < minUses || a.TopWorkspace == "" || a.TopWorkspacePct < minShare {
				continue
			}
			wsBase := filepath.Base(a.TopWorkspace)
			recs = append(recs, Recommendation{
				ID:            "scope:" + a.Key,
				Category:      "scope",
				Severity:      "medium",
				Priority:      90,
				TitleZh:       fmt.Sprintf("让「%s」只在「%s」项目里自动开启", a.Name, wsBase),
				TitleEn:       fmt.Sprintf("Load \"%s\" only inside project \"%s\"", a.Name, wsBase),
				ReasonZh:      fmt.Sprintf("你最近 %d%% 的使用都在这个项目里。改成项目专用后，进该项目照常自动可用，其他聊天不再多带它。", a.TopWorkspacePct),
				ReasonEn:      fmt.Sprintf("%d%% of your recent usage was in \"%s\". Making it project-only keeps it ready there while freeing other chats.", a.TopWorkspacePct, wsBase),
				EvidenceZh:    fmt.Sprintf("近 30 天在该项目使用 %d 次", a.Uses30d),
				EvidenceEn:    fmt.Sprintf("Used %d times in \"%s\" (30d)", a.Uses30d, wsBase),
				EstimatedSave: a.AlwaysOnTokens,
				AffectedKeys:  []string{a.Key},
				AffectedNames: []string{a.Name},
				Actions: []ActionSpec{
					{
						Type:            ActionScopeToWorkspace,
						LabelZh:         fmt.Sprintf("只给「%s」项目用", wsBase),
						LabelEn:         fmt.Sprintf("Only in \"%s\"", wsBase),
						AssetKeys:       []string{a.Key},
						TargetWorkspace: a.TopWorkspace,
						Primary:         true,
					},
					{
						Type:      ActionAllowlist,
						LabelZh:   "设为常用",
						LabelEn:   "Pin Essential",
						AssetKeys: []string{a.Key},
					},
				},
			})
		}
		return recs
	},
}

var ruleHeavyMCPOverhead = AdvisorRuleDef{
	ID:        "heavy_mcp_overhead",
	Category:  "archive",
	DefaultOn: true,
	Priority:  92,
	TitleZh:   "体积较大的外部服务平时按需收起",
	TitleEn:   "Turn Off Large External Services When Idle",
	DescZh:    "当某个外部工具连接自带很多功能说明、平时又不天天用到时，可以先暂时收起（账号和密钥都会原样保存，用时一键恢复）。",
	DescEn:    "Flags large external tool connections so you can turn them off when idle while keeping commands and keys safely saved.",
	Options: []RuleOptionSpec{
		{
			Key:     "min_tools",
			LabelZh: "包含功能数超过",
			LabelEn: "Tool Count Over",
			Default: 10,
			Choices: []RuleOptionChoice{
				{Value: 5, LabelZh: "5 个功能", LabelEn: "5 tools"},
				{Value: 10, LabelZh: "10 个功能", LabelEn: "10 tools"},
				{Value: 20, LabelZh: "20 个功能", LabelEn: "20 tools"},
			},
		},
	},
	Evaluate: func(ctx *EvalContext) []Recommendation {
		minTools := int(ctx.Param("min_tools", 10))
		var recs []Recommendation
		for _, a := range ctx.Assets {
			if a.Kind != KindMCP || a.Scope != ScopeGlobal || !a.Enabled || a.Allowlisted {
				continue
			}
			if a.ToolCount < minTools && a.AlwaysOnTokens < 250 {
				continue
			}
			recs = append(recs, Recommendation{
				ID:            "heavy-mcp:" + a.ID,
				Category:      "archive",
				Severity:      "high",
				Priority:      92,
				TitleZh:       fmt.Sprintf("暂时收起外部服务「%s」", a.Name),
				TitleEn:       fmt.Sprintf("Turn off external service \"%s\" for now", a.Name),
				ReasonZh:      fmt.Sprintf("它自带 %d 个功能接口，每次聊天都会默认挂载。收起后账号配置与密钥都会安全保留，要用时点一下即可恢复。", a.ToolCount),
				ReasonEn:      fmt.Sprintf("Carries %d tool endpoints into every chat. Turning it off keeps its settings and API keys saved for instant restore.", a.ToolCount),
				EvidenceZh:    fmt.Sprintf("近两周用过 %d 次", a.Uses14d),
				EvidenceEn:    fmt.Sprintf("Used %d times in 2 weeks", a.Uses14d),
				EstimatedSave: a.AlwaysOnTokens,
				AffectedKeys:  []string{a.Key},
				AffectedNames: []string{a.Name},
				Actions: []ActionSpec{
					{
						Type:      ActionArchive,
						LabelZh:   "暂时收起",
						LabelEn:   "Turn Off",
						AssetKeys: []string{a.Key},
						Primary:   true,
					},
					{
						Type:      ActionAllowlist,
						LabelZh:   "设为常用",
						LabelEn:   "Pin Essential",
						AssetKeys: []string{a.Key},
					},
				},
			})
		}
		return recs
	},
}

var ruleIdleGlobalArchive = AdvisorRuleDef{
	ID:        "idle_global_archive",
	Category:  "archive",
	DefaultOn: true,
	Priority:  86,
	TitleZh:   "两周没用过的临时扩展提醒收起",
	TitleEn:   "Turn Off Extensions Unused for 2 Weeks",
	DescZh:    "找出最近 14 天没用过、也没被你标为常用的扩展，一键暂时收起（不会删文件，随时能重新开启）。",
	DescEn:    "Finds extensions you haven't used in 14 days so you can turn them off cleanly without deleting any files.",
	Options: []RuleOptionSpec{
		{
			Key:     "min_tokens",
			LabelZh: "占用超过多少时提醒",
			LabelEn: "Minimum Size to Flag",
			Default: 20,
			Choices: []RuleOptionChoice{
				{Value: 20, LabelZh: "全部闲置项 (约 30 字以上)", LabelEn: "All unused (~15+ words)"},
				{Value: 60, LabelZh: "中等以上 (约 90 字)", LabelEn: "Medium (~45+ words)"},
				{Value: 150, LabelZh: "仅大篇幅项 (约 220 字)", LabelEn: "Large only (~110+ words)"},
			},
		},
	},
	Evaluate: func(ctx *EvalContext) []Recommendation {
		minTok := int(ctx.Param("min_tokens", 20))
		var matched []Asset
		for _, a := range ctx.Assets {
			if (a.Kind != KindSkill && a.Kind != KindMCP) || a.Scope != ScopeGlobal || !a.Enabled || a.Allowlisted {
				continue
			}
			if a.Uses14d == 0 && a.AlwaysOnTokens >= minTok {
				matched = append(matched, a)
			}
		}
		if len(matched) == 0 {
			return nil
		}
		var keys, names []string
		totalTok := 0
		for _, a := range matched {
			keys = append(keys, a.Key)
			names = append(names, a.Name)
			totalTok += a.AlwaysOnTokens
		}
		actions := []ActionSpec{
			{
				Type:      ActionArchive,
				LabelZh:   "暂时收起",
				LabelEn:   "Turn Off",
				AssetKeys: keys,
				Primary:   true,
			},
			{
				Type:      ActionAllowlist,
				LabelZh:   "设为常用",
				LabelEn:   "Pin Essential",
				AssetKeys: keys,
			},
		}

		return []Recommendation{
			{
				ID:            "idle-global-batch",
				Category:      "archive",
				Severity:      "medium",
				Priority:      86,
				TitleZh:       fmt.Sprintf("暂时收起 %d 个最近两周没用过的扩展", len(matched)),
				TitleEn:       fmt.Sprintf("Turn off %d extensions unused in the last 2 weeks", len(matched)),
				ReasonZh:      "最近两周的对话都没有用到它们，但每次新开聊天仍会自动带上说明；收起后原文件都在，需要时随时一键恢复。",
				ReasonEn:      "Unused across all chats in the past 2 weeks. Turning them off keeps files intact so you can re-enable anytime.",
				EvidenceZh:    fmt.Sprintf("包含：%s", summarizeNamesZh(names, 4)),
				EvidenceEn:    fmt.Sprintf("Includes: %s", summarizeNamesEn(names, 4)),
				EstimatedSave: totalTok,
				AffectedKeys:  keys,
				AffectedNames: names,
				Actions:       actions,
			},
		}
	},
}

var ruleVerboseSkillDesc = AdvisorRuleDef{
	ID:        "verbose_skill_desc",
	Category:  "trim",
	DefaultOn: true,
	Priority:  60,
	TitleZh:   "扩展开头简介写得太长提醒精简",
	TitleEn:   "Shorten Overly Long Extension Summaries",
	DescZh:    "扩展文件最开头的简介每次聊天都会整段发给 AI；只留一句话介绍用途、把详细说明放在正文里会更省空间。",
	DescEn:    "An extension's summary line is sent on every chat turn. Keeping it to one sentence saves space.",
	Options: []RuleOptionSpec{
		{
			Key:     "max_desc_bytes",
			LabelZh: "简介建议字数上限",
			LabelEn: "Summary Length Limit",
			Default: 550,
			Choices: []RuleOptionChoice{
				{Value: 350, LabelZh: "约 120 字", LabelEn: "~350 chars"},
				{Value: 550, LabelZh: "约 180 字", LabelEn: "~550 chars"},
				{Value: 800, LabelZh: "约 260 字", LabelEn: "~800 chars"},
			},
		},
	},
	Evaluate: func(ctx *EvalContext) []Recommendation {
		maxBytes := int(ctx.Param("max_desc_bytes", 550))
		var fat []Asset
		for _, a := range ctx.Assets {
			if a.Kind == KindSkill && !a.Builtin && a.Enabled && a.DescriptionBytes > maxBytes {
				fat = append(fat, a)
			}
		}
		if len(fat) == 0 {
			return nil
		}
		sort.Slice(fat, func(i, j int) bool { return fat[i].DescriptionBytes > fat[j].DescriptionBytes })
		top := fat[0]
		estSave := maxInt(30, top.AlwaysOnTokens/2)
		skillMD := filepath.Join(top.Path, "SKILL.md")

		return []Recommendation{
			{
				ID:            "trim-desc:" + top.Key,
				Category:      "trim",
				Severity:      "low",
				Priority:      60,
				TitleZh:       fmt.Sprintf("把「%s」过长的开头简介改短一些", top.Name),
				TitleEn:       fmt.Sprintf("Shorten the long summary on \"%s\"", top.Name),
				ReasonZh:      "它的开头简介写了很长一段，每次新对话都会整段发给 AI；开头只留一句用途介绍，详细列表留在正文即可。",
				ReasonEn:      "Its top summary packs a long paragraph sent every chat. Keep the top line brief and leave details in the body.",
				EvidenceZh:    fmt.Sprintf("来自：%s（开头简介约 %d 字）", top.Name, maxInt(100, top.DescriptionBytes/3)),
				EvidenceEn:    fmt.Sprintf("Skill: %s (%d chars in summary)", top.Name, top.DescriptionBytes),
				EstimatedSave: estSave,
				AffectedKeys:  []string{top.Key},
				AffectedNames: []string{top.Name},
				Actions: []ActionSpec{
					{
						Type:      ActionOpenFile,
						LabelZh:   "打开文件修改",
						LabelEn:   "Edit File",
						AssetKeys: []string{top.Key},
						FilePath:  skillMD,
						Primary:   true,
					},
				},
			},
		}
	},
}

var ruleRulesBudgetGuard = AdvisorRuleDef{
	ID:        "rules_budget_guard",
	Category:  "trim",
	DefaultOn: true,
	Priority:  88,
	TitleZh:   "个人规则写得快满时提前提醒",
	TitleEn:   "Warn Before Custom Rules Hit Capacity",
	DescZh:    "软件对全局个人规则有容量上限，写得太满时多余的规则会被自动忽略或截断。",
	DescEn:    "Warns when your global custom rules approach capacity, beyond which rules get truncated.",
	Options: []RuleOptionSpec{
		{
			Key:     "warn_pct",
			LabelZh: "容量达到多少时提醒",
			LabelEn: "Warn at Capacity",
			Default: 70,
			Choices: []RuleOptionChoice{
				{Value: 50, LabelZh: "50% 容量", LabelEn: "50% full"},
				{Value: 70, LabelZh: "70% 容量", LabelEn: "70% full"},
				{Value: 85, LabelZh: "85% 容量", LabelEn: "85% full"},
			},
		},
	},
	Evaluate: func(ctx *EvalContext) []Recommendation {
		warnPct := int(ctx.Param("warn_pct", 70))
		warnTok := (DefaultRulesBudgetTokens * warnPct) / 100
		if ctx.RulesTok < warnTok {
			return nil
		}
		var actions []ActionSpec
		if ctx.Paths.GlobalGeminiRule != "" {
			actions = append(actions, ActionSpec{
				Type:      ActionOpenFile,
				LabelZh:   "打开规则文件",
				LabelEn:   "Edit Rules File",
				AssetKeys: []string{"rule:global-gemini"},
				FilePath:  ctx.Paths.GlobalGeminiRule,
				Primary:   true,
			})
		}
		return []Recommendation{
			{
				ID:            "rules-aggregate-budget",
				Category:      "trim",
				Severity:      "high",
				Priority:      88,
				TitleZh:       "全局个人规则快装满了，建议把项目要求拆回各项目",
				TitleEn:       "Global custom rules are nearing capacity",
				ReasonZh:      fmt.Sprintf("目前已占用 %d%% 规则容量，超过上限后部分规则会被自动忽略。", (ctx.RulesTok*100)/DefaultRulesBudgetTokens),
				ReasonEn:      fmt.Sprintf("Using %d%% of total rule capacity; over-limit rules get omitted.", (ctx.RulesTok*100)/DefaultRulesBudgetTokens),
				EvidenceZh:    fmt.Sprintf("文件：GEMINI.md（已占用 %d%%）", (ctx.RulesTok*100)/DefaultRulesBudgetTokens),
				EvidenceEn:    fmt.Sprintf("File: GEMINI.md (%d%% capacity used)", (ctx.RulesTok*100)/DefaultRulesBudgetTokens),
				EstimatedSave: ctx.RulesTok - warnTok,
				AffectedKeys:  []string{"rule:global-gemini"},
				AffectedNames: []string{"GEMINI.md"},
				Actions:       actions,
			},
		}
	},
}

var ruleOrphanMCPCache = AdvisorRuleDef{
	ID:        "orphan_mcp_cache",
	Category:  "cleanup",
	DefaultOn: true,
	Priority:  50,
	TitleZh:   "已卸载工具留下的旧残留文件清理",
	TitleEn:   "Clean Leftover Files from Removed Tools",
	DescZh:    "检查以前装过、现在已经删掉的工具在本地留下的旧缓存文件夹。",
	DescEn:    "Finds leftover local folders from external tools you previously uninstalled.",
	Evaluate: func(ctx *EvalContext) []Recommendation {
		var orphans []Asset
		totalTools := 0
		for _, a := range ctx.Assets {
			if a.Scope == ScopeOrphan {
				orphans = append(orphans, a)
				totalTools += a.ToolCount
			}
		}
		if len(orphans) == 0 {
			return nil
		}
		var keys, names []string
		for _, o := range orphans {
			keys = append(keys, o.Key)
			names = append(names, o.Name)
		}
		return []Recommendation{
			{
				ID:            "clean-orphan-mcp-caches",
				Category:      "cleanup",
				Severity:      "low",
				Priority:      50,
				TitleZh:       fmt.Sprintf("顺手清理 %d 个已卸载工具留下的旧文件夹", len(orphans)),
				TitleEn:       fmt.Sprintf("Clean leftover folders from %d uninstalled tools", len(orphans)),
				ReasonZh:      fmt.Sprintf("之前删掉的外部工具还在本地留着 %d 个旧文件（不影响聊天速度，清掉更整洁，支持撤回）。", totalTools),
				ReasonEn:      fmt.Sprintf("Previously uninstalled tools left %d old cache files on disk (reversible).", totalTools),
				EvidenceZh:    fmt.Sprintf("包含：%s", summarizeNamesZh(names, 4)),
				EvidenceEn:    fmt.Sprintf("Includes: %s", summarizeNamesEn(names, 4)),
				EstimatedSave: 0,
				AffectedKeys:  keys,
				AffectedNames: names,
				Actions: []ActionSpec{
					{
						Type:      ActionCleanOrphanCache,
						LabelZh:   "清理旧文件",
						LabelEn:   "Clean Files",
						AssetKeys: keys,
						Primary:   true,
					},
				},
			},
		}
	},
}

func summarizeNames(names []string, limit int) string {
	return summarizeNamesEn(names, limit)
}

func summarizeNamesZh(names []string, limit int) string {
	if len(names) <= limit {
		return strings.Join(names, "、")
	}
	return fmt.Sprintf("%s 等 %d 项", strings.Join(names[:limit], "、"), len(names))
}

func summarizeNamesEn(names []string, limit int) string {
	if len(names) <= limit {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s (+%d more)", strings.Join(names[:limit], ", "), len(names)-limit)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
