import {
  App,
  applyDocumentTheme,
  applyHostStyleVariables,
} from '@modelcontextprotocol/ext-apps';

type Lang = 'zh' | 'en';
type ViewTab = 'radar' | 'extensions' | 'prompt' | 'advanced' | 'log';
type ItemFilter = 'unpinned' | 'baseline' | 'archived' | 'builtin';

interface MCPToolSummary {
  name: string;
  bytes: number;
  tokens: number;
  loadMode: string;
  schemaPath?: string;
}

interface Asset {
  key: string;
  id: string;
  name: string;
  nameZh?: string;
  kind: 'skill' | 'mcp' | 'plugin' | 'rule' | 'memory' | 'subagent';
  scope: 'global' | 'plugin' | 'workspace' | 'archived' | 'builtin' | 'orphan';
  sourceLabel: string;
  parentPlugin?: string;
  managedBundle?: boolean;
  path: string;
  enabled: boolean;
  allowlisted: boolean;
  builtin: boolean;
  alwaysOnTokens: number;
  onDemandTokens: number;
  descriptionBytes: number;
  description?: string;
  descriptionZh?: string;
  injectedPreview?: string;
  toolCount?: number;
  topTools?: MCPToolSummary[];
  prefixGroup?: string;
  ageDays: number;
  uses14d: number;
  uses30d: number;
  topWorkspace?: string;
  topWorkspacePct?: number;
  boundWorkspaces?: string[];
  customLink?: string;
}

interface ActionSpec {
  type: string;
  labelZh: string;
  labelEn: string;
  assetKeys: string[];
  targetWorkspace?: string;
  bundleName?: string;
  filePath?: string;
  primary?: boolean;
}

interface Recommendation {
  id: string;
  ruleId: string;
  category: string;
  severity: string;
  priority: number;
  titleZh: string;
  titleEn: string;
  reasonZh: string;
  reasonEn: string;
  evidenceZh: string;
  evidenceEn: string;
  estimatedSave: number;
  affectedKeys: string[];
  affectedNames: string[];
  actions: ActionSpec[];
}

interface BuiltinRuleView {
  id: string;
  category: string;
  enabled: boolean;
  titleZh: string;
  titleEn: string;
  descZh: string;
  descEn: string;
  hitCount: number;
  saveTokens: number;
  hitSummaryZh?: string;
  hitSummaryEn?: string;
  options?: Array<{
    key: string;
    labelZh: string;
    labelEn: string;
    value: number;
    choices: Array<{ value: number; labelZh: string; labelEn: string }>;
  }>;
}

interface CustomAdvisorRule {
  id: string;
  name: string;
  enabled: boolean;
  source?: string;
  targetKind: string;
  scopeFilter: string;
  namePattern: string;
  excludePinned: boolean;
  metric: string;
  operator: string;
  threshold: number;
  action: string;
}

interface CustomRuleTestResult {
  rule: CustomAdvisorRule;
  matchedCount: number;
  totalSavings: number;
  matchedAssets: string[];
}

interface Profile {
  id: string;
  nameZh: string;
  nameEn: string;
  isBuiltin: boolean;
  activeKeys: string[];
  updatedAt: number;
}

interface TxRecord {
  txId: string;
  actionType: string;
  summaryZh: string;
  summaryEn: string;
  savedTokens: number;
  status: string;
  createdAt: number;
  canUndoNow?: boolean;
}

interface PromptSectionView {
  id: string;
  category: string;
  titleZh: string;
  titleEn: string;
  sourcePath?: string;
  tokens: number;
  bytes: number;
  readOnly: boolean;
  previewText: string;
}

interface PromptSearchHit {
  sectionId: string;
  titleZh: string;
  titleEn: string;
  sourcePath?: string;
  lineNum: number;
  snippet: string;
}

interface ItemInspection {
  key: string;
  name: string;
  kind: string;
  path: string;
  injectedText: string;
  fullText?: string;
}

interface WorkspaceInfo {
  path: string;
  name: string;
  lastActiveTs: number;
  sessionCount: number;
}

interface HygieneSnapshot {
  lazyLoad?: boolean;
  generatedAt: number;
  scanMs: number;
  overallTone: 'ok' | 'warn' | 'crit';
  statusTextZh: string;
  statusTextEn: string;
  activeProfileId?: string;
  metrics: {
    alwaysOnUserTokens: number;
    baselineTargetTokens: number;
    optimizableTokens: number;
    builtinTokens: number;
    observedTurn1Tokens: number;
    rulesTokens: number;
    rulesBudgetLimit: number;
    unpinnedGlobalCount: number;
    allowlistedCount: number;
    archivedCount: number;
    workspaceScopedCount: number;
    orphanCacheCount?: number;
  };
  policy: {
    sessionNoticeMode: string; // "off" | "monitor" | "auto"
    warnThresholdTok: number;
    autoArchiveIdleDays: number;
    locale?: string;
  };
  recommendations: Recommendation[];
  assets: Asset[];
  promptSections: PromptSectionView[];
  builtinRules: BuiltinRuleView[];
  customRules: CustomAdvisorRule[];
  profiles: Profile[];
  workspaces: WorkspaceInfo[];
  history: TxRecord[];
  canUndo: boolean;
}

declare global {
  interface Window {
    __HYGIENE_PREVIEW__?: {
      snapshot: HygieneSnapshot;
      tab?: ViewTab;
      lang?: Lang;
      theme?: 'dark' | 'light';
      noBlipDelay?: boolean;
    };
  }
}

// Unified 16x16 1.65px-stroke monochrome vector SVG icons (strictly zero emojis)
const ICON = {
  brand: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 1.9 13.2 4.6v6.2L8 13.6 2.8 10.8V4.6L8 1.9Z"/><path d="M3 4.8 8 7.5l5-2.7M8 7.5v6"/></svg>`,
  shieldBolt: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 1.75 13 3.6v3.9c0 3.25-2.15 5.85-5 6.85-2.85-1-5-3.6-5-6.85V3.6L8 1.75Z"/><path d="M8.5 5.2 6.3 8.3h2.1l-.5 2.7 2.3-3.2H8.1l.4-2.6Z"/></svg>`,
  refresh: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M13.25 8A5.25 5.25 0 1 1 11.7 4.3"/><path d="M13.25 2.75v2.6h-2.6"/></svg>`,
  undo: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.25 6.25h6a3.5 3.5 0 1 1 0 7H6"/><path d="M5.75 3.75 3.25 6.25l2.5 2.5"/></svg>`,
  layers: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2.25 13.75 5.2 8 8.15 2.25 5.2 8 2.25Z"/><path d="m2.25 8.1 5.75 2.95 5.75-2.95"/><path d="m2.25 11 5.75 2.95L13.75 11"/></svg>`,
  folder: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M2.25 4.5A1.5 1.5 0 0 1 3.75 3h2.6l1.4 1.5h4.5a1.5 1.5 0 0 1 1.5 1.5v5.5a1.5 1.5 0 0 1-1.5 1.5h-8.5a1.5 1.5 0 0 1-1.5-1.5V4.5Z"/></svg>`,
  archive: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><rect x="2.25" y="2.75" width="11.5" height="2.75" rx=".8"/><path d="M3.25 5.5v6.25a1.5 1.5 0 0 0 1.5 1.5h6.5a1.5 1.5 0 0 0 1.5-1.5V5.5"/><path d="M6.5 8.5h3"/></svg>`,
  fileText: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M9.5 2.25H4.75A1.5 1.5 0 0 0 3.25 3.75v8.5a1.5 1.5 0 0 0 1.5 1.5h6.5a1.5 1.5 0 0 0 1.5-1.5V5.5L9.5 2.25Z"/><path d="M9.25 2.25V5.5h3.5M5.75 8.25h4.5M5.75 10.75h3"/></svg>`,
  sliders: `<svg class="icon" viewBox="0 0 16 16" aria-hidden="true"><path d="M2.5 4.5h7M11.5 4.5h2M2.5 8h2.5M7 8h6.5M2.5 11.5h5.5M10 11.5h3.5"/><circle cx="10.5" cy="4.5" r="1.25"/><circle cx="6" cy="8" r="1.25"/><circle cx="9" cy="11.5" r="1.25"/></svg>`,
  code: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="m5.5 4.75-3.25 3.25 3.25 3.25M10.5 4.75l3.25 3.25-3.25 3.25"/></svg>`,
  check: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="m3.5 8.2 3 3 6-6.2"/></svg>`,
  pin: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="M5.5 2.75h5l-.6 3.6 2.1 1.9v1H4v-1l2.1-1.9-.6-3.6Z"/><path d="M8 9.25v4.25"/></svg>`,
  search: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><circle cx="7.25" cy="7.25" r="4.25"/><path d="m10.4 10.4 3.1 3.1"/></svg>`,
  chevronRight: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="m6 3.75 4.25 4.25L6 12.25"/></svg>`,
  chevronDown: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="m3.75 6 4.25 4.25L12.25 6"/></svg>`,
  external: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="M9.5 2.75h3.75V6.5M13 3 7.5 8.5"/><path d="M11.5 9.25v3a1 1 0 0 1-1 1h-6.75a1 1 0 0 1-1-1V5.5a1 1 0 0 1 1-1h3"/></svg>`,
  plus: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3.25v9.5M3.25 8h9.5"/></svg>`,
  trash: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.25 4.5h9.5M6.25 4.5V3.25a.75.75 0 0 1 .75-.75h2a.75.75 0 0 1 .75.75V4.5M4.5 4.5l.55 8.1a1.25 1.25 0 0 0 1.25 1.15h3.4a1.25 1.25 0 0 0 1.25-1.15l.55-8.1"/></svg>`,
  arrowRight: `<svg class="icon icon-sm" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 8h9M9 4.5 12.5 8 9 11.5"/></svg>`,
};

const RULE_TECH_BASIS: Record<string, { zh: string; en: string }> = {
  prefix_cluster_bundle: {
    zh: '扫描全局 skills 目录同前缀项，合并至 ~/.gemini/config/archive/bundles/<prefix>-suite/plugin.json（不污染共享 ~/.agents，且支持 use_sleeping_skill 按需单次唤醒）',
    en: 'Clusters matching prefixes into ~/.gemini/config/archive/bundles/<prefix>-suite/plugin.json (keeps ~/.agents clean and stays recallable via use_sleeping_skill)',
  },
  workspace_affinity_scope: {
    zh: '统计近 30 天 transcript.jsonl 中 SKILL.md 读取路径分布，迁入 ~/.gemini/config/archive/skills 并写入项目 .agents/skills.json include_only',
    en: 'Computes 30d workspace read share from transcript.jsonl and scopes via <workspace>/.agents/skills.json include_only',
  },
  heavy_mcp_overhead: {
    zh: '将全局 mcp_config.json 条目暂存至 state.db mcp_registry (0600 权限 + SHA-256 双向对账) 并触发 RefreshMcpServers',
    en: 'Archives global mcp_config.json entry into state.db mcp_registry (0600 perms + SHA-256 sync) and calls RefreshMcpServers',
  },
  idle_global_archive: {
    zh: '对比 L2 历史增量归档库 (14d 激活次数 == 0)，自动保护 Claude/Cursor/Codex 跨端软链并移入 ~/.gemini/config/archive/skills',
    en: 'Checks L2 usage rollup (14d activations == 0), protects sibling-client symlinks, and moves to ~/.gemini/config/archive/skills',
  },
  verbose_skill_desc: {
    zh: '解析 SKILL.md YAML Frontmatter description 字节数（每轮固定拼入 <skills> 系统块）',
    en: 'Measures SKILL.md YAML frontmatter description byte length (injected verbatim into <skills> block every turn)',
  },
  rules_budget_guard: {
    zh: '监控 ~/.gemini/GEMINI.md 与启用插件 rules/AGENTS.md 对官方 defaultRulesBudget (20,000 tok / 单文件 24 KB) 的水位',
    en: 'Checks GEMINI.md and plugin rules/AGENTS.md against Antigravity defaultRulesBudget (20,000 tok / 24 KB per file)',
  },
  orphan_mcp_cache: {
    zh: '比对 ~/.gemini/antigravity/mcp/* 落盘工具缓存与当前已注册全局/插件 MCP 服务列表，移入 backups/<tx_id>/ 支持无损撤回',
    en: 'Diffs ~/.gemini/antigravity/mcp/* cached tool JSON folders against active global and plugin MCP declarations with reversible backup',
  },
};

