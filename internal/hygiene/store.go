package hygiene

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type EnvPaths struct {
	HomeDir          string
	GeminiDir        string // ~/.gemini
	ConfigDir        string // ~/.gemini/config
	AntigravityDir   string // ~/.gemini/antigravity
	AgentsDir        string // ~/.agents
	GlobalSkillsDir       string // ~/.agents/skills
	ConfigSkillsDir       string // ~/.gemini/config/skills
	SkillArchiveDir       string // ~/.gemini/config/archive/skills (Antigravity-private sleeping skills vault)
	PluginArchiveDir      string // ~/.gemini/config/archive/bundles (Antigravity-private sleeping skill suites)
	LegacySkillArchiveDir string // ~/.agents/skills-archive (v1.0.x legacy path, auto-migrated)
	LegacyPluginArchDir   string // ~/.agents/plugins-archive (v1.0.x legacy path, auto-migrated)
	PluginsDir       string // ~/.gemini/config/plugins
	GlobalMCPFile    string // ~/.gemini/config/mcp_config.json
	GlobalGeminiRule string // ~/.gemini/GEMINI.md
	ProjectsDir      string // ~/.gemini/config/projects
	BuiltinDir       string // ~/.gemini/antigravity/builtin
	MCPCacheDir      string // ~/.gemini/antigravity/mcp
	ConvSummariesDB  string // ~/.gemini/antigravity/conversation_summaries.db
	ConversationsDir string // ~/.gemini/antigravity/conversations
	BrainDir         string // ~/.gemini/antigravity/brain
	DataDir          string // ${PLUGIN_DATA} or ~/.gemini/antigravity/plugin_data/context-hygiene
}

func DefaultPaths(overrideDataDir string) EnvPaths {
	home, _ := os.UserHomeDir()
	return PathsFromHome(home, overrideDataDir)
}

func PathsFromHome(home, overrideDataDir string) EnvPaths {
	geminiDir := filepath.Join(home, ".gemini")
	agDir := filepath.Join(geminiDir, "antigravity")
	agentsDir := filepath.Join(home, ".agents")
	dataDir := overrideDataDir
	if dataDir == "" {
		dataDir = os.Getenv("PLUGIN_DATA")
	}
	if dataDir == "" {
		dataDir = filepath.Join(agDir, "plugin_data", "context-hygiene")
	}
	return EnvPaths{
		HomeDir:          home,
		GeminiDir:        geminiDir,
		ConfigDir:        filepath.Join(geminiDir, "config"),
		AntigravityDir:   agDir,
		AgentsDir:        agentsDir,
		GlobalSkillsDir:       filepath.Join(agentsDir, "skills"),
		ConfigSkillsDir:       filepath.Join(geminiDir, "config", "skills"),
		SkillArchiveDir:       filepath.Join(geminiDir, "config", "archive", "skills"),
		PluginArchiveDir:      filepath.Join(geminiDir, "config", "archive", "bundles"),
		LegacySkillArchiveDir: filepath.Join(agentsDir, "skills-archive"),
		LegacyPluginArchDir:   filepath.Join(agentsDir, "plugins-archive"),
		PluginsDir:       filepath.Join(geminiDir, "config", "plugins"),
		GlobalMCPFile:    filepath.Join(geminiDir, "config", "mcp_config.json"),
		GlobalGeminiRule: filepath.Join(geminiDir, "GEMINI.md"),
		ProjectsDir:      filepath.Join(geminiDir, "config", "projects"),
		BuiltinDir:       filepath.Join(agDir, "builtin"),
		MCPCacheDir:      filepath.Join(agDir, "mcp"),
		ConvSummariesDB:  filepath.Join(agDir, "conversation_summaries.db"),
		ConversationsDir: filepath.Join(agDir, "conversations"),
		BrainDir:         filepath.Join(agDir, "brain"),
		DataDir:          dataDir,
	}
}

