package hygiene

// Version is set at compile time via -ldflags or defaults to 1.1.0.
var Version = "1.1.0"

type AssetKind string

const (
	KindSkill    AssetKind = "skill"
	KindMCP      AssetKind = "mcp"
	KindPlugin   AssetKind = "plugin"
	KindRule     AssetKind = "rule"
	KindMemory   AssetKind = "memory"
	KindSubagent AssetKind = "subagent"
)

type AssetScope string

const (
	ScopeGlobal    AssetScope = "global"
	ScopePlugin    AssetScope = "plugin"
	ScopeWorkspace AssetScope = "workspace"
	ScopeArchived  AssetScope = "archived"
	ScopeBuiltin   AssetScope = "builtin"
	ScopeOrphan    AssetScope = "orphan"
)

type MCPToolSummary struct {
	Name       string `json:"name"`
	Bytes      int    `json:"bytes"`
	Tokens     int    `json:"tokens"`
	LoadMode   string `json:"loadMode"` // "eager" | "lazy" | "cached"
	SchemaPath string `json:"schemaPath,omitempty"`
}

type Asset struct {
	Key              string           `json:"key"` // e.g. "skill:lark-doc", "mcp:sqlite", "plugin:model-watchdog"
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	NameZh           string           `json:"nameZh,omitempty"`
	Kind             AssetKind        `json:"kind"`
	Scope            AssetScope       `json:"scope"`
	SourceLabel      string           `json:"sourceLabel"`
	ParentPlugin     string           `json:"parentPlugin,omitempty"`
	ManagedBundle    bool             `json:"managedBundle,omitempty"`
	Path             string           `json:"path"`
	IsSymlink        bool             `json:"isSymlink,omitempty"`
	SymlinkTarget    string           `json:"symlinkTarget,omitempty"`
	Enabled          bool             `json:"enabled"`
	Allowlisted      bool             `json:"allowlisted"`
	Builtin          bool             `json:"builtin"`
	AlwaysOnTokens   int              `json:"alwaysOnTokens"`
	OnDemandTokens   int              `json:"onDemandTokens"`
	DescriptionBytes int              `json:"descriptionBytes"`
	Description      string           `json:"description,omitempty"`
	DescriptionZh    string           `json:"descriptionZh,omitempty"`
	InjectedPreview  string           `json:"injectedPreview,omitempty"`
	ToolCount        int              `json:"toolCount,omitempty"`
	EagerToolCount   int              `json:"eagerToolCount,omitempty"`
	LazyToolCount    int              `json:"lazyToolCount,omitempty"`
	TopTools         []MCPToolSummary `json:"topTools,omitempty"`
	PrefixGroup      string           `json:"prefixGroup,omitempty"`
	AgeDays          int              `json:"ageDays"`
	Uses14d          int              `json:"uses14d"`
	Uses30d          int              `json:"uses30d"`
	LastUsedTs       int64            `json:"lastUsedTs,omitempty"`
	TopWorkspace     string           `json:"topWorkspace,omitempty"`
	TopWorkspacePct  int              `json:"topWorkspacePct,omitempty"`
	BoundWorkspaces  []string         `json:"boundWorkspaces,omitempty"`
	CustomLink       string           `json:"customLink,omitempty"` // customization://<dir>
}

type ActionType string

const (
	ActionArchive          ActionType = "archive"
	ActionRestore          ActionType = "restore"
	ActionScopeToWorkspace ActionType = "scope_to_workspace"
	ActionBundlePlugin     ActionType = "bundle_plugin"
	ActionUnbundlePlugin   ActionType = "unbundle_plugin"
	ActionAllowlist        ActionType = "allowlist"
	ActionCleanOrphanCache ActionType = "clean_orphan_cache"
	ActionOpenFile         ActionType = "open_file"
	ActionResetBaseline    ActionType = "reset_baseline"
)

type ActionSpec struct {
	Type            ActionType `json:"type"`
	LabelZh         string     `json:"labelZh"`
	LabelEn         string     `json:"labelEn"`
	AssetKeys       []string   `json:"assetKeys"`
	TargetWorkspace string     `json:"targetWorkspace,omitempty"`
	BundleName      string     `json:"bundleName,omitempty"`
	FilePath        string     `json:"filePath,omitempty"`
	Primary         bool       `json:"primary,omitempty"`
}