type CustomCondPreset = 'idle14' | 'idle30' | 'large' | 'any';

function defaultDraftRule(): CustomAdvisorRule {
  return {
    id: '',
    name: '',
    enabled: true,
    targetKind: 'any',
    scopeFilter: 'global',
    namePattern: '',
    excludePinned: true,
    metric: 'uses_14d',
    operator: '==',
    threshold: 0,
    action: 'archive',
  };
}

function condFromDraft(r: CustomAdvisorRule): CustomCondPreset {
  if (r.metric === 'uses_14d' && r.threshold === 0) return 'idle14';
  if (r.metric === 'uses_30d' && r.threshold === 0) return 'idle30';
  if (r.metric === 'always_on_tokens' && r.threshold >= 200) return 'large';
  return 'any';
}

function applyCondToDraft(cond: CustomCondPreset, base: CustomAdvisorRule): CustomAdvisorRule {
  switch (cond) {
    case 'idle14':
      return { ...base, metric: 'uses_14d', operator: '==', threshold: 0 };
    case 'idle30':
      return { ...base, metric: 'uses_30d', operator: '==', threshold: 0 };
    case 'large':
      return { ...base, metric: 'always_on_tokens', operator: '>=', threshold: 250 };
    default:
      return { ...base, metric: 'always_on_tokens', operator: '>=', threshold: 0 };
  }
}

let state: HygieneSnapshot | null = null;
let activeTab: ViewTab = 'radar';
let itemFilter: ItemFilter = 'unpinned';
let showTechDetails = false;
let isScanningAnim = false;
let scanAnimKey = 0;
let noBlipDelay = false;

let detectedHostLocale = (navigator.language || 'en').toLowerCase();
let lang: Lang = detectedHostLocale.startsWith('zh') ? 'zh' : 'en';
let toastTimer: number | null = null;

let inspectedItem: ItemInspection | null = null;
let inspectShowFullFile = false;
let scopingAssetKey: string | null = null;
let saveProfileModalOpen = false;

let promptQuery = '';
let promptSearchHits: PromptSearchHit[] | null = null;
const openSections = new Set<string>(['rule:global-gemini']);

let ruleTestOutput: CustomRuleTestResult | null = null;
let draftRule: CustomAdvisorRule = defaultDraftRule();

const app = new App({ name: 'Context Hygiene', version: '1.1.0' }, {});
const t = (zh: string, en: string) => (lang === 'zh' ? zh : en);

function resolveEffectiveLang(cfgLocale?: string): Lang {
  if (cfgLocale === 'zh') return 'zh';
  if (cfgLocale === 'en') return 'en';
  return detectedHostLocale.startsWith('zh') ? 'zh' : 'en';
}

function applyLang(nextLang: Lang) {
  if (lang !== nextLang) {
    lang = nextLang;
    document.documentElement.lang = lang === 'zh' ? 'zh-CN' : 'en';
  }
}

function esc(s: unknown): string {
  return String(s ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function approxWordsZh(tok: number): string {
  if (tok <= 0) return '0 字';
  const w = Math.max(20, Math.round((tok * 1.5) / 50) * 50);
  return `约 ${w.toLocaleString()} 字`;
}

function approxWordsEn(tok: number): string {
  if (tok <= 0) return '0 words';
  const w = Math.max(15, Math.round((tok * 0.75) / 10) * 10);
  return `~${w.toLocaleString()} words`;
}

function fmtSizeHuman(tok: number): string {
  const base = lang === 'zh' ? approxWordsZh(tok) : approxWordsEn(tok);
  return showTechDetails ? `${base} (${tok} tok)` : base;
}

function fmtAgo(unixSec: number): string {
  if (!unixSec) return '—';
  const diff = Math.max(0, Math.floor(Date.now() / 1000 - unixSec));
  if (diff < 60) return t('刚刚', 'just now');
  if (diff < 3600) return t(`${Math.floor(diff / 60)} 分钟前`, `${Math.floor(diff / 60)}m ago`);
  if (diff < 86400) return t(`${(diff / 3600).toFixed(1)} 小时前`, `${(diff / 3600).toFixed(1)}h ago`);
  return t(`${Math.floor(diff / 86400)} 天前`, `${Math.floor(diff / 86400)}d ago`);
}

function showToast(msg: string) {
  const root = document.getElementById('toast-root');
  if (!root) return;
  root.innerHTML = msg ? `<div class="toast">${esc(msg)}</div>` : '';
  if (toastTimer) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    root.innerHTML = '';
  }, 2800);
}

async function callBackend<T>(toolName: string, args: Record<string, unknown> = {}): Promise<T | null> {
  try {
    const res = await app.callServerTool({ name: toolName, arguments: args });
    if (res?.isError) {
      const txt = (res.content?.[0] as { text?: string } | undefined)?.text || 'Operation failed';
      showToast(txt);
      return null;
    }
    return (res?.structuredContent as T) ?? null;
  } catch (err) {
    showToast(String(err));
    return null;
  }
}

async function openFileInSidePane(filePath: string) {
  if (!filePath) return;
  const uri = filePath.startsWith('file://') ? filePath : 'file://' + filePath;
  try {
    const res = (await (app as unknown as {
      request: (req: unknown, schema?: unknown) => Promise<{ isError?: boolean }>;
    }).request({
      method: 'com.google.antigravity/toggle-aux-pane',
      params: { tabType: 'fileView', uri },
    })) as { isError?: boolean } | undefined;
    if (res?.isError) {
      await navigator.clipboard?.writeText(filePath);
      showToast(t(`已复制文件路径：${filePath}`, `Copied path: ${filePath}`));
    }
  } catch {
    await navigator.clipboard?.writeText(filePath);
    showToast(t(`已复制文件路径：${filePath}`, `Copied path: ${filePath}`));
  }
}

async function executeRecommendationAction(recIdx: number, actIdx: number) {
  if (!state) return;
  const rec = state.recommendations[recIdx];
  const act = rec?.actions?.[actIdx];
  if (!act) return;
  if (act.type === 'open_file' && act.filePath) {
    await openFileInSidePane(act.filePath);
    return;
  }
  const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
    type: act.type,
    assetKeys: act.assetKeys,
    targetWorkspace: act.targetWorkspace || '',
    bundleName: act.bundleName || '',
  });
  if (snap) {
    state = snap;
    render();
    showToast(t('已完成整理（新开对话即生效，随时可在记录中撤回）', 'Done (applies to new chats; Undo available anytime)'));
  }
}

async function refreshDashboard(withAnim = false) {
  if (withAnim) {
    isScanningAnim = true;
    scanAnimKey++;
    render();
  }
  const snap = await callBackend<HygieneSnapshot>('app_get_snapshot', {});
  isScanningAnim = false;
  if (snap) {
    state = snap;
    applyLang(resolveEffectiveLang(snap.policy?.locale));
    render();
    if (withAnim) showToast(t('已完成上下文扫描', 'Context scan refreshed'));
  }
}

function recIcon(cat: string): string {
  switch (cat) {
    case 'bundle':
      return ICON.layers;
    case 'scope':
      return ICON.folder;
    case 'trim':
      return ICON.fileText;
    case 'custom':
      return ICON.sliders;
    default:
      return ICON.archive;
  }
}

