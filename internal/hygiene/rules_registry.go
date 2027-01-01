package hygiene

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type RuleOptionSpec struct {
	Key     string
	LabelZh string
	LabelEn string
	Default int64
	Choices []RuleOptionChoice
}

type EvalContext struct {
	Paths      EnvPaths
	Assets     []Asset
	Workspaces []WorkspaceInfo
	RulesTok   int
	Params     map[string]int64
}

func (c *EvalContext) Param(key string, fallback int64) int64 {
	if c.Params != nil {
		if v, ok := c.Params[key]; ok {
			return v
		}
	}
	return fallback
}

type AdvisorRuleDef struct {
	ID        string
	Category  string
	DefaultOn bool
	Priority  int
	TitleZh   string
	TitleEn   string
	DescZh    string
	DescEn    string
	Options   []RuleOptionSpec
	Evaluate  func(ctx *EvalContext) []Recommendation
}

// BuiltinAdvisorRules is the central extensible registry of recommendation rules.
// Adding a new built-in heuristic requires only appending an AdvisorRuleDef entry here;
// its configuration persistence, parameter controls, hit counters, and UI cards render automatically.
var BuiltinAdvisorRules = []AdvisorRuleDef{
	rulePrefixClusterBundle,
	ruleWorkspaceAffinityScope,
	ruleHeavyMCPOverhead,
	ruleIdleGlobalArchive,
	ruleVerboseSkillDesc,
	ruleRulesBudgetGuard,
	ruleOrphanMCPCache,
}

func EvaluateAllRecommendations(paths EnvPaths, store *StateStore, assets []Asset, workspaces []WorkspaceInfo, rulesTok int, nowUnix int64) ([]Recommendation, []BuiltinRuleView, []CustomAdvisorRule) {
	snoozed := store.GetActiveSnoozes(nowUnix)
	var allRecs []Recommendation
	var ruleViews []BuiltinRuleView

	// Track keys already claimed by higher-priority structural prescriptions (bundle / workspace scope / heavy MCP)
	// so the user isn't shown duplicate overlapping advice for the exact same item.
	claimedPrimary := make(map[string]bool)

	for _, def := range BuiltinAdvisorRules {
		enabled, params := store.GetRuleConfigWithDefault(def.ID, def.DefaultOn)
		var optViews []RuleOptionView
		effectiveParams := make(map[string]int64)
		for _, opt := range def.Options {
			val := opt.Default
			if v, ok := params[opt.Key]; ok {
				val = v
			}
			effectiveParams[opt.Key] = val
			optViews = append(optViews, RuleOptionView{
				Key:     opt.Key,
				LabelZh: opt.LabelZh,
				LabelEn: opt.LabelEn,
				Value:   val,
				Choices: opt.Choices,
			})
		}

		ctx := &EvalContext{
			Paths:      paths,
			Assets:     filterUnclaimedForRule(def.ID, assets, claimedPrimary),
			Workspaces: workspaces,
			RulesTok:   rulesTok,
			Params:     effectiveParams,
		}

		var rawRecs []Recommendation
		if enabled && def.Evaluate != nil {
			rawRecs = def.Evaluate(ctx)
		}

		hitCount := 0
		saveTok := 0
		var hitNames []string
		for _, r := range rawRecs {
			r.RuleID = def.ID
			if r.Priority == 0 {
				r.Priority = def.Priority
			}
			if snoozed[r.ID] {
				continue
			}
			hitCount++
			saveTok += r.EstimatedSave
			hitNames = append(hitNames, r.AffectedNames...)
			allRecs = append(allRecs, r)
			if def.Category == "bundle" || def.Category == "scope" || def.ID == "heavy_mcp_overhead" {
				for _, k := range r.AffectedKeys {
					claimedPrimary[k] = true
				}
			}
		}

		var hitSumZh, hitSumEn string
		if len(hitNames) > 0 {
			hitSumZh = summarizeNamesZh(hitNames, 3)
			hitSumEn = summarizeNamesEn(hitNames, 3)
		}

		ruleViews = append(ruleViews, BuiltinRuleView{
			ID:           def.ID,
			Category:     def.Category,
			Enabled:      enabled,
			TitleZh:      def.TitleZh,
			TitleEn:      def.TitleEn,
			DescZh:       def.DescZh,
			DescEn:       def.DescEn,
			HitCount:     hitCount,
			SaveTokens:   saveTok,
			HitSummaryZh: hitSumZh,
			HitSummaryEn: hitSumEn,
			Options:      optViews,
		})
	}

	// Evaluate user-defined & rules.d declarative custom rules
	customRules := store.ListCustomRules()
	for _, cr := range customRules {
		if !cr.Enabled {
			continue
		}
		if rec := evaluateDeclarativeRule(cr, assets, workspaces); rec != nil && !snoozed[rec.ID] {
			allRecs = append(allRecs, *rec)
		}
	}

	sort.SliceStable(allRecs, func(i, j int) bool {
		if allRecs[i].Priority != allRecs[j].Priority {
			return allRecs[i].Priority > allRecs[j].Priority
		}
		return allRecs[i].EstimatedSave > allRecs[j].EstimatedSave
	})

	return allRecs, ruleViews, customRules
}