type Recommendation struct {
	ID            string       `json:"id"`
	RuleID        string       `json:"ruleId"`
	Category      string       `json:"category"` // "bundle" | "scope" | "archive" | "trim" | "cleanup" | "custom"
	Severity      string       `json:"severity"` // "high" | "medium" | "low"
	Priority      int          `json:"priority"`
	TitleZh       string       `json:"titleZh"`
	TitleEn       string       `json:"titleEn"`
	ReasonZh      string       `json:"reasonZh"`
	ReasonEn      string       `json:"reasonEn"`
	EvidenceZh    string       `json:"evidenceZh"`
	EvidenceEn    string       `json:"evidenceEn"`
	EstimatedSave int          `json:"estimatedSave"`
	AffectedKeys  []string     `json:"affectedKeys"`
	AffectedNames []string     `json:"affectedNames"`
	Actions       []ActionSpec `json:"actions"`
}

type RuleOptionChoice struct {
	Value   int64  `json:"value"`
	LabelZh string `json:"labelZh"`
	LabelEn string `json:"labelEn"`
}

type RuleOptionView struct {
	Key     string             `json:"key"`
	LabelZh string             `json:"labelZh"`
	LabelEn string             `json:"labelEn"`
	Value   int64              `json:"value"`
	Choices []RuleOptionChoice `json:"choices"`
}

type BuiltinRuleView struct {
	ID          string           `json:"id"`
	Category    string           `json:"category"`
	Enabled     bool             `json:"enabled"`
	TitleZh     string           `json:"titleZh"`
	TitleEn     string           `json:"titleEn"`
	DescZh      string           `json:"descZh"`
	DescEn      string           `json:"descEn"`
	HitCount    int              `json:"hitCount"`
	SaveTokens  int              `json:"saveTokens"`
	HitSummaryZh string          `json:"hitSummaryZh,omitempty"`
	HitSummaryEn string          `json:"hitSummaryEn,omitempty"`
	Options     []RuleOptionView `json:"options,omitempty"`
}

type CustomAdvisorRule struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Enabled         bool       `json:"enabled"`
	Source          string     `json:"source,omitempty"` // "user" | "file"
	TargetKind      string     `json:"targetKind"`       // "any" | "skill" | "mcp" | "plugin" | "rule"
	ScopeFilter     string     `json:"scopeFilter"`      // "global" | "any_active"
	NamePattern     string     `json:"namePattern"`      // comma keywords or /regex/
	ExcludePinned   bool       `json:"excludePinned"`
	Metric          string     `json:"metric"`   // "always_on_tokens" | "uses_14d" | "uses_30d" | "description_bytes" | "top_workspace_pct" | "tool_count" | "age_days"
	Operator        string     `json:"operator"` // ">=" | ">" | "==" | "<=" | "<"
	Threshold       int64      `json:"threshold"`
	Action          ActionType `json:"action"` // "archive" | "scope_to_workspace" | "bundle_plugin" | "open_file"
	TargetWorkspace string     `json:"targetWorkspace,omitempty"`
	BundleName      string     `json:"bundleName,omitempty"`
	ReasonTemplate  string     `json:"reasonTemplate,omitempty"`
}

type CustomRuleTestResult struct {
	Rule          CustomAdvisorRule `json:"rule"`
	MatchedCount  int               `json:"matchedCount"`
	TotalSavings  int               `json:"totalSavings"`
	MatchedAssets []string          `json:"matchedAssets"`
}

type Profile struct {
	ID         string   `json:"id"`
	NameZh     string   `json:"nameZh"`
	NameEn     string   `json:"nameEn"`
	IsBuiltin  bool     `json:"isBuiltin"`
	ActiveKeys []string `json:"activeKeys"`
	UpdatedAt  int64    `json:"updatedAt"`
}

type TxOperation struct {
	Op          string `json:"op"` // "move_path" | "write_file" | "remove_path" | "mcp_restore" | "allowlist_restore"
	SrcPath     string `json:"srcPath,omitempty"`
	DstPath     string `json:"dstPath,omitempty"`
	BackupFile  string `json:"backupFile,omitempty"`
	Existed     bool   `json:"existed,omitempty"`
	MCPServerID string `json:"mcpServerId,omitempty"`
	WasArchived bool   `json:"wasArchived,omitempty"`
	AssetKey    string `json:"assetKey,omitempty"`
	WasPinned   bool   `json:"wasPinned,omitempty"`
}

type TxRecord struct {
	TxID        string        `json:"txId"`
	ActionType  string        `json:"actionType"`
	SummaryZh   string        `json:"summaryZh"`
	SummaryEn   string        `json:"summaryEn"`
	SavedTokens int           `json:"savedTokens"`
	Status      string        `json:"status"` // "committed" | "undone"
	CreatedAt   int64         `json:"createdAt"`
	CanUndoNow  bool          `json:"canUndoNow,omitempty"`
	Ops         []TxOperation `json:"-"`
}