// =========================================================================
// TAB 1: WATCHDOG-STYLE RADAR HERO STAGE (Visual, Alive, 1-Click Action)
// =========================================================================
function renderRadarHomeTab(s: HygieneSnapshot): string {
  const m = s.metrics;
  const totalUser = Math.max(1, m.alwaysOnUserTokens);
  const savePct = m.alwaysOnUserTokens > 0 ? Math.round((m.optimizableTokens * 100) / totalUser) : 0;
  const rulesPct = (m.rulesTokens * 100) / Math.max(1, m.rulesBudgetLimit);
  const autoArmed = s.policy.sessionNoticeMode === 'auto';
  const isClean = m.unpinnedGlobalCount === 0 && m.optimizableTokens === 0;

  const recs = s.recommendations || [];
  const bundleRec = recs.find((r) => r.category === 'bundle');
  const idleRec = recs.find((r) => r.category === 'archive');
  const scopeRec = recs.find((r) => r.category === 'scope');
  const otherRec = recs.find((r) => r.category === 'custom' || r.category === 'trim');
  const orphanCount = (s.assets || []).filter((a) => a.scope === 'orphan').length;

  const bundleCount = bundleRec ? bundleRec.affectedKeys.length : 0;
  const otherIdleCount = Math.max(0, m.unpinnedGlobalCount - bundleCount);

  const d = (ms: number) => (noBlipDelay ? 0 : ms);

  // 5 Radar Blip Signals popping sequentially around the 286x266 scope (counts sum cleanly without double-counting!)
  const blips: Array<{
    label: string;
    tone: 'ok' | 'warn' | 'crit';
    xPct: number;
    yPct: number;
    delayMs: number;
    targetTab: ViewTab;
    filter?: ItemFilter;
  }> = [
    {
      label: bundleRec
        ? t(`可合并系列 (${bundleCount}项)`, `Groupable Set (${bundleCount})`)
        : t('同系列已归组', 'Suites Clean'),
      tone: bundleRec ? 'warn' : 'ok',
      xPct: 50,
      yPct: 11,
      delayMs: d(120),
      targetTab: 'extensions',
      filter: 'unpinned',
    },
    {
      label:
        otherIdleCount > 0
          ? bundleCount > 0
            ? t(`其他闲置 (${otherIdleCount}项)`, `Other Idle (${otherIdleCount})`)
            : t(`闲置扩展 (${otherIdleCount}项)`, `Idle Extra (${otherIdleCount})`)
          : m.unpinnedGlobalCount > 0
          ? t(`待整理 (${m.unpinnedGlobalCount}项)`, `To Tidy (${m.unpinnedGlobalCount})`)
          : t('无闲置累赘', 'Zero Idle Bloat'),
      tone: otherIdleCount > 0 || m.unpinnedGlobalCount > 0 ? 'warn' : 'ok',
      xPct: 84,
      yPct: 37,
      delayMs: d(320),
      targetTab: 'extensions',
      filter: 'unpinned',
    },
    {
      label: autoArmed
        ? s.policy.autoArchiveIdleDays === 0
          ? t('每次新聊即净', 'Clean Every Chat')
          : t(`自动休眠 (${s.policy.autoArchiveIdleDays}天)`, `Auto-Sleep (${s.policy.autoArchiveIdleDays}d)`)
        : t('防复胖待开启', 'Auto-Sleep Off'),
      tone: autoArmed ? 'ok' : m.unpinnedGlobalCount > 0 ? 'warn' : 'ok',
      xPct: 76,
      yPct: 81,
      delayMs: d(520),
      targetTab: 'advanced',
    },
    {
      label: rulesPct >= 70 ? t(`规则偏满 (${rulesPct.toFixed(0)}%)`, `Rules ${rulesPct.toFixed(0)}%`) : t('规则容量健康', 'Rules Healthy'),
      tone: rulesPct >= 70 ? 'warn' : 'ok',
      xPct: 24,
      yPct: 81,
      delayMs: d(720),
      targetTab: 'prompt',
    },
    {
      label: t(`常用核心 (${m.allowlistedCount}项)`, `Essentials (${m.allowlistedCount})`),
      tone: 'ok',
      xPct: 16,
      yPct: 37,
      delayMs: d(920),
      targetTab: 'extensions',
      filter: 'baseline',
    },
  ];

  // Build concise plain-language findings (max 3 single-line rows; 1-click rows execute directly!)
  const findings: Array<{
    tone: 'ok' | 'warn' | 'crit';
    title: string;
    why: string;
    actionHint: string;
    recIdx?: number;
    enableAutoGuard?: boolean;
    targetTab?: ViewTab;
    filter?: ItemFilter;
  }> = [];

  if (bundleRec) {
    const bPct = Math.max(1, Math.round((bundleRec.estimatedSave * 100) / totalUser));
    findings.push({
      tone: 'warn',
      title: lang === 'zh' ? bundleRec.titleZh : bundleRec.titleEn,
      why: t(`占 ${bPct}% 额外空间，可整组收起`, `${bPct}% of extra load`),
      actionHint: t('一键合并', '1-click group'),
      recIdx: recs.indexOf(bundleRec),
    });
  }
  if (scopeRec && findings.length < 3) {
    findings.push({
      tone: 'warn',
      title: lang === 'zh' ? scopeRec.titleZh : scopeRec.titleEn,
      why: t('改为项目专用后其他聊天不再带它', 'Zero cost outside that project'),
      actionHint: t('一键限定', '1-click scope'),
      recIdx: recs.indexOf(scopeRec),
    });
  }
  if (idleRec && findings.length < 3) {
    findings.push({
      tone: 'warn',
      title: lang === 'zh' ? idleRec.titleZh : idleRec.titleEn,
      why: t('每次新聊都白带说明，随时可恢复', 'Loads every chat · reversible'),
      actionHint: t('一键收起', '1-click off'),
      recIdx: recs.indexOf(idleRec),
    });
  }
  if (!autoArmed && findings.length < 3) {
    findings.push({
      tone: m.unpinnedGlobalCount > 0 ? 'warn' : 'ok',
      title: t('尚未开启「闲置扩展自动休眠」守护', 'Auto-sleep for idle extensions is off'),
      why: t('满 14 天未用的临时扩展自动收起', 'Tidies temporary items after 14d'),
      actionHint: t('一键开启', '1-click on'),
      enableAutoGuard: true,
    });
  }
  if (otherRec && findings.length < 3) {
    findings.push({
      tone: 'warn',
      title: lang === 'zh' ? otherRec.titleZh : otherRec.titleEn,
      why: '',
      actionHint: t('去查看 →', 'Review →'),
      targetTab: 'extensions',
      filter: 'unpinned',
    });
  }
  if (findings.length === 0 || (isClean && autoArmed && !otherRec)) {
    findings.length = 0;
    findings.push({
      tone: 'ok',
      title: t(`仅保留 ${m.allowlistedCount} 项日常核心工具与个人规则`, `Only ${m.allowlistedCount} everyday essentials and rules load by default`),
      why: t('新对话没有多余累赘，AI 注意力更集中', 'New chats start clean with zero extra distractions'),
      actionHint: t('查看原文 →', 'Inspect →'),
      targetTab: 'prompt',
    });
    findings.push({
      tone: 'ok',
      title:
        s.policy.autoArchiveIdleDays === 0
          ? t('严格新对话净化运行中（每次新开对话自动收起临时项，支持单次按需唤醒）', 'Strict new-chat clean active (parks temporary items each chat; recallable on demand)')
          : t(`防复胖守护运行中（闲置满 ${s.policy.autoArchiveIdleDays} 天自动休眠，支持单次按需唤醒）`, `Auto-sleep active (tidies items unused for ${s.policy.autoArchiveIdleDays}d; recallable on demand)`),
      why: '',
      actionHint: t('细项设置 →', 'Settings →'),
      targetTab: 'advanced',
    });
  }

  const totalItemsScanned = (s.assets || []).length;
  const verdictTitle = isClean
    ? t('当前新对话轻装满血，没有多余扩展拖累', 'New Chats Start Light & Clean — Zero Extra Bloat')
    : t(
        `雷达扫出 ${m.unpinnedGlobalCount} 个「白占新对话空间」的扩展（可减负 ${savePct}%）`,
        `Radar Found ${m.unpinnedGlobalCount} Idle Extensions Weighing Down Chats (-${savePct}%)`
      );

  const verdictSub = isClean
    ? t(
        `每次新开聊天仅附带${fmtSizeHuman(m.baselineTargetTokens)}核心配置 · 已收起 ${m.archivedCount + m.workspaceScopedCount} 项（聊天中提到即可单次按需唤醒，无需手动开关）`,
        `Only ${fmtSizeHuman(m.baselineTargetTokens)} of essentials load per chat · ${m.archivedCount + m.workspaceScopedCount} sleeping items recallable on demand without toggling`
      )
    : t(
        '智能识别近期常用、单项目专用与闲置项：一键分流瘦身并开启防复胖（已收起技能在对话中提到即可单次按需唤醒，随时可撤回）。',
        'Smart 4-way triage keeps active tools, scopes project-only skills, and puts idle items to sleep (still recallable on demand per turn; Undo anytime).'
      );

  const beamColor = isClean ? '#10b981' : '#f59e0b';

  return `
    <section class="radar-hero ${isScanningAnim ? 'is-scanning' : ''}" data-scan-key="${scanAnimKey}">
      <div class="radar-stage">
        <svg class="radar-svg" viewBox="0 0 240 240" aria-hidden="true">
          <defs>
            <linearGradient id="hygieneBeamGrad" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stop-color="${beamColor}" stop-opacity="0.34"/>
              <stop offset="65%" stop-color="${beamColor}" stop-opacity="0.06"/>
              <stop offset="100%" stop-color="${beamColor}" stop-opacity="0"/>
            </linearGradient>
          </defs>
          <circle cx="120" cy="120" r="106" fill="none" stroke="var(--radar-ring)" stroke-width="1"/>
          <circle cx="120" cy="120" r="74" fill="none" stroke="var(--radar-ring)" stroke-width="1" stroke-dasharray="3 3"/>
          <circle cx="120" cy="120" r="42" fill="none" stroke="var(--radar-ring)" stroke-width="1"/>
          <line x1="14" y1="120" x2="226" y2="120" stroke="var(--radar-ring)" stroke-width="1"/>
          <line x1="120" y1="14" x2="120" y2="226" stroke="var(--radar-ring)" stroke-width="1"/>
          <g class="radar-beam">
            <path d="M120,120 L120,14 A106,106 0 0,1 212,67 Z" fill="url(#hygieneBeamGrad)"/>
            <line x1="120" y1="120" x2="120" y2="14" stroke="${beamColor}" stroke-width="1.6" stroke-opacity="0.78"/>
          </g>
        </svg>

        <button type="button" class="radar-core-btn" id="btn-radar-rescan" title="${t('点击重新扫描', 'Click to rescan')}">
          ${ICON.brand}
          <span class="radar-core-txt">${t('重扫', 'Scan')}</span>
        </button>

        ${blips
          .map(
            (b) => `
          <button
            type="button"
            class="blip-node tone-${b.tone}"
            style="left:${b.xPct}%;top:${b.yPct}%;animation-delay:${b.delayMs}ms"
            data-jump-tab="${b.targetTab}"
            ${b.filter ? `data-jump-filter="${b.filter}"` : ''}
          >
            <span class="blip-dot ${b.tone}"></span>
            <span>${esc(b.label)}</span>
          </button>`
          )
          .join('')}
      </div>

      <div class="radar-summary">
        <div>
          <div class="verdict-kicker">
            <span>${t('CONTEXT HYGIENE 新对话负重雷达', 'CONTEXT HYGIENE STARTUP RADAR')}</span>
            <span>·</span>
            <span class="tabular">${totalItemsScanned} ${t('项本机组件已核对', 'components checked')}</span>
          </div>
          <div class="verdict-title">${esc(verdictTitle)}</div>
          <div class="verdict-sub">${esc(verdictSub)}</div>
        </div>

        <div class="finding-stack">
          ${findings
            .slice(0, 3)
            .map((f) => {
              const attrs =
                f.recIdx !== undefined && f.recIdx >= 0
                  ? `data-rec-idx="${f.recIdx}" data-act-idx="0"`
                  : f.enableAutoGuard
                  ? `data-enable-autoguard="1"`
                  : `data-jump-tab="${f.targetTab || 'extensions'}" ${f.filter ? `data-jump-filter="${f.filter}"` : ''}`;
              return `
                <div class="finding-item is-${f.tone}" ${attrs}>
                  <div class="finding-left">
                    <span class="status-dot ${f.tone}"></span>
                    <div>
                      <span class="finding-main">${esc(f.title)}</span>
                      ${f.why ? `<span class="finding-why">— ${esc(f.why)}</span>` : ''}
                    </div>
                  </div>
                  <span class="finding-tag">${esc(f.actionHint)}</span>
                </div>`;
            })
            .join('')}
        </div>

        <div class="cta-bar">
          ${
            !isClean || !autoArmed
              ? `<button type="button" class="primary-btn" id="btn-oneclick-smart">
                  ${ICON.shieldBolt}
                  <span>${
                    !isClean
                      ? t(`一键瘦身并开启防复胖 (省 ${savePct}%)`, `1-Click Clean & Auto-Guard (-${savePct}%)`)
                      : t('一键开启自动防复胖守护', '1-Click Enable Auto-Tidy Guard')
                  }</span>
                </button>`
              : `<button type="button" class="success-btn" data-jump-tab="extensions" data-jump-filter="archived">
                  ${ICON.check}
                  <span>${t('已轻装并开启防复胖守护', 'Clean & Auto-Tidy Active')}</span>
                </button>`
          }
          ${
            m.unpinnedGlobalCount > 0
              ? `<button type="button" class="action-btn" data-jump-tab="extensions" data-jump-filter="unpinned">
                  ${ICON.layers}
                  <span>${t(`去逐项挑选 (${m.unpinnedGlobalCount})`, `Pick Manually (${m.unpinnedGlobalCount})`)}</span>
                </button>`
              : orphanCount > 0
              ? `<button type="button" class="action-btn" id="btn-quick-clean-orphans">
                  <span>${t(`清理 ${orphanCount} 处旧卸载残留`, `Clean ${orphanCount} Leftovers`)}</span>
                </button>`
              : ''
          }
          <button type="button" class="ghost-btn" data-jump-tab="advanced" style="height:32px">
            <span>${t('高级细项设置', 'Detailed Settings')}</span>
            ${ICON.arrowRight}
          </button>
        </div>
      </div>
    </section>

    <section class="mini-vitals">
      <div class="vital-card" data-jump-tab="extensions" data-jump-filter="unpinned">
        <div>
          <div class="vital-label">${t('每次新对话额外附带', 'Extra Startup Context')}</div>
          <div class="vital-desc">${
            isClean
              ? t('仅带日常核心配置，无多余负担', 'Only essentials loaded per chat')
              : t(`其中${fmtSizeHuman(m.optimizableTokens)}来自近期未用项`, `${fmtSizeHuman(m.optimizableTokens)} from unused items`)
          }</div>
        </div>
        <div class="vital-val ${isClean ? 'tone-ok' : 'tone-warn'}">${
          isClean ? t('清爽', 'Clean') : `-${savePct}%`
        }</div>
      </div>
      <div class="vital-card" data-jump-tab="advanced">
        <div>
          <div class="vital-label">${t('长期防复胖自动休眠', 'Auto-Sleep Unused Items')}</div>
          <div class="vital-desc">${
            autoArmed
              ? s.policy.autoArchiveIdleDays === 0
                ? t('每次新开对话自动剥离非标星临时项', 'Strips temporary items on every new chat')
                : t(`闲置满 ${s.policy.autoArchiveIdleDays} 天自动收起临时扩展`, `Auto-sleeps items unused for ${s.policy.autoArchiveIdleDays}d`)
              : t('防止以后随手装的工具越积越多', 'Warns when idle tools pile up')
          }</div>
        </div>
        <div class="vital-val ${autoArmed ? 'tone-ok' : ''}">${
          autoArmed ? t('已守护', 'Active') : s.policy.sessionNoticeMode === 'off' ? t('已关闭', 'Off') : t('仅提醒', 'Alert Only')
        }</div>
      </div>
      <div class="vital-card" data-jump-tab="prompt">
        <div>
          <div class="vital-label">${t('个人规则容量与原文', 'Rules Capacity & Raw Text')}</div>
          <div class="vital-desc">${t('点击查看每次后台发给 AI 的全部文字', 'Click to inspect exact text sent to AI')}</div>
        </div>
        <div class="vital-val ${rulesPct >= 70 ? 'tone-warn' : 'tone-ok'}">${rulesPct.toFixed(1)}%</div>
      </div>
    </section>
  `;
}