func filterUnclaimedForRule(ruleID string, assets []Asset, claimed map[string]bool) []Asset {
	if ruleID != "idle_global_archive" || len(claimed) == 0 {
		return assets
	}
	out := make([]Asset, 0, len(assets))
	for _, a := range assets {
		if claimed[a.Key] {
			continue
		}
		out = append(out, a)
	}
	return out
}

func TestDeclarativeRule(rule CustomAdvisorRule, assets []Asset, workspaces []WorkspaceInfo) CustomRuleTestResult {
	matched := matchDeclarativeAssets(rule, assets)
	res := CustomRuleTestResult{
		Rule:         rule,
		MatchedCount: len(matched),
	}
	for _, a := range matched {
		res.TotalSavings += a.AlwaysOnTokens
		res.MatchedAssets = append(res.MatchedAssets, a.Name)
	}
	return res
}

func compileUserPattern(raw string) (re *regexp.Regexp, tokens []string) {
	pat := strings.TrimSpace(raw)
	if pat == "" {
		return nil, nil
	}
	if len(pat) >= 2 && strings.HasPrefix(pat, "/") && strings.HasSuffix(pat, "/") {
		compiled, err := regexp.Compile("(?i)" + pat[1:len(pat)-1])
		if err == nil {
			return compiled, nil
		}
	}
	if strings.ContainsAny(pat, "^$*+?()[]|") {
		if compiled, err := regexp.Compile("(?i)" + pat); err == nil {
			return compiled, nil
		}
	}
	for _, part := range strings.FieldsFunc(pat, func(r rune) bool { return r == ',' || r == '，' || r == '、' }) {
		t := strings.ToLower(strings.TrimSpace(part))
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	return nil, tokens
}

func matchDeclarativeAssets(rule CustomAdvisorRule, assets []Asset) []Asset {
	re, kwTokens := compileUserPattern(rule.NamePattern)
	hasPat := strings.TrimSpace(rule.NamePattern) != ""

	var out []Asset
	for _, a := range assets {
		if a.Builtin || a.Kind == KindRule {
			continue
		}
		if a.Kind == KindPlugin && !a.ManagedBundle {
			continue
		}
		if rule.ScopeFilter == "" || rule.ScopeFilter == "global" {
			if a.Scope != ScopeGlobal || !a.Enabled {
				continue
			}
		} else if rule.ScopeFilter == "any_active" {
			if !a.Enabled {
				continue
			}
		}
		if rule.ExcludePinned && a.Allowlisted {
			continue
		}
		if rule.TargetKind != "" && rule.TargetKind != "any" && string(a.Kind) != rule.TargetKind {
			continue
		}
		if hasPat {
			matchedName := false
			if re != nil {
				matchedName = re.MatchString(a.Name) || re.MatchString(a.ID)
			} else {
				lowName := strings.ToLower(a.Name)
				lowID := strings.ToLower(a.ID)
				for _, kw := range kwTokens {
					if strings.Contains(lowName, kw) || strings.Contains(lowID, kw) {
						matchedName = true
						break
					}
				}
			}
			if !matchedName {
				continue
			}
		}

		var metricVal int64
		switch rule.Metric {
		case "uses_14d":
			metricVal = int64(a.Uses14d)
		case "uses_30d":
			metricVal = int64(a.Uses30d)
		case "description_bytes":
			metricVal = int64(a.DescriptionBytes)
		case "top_workspace_pct":
			metricVal = int64(a.TopWorkspacePct)
		case "tool_count":
			metricVal = int64(a.ToolCount)
		case "age_days":
			metricVal = int64(a.AgeDays)
		default: // "always_on_tokens"
			metricVal = int64(a.AlwaysOnTokens)
		}
		if !compareInt64(metricVal, rule.Operator, rule.Threshold) {
			continue
		}
		out = append(out, a)
	}
	return out
}

func sanitizeBundleSlug(raw string) string {
	low := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	for _, r := range low {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == '-' || r == '_' {
			b.WriteRune('-')
		}
	}
	res := strings.Trim(b.String(), "-")
	if len(res) < 2 {
		return "custom-suite"
	}
	if len(res) > 30 {
		res = res[:30]
	}
	return res
}

func evaluateDeclarativeRule(rule CustomAdvisorRule, assets []Asset, workspaces []WorkspaceInfo) *Recommendation {
	matched := matchDeclarativeAssets(rule, assets)
	if len(matched) == 0 {
		return nil
	}
	var keys, names []string
	save := 0
	for _, a := range matched {
		keys = append(keys, a.Key)
		names = append(names, a.Name)
		save += a.AlwaysOnTokens
	}

	actType := rule.Action
	if actType == "" {
		actType = ActionArchive
	}
	targetWS := strings.TrimSpace(rule.TargetWorkspace)
	if actType == ActionScopeToWorkspace && targetWS == "" {
		if matched[0].TopWorkspace != "" {
			targetWS = matched[0].TopWorkspace
		} else if len(workspaces) > 0 {
			targetWS = workspaces[0].Path
		} else {
			actType = ActionArchive
		}
	}
	bundle := strings.TrimSpace(rule.BundleName)
	if actType == ActionBundlePlugin && bundle == "" {
		bundle = sanitizeBundleSlug("custom-" + rule.ID)
	}

	var primaryAct ActionSpec
	switch actType {
	case ActionScopeToWorkspace:
		wsBase := filepath.Base(targetWS)
		if wsBase == "." || wsBase == "" {
			wsBase = "Project"
		}
		primaryAct = ActionSpec{
			Type:            ActionScopeToWorkspace,
			LabelZh:         fmt.Sprintf("只给「%s」项目用", wsBase),
			LabelEn:         fmt.Sprintf("Only in \"%s\"", wsBase),
			AssetKeys:       keys,
			TargetWorkspace: targetWS,
			Primary:         true,
		}
	case ActionBundlePlugin:
		primaryAct = ActionSpec{
			Type:       ActionBundlePlugin,
			LabelZh:    "合并并先收起",
			LabelEn:    "Combine & Turn Off",
			AssetKeys:  keys,
			BundleName: bundle,
			Primary:    true,
		}
	case ActionOpenFile:
		fp := matched[0].Path
		if matched[0].Kind == KindSkill {
			fp = filepath.Join(fp, "SKILL.md")
		}
		primaryAct = ActionSpec{
			Type:      ActionOpenFile,
			LabelZh:   "打开文件修改",
			LabelEn:   "Edit File",
			AssetKeys: keys[:1],
			FilePath:  fp,
			Primary:   true,
		}
	default:
		primaryAct = ActionSpec{
			Type:      ActionArchive,
			LabelZh:   "暂时收起",
			LabelEn:   "Turn Off",
			AssetKeys: keys,
			Primary:   true,
		}
	}

	reasonZh := strings.TrimSpace(rule.ReasonTemplate)
	reasonEn := reasonZh
	if reasonZh == "" {
		reasonZh = fmt.Sprintf("符合你设置的自定义规则「%s」（共命中 %d 项，收起后原文件保留、随时可恢复）。", rule.Name, len(matched))
		reasonEn = fmt.Sprintf("Matched your custom rule %q (%d items; files stay intact and reversible).", rule.Name, len(matched))
	}

	return &Recommendation{
		ID:            "custom:" + rule.ID,
		RuleID:        rule.ID,
		Category:      "custom",
		Severity:      "medium",
		Priority:      85,
		TitleZh:       rule.Name,
		TitleEn:       rule.Name,
		ReasonZh:      reasonZh,
		ReasonEn:      reasonEn,
		EvidenceZh:    fmt.Sprintf("包含：%s", summarizeNamesZh(names, 4)),
		EvidenceEn:    fmt.Sprintf("Includes: %s", summarizeNamesEn(names, 4)),
		EstimatedSave: save,
		AffectedKeys:  keys,
		AffectedNames: names,
		Actions: []ActionSpec{
			primaryAct,
			{
				Type:      ActionAllowlist,
				LabelZh:   "设为常用",
				LabelEn:   "Pin Essential",
				AssetKeys: keys,
			},
		},
	}
}

func compareInt64(v int64, op string, th int64) bool {
	switch strings.TrimSpace(op) {
	case ">":
		return v > th
	case ">=":
		return v >= th
	case "==", "=":
		return v == th
	case "<=":
		return v <= th
	case "<":
		return v < th
	default:
		return v >= th
	}
}