func isWindowsDrive(p string) bool {
	return len(p) >= 3 &&
		((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) &&
		p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

func FormatSQLiteURI(rawPath string, readOnly bool, busyMS int, immutable bool) string {
	var uncHost, slashed string
	if isWindowsDrive(rawPath) {
		slashed = "/" + strings.ReplaceAll(rawPath, "\\", "/")
	} else if strings.HasPrefix(rawPath, `\\`) {
		trimmed := strings.TrimLeft(strings.ReplaceAll(rawPath, "\\", "/"), "/")
		if idx := strings.IndexByte(trimmed, '/'); idx > 0 {
			uncHost = trimmed[:idx]
			slashed = trimmed[idx:]
		} else {
			uncHost = trimmed
			slashed = "/"
		}
	} else {
		abs, err := filepath.Abs(rawPath)
		if err != nil {
			abs = rawPath
		}
		slashed = filepath.ToSlash(abs)
		if !strings.HasPrefix(slashed, "/") {
			slashed = "/" + slashed
		}
	}
	if busyMS <= 0 {
		busyMS = 1000
	}
	u := url.URL{Scheme: "file", Host: uncHost, Path: slashed}
	var q string
	if readOnly {
		q = "mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(" + strconv.Itoa(busyMS) + ")"
		if immutable {
			q += "&immutable=1"
		}
	} else {
		q = "mode=rwc&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(" + strconv.Itoa(busyMS) + ")"
	}
	return u.String() + "?" + q
}

type MCPRegistryRow struct {
	ServerID  string
	RawJSON   string
	SHA256    string
	Archived  bool
	UpdatedAt int64
}

type StateStore struct {
	mu    sync.Mutex
	paths EnvPaths
	db    *sql.DB
}

func OpenStateStore(paths EnvPaths) (*StateStore, error) {
	if err := os.MkdirAll(paths.DataDir, 0o700); err != nil {
		return nil, err
	}
	_ = os.MkdirAll(filepath.Join(paths.DataDir, "cache"), 0o700)
	_ = os.MkdirAll(filepath.Join(paths.DataDir, "backups"), 0o700)
	_ = os.MkdirAll(filepath.Join(paths.DataDir, "rules.d"), 0o700)

	dbPath := filepath.Join(paths.DataDir, "state.db")
	db, err := sql.Open("sqlite", FormatSQLiteURI(dbPath, false, 3000, false))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := initStateSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	_ = os.Chmod(dbPath, 0o600)

	s := &StateStore{paths: paths, db: db}
	s.seedDefaultsOnce()
	s.migrateLegacyArchivesOnce()
	return s, nil
}

func (s *StateStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func initStateSchema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta_kv (
			k TEXT PRIMARY KEY,
			v TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS allowlist (
			asset_key TEXT PRIMARY KEY,
			pinned_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS mcp_registry (
			server_id TEXT PRIMARY KEY,
			raw_json TEXT NOT NULL,
			sha256 TEXT NOT NULL,
			archived INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS rule_configs (
			rule_id TEXT PRIMARY KEY,
			enabled INTEGER NOT NULL DEFAULT 1,
			params_json TEXT NOT NULL DEFAULT '{}'
		);`,
		`CREATE TABLE IF NOT EXISTS custom_rules (
			rule_id TEXT PRIMARY KEY,
			rule_json TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS snoozes (
			rec_id TEXT PRIMARY KEY,
			expires_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS profiles (
			profile_id TEXT PRIMARY KEY,
			name_zh TEXT NOT NULL,
			name_en TEXT NOT NULL,
			is_builtin INTEGER NOT NULL DEFAULT 0,
			active_keys_json TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS session_memory (
			conversation_id TEXT PRIMARY KEY,
			active_keys_json TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS tx_journal (
			tx_id TEXT PRIMARY KEY,
			action_type TEXT NOT NULL,
			summary_zh TEXT NOT NULL,
			summary_en TEXT NOT NULL,
			saved_tokens INTEGER NOT NULL DEFAULT 0,
			ops_json TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS skill_origins (
			skill_id TEXT PRIMARY KEY,
			origin_dir TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *StateStore) seedDefaultsOnce() {
	var seeded string
	_ = s.db.QueryRow(`SELECT v FROM meta_kv WHERE k = 'seeded_v1'`).Scan(&seeded)
	if seeded == "1" {
		return
	}
	now := time.Now().Unix()
	defaultPinned := []string{
		"plugin:context-hygiene",
		"plugin:model-watchdog",
		"plugin:model-routing-guard",
		"rule:global-gemini",
	}
	for _, k := range defaultPinned {
		_, _ = s.db.Exec(`INSERT OR IGNORE INTO allowlist(asset_key, pinned_at) VALUES(?, ?)`, k, now)
	}
	bKeys, _ := json.Marshal(defaultPinned)
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO profiles(profile_id, name_zh, name_en, is_builtin, active_keys_json, updated_at)
		VALUES('baseline', '日常精简模式', 'Everyday Clean', 1, ?, ?)`, string(bKeys), now)
	_, _ = s.db.Exec(`INSERT OR REPLACE INTO meta_kv(k, v) VALUES('seeded_v1', '1')`)
}

func (s *StateStore) GetPolicy() PolicyConfig {
	p := PolicyConfig{
		SessionNoticeMode:   "monitor",
		WarnThresholdTok:    1000,
		AutoArchiveIdleDays: 14,
	}
	var raw string
	if err := s.db.QueryRow(`SELECT v FROM meta_kv WHERE k = 'policy'`).Scan(&raw); err == nil && raw != "" {
		_ = json.Unmarshal([]byte(raw), &p)
	}
	if p.SessionNoticeMode != "off" && p.SessionNoticeMode != "monitor" && p.SessionNoticeMode != "auto" {
		p.SessionNoticeMode = "monitor"
	}
	if p.WarnThresholdTok <= 0 {
		p.WarnThresholdTok = 1000
	}
	if p.AutoArchiveIdleDays < 0 {
		p.AutoArchiveIdleDays = 14
	}
	if p.Locale == "" {
		p.Locale = "auto"
	}
	return p
}

func (s *StateStore) SavePolicy(p PolicyConfig) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO meta_kv(k, v) VALUES('policy', ?)`, string(b))
	return err
}

func (s *StateStore) GetActiveProfileID() string {
	var v string
	_ = s.db.QueryRow(`SELECT v FROM meta_kv WHERE k = 'active_profile_id'`).Scan(&v)
	return v
}

func (s *StateStore) SetActiveProfileID(id string) {
	_, _ = s.db.Exec(`INSERT OR REPLACE INTO meta_kv(k, v) VALUES('active_profile_id', ?)`, id)
}

func (s *StateStore) RecordKnownWorkspace(wsPath string) {
	clean := filepath.Clean(strings.TrimSpace(wsPath))
	if clean == "" || clean == "." {
		return
	}
	list := s.ListKnownWorkspaces()
	for _, existing := range list {
		if existing == clean {
			return
		}
	}
	list = append(list, clean)
	b, _ := json.Marshal(list)
	_, _ = s.db.Exec(`INSERT OR REPLACE INTO meta_kv(k, v) VALUES('known_workspaces', ?)`, string(b))
}

func (s *StateStore) ListKnownWorkspaces() []string {
	var raw string
	if err := s.db.QueryRow(`SELECT v FROM meta_kv WHERE k = 'known_workspaces'`).Scan(&raw); err != nil || raw == "" {
		return nil
	}
	var list []string
	_ = json.Unmarshal([]byte(raw), &list)
	return list
}

func (s *StateStore) RecordSkillOrigin(skillID, originDir string) {
	skillID = strings.TrimSpace(skillID)
	originDir = filepath.Clean(strings.TrimSpace(originDir))
	if skillID == "" || originDir == "" || originDir == "." {
		return
	}
	_, _ = s.db.Exec(`INSERT OR REPLACE INTO skill_origins(skill_id, origin_dir, updated_at) VALUES(?, ?, ?)`,
		skillID, originDir, time.Now().Unix())
}

func (s *StateStore) GetSkillOrigin(skillID string) string {
	var dir string
	if err := s.db.QueryRow(`SELECT origin_dir FROM skill_origins WHERE skill_id = ?`, strings.TrimSpace(skillID)).Scan(&dir); err == nil {
		return dir
	}
	return ""
}

// migrateLegacyArchivesOnce transparently migrates any v1.0.x ~/.agents/skills-archive or ~/.agents/plugins-archive
// items into ~/.gemini/config/archive/{skills,bundles} and updates workspace .agents/skills.json references.
func (s *StateStore) migrateLegacyArchivesOnce() {
	migratedAny := false
	for _, pair := range []struct {
		oldDir string
		newDir string
	}{
		{s.paths.LegacySkillArchiveDir, s.paths.SkillArchiveDir},
		{s.paths.LegacyPluginArchDir, s.paths.PluginArchiveDir},
	} {
		if pair.oldDir == "" || pair.newDir == "" || filepath.Clean(pair.oldDir) == filepath.Clean(pair.newDir) {
			continue
		}
		entries, err := os.ReadDir(pair.oldDir)
		if err != nil {
			continue
		}
		_ = os.MkdirAll(pair.newDir, 0o755)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			src := filepath.Join(pair.oldDir, e.Name())
			dst := filepath.Join(pair.newDir, e.Name())
			if _, existsErr := os.Lstat(dst); existsErr == nil {
				continue
			}
			if os.Rename(src, dst) == nil {
				migratedAny = true
			}
		}
		if rem, rerr := os.ReadDir(pair.oldDir); rerr == nil && len(rem) == 0 {
			_ = os.Remove(pair.oldDir)
		}
	}
	if migratedAny {
		for _, ws := range s.ListKnownWorkspaces() {
			sjPath := filepath.Join(ws, ".agents", "skills.json")
			if raw, err := os.ReadFile(sjPath); err == nil && strings.Contains(string(raw), "~/.agents/skills-archive") {
				updated := strings.ReplaceAll(string(raw), "~/.agents/skills-archive", "~/.gemini/config/archive/skills")
				_ = AtomicWriteFile(sjPath, []byte(updated), 0o644)
			}
		}
	}
}

func (s *StateStore) GetAllowlistMap() map[string]bool {
	out := make(map[string]bool)
	rows, err := s.db.Query(`SELECT asset_key FROM allowlist`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		if rows.Scan(&k) == nil && k != "" {
			out[k] = true
		}
	}
	return out
}

func (s *StateStore) SetAllowlisted(assetKey string, pinned bool) error {
	now := time.Now().Unix()
	if pinned {
		_, err := s.db.Exec(`INSERT OR REPLACE INTO allowlist(asset_key, pinned_at) VALUES(?, ?)`, assetKey, now)
		s.syncBaselineProfileKeys()
		return err
	}
	_, err := s.db.Exec(`DELETE FROM allowlist WHERE asset_key = ?`, assetKey)
	s.syncBaselineProfileKeys()
	return err
}

func (s *StateStore) syncBaselineProfileKeys() {
	m := s.GetAllowlistMap()
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b, _ := json.Marshal(keys)
	_, _ = s.db.Exec(`UPDATE profiles SET active_keys_json = ?, updated_at = ? WHERE profile_id = 'baseline'`,
		string(b), time.Now().Unix())
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// ReconcileGlobalMCP syncs ~/.gemini/config/mcp_config.json with mcp_registry so that external manual edits
// (e.g., updated API keys/args via CLI or editor) are always preserved without overwriting user credentials.
func (s *StateStore) ReconcileGlobalMCP(liveServers map[string]json.RawMessage) (map[string]MCPRegistryRow, error) {
	now := time.Now().Unix()
	existing := make(map[string]MCPRegistryRow)
	rows, err := s.db.Query(`SELECT server_id, raw_json, sha256, archived, updated_at FROM mcp_registry`)
	if err == nil {
		for rows.Next() {
			var r MCPRegistryRow
			var arch int
			if rows.Scan(&r.ServerID, &r.RawJSON, &r.SHA256, &arch, &r.UpdatedAt) == nil {
				r.Archived = arch != 0
				existing[r.ServerID] = r
			}
		}
		rows.Close()
	}

	// Upsert any live server currently present in mcp_config.json
	for id, raw := range liveServers {
		canonical := strings.TrimSpace(string(raw))
		hash := sha256Hex([]byte(canonical))
		prev, ok := existing[id]
		if !ok || prev.SHA256 != hash || prev.Archived {
			_, _ = s.db.Exec(`INSERT OR REPLACE INTO mcp_registry(server_id, raw_json, sha256, archived, updated_at)
				VALUES(?, ?, ?, 0, ?)`, id, canonical, hash, now)
			existing[id] = MCPRegistryRow{
				ServerID:  id,
				RawJSON:   canonical,
				SHA256:    hash,
				Archived:  false,
				UpdatedAt: now,
			}
		}
	}

	// If a previously unarchived entry disappeared from live mcp_config.json externally, drop stale active flag
	for id, prev := range existing {
		if _, isLive := liveServers[id]; !isLive && !prev.Archived {
			delete(existing, id)
			_, _ = s.db.Exec(`DELETE FROM mcp_registry WHERE server_id = ? AND archived = 0`, id)
		}
	}
	return existing, nil
}

func (s *StateStore) SetMCPArchived(serverID string, rawJSON string, archived bool) error {
	now := time.Now().Unix()
	archInt := 0
	if archived {
		archInt = 1
	}
	if rawJSON == "" {
		_ = s.db.QueryRow(`SELECT raw_json FROM mcp_registry WHERE server_id = ?`, serverID).Scan(&rawJSON)
	}
	if rawJSON == "" {
		return fmt.Errorf("mcp server %s not found in registry", serverID)
	}
	hash := sha256Hex([]byte(strings.TrimSpace(rawJSON)))
	_, err := s.db.Exec(`INSERT OR REPLACE INTO mcp_registry(server_id, raw_json, sha256, archived, updated_at)
		VALUES(?, ?, ?, ?, ?)`, serverID, rawJSON, hash, archInt, now)
	return err
}

func (s *StateStore) GetMCPRegistryRow(serverID string) (MCPRegistryRow, bool) {
	var r MCPRegistryRow
	var arch int
	err := s.db.QueryRow(`SELECT server_id, raw_json, sha256, archived, updated_at FROM mcp_registry WHERE server_id = ?`, serverID).
		Scan(&r.ServerID, &r.RawJSON, &r.SHA256, &arch, &r.UpdatedAt)
	if err != nil {
		return MCPRegistryRow{}, false
	}
	r.Archived = arch != 0
	return r, true
}

func (s *StateStore) GetRuleConfig(ruleID string) (enabled bool, params map[string]int64) {
	return s.GetRuleConfigWithDefault(ruleID, true)
}

func (s *StateStore) GetRuleConfigWithDefault(ruleID string, defaultOn bool) (enabled bool, params map[string]int64) {
	enabled = defaultOn
	params = make(map[string]int64)
	var en int
	var raw string
	err := s.db.QueryRow(`SELECT enabled, params_json FROM rule_configs WHERE rule_id = ?`, ruleID).Scan(&en, &raw)
	if err == nil {
		enabled = en != 0
		_ = json.Unmarshal([]byte(raw), &params)
	}
	return enabled, params
}

func (s *StateStore) SetRuleConfig(ruleID string, enabled *bool, patchParam map[string]int64) error {
	curEn, curParams := s.GetRuleConfig(ruleID)
	if enabled != nil {
		curEn = *enabled
	}
	for k, v := range patchParam {
		curParams[k] = v
	}
	enInt := 0
	if curEn {
		enInt = 1
	}
	b, _ := json.Marshal(curParams)
	_, err := s.db.Exec(`INSERT OR REPLACE INTO rule_configs(rule_id, enabled, params_json) VALUES(?, ?, ?)`,
		ruleID, enInt, string(b))
	return err
}

func (s *StateStore) ListCustomRules() []CustomAdvisorRule {
	var list []CustomAdvisorRule
	seen := make(map[string]bool)

	rows, err := s.db.Query(`SELECT rule_json FROM custom_rules ORDER BY updated_at DESC`)
	if err == nil {
		for rows.Next() {
			var raw string
			if rows.Scan(&raw) == nil {
				var r CustomAdvisorRule
				if json.Unmarshal([]byte(raw), &r) == nil && r.ID != "" {
					if r.Source == "" {
						r.Source = "user"
					}
					seen[r.ID] = true
					list = append(list, r)
				}
			}
		}
		rows.Close()
	}

	// Overlay rules.d/*.json from DataDir/rules.d and optional PLUGIN_ROOT/rules.d
	ruleDirs := []string{filepath.Join(s.paths.DataDir, "rules.d")}
	if pr := strings.TrimSpace(os.Getenv("PLUGIN_ROOT")); pr != "" {
		ruleDirs = append(ruleDirs, filepath.Join(pr, "rules.d"))
	}
	for _, rulesDir := range ruleDirs {
		if entries, err := os.ReadDir(rulesDir); err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
					continue
				}
				b, rerr := os.ReadFile(filepath.Join(rulesDir, e.Name()))
				if rerr != nil {
					continue
				}
				var r CustomAdvisorRule
				if json.Unmarshal(b, &r) == nil {
					if r.ID == "" {
						r.ID = "file_" + strings.TrimSuffix(e.Name(), ".json")
					}
					if seen[r.ID] {
						continue
					}
					seen[r.ID] = true
					r.Source = "file"
					en := s.GetRuleConfigOnly("custom:"+r.ID, r.Enabled)
					r.Enabled = en
					list = append(list, r)
				}
			}
		}
	}
	return list
}

func (s *StateStore) GetRuleConfigOnly(ruleID string, fallback bool) bool {
	en, _ := s.GetRuleConfigWithDefault(ruleID, fallback)
	return en
}

func (s *StateStore) SaveCustomRule(r CustomAdvisorRule) error {
	if r.ID == "" {
		r.ID = fmt.Sprintf("crule_%d", time.Now().UnixMilli())
	}
	if r.Source == "file" {
		en := r.Enabled
		return s.SetRuleConfig("custom:"+r.ID, &en, nil)
	}
	r.Source = "user"
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO custom_rules(rule_id, rule_json, updated_at) VALUES(?, ?, ?)`,
		r.ID, string(b), time.Now().Unix())
	return err
}

func (s *StateStore) DeleteCustomRule(id string) error {
	_, err := s.db.Exec(`DELETE FROM custom_rules WHERE rule_id = ?`, id)
	return err
}

func (s *StateStore) GetActiveSnoozes(nowUnix int64) map[string]bool {
	out := make(map[string]bool)
	rows, err := s.db.Query(`SELECT rec_id, expires_at FROM snoozes WHERE expires_at > ?`, nowUnix)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var exp int64
		if rows.Scan(&id, &exp) == nil {
			out[id] = true
		}
	}
	return out
}

func (s *StateStore) SnoozeRecommendation(recID string, days int) error {
	if days <= 0 {
		days = 7
	}
	exp := time.Now().Add(time.Duration(days) * 24 * time.Hour).Unix()
	_, err := s.db.Exec(`INSERT OR REPLACE INTO snoozes(rec_id, expires_at) VALUES(?, ?)`, recID, exp)
	return err
}

func (s *StateStore) ListProfiles() []Profile {
	var out []Profile
	rows, err := s.db.Query(`SELECT profile_id, name_zh, name_en, is_builtin, active_keys_json, updated_at FROM profiles ORDER BY is_builtin DESC, updated_at ASC`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var p Profile
		var bi int
		var raw string
		if rows.Scan(&p.ID, &p.NameZh, &p.NameEn, &bi, &raw, &p.UpdatedAt) == nil {
			p.IsBuiltin = bi != 0
			_ = json.Unmarshal([]byte(raw), &p.ActiveKeys)
			out = append(out, p)
		}
	}
	return out
}

func (s *StateStore) SaveProfile(p Profile) error {
	if p.ID == "" {
		p.ID = fmt.Sprintf("prof_%d", time.Now().UnixMilli())
	}
	if p.NameEn == "" {
		p.NameEn = p.NameZh
	}
	if p.NameZh == "" {
		p.NameZh = p.NameEn
	}
	b, _ := json.Marshal(p.ActiveKeys)
	bi := 0
	if p.IsBuiltin {
		bi = 1
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO profiles(profile_id, name_zh, name_en, is_builtin, active_keys_json, updated_at)
		VALUES(?, ?, ?, ?, ?, ?)`, p.ID, p.NameZh, p.NameEn, bi, string(b), time.Now().Unix())
	return err
}

func (s *StateStore) DeleteProfile(id string) error {
	if id == "baseline" {
		return fmt.Errorf("cannot delete builtin baseline profile")
	}
	_, err := s.db.Exec(`DELETE FROM profiles WHERE profile_id = ? AND is_builtin = 0`, id)
	return err
}

func (s *StateStore) RecordSessionActiveKeys(convID string, keys []string) {
	if convID == "" || len(keys) == 0 {
		return
	}
	b, _ := json.Marshal(keys)
	_, _ = s.db.Exec(`INSERT OR REPLACE INTO session_memory(conversation_id, active_keys_json, updated_at) VALUES(?, ?, ?)`,
		convID, string(b), time.Now().Unix())
}

func (s *StateStore) GetSessionMemoryKeys(convID string) []string {
	if convID == "" {
		return nil
	}
	var raw string
	if err := s.db.QueryRow(`SELECT active_keys_json FROM session_memory WHERE conversation_id = ?`, convID).Scan(&raw); err != nil {
		return nil
	}
	var keys []string
	_ = json.Unmarshal([]byte(raw), &keys)
	return keys
}

func (s *StateStore) AppendTransaction(rec TxRecord) error {
	opsBytes, err := json.Marshal(rec.Ops)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO tx_journal(tx_id, action_type, summary_zh, summary_en, saved_tokens, ops_json, status, created_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.TxID, rec.ActionType, rec.SummaryZh, rec.SummaryEn, rec.SavedTokens, string(opsBytes), rec.Status, rec.CreatedAt)
	return err
}

func (s *StateStore) LatestUndoableTransaction() (*TxRecord, error) {
	var rec TxRecord
	var opsRaw string
	err := s.db.QueryRow(`SELECT tx_id, action_type, summary_zh, summary_en, saved_tokens, ops_json, status, created_at
		FROM tx_journal WHERE status = 'committed' ORDER BY created_at DESC, rowid DESC LIMIT 1`).
		Scan(&rec.TxID, &rec.ActionType, &rec.SummaryZh, &rec.SummaryEn, &rec.SavedTokens, &opsRaw, &rec.Status, &rec.CreatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(opsRaw), &rec.Ops)
	return &rec, nil
}

func (s *StateStore) GetTransactionByID(txID string) (*TxRecord, error) {
	var rec TxRecord
	var opsRaw string
	err := s.db.QueryRow(`SELECT tx_id, action_type, summary_zh, summary_en, saved_tokens, ops_json, status, created_at
		FROM tx_journal WHERE tx_id = ?`, txID).
		Scan(&rec.TxID, &rec.ActionType, &rec.SummaryZh, &rec.SummaryEn, &rec.SavedTokens, &opsRaw, &rec.Status, &rec.CreatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(opsRaw), &rec.Ops)
	return &rec, nil
}

func (s *StateStore) MarkTransactionUndone(txID string) error {
	_, err := s.db.Exec(`UPDATE tx_journal SET status = 'undone' WHERE tx_id = ?`, txID)
	return err
}

func (s *StateStore) ListTransactions(limit int) []TxRecord {
	if limit <= 0 {
		limit = 25
	}
	var out []TxRecord
	rows, err := s.db.Query(`SELECT tx_id, action_type, summary_zh, summary_en, saved_tokens, status, created_at
		FROM tx_journal ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var r TxRecord
		if rows.Scan(&r.TxID, &r.ActionType, &r.SummaryZh, &r.SummaryEn, &r.SavedTokens, &r.Status, &r.CreatedAt) == nil {
			out = append(out, r)
		}
	}
	return out
}

func AtomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".hygiene-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}