// =========================================================================
// TAB 2: EXTENSIONS CLEANUP & PROJECT SCOPING (Grouped Action Cards + List)
// =========================================================================
function isActionableAssetUI(a: Asset): boolean {
  if (a.builtin || a.parentPlugin) return false;
  if (a.kind === 'skill' || a.kind === 'mcp') return true;
  if (a.kind === 'plugin' && a.managedBundle) return true;
  return false;
}

function renderExtensionsTab(s: HygieneSnapshot): string {
  const m = s.metrics;
  const totalUser = Math.max(1, m.alwaysOnUserTokens);
  const keepPct = Math.min(100, Math.round((m.baselineTargetTokens * 100) / totalUser));
  const optPct = Math.max(0, 100 - keepPct);

  const all = s.assets || [];
  const counts = {
    unpinned: all.filter((a) => isActionableAssetUI(a) && a.enabled && !a.allowlisted).length,
    baseline: all.filter((a) => !a.builtin && a.enabled && (a.allowlisted || !isActionableAssetUI(a))).length,
    archived: all.filter((a) => !a.builtin && !a.enabled && a.scope !== 'orphan').length,
    builtin: all.filter((a) => a.builtin).length,
  };

  const filtered = all.filter((a) => {
    if (itemFilter === 'unpinned') return isActionableAssetUI(a) && a.enabled && !a.allowlisted;
    if (itemFilter === 'baseline') return !a.builtin && a.enabled && (a.allowlisted || !isActionableAssetUI(a));
    if (itemFilter === 'archived') return !a.builtin && !a.enabled && a.scope !== 'orphan';
    return a.builtin;
  });

  const activeProf = s.activeProfileId || 'baseline';
  const profileOpts = (s.profiles || [])
    .map((p) => {
      const label = p.id === 'baseline' ? t('预设：日常精简模式', 'Preset: Everyday Clean') : lang === 'zh' ? p.nameZh : p.nameEn;
      const sel = p.id === activeProf ? 'selected' : '';
      return `<option value="${esc(p.id)}" ${sel}>${esc(label)}</option>`;
    })
    .join('');

  // Render ALL recommendation categories (bundle, scope, archive, trim, custom, cleanup) so zero hits are ever hidden!
  const visibleRecs = (s.recommendations || []).filter((r) => {
    if (itemFilter === 'unpinned') return true;
    if (itemFilter === 'archived') return r.category === 'cleanup';
    return false;
  });

  const recsHTML =
    visibleRecs.length > 0
      ? `<div class="rule-list">
          ${visibleRecs
            .map((r) => {
              const origIdx = s.recommendations.indexOf(r);
              const evidence = lang === 'zh' ? r.evidenceZh : r.evidenceEn;
              const btns = (r.actions || [])
                .map((act, aIdx) => {
                  const cls = act.primary ? 'primary-btn' : 'ghost-btn';
                  const style = act.primary ? 'height:30px;padding:0 13px;' : '';
                  return `<button type="button" class="${cls}" style="${style}" data-rec-idx="${origIdx}" data-act-idx="${aIdx}">${esc(
                    lang === 'zh' ? act.labelZh : act.labelEn
                  )}</button>`;
                })
                .join('');
              return `
                <div class="rule-card ${r.category === 'cleanup' ? '' : 'is-warn'}">
                  <div class="rule-top">
                    <div class="rule-info">
                      <div class="rule-icon-box">${recIcon(r.category)}</div>
                      <div>
                        <div class="rule-title-row">
                          <span class="rule-title">${esc(lang === 'zh' ? r.titleZh : r.titleEn)}</span>
                          ${
                            r.estimatedSave > 0
                              ? `<span class="badge badge-warn">${t(`每次少带${fmtSizeHuman(r.estimatedSave)}`, `-${fmtSizeHuman(r.estimatedSave)}/chat`)}</span>`
                              : ''
                          }
                        </div>
                        <div class="rule-desc">${esc(lang === 'zh' ? r.reasonZh : r.reasonEn)}</div>
                        ${
                          evidence
                            ? `<div style="font-size:11.5px;color:var(--fg-muted);margin-top:3px;">${esc(evidence)}</div>`
                            : ''
                        }
                      </div>
                    </div>
                    <div style="display:flex;gap:7px;flex-wrap:wrap;align-items:center;">
                      ${btns}
                    </div>
                  </div>
                </div>`;
            })
            .join('')}
         </div>`
      : '';

  const saveModal = saveProfileModalOpen
    ? `
      <div class="panel">
        <div class="panel-title">${t('保存当前开启组合为新工作模式', 'Save Active Extensions as a Mode')}</div>
        <div class="form-grid" style="margin-top:8px;">
          <div class="field">
            <label class="field-label">${t('模式名称', 'Mode Name')}</label>
            <input type="text" id="inp-prof-zh" placeholder="${t('如：飞书办公模式', 'e.g. Feishu Docs Mode')}" />
          </div>
          <div class="field" style="flex-direction:row;align-items:flex-end;gap:6px;">
            <button type="button" class="primary-btn" style="height:30px" id="btn-confirm-save-prof">${t('保存', 'Save')}</button>
            <button type="button" class="ghost-btn" id="btn-cancel-save-prof">${t('取消', 'Cancel')}</button>
          </div>
        </div>
      </div>`
    : '';

  return `
    <div class="legend-strip">
      <div style="flex:1 1 280px;display:flex;flex-direction:column;gap:6px;">
        <span>${t(
          '标为「常用」的项永久保留；「暂时收起」的技能平时 0 占用，但你在对话里需要用时 AI 可自动按需单次唤醒（无需来回开关），也可指定仅在某项目文件夹内生效。',
          'Pinned Essentials stay active everywhere; sleeping skills take 0 startup space yet can be recalled on demand by AI for a single turn without flipping switches.'
        )}</span>
        <div class="bar-track">
          <div style="width:${keepPct}%;background:var(--ok);height:100%;"></div>
          <div style="width:${optPct}%;background:var(--warn);height:100%;"></div>
        </div>
      </div>
      <div class="legend-items">
        <span class="legend-item"><span class="swatch warm"></span>${t(`日常保留 (${fmtSizeHuman(m.baselineTargetTokens)})`, `Essentials (${fmtSizeHuman(m.baselineTargetTokens)})`)}</span>
        <span class="legend-item"><span class="swatch cold"></span>${t(`可收起临时项 (${fmtSizeHuman(m.optimizableTokens)})`, `Temporary (${fmtSizeHuman(m.optimizableTokens)})`)}</span>
      </div>
    </div>

    ${saveModal}
    ${recsHTML}

    <div class="section-bar">
      <div class="segmented">
        <button type="button" class="seg-item ${itemFilter === 'unpinned' ? 'active' : ''}" data-filter="unpinned">${t('临时 / 待整理', 'Temporary')} (${counts.unpinned})</button>
        <button type="button" class="seg-item ${itemFilter === 'baseline' ? 'active' : ''}" data-filter="baseline">${t('日常常用', 'Essentials')} (${counts.baseline})</button>
        <button type="button" class="seg-item ${itemFilter === 'archived' ? 'active' : ''}" data-filter="archived">${t('已收起 / 项目专用', 'Sleeping / Scoped')} (${counts.archived})</button>
        <button type="button" class="seg-item ${itemFilter === 'builtin' ? 'active' : ''}" data-filter="builtin">${t('系统自带', 'Built-in')} (${counts.builtin})</button>
      </div>
      <div style="display:flex;gap:6px;align-items:center;">
        <select id="sel-profile">
          ${profileOpts}
          <option value="__save_new__">${t('+ 存为新工作模式', '+ Save Current as Mode')}</option>
        </select>
        ${
          activeProf !== 'baseline'
            ? `<button type="button" class="icon-btn" id="btn-del-profile" data-prof-id="${esc(activeProf)}" title="${t('删除当前自定义模式', 'Delete current mode')}">${ICON.trash}</button>`
            : ''
        }
      </div>
    </div>

    ${
      filtered.length === 0
        ? `<div class="panel empty-state">${t('当前分类下没有项目，非常清爽。', 'Nothing in this category — nice and clean.')}</div>`
        : `<div class="rule-list">${filtered.map((a) => renderAssetCard(a, s.workspaces || [])).join('')}</div>`
    }
  `;
}