type PromptSectionView struct {
	ID          string `json:"id"`
	Category    string `json:"category"` // "rules" | "skills" | "mcp" | "memory" | "system"
	TitleZh     string `json:"titleZh"`
	TitleEn     string `json:"titleEn"`
	SourcePath  string `json:"sourcePath,omitempty"`
	Tokens      int    `json:"tokens"`
	Bytes       int    `json:"bytes"`
	ReadOnly    bool   `json:"readOnly"`
	PreviewText string `json:"previewText"`
}

type PromptSearchHit struct {
	SectionID  string `json:"sectionId"`
	TitleZh    string `json:"titleZh"`
	TitleEn    string `json:"titleEn"`
	SourcePath string `json:"sourcePath,omitempty"`
	LineNum    int    `json:"lineNum"`
	Snippet    string `json:"snippet"`
}

type ItemInspection struct {
	Key          string           `json:"key"`
	Name         string           `json:"name"`
	Kind         AssetKind        `json:"kind"`
	Path         string           `json:"path"`
	InjectedText string           `json:"injectedText"`
	FullText     string           `json:"fullText,omitempty"`
	Tools        []MCPToolSummary `json:"tools,omitempty"`
}

type WorkspaceInfo struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	LastActiveTs int64  `json:"lastActiveTs"`
	SessionCount int    `json:"sessionCount"`
}

type SessionOption struct {
	ConversationID string `json:"conversationId"`
	ShortID        string `json:"shortId"`
	Title          string `json:"title"`
	Workspace      string `json:"workspace,omitempty"`
	LastActiveTs   int64  `json:"lastActiveTs"`
	Turn1Tokens    int    `json:"turn1Tokens,omitempty"`
	IsRunning      bool   `json:"isRunning"`
}

type PolicyConfig struct {
	SessionNoticeMode   string `json:"sessionNoticeMode"`   // "off" | "monitor" | "auto"
	WarnThresholdTok    int    `json:"warnThresholdTok"`
	AutoArchiveIdleDays int    `json:"autoArchiveIdleDays"` // e.g. 7, 14, 30
	Locale              string `json:"locale,omitempty"`    // "auto" | "zh" | "en"
}

type HygieneSnapshot struct {
	LazyLoad             bool     `json:"lazyLoad,omitempty"`
	GeneratedAt          int64    `json:"generatedAt"`
	ScanMs               float64  `json:"scanMs"`
	ViewMode             string   `json:"viewMode"` // "global" | "session"
	SelectedSessionID    string   `json:"selectedSessionId,omitempty"`
	OverallTone          string   `json:"overallTone"` // "ok" | "warn" | "crit"
	StatusTextZh         string   `json:"statusTextZh"`
	StatusTextEn         string   `json:"statusTextEn"`
	ActiveSessionRunning int      `json:"activeSessionRunning"`
	ActiveProfileID      string   `json:"activeProfileId,omitempty"`
	SessionMemoryMissing []string `json:"sessionMemoryMissing,omitempty"`

	Metrics struct {
		AlwaysOnUserTokens   int `json:"alwaysOnUserTokens"`
		BaselineTargetTokens int `json:"baselineTargetTokens"`
		OptimizableTokens    int `json:"optimizableTokens"`
		BuiltinTokens        int `json:"builtinTokens"`
		ObservedTurn1Tokens  int `json:"observedTurn1Tokens"`
		RulesTokens          int `json:"rulesTokens"`
		RulesBudgetLimit     int `json:"rulesBudgetLimit"`
		UnpinnedGlobalCount  int `json:"unpinnedGlobalCount"`
		AllowlistedCount     int `json:"allowlistedCount"`
		ArchivedCount        int `json:"archivedCount"`
		WorkspaceScopedCount int `json:"workspaceScopedCount"`
		OrphanCacheCount     int `json:"orphanCacheCount"`
		MCPTokens            int `json:"mcpTokens"`
		SkillTokens          int `json:"skillTokens"`
	} `json:"metrics"`

	Policy          PolicyConfig        `json:"policy"`
	Recommendations []Recommendation    `json:"recommendations"`
	Assets          []Asset             `json:"assets"`
	PromptSections  []PromptSectionView `json:"promptSections"`
	BuiltinRules    []BuiltinRuleView   `json:"builtinRules"`
	CustomRules     []CustomAdvisorRule `json:"customRules"`
	Profiles        []Profile           `json:"profiles"`
	Workspaces      []WorkspaceInfo     `json:"workspaces"`
	RecentSessions  []SessionOption     `json:"recentSessions"`
	History         []TxRecord          `json:"history"`
	CanUndo         bool                `json:"canUndo"`
}