function renderAssetCard(a: Asset, workspaces: WorkspaceInfo[]): string {
  const isInspected = inspectedItem && inspectedItem.key === a.key;
  const isScoping = scopingAssetKey === a.key;

  const displayName = lang === 'zh' && a.nameZh ? a.nameZh : a.name;
  const displayDesc = lang === 'zh' && a.descriptionZh ? a.descriptionZh : a.description;

  const kindLabel =
    a.kind === 'plugin' && a.managedBundle
      ? t('合并开关组', 'Combined Suite')
      : a.kind === 'plugin'
      ? t('已装插件', 'Plugin')
      : a.kind === 'mcp'
      ? t('外部服务', 'External Tool')
      : a.kind === 'rule'
      ? t('个人规则', 'Custom Rules')
      : t('技能', 'Skill');

  let usageBadge = '';
  if (a.scope === 'orphan') {
    usageBadge = `<span class="badge">${t('旧卸载残留', 'Leftover Cache')}</span>`;
  } else if (!a.builtin && a.kind !== 'rule' && a.kind !== 'plugin') {
    usageBadge =
      a.uses30d === 0
        ? `<span class="badge badge-warn">${t('近 30 天未用', 'Unused 30d')}</span>`
        : a.uses14d === 0
        ? `<span class="badge">${t(`近两周未用 (30天${a.uses30d}次)`, `Idle 2w (${a.uses30d}x in 30d)`)}</span>`
        : `<span class="badge badge-ok">${t(`近两周用过 ${a.uses14d} 次`, `Used ${a.uses14d}x (2w)`)}</span>`;
  } else if (a.kind === 'plugin' && !a.managedBundle) {
    usageBadge = `<span class="badge">${t('在软件插件页管理', 'Managed in Plugins UI')}</span>`;
  }

  let controls = '';
  if (!a.builtin) {
    if (a.scope === 'orphan') {
      controls = `<button type="button" class="ghost-btn" data-clean-orphan="${esc(a.key)}">${t('清理旧残留', 'Clean')}</button>`;
    } else if (a.kind === 'rule') {
      controls = `<button type="button" class="ghost-btn" data-open-file="${esc(a.path)}">${ICON.external}<span>${t('编辑规则', 'Edit Rules')}</span></button>`;
    } else if (a.kind === 'plugin' && !a.managedBundle) {
      controls = '';
    } else if (a.kind === 'plugin' && a.managedBundle) {
      if (a.enabled) {
        controls = `
          <button type="button" class="ghost-btn" data-pin-key="${esc(a.key)}" data-pin-val="${a.allowlisted ? '0' : '1'}">
            ${ICON.pin}<span>${a.allowlisted ? t('取消常用', 'Unpin') : t('设为常用', 'Pin Essential')}</span>
          </button>
          <button type="button" class="ghost-btn" data-unbundle-key="${esc(a.key)}">${t('拆回单条', 'Unbundle')}</button>
          <button type="button" class="action-btn" style="height:27px;padding:0 11px" data-archive-key="${esc(a.key)}">${t('暂时收起', 'Turn Off')}</button>
        `;
      } else {
        controls = `
          <button type="button" class="ghost-btn" data-unbundle-key="${esc(a.key)}">${t('拆回单条', 'Unbundle')}</button>
          <button type="button" class="primary-btn" style="height:27px;padding:0 12px" data-restore-key="${esc(a.key)}">${t('整组开启', 'Turn Group On')}</button>
        `;
      }
    } else if (a.scope === 'workspace' && !a.enabled) {
      controls = `
        <button type="button" class="ghost-btn" data-open-scope="${esc(a.key)}">${t('更换项目', 'Change Project')}</button>
        <button type="button" class="action-btn" style="height:27px;padding:0 11px" data-restore-key="${esc(a.key)}">${t('改为全局开启', 'Enable Everywhere')}</button>
      `;
    } else if (a.enabled) {
      controls = `
        <button type="button" class="ghost-btn" data-pin-key="${esc(a.key)}" data-pin-val="${a.allowlisted ? '0' : '1'}">
          ${ICON.pin}<span>${a.allowlisted ? t('取消常用', 'Unpin') : t('设为常用', 'Pin Essential')}</span>
        </button>
        ${
          a.kind === 'skill' && !a.parentPlugin
            ? `<button type="button" class="ghost-btn" data-open-scope="${esc(a.key)}">${t('只给某项目用', 'Project-Only')}</button>`
            : ''
        }
        <button type="button" class="action-btn" style="height:27px;padding:0 11px" data-archive-key="${esc(a.key)}">${t('暂时收起', 'Turn Off')}</button>
      `;
    } else {
      controls = `<button type="button" class="action-btn" style="height:27px;padding:0 11px" data-restore-key="${esc(a.key)}">${t('重新开启', 'Turn On')}</button>`;
    }
  }

  const scopeDrawer = isScoping
    ? `
      <div class="inline-drawer">
        <div style="font-size:12px;font-weight:500;">${t('指定项目文件夹（仅在打开该项目时自动生效，其他日常聊天零打扰）：', 'Select project folder (loads automatically only inside this project):')}</div>
        <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center;">
          ${
            workspaces.length > 0
              ? `<select id="sel-scope-ws-${esc(a.id)}">
                  ${workspaces.map((w) => `<option value="${esc(w.path)}">${esc(w.name)} (${esc(w.path)})</option>`).join('')}
                 </select>`
              : ''
          }
          <input type="text" id="inp-scope-ws-custom-${esc(a.id)}" placeholder="${t('或粘贴项目文件夹路径...', 'Or paste project folder path...')}" style="flex:1 1 180px;" />
          <button type="button" class="primary-btn" style="height:28px;padding:0 12px" data-confirm-scope="${esc(a.key)}" data-scope-id="${esc(a.id)}">${t('确定', 'Apply')}</button>
          <button type="button" class="ghost-btn" data-cancel-scope="1">${t('取消', 'Cancel')}</button>
        </div>
      </div>`
    : '';

  const hasDistinctFull = Boolean(
    isInspected && inspectedItem?.fullText && inspectedItem.fullText !== inspectedItem.injectedText
  );
  const shownPreviewText =
    isInspected && inspectedItem
      ? inspectShowFullFile && inspectedItem.fullText
        ? inspectedItem.fullText
        : inspectedItem.injectedText || inspectedItem.fullText || ''
      : '';

  const inspectDrawer =
    isInspected && inspectedItem
      ? `
      <div class="inline-drawer">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;">
          <div style="display:flex;flex-direction:column;gap:2px;">
            <span style="font-size:11.5px;font-weight:600;color:var(--fg-secondary);">${
              inspectShowFullFile
                ? t('完整本地文件内容（仅在 AI 按需调用该功能时读取）：', 'Full local file content (read on demand only when invoked):')
                : t('每次新开对话默认发给 AI 的简介行：', 'Summary sent to AI at the start of every new chat:')
            }</span>
            <span style="font-size:11px;color:var(--fg-muted);font-family:var(--font-mono);">${esc(inspectedItem.path)}</span>
          </div>
          <div style="display:flex;gap:6px;align-items:center;">
            ${
              hasDistinctFull
                ? `<button type="button" class="ghost-btn" id="btn-toggle-fullfile">${
                    inspectShowFullFile ? t('只看默认注入行', 'Show Injected Summary') : t('查看完整文件', 'View Full File')
                  }</button>`
                : ''
            }
            <button type="button" class="ghost-btn" data-open-file="${esc(inspectedItem.path)}">${ICON.external}<span>${t('在侧栏打开文件', 'Open File')}</span></button>
          </div>
        </div>
        <pre class="code-block">${esc(shownPreviewText)}</pre>
      </div>`
      : '';

  return `
    <div class="rule-card" style="padding:12px 15px;">
      <div class="rule-top" style="align-items:center;">
        <div style="min-width:0;flex:1 1 260px;">
          <div class="rule-title-row">
            <span class="badge">${esc(kindLabel)}</span>
            <span class="rule-title">${esc(displayName)}</span>
            ${usageBadge}
            ${
              a.boundWorkspaces && a.boundWorkspaces.length > 0
                ? `<span class="badge badge-ok">${t(`仅在「${a.boundWorkspaces.map((p) => p.split('/').pop()).join(', ')}」项目生效`, `Active in: ${a.boundWorkspaces.map((p) => p.split('/').pop()).join(', ')}`)}</span>`
                : ''
            }
            ${
              a.alwaysOnTokens > 0
                ? `<span class="badge">${esc(fmtSizeHuman(a.alwaysOnTokens))}</span>`
                : ''
            }
          </div>
          ${
            displayDesc
              ? `<div style="font-size:12px;color:var(--fg-muted);margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;">${esc(displayDesc)}</div>`
              : ''
          }
        </div>
        <div style="display:flex;gap:6px;flex-wrap:wrap;align-items:center;">
          <button type="button" class="ghost-btn" data-inspect-key="${esc(a.key)}">${isInspected ? t('收起原文', 'Hide') : t('查看原文', 'Preview')}</button>
          ${controls}
        </div>
      </div>
      ${scopeDrawer}
      ${inspectDrawer}
    </div>
  `;
}

// =========================================================================
// TAB 3: WHAT AI SEES (Transparent Raw Text & Keyword Source Finder)
// =========================================================================
function renderPromptTab(s: HygieneSnapshot): string {
  const hitsHTML =
    promptSearchHits !== null
      ? `
      <section class="panel">
        <div class="panel-title">${t(`包含「${promptQuery}」的文件来源 (${promptSearchHits.length})`, `Matches for "${promptQuery}" (${promptSearchHits.length})`)}</div>
        ${
          promptSearchHits.length === 0
            ? `<div class="panel-sub">${t('当前生效的规则或扩展说明里没有搜到这个词。', 'No active rules or extension summaries contain this phrase.')}</div>`
            : `<div class="activity-list" style="margin-top:6px;">
                ${promptSearchHits
                  .map(
                    (h) => `
                  <div class="activity-row">
                    <div style="min-width:0;flex:1;">
                      <div style="font-weight:600;font-size:12px;">${esc(lang === 'zh' ? h.titleZh : h.titleEn)} <span class="badge">${t(`第 ${h.lineNum} 行`, `L${h.lineNum}`)}</span></div>
                      <div style="font-family:var(--font-mono);font-size:11.5px;color:var(--fg-secondary);margin-top:2px;">${esc(h.snippet)}</div>
                    </div>
                    ${
                      h.sourcePath
                        ? `<button type="button" class="ghost-btn" data-open-file="${esc(h.sourcePath)}">${ICON.external}<span>${t('打开文件', 'Open')}</span></button>`
                        : ''
                    }
                  </div>`
                  )
                  .join('')}
               </div>`
        }
      </section>`
      : '';

  const secsHTML = (s.promptSections || [])
    .map((sec) => {
      const open = openSections.has(sec.id);
      return `
        <div class="rule-card" style="padding:12px 15px;">
          <div style="display:flex;justify-content:space-between;align-items:center;cursor:pointer;" data-toggle-sec="${esc(sec.id)}">
            <div style="display:flex;align-items:center;gap:8px;font-weight:600;font-size:13px;">
              <span>${open ? ICON.chevronDown : ICON.chevronRight}</span>
              <span>${esc(lang === 'zh' ? sec.titleZh : sec.titleEn)}</span>
            </div>
            <span class="badge">${sec.tokens > 0 ? esc(fmtSizeHuman(sec.tokens)) : `${sec.bytes} B`}</span>
          </div>
          ${
            open
              ? `<div style="padding-top:8px;border-top:1px solid var(--border);display:flex;flex-direction:column;gap:8px;">
                  ${
                    sec.sourcePath
                      ? `<div style="display:flex;justify-content:space-between;align-items:center;">
                          <span style="font-family:var(--font-mono);font-size:11.5px;color:var(--fg-muted);">${esc(sec.sourcePath)}</span>
                          <button type="button" class="ghost-btn" data-open-file="${esc(sec.sourcePath)}">${ICON.external}<span>${t('编辑原文件', 'Edit File')}</span></button>
                         </div>`
                      : ''
                  }
                  <pre class="code-block">${esc(sec.previewText)}</pre>
                 </div>`
              : ''
          }
        </div>`;
    })
    .join('');

  return `
    <section class="panel">
      <div class="panel-head" style="margin-bottom:8px;">
        <div>
          <div class="panel-title">${t('后台默认发给 AI 的文字透视与反查', 'Inspect & Search Exact Text Sent to AI')}</div>
          <div class="panel-sub">${t('如果发现 AI 老是按某句旧习惯行事，输入关键词即可查出是哪个规则或扩展文件塞进去的。', 'Search any phrase or instruction to pinpoint which rule or skill file is injecting it.')}</div>
        </div>
      </div>
      <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap;">
        <input type="text" id="inp-prompt-search" value="${esc(promptQuery)}" placeholder="${t('输入关键词查找来源文件（如：飞书、docker、typescript）...', 'Search any keyword (e.g. lark, docker, typescript)...')}" style="flex:1 1 240px;" />
        <button type="button" class="primary-btn" style="height:30px;padding:0 14px" id="btn-prompt-search">${ICON.search}<span>${t('查找来源', 'Find Source')}</span></button>
        ${
          promptSearchHits !== null
            ? `<button type="button" class="ghost-btn" style="height:30px" id="btn-prompt-clear">${t('清除结果', 'Clear')}</button>`
            : ''
        }
      </div>
    </section>
    ${hitsHTML}
    <div class="rule-list">${secsHTML}</div>
  `;
}

// =========================================================================
// TAB 4: ADVANCED GRANULAR RULES, AUTO-SLEEP GUARD & CUSTOM BUILDER
// =========================================================================
function renderAdvancedTab(s: HygieneSnapshot): string {
  const mode = s.policy.sessionNoticeMode || 'monitor';
  const idleDays = s.policy.autoArchiveIdleDays ?? 14;
  const builtinList = s.builtinRules || [];
  const customList = s.customRules || [];
  const curCond = condFromDraft(draftRule);

  const autoGuardCard = `
    <div class="rule-card ${mode === 'auto' ? 'is-protect' : mode === 'off' ? 'is-off' : ''}">
      <div class="rule-top">
        <div class="rule-info">
          <div class="rule-icon-box">${ICON.shieldBolt}</div>
          <div>
            <div class="rule-title-row">
              <span class="rule-title">${t('长期防复胖：闲置临时扩展自动休眠', 'Auto-Sleep Long-Unused Temporary Extensions')}</span>
            </div>
            <div class="rule-desc">${t('防止以后随手装的临时工具越积越多：连续一段时间没用过的非标星扩展会自动收起休眠（常用保留项永不受影响）。', 'Automatically turns off unpinned temporary extensions after an idle period so startup bloat never creeps back.')}</div>
          </div>
        </div>
        <div class="segmented">
          <button type="button" class="seg-item ${mode === 'off' ? 'active' : ''}" data-policy-mode="off">
            ${mode === 'off' ? '<span class="status-dot"></span>' : ''}${t('关闭', 'Off')}
          </button>
          <button type="button" class="seg-item ${mode === 'monitor' ? 'active' : ''}" data-policy-mode="monitor">
            ${mode === 'monitor' ? '<span class="status-dot info"></span>' : ''}${t('仅提醒', 'Alert Only')}
          </button>
          <button type="button" class="seg-item ${mode === 'auto' ? 'active' : ''}" data-policy-mode="auto">
            ${mode === 'auto' ? '<span class="status-dot ok"></span>' : ''}${t('自动休眠', 'Auto-Sleep')}
          </button>
        </div>
      </div>
      ${
        showTechDetails
          ? `<div class="tech-strip"><span class="tech-label">${t('技术原理：', 'Technical basis:')}</span><span>SessionStart L0 目录与子清单指纹检查 (~2.5ms, 推理热路径 0 Hook)，超期项通过原子事务移入 ~/.gemini/config/archive/skills 并支持 use_sleeping_skill 按需单次唤醒</span></div>`
          : ''
      }
      <div class="rule-footer">
        <span style="color:var(--fg-secondary);">
          ${
            mode === 'auto'
              ? idleDays === 0
                ? t('当前生效：每次新开对话自动收起非标星临时项（对话中需要时 AI 可单次按需唤醒，随时可撤回）。', 'Active: strips unpinned temporary items on every new chat (still recallable on demand per turn).')
                : t(`当前生效：闲置满 ${idleDays} 天未使用的临时扩展将自动收起休眠（对话中仍可按需单次唤醒，随时可撤回）。`, `Active: unpinned items unused for ${idleDays}+ days are put to sleep (still recallable on demand).`)
              : mode === 'monitor'
              ? t('当前生效：仅在新开对话且临时扩展偏多时温和提醒，不自动改动开关。', 'Active: shows a gentle non-intrusive notice on new chats without changing settings.')
              : t('已关闭新对话提醒与自动休眠。', 'Startup reminders and auto-sleep are turned off.')
          }
        </span>
        <div style="display:flex;gap:10px;align-items:center;">
          <label style="display:inline-flex;align-items:center;gap:6px;font-size:11.5px;color:var(--fg-muted);">
            <span>${t('自动收起时机', 'Sleep timing')}</span>
            <select id="sel-auto-days">
              <option value="0" ${idleDays === 0 ? 'selected' : ''}>${t('每次新开对话即收起临时项', 'Every new chat (strict)')}</option>
              ${[7, 14, 30]
                .map((d) => `<option value="${d}" ${d === idleDays ? 'selected' : ''}>${t(`闲置满 ${d} 天未用`, `Unused for ${d} days`)}</option>`)
                .join('')}
            </select>
          </label>
        </div>
      </div>
    </div>
  `;

  const builtinCards = builtinList
    .map((r) => {
      const tech = RULE_TECH_BASIS[r.id]?.[lang] || '';
      const hitSum = lang === 'zh' ? r.hitSummaryZh : r.hitSummaryEn;
      const opts = (r.options || [])
        .map(
          (o) => `
          <label style="display:inline-flex;align-items:center;gap:6px;font-size:11.5px;color:var(--fg-muted);">
            <span>${esc(lang === 'zh' ? o.labelZh : o.labelEn)}</span>
            <select data-rule-param="${esc(r.id)}" data-param-key="${esc(o.key)}">
              ${o.choices
                .map((c) => `<option value="${c.value}" ${c.value === o.value ? 'selected' : ''}>${esc(lang === 'zh' ? c.labelZh : c.labelEn)}</option>`)
                .join('')}
            </select>
          </label>`
        )
        .join('');

      return `
        <div class="rule-card ${!r.enabled ? 'is-off' : ''}">
          <div class="rule-top">
            <div class="rule-info">
              <div class="rule-icon-box">${recIcon(r.category)}</div>
              <div>
                <div class="rule-title-row">
                  <span class="rule-title">${esc(lang === 'zh' ? r.titleZh : r.titleEn)}</span>
                  ${
                    r.hitCount > 0
                      ? `<button type="button" class="badge badge-warn" style="cursor:pointer;" data-jump-tab="extensions" data-jump-filter="unpinned" title="${t('点击前往处理', 'Click to review')}">${esc(
                          t(
                            `命中 ${r.hitCount}${hitSum ? '：' + hitSum : ''} →`,
                            `${r.hitCount} active${hitSum ? ': ' + hitSum : ''} →`
                          )
                        )}</button>`
                      : ''
                  }
                </div>
                <div class="rule-desc">${esc(lang === 'zh' ? r.descZh : r.descEn)}</div>
              </div>
            </div>
            <div class="segmented">
              <button type="button" class="seg-item ${!r.enabled ? 'active' : ''}" data-toggle-brule="${esc(r.id)}" data-brule-val="0">${t('关闭', 'Off')}</button>
              <button type="button" class="seg-item ${r.enabled ? 'active' : ''}" data-toggle-brule="${esc(r.id)}" data-brule-val="1">${t('启用', 'On')}</button>
            </div>
          </div>
          ${showTechDetails && tech ? `<div class="tech-strip"><span class="tech-label">${t('技术原理：', 'Technical basis:')}</span><span>${esc(tech)}</span></div>` : ''}
          ${opts ? `<div class="rule-footer"><span style="color:var(--fg-muted)">${t('灵敏度参数', 'Rule Threshold')}</span><div style="display:flex;gap:10px;flex-wrap:wrap;">${opts}</div></div>` : ''}
        </div>`;
    })
    .join('');

  return `
    <div class="section-bar">
      <div class="section-bar-left">
        <span class="section-heading">${t('防复胖守护与 7 项智能诊断规则', 'Auto-Tidy Guard & Recommendation Rules')}</span>
        <span class="section-note">${t('单独控制每条检查规则与灵敏度，或扩展新的自定义规则', 'Toggle rules, adjust thresholds, or extend with custom rules')}</span>
      </div>
      <button type="button" class="ghost-btn ${showTechDetails ? 'is-on' : ''}" id="btn-toggle-tech">
        ${ICON.code}
        <span>${showTechDetails ? t('隐藏技术原理', 'Hide Tech Details') : t('显示技术原理', 'Technical Details')}</span>
      </button>
    </div>

    <div class="rule-list">
      ${autoGuardCard}
      ${builtinCards}
    </div>

    <section class="panel">
      <div class="panel-head">
        <div>
          <div class="panel-title-wrap">
            ${ICON.sliders}
            <span class="panel-title">${t('扩展自定义清理规则', 'Custom Cleanup Rule Builder')}</span>
          </div>
          <div class="panel-sub">${t('按名称关键词或使用状态自建建议规则，保存前可直接试算当前本机命中项。', 'Create your own keyword or idle-time cleanup rules and preview matches before saving.')}</div>
        </div>
        <div style="display:flex;gap:6px;align-items:center;">
          <span style="font-size:11.5px;color:var(--fg-muted)">${t('快捷模板：', 'Presets:')}</span>
          <button type="button" class="ghost-btn" data-crule-tpl="temp">${t('名字含 test/tmp', 'test/tmp items')}</button>
          <button type="button" class="ghost-btn" data-crule-tpl="heavy">${t('大篇幅扩展 (>约350字)', 'Large (>~200 words)')}</button>
        </div>
      </div>

      <div class="form-grid" style="grid-template-columns:repeat(auto-fit, minmax(175px, 1fr));">
        <label class="field">
          <span class="field-label">${t('规则名称', 'Rule Name')}</span>
          <input type="text" id="cr-name" value="${esc(draftRule.name)}" placeholder="${t('如：收起测试用临时扩展', 'e.g. Tidy test extensions')}" />
        </label>
        <label class="field">
          <span class="field-label">${t('名字包含关键词（选填）', 'Name Keywords (Optional)')}</span>
          <input type="text" id="cr-pattern" value="${esc(draftRule.namePattern)}" placeholder="${t('如：test, tmp, demo', 'e.g. test, tmp, demo')}" />
        </label>
        <label class="field">
          <span class="field-label">${t('触发条件', 'Condition')}</span>
          <select id="cr-cond">
            <option value="idle14" ${curCond === 'idle14' ? 'selected' : ''}>${t('近 14 天未使用', 'Unused for 14 days')}</option>
            <option value="idle30" ${curCond === 'idle30' ? 'selected' : ''}>${t('近 30 天未使用', 'Unused for 30 days')}</option>
            <option value="large" ${curCond === 'large' ? 'selected' : ''}>${t('说明篇幅偏大 (>约 350 字)', 'Large summary (>~200 words)')}</option>
            <option value="any" ${curCond === 'any' ? 'selected' : ''}>${t('不限（仅按关键词匹配）', 'Any active match')}</option>
          </select>
        </label>
        <label class="field">
          <span class="field-label">${t('推荐处理方式', 'Recommended Action')}</span>
          <select id="cr-action">
            <option value="archive" ${draftRule.action === 'archive' ? 'selected' : ''}>${t('提醒暂时收起', 'Suggest turning off')}</option>
            <option value="scope_to_workspace" ${draftRule.action === 'scope_to_workspace' ? 'selected' : ''}>${t('提醒改为项目专用', 'Suggest project-only')}</option>
            <option value="bundle_plugin" ${draftRule.action === 'bundle_plugin' ? 'selected' : ''}>${t('提醒合并成单开关', 'Suggest combining')}</option>
          </select>
        </label>
      </div>

      <div style="display:flex;justify-content:flex-end;gap:8px;margin-top:10px;">
        <button type="button" class="action-btn" style="height:30px" id="btn-test-crule">${t('预览命中项', 'Preview Matches')}</button>
        <button type="button" class="primary-btn" style="height:30px;padding:0 13px" id="btn-save-crule">${ICON.plus}<span>${t('保存启用', 'Save Rule')}</span></button>
      </div>

      ${
        ruleTestOutput
          ? `<div class="inline-drawer" style="font-size:12px;">${t(
              `试算结果：当前命中 ${ruleTestOutput.matchedCount} 项`,
              `Preview: matched ${ruleTestOutput.matchedCount} items`
            )}${ruleTestOutput.matchedAssets?.length ? ` (${esc(ruleTestOutput.matchedAssets.join(', '))})` : ''}</div>`
          : ''
      }
      ${
        customList.length > 0
          ? `<div class="activity-list" style="margin-top:10px;border-top:1px solid var(--border);padding-top:6px;">
              ${customList
                .map(
                  (cr) => `
                <div class="activity-row">
                  <div style="display:flex;align-items:center;gap:8px;">
                    <span style="font-weight:500;">${esc(cr.name)}</span>
                    ${cr.source === 'file' ? `<span class="badge">rules.d</span>` : ''}
                  </div>
                  <div style="display:flex;align-items:center;gap:8px;">
                    <div class="segmented">
                      <button type="button" class="seg-item ${!cr.enabled ? 'active' : ''}" data-toggle-crule="${esc(cr.id)}" data-crule-val="0">${t('关闭', 'Off')}</button>
                      <button type="button" class="seg-item ${cr.enabled ? 'active' : ''}" data-toggle-crule="${esc(cr.id)}" data-crule-val="1">${t('启用', 'On')}</button>
                    </div>
                    ${
                      cr.source !== 'file'
                        ? `<button type="button" class="icon-btn" data-del-crule="${esc(cr.id)}" title="${t('删除规则', 'Delete rule')}">${ICON.trash}</button>`
                        : ''
                    }
                  </div>
                </div>`
                )
                .join('')}
             </div>`
          : ''
      }
    </section>
  `;
}

// =========================================================================
// TAB 5: CHANGE HISTORY & ONE-CLICK UNDO (Strict LIFO Head)
// =========================================================================
function renderLogTab(s: HygieneSnapshot): string {
  const list = s.history || [];
  return `
    <section class="panel">
      <div class="panel-head">
        <div>
          <div class="panel-title">${t(`变更与撤回记录（共 ${list.length} 条）`, `Change & Undo Log (${list.length})`)}</div>
          <div class="panel-sub">${t('所有收起、合并或自动休眠操作均已完整备份，支持从最新一步起按顺序无损撤回。', 'Every cleanup, bundle, or auto-sleep action is backed up and can be safely reverted step-by-step from most recent.')}</div>
        </div>
      </div>
      ${
        list.length === 0
          ? `<div class="empty-state">${t('暂无变更记录。', 'No changes recorded yet.')}</div>`
          : `<div class="activity-list">
              ${list
                .map(
                  (h) => `
                <div class="activity-row" style="${h.status === 'undone' ? 'opacity:0.52;' : ''}">
                  <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">
                    <span class="badge ${h.status === 'undone' ? '' : 'badge-ok'}">${
                      h.status === 'undone' ? t('已撤回', 'Undone') : t('已生效', 'Active')
                    }</span>
                    <span style="font-weight:500;">${esc(lang === 'zh' ? h.summaryZh : h.summaryEn)}</span>
                    ${
                      h.savedTokens > 0
                        ? `<span class="badge badge-warn">${t(`省${fmtSizeHuman(h.savedTokens)}`, `-${fmtSizeHuman(h.savedTokens)}`)}</span>`
                        : ''
                    }
                  </div>
                  <div style="display:flex;align-items:center;gap:10px;">
                    <span style="font-size:11.5px;color:var(--fg-muted)" class="tabular">${fmtAgo(h.createdAt)}</span>
                    ${
                      h.status !== 'undone' && h.canUndoNow
                        ? `<button type="button" class="ghost-btn" data-undo-tx="${esc(h.txId)}">${ICON.undo}<span>${t('撤回', 'Undo')}</span></button>`
                        : h.status !== 'undone'
                        ? `<span style="font-size:11px;color:var(--fg-muted);">${t('请先撤回上一步', 'Undo newer first')}</span>`
                        : ''
                    }
                  </div>
                </div>`
                )
                .join('')}
             </div>`
      }
    </section>
  `;
}

function render() {
  const root = document.getElementById('app');
  if (!root) return;
  if (!state) {
    root.innerHTML = `<div class="container"><div class="panel empty-state">${t('雷达正在扫描本机对话环境...', 'Radar scanning local context overhead...')}</div></div>`;
    return;
  }

  const s = state;
  const unpinnedCount = s.metrics.unpinnedGlobalCount;
  const dotTone = unpinnedCount > 0 ? 'warn' : 'ok';
  const statusShort =
    unpinnedCount > 0
      ? t(`${unpinnedCount} 项闲置可瘦身`, `${unpinnedCount} to Clean`)
      : t('轻装满血', 'Clean & Light');

  const historyCount = (s.history || []).length;

  root.innerHTML = `
    <header class="topbar">
      <div class="topbar-inner">
        <div class="topbar-row">
          <div class="brand">
            <span class="brand-mark">${ICON.brand}</span>
            <span class="brand-title">Context Hygiene</span>
            <span class="status-chip">
              <span class="status-dot ${dotTone}"></span>
              <span>${esc(statusShort)}</span>
            </span>
          </div>
          <div class="topbar-actions">
            ${
              s.canUndo
                ? `<button type="button" class="ghost-btn" id="btn-undo" style="height:26px">${ICON.undo}<span>${t('撤回', 'Undo')}</span></button>`
                : ''
            }
            <select id="sel-locale" aria-label="Language" style="height:26px;font-size:11.5px;padding:0 6px">
              <option value="auto" ${(s.policy.locale || 'auto') === 'auto' ? 'selected' : ''}>${t('自动 (跟随软件)', 'Auto (Host)')}</option>
              <option value="zh" ${s.policy.locale === 'zh' ? 'selected' : ''}>简体中文</option>
              <option value="en" ${s.policy.locale === 'en' ? 'selected' : ''}>English</option>
            </select>
            <button type="button" class="icon-btn" id="btn-refresh" title="${t('重新扫描', 'Rescan')}" aria-label="Refresh">
              ${ICON.refresh}
            </button>
          </div>
        </div>

        <nav class="tabs" role="tablist">
          <button type="button" role="tab" class="tab-btn ${activeTab === 'radar' ? 'active' : ''}" data-tab="radar">
            <span>${t('雷达体检', 'Radar Scan')}</span>
          </button>
          <button type="button" role="tab" class="tab-btn ${activeTab === 'extensions' ? 'active' : ''}" data-tab="extensions">
            <span>${t('扩展瘦身', 'Extensions')}</span>
            ${unpinnedCount > 0 ? `<span class="tab-count warn">${unpinnedCount}</span>` : ''}
          </button>
          <button type="button" role="tab" class="tab-btn ${activeTab === 'prompt' ? 'active' : ''}" data-tab="prompt">
            <span>${t('AI 看到的内容', 'What AI Sees')}</span>
          </button>
          <button type="button" role="tab" class="tab-btn ${activeTab === 'advanced' ? 'active' : ''}" data-tab="advanced">
            <span>${t('高级细项', 'Advanced')}</span>
          </button>
          <button type="button" role="tab" class="tab-btn ${activeTab === 'log' ? 'active' : ''}" data-tab="log">
            <span>${t('记录', 'Log')}</span>
            ${historyCount > 0 ? `<span class="tab-count">${historyCount}</span>` : ''}
          </button>
        </nav>
      </div>
    </header>

    <main class="container">
      ${
        activeTab === 'radar'
          ? renderRadarHomeTab(s)
          : activeTab === 'extensions'
          ? renderExtensionsTab(s)
          : activeTab === 'prompt'
          ? renderPromptTab(s)
          : activeTab === 'advanced'
          ? renderAdvancedTab(s)
          : renderLogTab(s)
      }
    </main>
  `;

  bindEvents();
}

function readDraftRuleFromDOM(): CustomAdvisorRule {
  const name = (document.getElementById('cr-name') as HTMLInputElement | null)?.value ?? draftRule.name;
  const pat = (document.getElementById('cr-pattern') as HTMLInputElement | null)?.value ?? draftRule.namePattern;
  const cond = ((document.getElementById('cr-cond') as HTMLSelectElement | null)?.value as CustomCondPreset | undefined) || condFromDraft(draftRule);
  const act = (document.getElementById('cr-action') as HTMLSelectElement | null)?.value || draftRule.action;
  return applyCondToDraft(cond, {
    ...draftRule,
    name,
    namePattern: pat,
    action: act,
    targetKind: 'any',
  });
}

async function runPromptSearch() {
  promptQuery = (document.getElementById('inp-prompt-search') as HTMLInputElement | null)?.value.trim() || '';
  if (!promptQuery) return;
  const res = await callBackend<{ hits: PromptSearchHit[] }>('app_search_prompt', { query: promptQuery });
  promptSearchHits = res?.hits || [];
  render();
}

function bindEvents() {
  document.getElementById('btn-refresh')?.addEventListener('click', () => refreshDashboard(true));
  document.getElementById('btn-radar-rescan')?.addEventListener('click', () => refreshDashboard(true));

  document.getElementById('sel-locale')?.addEventListener('change', async (e) => {
    const nextPref = (e.target as HTMLSelectElement).value;
    applyLang(resolveEffectiveLang(nextPref));
    const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', { op: 'policy', locale: nextPref });
    if (snap) state = snap;
    render();
  });

  document.querySelectorAll<HTMLButtonElement>('[data-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      activeTab = btn.dataset.tab as ViewTab;
      render();
    });
  });

  document.querySelectorAll<HTMLElement>('[data-jump-tab]').forEach((el) => {
    el.addEventListener('click', () => {
      const target = el.dataset.jumpTab as ViewTab;
      const flt = el.dataset.jumpFilter as ItemFilter | undefined;
      if (flt) itemFilter = flt;
      activeTab = target;
      render();
    });
  });

  document.querySelectorAll<HTMLElement>('[data-enable-autoguard]').forEach((el) => {
    el.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', {
        op: 'policy',
        sessionNoticeMode: 'auto',
      });
      if (snap) {
        state = snap;
        render();
        showToast(t('已开启闲置扩展自动休眠守护', 'Enabled 14-day Auto-Sleep Guard'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      itemFilter = btn.dataset.filter as ItemFilter;
      render();
    });
  });

  document.getElementById('btn-toggle-tech')?.addEventListener('click', () => {
    showTechDetails = !showTechDetails;
    render();
  });

  document.getElementById('btn-toggle-fullfile')?.addEventListener('click', () => {
    inspectShowFullFile = !inspectShowFullFile;
    render();
  });

  document.getElementById('btn-undo')?.addEventListener('click', async () => {
    const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', { op: 'undo' });
    if (snap) {
      state = snap;
      render();
      showToast(t('已无损撤回上一步操作', 'Reverted last action'));
    }
  });

  document.getElementById('btn-oneclick-smart')?.addEventListener('click', async () => {
    const wasClean = state ? state.metrics.unpinnedGlobalCount === 0 : false;
    const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', { op: 'oneclick_smart' });
    if (snap) {
      state = snap;
      render();
      showToast(
        wasClean
          ? t('已开启长期自动防复胖守护', 'Enabled Auto-Tidy Guard')
          : t('已一键合并收起闲置项并开启防复胖（随时可撤回）', 'Cleaned up & enabled Auto-Tidy (Undo available)')
      );
    }
  });

  document.getElementById('btn-quick-clean-orphans')?.addEventListener('click', async () => {
    const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
      type: 'clean_orphan_cache',
      assetKeys: [],
    });
    if (snap) {
      state = snap;
      render();
      showToast(t('已清理旧卸载残留（支持撤回）', 'Cleaned leftover cache folders (Undo available)'));
    }
  });

  document.querySelectorAll<HTMLElement>('[data-rec-idx]').forEach((el) => {
    el.addEventListener('click', async () => {
      await executeRecommendationAction(Number(el.dataset.recIdx), Number(el.dataset.actIdx || '0'));
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-policy-mode]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', {
        op: 'policy',
        sessionNoticeMode: btn.dataset.policyMode!,
      });
      if (snap) {
        state = snap;
        render();
      }
    });
  });

  document.getElementById('sel-auto-days')?.addEventListener('change', async (e) => {
    const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', {
      op: 'policy',
      autoArchiveIdleDays: Number((e.target as HTMLSelectElement).value),
    });
    if (snap) {
      state = snap;
      render();
    }
  });

  document.getElementById('sel-profile')?.addEventListener('change', async (e) => {
    const val = (e.target as HTMLSelectElement).value;
    if (!val) return;
    if (val === '__save_new__') {
      saveProfileModalOpen = true;
      render();
      return;
    }
    const snap = await callBackend<HygieneSnapshot>('app_manage_profile', { op: 'apply', profileId: val });
    if (snap) {
      state = snap;
      render();
      showToast(t('已切换工作模式（新开对话即生效）', 'Switched work mode (applies to new chats)'));
    }
  });

  document.getElementById('btn-del-profile')?.addEventListener('click', async (e) => {
    const id = (e.currentTarget as HTMLButtonElement).dataset.profId;
    if (!id) return;
    const snap = await callBackend<HygieneSnapshot>('app_manage_profile', { op: 'delete', profileId: id });
    if (snap) {
      state = snap;
      render();
      showToast(t('已删除自定义模式', 'Deleted custom mode'));
    }
  });

  document.getElementById('btn-cancel-save-prof')?.addEventListener('click', () => {
    saveProfileModalOpen = false;
    render();
  });

  document.getElementById('btn-confirm-save-prof')?.addEventListener('click', async () => {
    const zh = (document.getElementById('inp-prof-zh') as HTMLInputElement | null)?.value.trim() || '';
    if (!zh) return;
    const snap = await callBackend<HygieneSnapshot>('app_manage_profile', { op: 'save', nameZh: zh, nameEn: zh });
    if (snap) {
      saveProfileModalOpen = false;
      state = snap;
      render();
      showToast(t('工作模式已保存', 'Mode saved'));
    }
  });

  document.querySelectorAll<HTMLButtonElement>('[data-pin-key]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const pinned = btn.dataset.pinVal === '1';
      const snap = await callBackend<HygieneSnapshot>('app_set_allowlist', {
        assetKeys: [btn.dataset.pinKey!],
        pinned,
      });
      if (snap) {
        state = snap;
        render();
        showToast(pinned ? t('已加入日常常用', 'Pinned as Essential') : t('已移出日常常用', 'Unpinned'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-archive-key]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
        type: 'archive',
        assetKeys: [btn.dataset.archiveKey!],
      });
      if (snap) {
        state = snap;
        render();
        showToast(t('已暂时收起（新开对话即生效，随时可撤回）', 'Turned off (applies to new chats; undo anytime)'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-restore-key]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
        type: 'restore',
        assetKeys: [btn.dataset.restoreKey!],
      });
      if (snap) {
        state = snap;
        render();
        showToast(t('已重新开启（新开对话即生效）', 'Turned back on (applies to new chats)'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-unbundle-key]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
        type: 'unbundle_plugin',
        assetKeys: [btn.dataset.unbundleKey!],
      });
      if (snap) {
        state = snap;
        itemFilter = 'unpinned';
        render();
        showToast(t('已拆回独立扩展项（支持撤回）', 'Unbundled into individual extensions'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-clean-orphan]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
        type: 'clean_orphan_cache',
        assetKeys: [btn.dataset.cleanOrphan!],
      });
      if (snap) {
        state = snap;
        render();
        showToast(t('已清理旧残留', 'Cleaned leftover cache'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-open-scope]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const k = btn.dataset.openScope!;
      scopingAssetKey = scopingAssetKey === k ? null : k;
      render();
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-cancel-scope]').forEach((btn) => {
    btn.addEventListener('click', () => {
      scopingAssetKey = null;
      render();
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-confirm-scope]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const sid = btn.dataset.scopeId!;
      const custom = (document.getElementById(`inp-scope-ws-custom-${sid}`) as HTMLInputElement | null)?.value.trim() || '';
      const sel = (document.getElementById(`sel-scope-ws-${sid}`) as HTMLSelectElement | null)?.value || '';
      const targetWS = custom || sel;
      if (!targetWS) return;
      const snap = await callBackend<HygieneSnapshot>('app_execute_action', {
        type: 'scope_to_workspace',
        assetKeys: [btn.dataset.confirmScope!],
        targetWorkspace: targetWS,
      });
      if (snap) {
        scopingAssetKey = null;
        state = snap;
        render();
        showToast(t('已设为仅在该项目内自动开启', 'Scoped to project (applies to new chats)'));
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-inspect-key]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const k = btn.dataset.inspectKey!;
      if (inspectedItem && inspectedItem.key === k) {
        inspectedItem = null;
        inspectShowFullFile = false;
        render();
        return;
      }
      const detail = await callBackend<ItemInspection>('app_inspect_item', { key: k });
      if (detail) {
        inspectedItem = detail;
        inspectShowFullFile = false;
        render();
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-open-file]').forEach((btn) => {
    btn.addEventListener('click', () => openFileInSidePane(btn.dataset.openFile!));
  });

  document.getElementById('btn-prompt-search')?.addEventListener('click', runPromptSearch);
  document.getElementById('inp-prompt-search')?.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      runPromptSearch();
    }
  });
  document.getElementById('btn-prompt-clear')?.addEventListener('click', () => {
    promptQuery = '';
    promptSearchHits = null;
    render();
  });

  document.querySelectorAll<HTMLElement>('[data-toggle-sec]').forEach((el) => {
    el.addEventListener('click', () => {
      const id = el.dataset.toggleSec!;
      if (openSections.has(id)) openSections.delete(id);
      else openSections.add(id);
      render();
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-toggle-brule]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_update_rule', {
        ruleId: btn.dataset.toggleBrule!,
        enabled: btn.dataset.bruleVal === '1',
      });
      if (snap) {
        state = snap;
        render();
      }
    });
  });

  document.querySelectorAll<HTMLSelectElement>('[data-rule-param]').forEach((sel) => {
    sel.addEventListener('change', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_update_rule', {
        ruleId: sel.dataset.ruleParam!,
        paramKey: sel.dataset.paramKey!,
        paramValue: Number(sel.value),
      });
      if (snap) {
        state = snap;
        render();
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-crule-tpl]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.cruleTpl === 'temp') {
        draftRule = applyCondToDraft('any', {
          ...defaultDraftRule(),
          name: t('收起名字含 test 或 tmp 的临时扩展', 'Turn off test/tmp temporary items'),
          namePattern: 'test, tmp, demo',
          action: 'archive',
        });
      } else {
        draftRule = applyCondToDraft('large', {
          ...defaultDraftRule(),
          name: t('大篇幅闲置扩展提醒收起', 'Flag large unused extensions'),
          namePattern: '',
          action: 'archive',
        });
      }
      ruleTestOutput = null;
      render();
    });
  });

  document.getElementById('btn-test-crule')?.addEventListener('click', async () => {
    draftRule = readDraftRuleFromDOM();
    const res = await callBackend<CustomRuleTestResult>('app_test_custom_rule', { rule: draftRule });
    if (res) {
      ruleTestOutput = res;
      render();
    }
  });

  document.getElementById('btn-save-crule')?.addEventListener('click', async () => {
    const next = readDraftRuleFromDOM();
    if (!next.name.trim()) {
      showToast(t('请填写规则名称', 'Enter a rule name'));
      return;
    }
    const toSave = { ...next, id: 'crule_' + Date.now(), name: next.name.trim(), namePattern: next.namePattern.trim(), enabled: true };
    const snap = await callBackend<HygieneSnapshot>('app_save_custom_rule', { rule: toSave });
    if (snap) {
      draftRule = defaultDraftRule();
      ruleTestOutput = null;
      state = snap;
      render();
      showToast(t('自定义规则已保存启用', 'Custom rule saved'));
    }
  });

  document.querySelectorAll<HTMLButtonElement>('[data-toggle-crule]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const id = btn.dataset.toggleCrule!;
      const cur = state?.customRules?.find((r) => r.id === id);
      if (!cur) return;
      const snap = await callBackend<HygieneSnapshot>('app_save_custom_rule', {
        rule: { ...cur, enabled: btn.dataset.cruleVal === '1' },
      });
      if (snap) {
        state = snap;
        render();
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-del-crule]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_delete_custom_rule', { id: btn.dataset.delCrule! });
      if (snap) {
        state = snap;
        render();
      }
    });
  });

  document.querySelectorAll<HTMLButtonElement>('[data-undo-tx]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const snap = await callBackend<HygieneSnapshot>('app_policy_or_undo', { op: 'undo', txId: btn.dataset.undoTx! });
      if (snap) {
        state = snap;
        render();
        showToast(t('已无损恢复原状', 'Reverted'));
      }
    });
  });
}

app.ontoolresult = (result) => {
  const sc = result?.structuredContent as Partial<HygieneSnapshot> | undefined;
  if (!sc || sc.lazyLoad) return;
  state = sc as HygieneSnapshot;
  render();
};

app.onhostcontextchanged = (ctx) => {
  if (ctx.theme) {
    applyDocumentTheme(ctx.theme);
    document.documentElement.dataset.theme = ctx.theme;
  }
  if (ctx.styles?.variables) applyHostStyleVariables(ctx.styles.variables);
  if ((ctx as { locale?: string }).locale) {
    detectedHostLocale = ((ctx as { locale?: string }).locale || 'en').toLowerCase();
    applyLang(resolveEffectiveLang(state?.policy?.locale));
    render();
  }
};

async function boot() {
  if (window.__HYGIENE_PREVIEW__) {
    const pv = window.__HYGIENE_PREVIEW__;
    if (pv.theme) document.documentElement.dataset.theme = pv.theme;
    if (pv.noBlipDelay) noBlipDelay = true;
    if (pv.lang) lang = pv.lang;
    if (pv.tab) activeTab = pv.tab;
    state = pv.snapshot;
    render();
    return;
  }
  render();
  await app.connect();
  const ctx = app.getHostContext();
  if (ctx?.theme) {
    applyDocumentTheme(ctx.theme);
    document.documentElement.dataset.theme = ctx.theme;
  } else {
    document.documentElement.dataset.theme = 'dark';
  }
  if (ctx?.styles?.variables) applyHostStyleVariables(ctx.styles.variables);
  if ((ctx as { locale?: string } | undefined)?.locale) {
    detectedHostLocale = ((ctx as { locale?: string }).locale || 'en').toLowerCase();
  }
  applyLang(resolveEffectiveLang());
  await refreshDashboard(false);
}

boot();
