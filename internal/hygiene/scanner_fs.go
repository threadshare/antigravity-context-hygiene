package hygiene

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	DefaultRulesBudgetTokens = 20000
	PerRuleFileByteCap       = 24000
)

// EstimateTokens estimates Gemini BPE token count for mixed ASCII/JSON/CJK text in pure memory (<50us).
func EstimateTokens(s string) int {
	if len(s) == 0 {
		return 0
	}
	asciiBytes := 0
	nonASCIIRunes := 0
	for i := 0; i < len(s); {
		b := s[i]
		if b < 0x80 {
			asciiBytes++
			i++
			continue
		}
		_, sz := utf8.DecodeRuneInString(s[i:])
		nonASCIIRunes++
		i += sz
	}
	tok := (asciiBytes + 3) / 4
	tok += (nonASCIIRunes*7 + 9) / 10
	if tok < 1 {
		tok = 1
	}
	return tok
}

type l1CacheEntry struct {
	Size             int64  `json:"sz"`
	MtimeNS          int64  `json:"mt"`
	Name             string `json:"nm"`
	Description      string `json:"ds"`
	AlwaysOnTokens   int    `json:"ao"`
	OnDemandTokens   int    `json:"od"`
	DescriptionBytes int    `json:"db"`
}

type l1FileCache struct {
	Entries map[string]l1CacheEntry `json:"entries"`
}

func loadL1Cache(paths EnvPaths) l1FileCache {
	p := filepath.Join(paths.DataDir, "cache", "l1_asset_index.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return l1FileCache{Entries: make(map[string]l1CacheEntry)}
	}
	var c l1FileCache
	if json.Unmarshal(b, &c) != nil || c.Entries == nil {
		return l1FileCache{Entries: make(map[string]l1CacheEntry)}
	}
	return c
}

func saveL1Cache(paths EnvPaths, c l1FileCache) {
	p := filepath.Join(paths.DataDir, "cache", "l1_asset_index.json")
	if b, err := json.Marshal(c); err == nil {
		_ = AtomicWriteFile(p, b, 0o600)
	}
}

type L0Fingerprint struct {
	Signature           string       `json:"sig"`
	UnpinnedGlobalCount int          `json:"unpinnedCount"`
	OptimizableTokens   int          `json:"optimizableTok"`
	TopNames            []string     `json:"topNames"`
	Policy              PolicyConfig `json:"policy"`
	UpdatedAt           int64        `json:"updatedAt"`
}

func ComputeDirFingerprint(paths EnvPaths) string {
	targets := []string{
		paths.GlobalSkillsDir,
		paths.ConfigSkillsDir,
		paths.SkillArchiveDir,
		paths.PluginArchiveDir,
		paths.PluginsDir,
		paths.GlobalMCPFile,
		paths.GlobalGeminiRule,
		filepath.Join(paths.DataDir, "state.db"),
		filepath.Join(paths.DataDir, "state.db-wal"),
	}
	var sb strings.Builder
	for _, t := range targets {
		fi, err := os.Stat(t)
		if err != nil {
			sb.WriteString(t + ":missing;")
			continue
		}
		fmt.Fprintf(&sb, "%s:%d:%d;", t, fi.Size(), fi.ModTime().UnixNano())
	}
	// Stat one-level child SKILL.md / plugin.json files so in-place edits invalidate L0 immediately (~0.8ms)
	for _, pair := range []struct {
		dir  string
		leaf string
	}{
		{paths.GlobalSkillsDir, "SKILL.md"},
		{paths.ConfigSkillsDir, "SKILL.md"},
		{paths.SkillArchiveDir, "SKILL.md"},
		{paths.PluginsDir, "plugin.json"},
		{paths.PluginArchiveDir, "plugin.json"},
	} {
		entries, err := os.ReadDir(pair.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			cf := filepath.Join(pair.dir, e.Name(), pair.leaf)
			if cfi, cerr := os.Stat(cf); cerr == nil {
				fmt.Fprintf(&sb, "%s:%d:%d;", cf, cfi.Size(), cfi.ModTime().UnixNano())
			}
		}
	}
	return sha256Hex([]byte(sb.String()))
}

func LoadL0Fingerprint(paths EnvPaths) (L0Fingerprint, bool) {
	p := filepath.Join(paths.DataDir, "cache", "l0_fingerprint.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return L0Fingerprint{}, false
	}
	var fp L0Fingerprint
	if json.Unmarshal(b, &fp) != nil || fp.Signature == "" {
		return L0Fingerprint{}, false
	}
	return fp, true
}

func SaveL0Fingerprint(paths EnvPaths, fp L0Fingerprint) {
	p := filepath.Join(paths.DataDir, "cache", "l0_fingerprint.json")
	if b, err := json.Marshal(fp); err == nil {
		_ = AtomicWriteFile(p, b, 0o600)
	}
}

// queryLivePluginDisabledMap asks the local Antigravity Language Server for authoritative live plugin enablement
// without ever touching ~/.gemini/config/config.json. Falls back cleanly to nil when offline or in CLI mode.
func queryLivePluginDisabledMap() map[string]bool {
	addr := strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	token := strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	if addr == "" || token == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"http://"+addr+"/exa.language_server_pb.LanguageServerService/GetAllPlugins",
		bytes.NewReader([]byte(`{}`)))
	if err != nil {
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-codeium-csrf-token", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp == nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var payload struct {
		Plugins []struct {
			Path     string `json:"path"`
			Disabled bool   `json:"disabled"`
		} `json:"plugins"`
	}
	if json.NewDecoder(resp.Body).Decode(&payload) != nil {
		return nil
	}
	out := make(map[string]bool, len(payload.Plugins))
	for _, p := range payload.Plugins {
		clean := strings.TrimRight(filepath.ToSlash(p.Path), "/")
		if idx := strings.LastIndexByte(clean, '/'); idx >= 0 && idx+1 < len(clean) {
			out[clean[idx+1:]] = p.Disabled
		}
	}
	return out
}

// ParseSkillFrontmatter extracts YAML frontmatter `name` and `description` without external YAML libraries.
func ParseSkillFrontmatter(raw []byte, fallbackName string) (name, desc string) {
	text := strings.ReplaceAll(string(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})), "\r\n", "\n")
	name = fallbackName
	if !strings.HasPrefix(text, "---\n") {
		return name, ""
	}
	end := strings.Index(text[4:], "\n---")
	if end < 0 {
		return name, ""
	}
	fm := text[4 : 4+end]
	lines := strings.Split(fm, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "name:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "name:"))
			val = strings.Trim(val, `"'`)
			if val != "" {
				name = val
			}
		} else if strings.HasPrefix(trimmed, "description:") {
			rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "description:"))
			if rest == ">-" || rest == ">" || rest == "|-" || rest == "|" || rest == "" {
				var block []string
				for j := i + 1; j < len(lines); j++ {
					l := lines[j]
					if len(l) > 0 && (l[0] == ' ' || l[0] == '\t') {
						block = append(block, strings.TrimSpace(l))
						i = j
					} else if strings.TrimSpace(l) == "" {
						i = j
					} else {
						break
					}
				}
				sep := " "
				if strings.HasPrefix(rest, "|") {
					sep = "\n"
				}
				desc = strings.TrimSpace(strings.Join(block, sep))
			} else {
				desc = strings.Trim(rest, `"'`)
			}
		}
	}
	return name, desc
}

func inferPrefixGroup(name string) string {
	idx := strings.IndexByte(name, '-')
	if idx <= 1 {
		idx = strings.IndexByte(name, '_')
	}
	if idx >= 2 {
		return strings.ToLower(name[:idx])
	}
	return ""
}

func ageDaysFromModTime(t time.Time) int {
	if t.IsZero() {
		return 0
	}
	d := int(time.Since(t).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}

// StripJSONComments removes // and /* */ comments and trailing commas for JSONC manifests like plugin.json.
func StripJSONComments(src []byte) []byte {
	var out bytes.Buffer
	inStr := false
	esc := false
	n := len(src)
	for i := 0; i < n; i++ {
		c := src[i]
		if inStr {
			out.WriteByte(c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			out.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '/' {
			for i < n && src[i] != '\n' {
				i++
			}
			if i < n {
				out.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		out.WriteByte(c)
	}
	cleaned := out.Bytes()
	var final bytes.Buffer
	inStr = false
	esc = false
	for i := 0; i < len(cleaned); i++ {
		c := cleaned[i]
		if inStr {
			final.WriteByte(c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			final.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(cleaned) && (cleaned[j] == ' ' || cleaned[j] == '\t' || cleaned[j] == '\r' || cleaned[j] == '\n') {
				j++
			}
			if j < len(cleaned) && (cleaned[j] == '}' || cleaned[j] == ']') {
				continue
			}
		}
		final.WriteByte(c)
	}
	return final.Bytes()
}

type skillsJSONManifest struct {
	Entries []struct {
		Path        string   `json:"path"`
		IncludeOnly []string `json:"include_only,omitempty"`
		Exclude     []string `json:"exclude,omitempty"`
	} `json:"entries"`
}

func scanSkillDirEntry(skillDir, dirName string, scope AssetScope, sourceLabel, parentPlugin string, allowlist map[string]bool, cache *l1FileCache, dirty *bool) *Asset {
	skillMD := filepath.Join(skillDir, "SKILL.md")
	fi, err := os.Stat(skillMD)
	if err != nil || fi.IsDir() {
		return nil
	}
	lfi, _ := os.Lstat(skillDir)
	isSymlink := lfi != nil && (lfi.Mode()&os.ModeSymlink != 0)
	symlinkTarget := ""
	if isSymlink {
		symlinkTarget, _ = os.Readlink(skillDir)
	}
	age := ageDaysFromModTime(fi.ModTime())
	if lfi != nil {
		if a2 := ageDaysFromModTime(lfi.ModTime()); a2 > 0 && a2 < age {
			age = a2
		}
	}

	ce, hit := cache.Entries[skillMD]
	if !hit || ce.Size != fi.Size() || ce.MtimeNS != fi.ModTime().UnixNano() {
		raw, rerr := os.ReadFile(skillMD)
		if rerr != nil {
			return nil
		}
		nm, ds := ParseSkillFrontmatter(raw, dirName)
		injectedLine := fmt.Sprintf("- %s (%s): %s", nm, skillMD, ds)
		ce = l1CacheEntry{
			Size:             fi.Size(),
			MtimeNS:          fi.ModTime().UnixNano(),
			Name:             nm,
			Description:      ds,
			AlwaysOnTokens:   EstimateTokens(injectedLine),
			OnDemandTokens:   EstimateTokens(string(raw)),
			DescriptionBytes: len(ds),
		}
		cache.Entries[skillMD] = ce
		*dirty = true
	}

	key := "skill:" + dirName
	if scope == ScopeBuiltin {
		key = "builtin-skill:" + dirName
	} else if scope == ScopePlugin && parentPlugin != "" {
		key = "plugin-skill:" + parentPlugin + "/" + dirName
	}
	enabled := scope != ScopeArchived && scope != ScopeWorkspace
	alwaysTok := ce.AlwaysOnTokens
	if !enabled {
		alwaysTok = 0
	}
	injPreview := fmt.Sprintf("- %s (%s): %s", ce.Name, skillMD, ce.Description)

	return &Asset{
		Key:              key,
		ID:               dirName,
		Name:             ce.Name,
		Kind:             KindSkill,
		Scope:            scope,
		SourceLabel:      sourceLabel,
		ParentPlugin:     parentPlugin,
		Path:             skillDir,
		IsSymlink:        isSymlink,
		SymlinkTarget:    symlinkTarget,
		Enabled:          enabled,
		Allowlisted:      allowlist[key] || (parentPlugin != "" && allowlist["plugin:"+parentPlugin]),
		Builtin:          scope == ScopeBuiltin,
		AlwaysOnTokens:   alwaysTok,
		OnDemandTokens:   ce.OnDemandTokens,
		DescriptionBytes: ce.DescriptionBytes,
		Description:      ce.Description,
		InjectedPreview:  injPreview,
		PrefixGroup:      inferPrefixGroup(dirName),
		AgeDays:          age,
	}
}

func scanMCPCacheDir(mcpCacheRoot, serverCacheName string) (tools []MCPToolSummary, lazyListingTok int, fullSchemaTok int) {
	dir := filepath.Join(mcpCacheRoot, serverCacheName)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, 0
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		toolName := strings.TrimSuffix(e.Name(), ".json")
		p := filepath.Join(dir, e.Name())
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			continue
		}
		tok := EstimateTokens(string(b))
		tools = append(tools, MCPToolSummary{
			Name:       toolName,
			Bytes:      len(b),
			Tokens:     tok,
			LoadMode:   "lazy",
			SchemaPath: p,
		})
		names = append(names, toolName)
		fullSchemaTok += tok
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Tokens > tools[j].Tokens })
	if len(names) > 0 {
		listing := fmt.Sprintf("# %s\nLazy:\n%s\n", serverCacheName, strings.Join(names, "\n"))
		lazyListingTok = EstimateTokens(listing)
	}
	return tools, lazyListingTok, fullSchemaTok
}

type DiskScanResult struct {
	Assets         []Asset
	PromptSections []PromptSectionView
	WorkspaceMap   map[string][]string // skillID -> workspaces referencing it in .agents/skills.json
}

func localizedBundleTitles(dirName string, skillCount int) (nameEn, nameZh string) {
	prefix := strings.TrimSuffix(strings.ToLower(dirName), "-suite")
	switch prefix {
	case "lark", "feishu":
		if skillCount > 0 {
			return fmt.Sprintf("Lark / Feishu Suite (%d items)", skillCount), fmt.Sprintf("飞书办公套件 (%d项)", skillCount)
		}
		return "Lark / Feishu Suite", "飞书办公套件"
	default:
		base := formatDisplayName(dirName)
		if skillCount > 0 {
			return fmt.Sprintf("%s (%d items)", base, skillCount), fmt.Sprintf("%s 组合 (%d项)", prefix, skillCount)
		}
		return base, base
	}
}

func ScanDiskAssets(paths EnvPaths, store *StateStore, knownWorkspaces []WorkspaceInfo) DiskScanResult {
	allowlist := store.GetAllowlistMap()
	cache := loadL1Cache(paths)
	cacheDirty := false
	livePluginDisabled := queryLivePluginDisabledMap()

	var assets []Asset
	var sections []PromptSectionView
	usedMCPCacheDirs := make(map[string]bool)

	// Pre-scan workspace .agents/skills.json bindings across telemetry + user-scoped workspaces
	wsPaths := make([]string, 0, len(knownWorkspaces)+4)
	for _, ws := range knownWorkspaces {
		wsPaths = appendUniqueStr(wsPaths, ws.Path)
	}
	for _, extraWS := range store.ListKnownWorkspaces() {
		wsPaths = appendUniqueStr(wsPaths, extraWS)
	}
	wsSkillBindings := make(map[string][]string)
	for _, wsPath := range wsPaths {
		sjPath := filepath.Join(wsPath, ".agents", "skills.json")
		if b, err := os.ReadFile(sjPath); err == nil {
			var mf skillsJSONManifest
			if json.Unmarshal(StripJSONComments(b), &mf) == nil {
				for _, ent := range mf.Entries {
					for _, inc := range ent.IncludeOnly {
						wsSkillBindings[inc] = appendUniqueStr(wsSkillBindings[inc], wsPath)
					}
				}
			}
		}
	}

	// 1. Global Loose Skills (~/.agents/skills & ~/.gemini/config/skills)
	var activeSkillLines []string
	seenGlobalSkills := make(map[string]bool)
	for _, root := range []struct {
		dir   string
		label string
	}{
		{paths.GlobalSkillsDir, "~/.agents/skills"},
		{paths.ConfigSkillsDir, "~/.gemini/config/skills"},
	} {
		entries, err := os.ReadDir(root.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") || seenGlobalSkills[e.Name()] {
				continue
			}
			full := filepath.Join(root.dir, e.Name())
			if a := scanSkillDirEntry(full, e.Name(), ScopeGlobal, root.label, "", allowlist, &cache, &cacheDirty); a != nil {
				seenGlobalSkills[e.Name()] = true
				assets = append(assets, *a)
				activeSkillLines = append(activeSkillLines, a.InjectedPreview)
			}
		}
	}

	// 2. Archived / Workspace-Scoped Skills (~/.gemini/config/archive/skills)
	if entries, err := os.ReadDir(paths.SkillArchiveDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			full := filepath.Join(paths.SkillArchiveDir, e.Name())
			scope := ScopeArchived
			srcLabel := "~/.gemini/config/archive/skills"
			if bound := wsSkillBindings[e.Name()]; len(bound) > 0 && !seenGlobalSkills[e.Name()] {
				scope = ScopeWorkspace
				srcLabel = fmt.Sprintf("Scoped (%d projects)", len(bound))
			}
			if a := scanSkillDirEntry(full, e.Name(), scope, srcLabel, "", allowlist, &cache, &cacheDirty); a != nil {
				if seenGlobalSkills[e.Name()] {
					a.Key = "archived-skill:" + e.Name()
				}
				a.Enabled = false
				a.AlwaysOnTokens = 0
				if scope == ScopeWorkspace {
					a.BoundWorkspaces = wsSkillBindings[a.ID]
				}
				assets = append(assets, *a)
			}
		}
	}

	// 3. Installed Plugins (~/.gemini/config/plugins) & Sleeping Context Hygiene Bundles (~/.gemini/config/archive/bundles)
	seenPlugins := make(map[string]bool)
	for _, pRoot := range []struct {
		dir      string
		archived bool
	}{
		{paths.PluginsDir, false},
		{paths.PluginArchiveDir, true},
	} {
		entries, err := os.ReadDir(pRoot.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || seenPlugins[e.Name()] {
				continue
			}
			dirName := e.Name()
			pDir := filepath.Join(pRoot.dir, dirName)
			manifestBytes, merr := os.ReadFile(filepath.Join(pDir, "plugin.json"))
			if merr != nil {
				continue
			}
			seenPlugins[dirName] = true
			var mf struct {
				Name        string          `json:"name"`
				DisplayName string          `json:"displayName"`
				Description string          `json:"description"`
				Author      json.RawMessage `json:"author"`
				Disabled    bool            `json:"disabled"`
			}
			_ = json.Unmarshal(StripJSONComments(manifestBytes), &mf)
			pName := mf.Name
			if pName == "" {
				pName = dirName
			}
			display := mf.DisplayName
			if display == "" {
				display = pName
			}

			authorStr := strings.ToLower(string(mf.Author))
			managedBundle := pRoot.archived || strings.Contains(authorStr, "context-hygiene") || strings.Contains(mf.Description, "Context Hygiene")

			pEnabled := !mf.Disabled
			if pRoot.archived {
				pEnabled = false
			} else if livePluginDisabled != nil {
				if dis, exists := livePluginDisabled[dirName]; exists {
					pEnabled = !dis
				}
			}
			pKey := "plugin:" + dirName

			pluginAlwaysTok := 0
			pluginOnDemandTok := 0
			bundledSkillCount := 0
			var bundledSkillNames []string
			var pluginPreviewParts []string

			if skEntries, serr := os.ReadDir(filepath.Join(pDir, "skills")); serr == nil {
				for _, se := range skEntries {
					if !se.IsDir() || strings.HasPrefix(se.Name(), ".") {
						continue
					}
					if sa := scanSkillDirEntry(filepath.Join(pDir, "skills", se.Name()), se.Name(), ScopePlugin, "Plugin: "+display, dirName, allowlist, &cache, &cacheDirty); sa != nil {
						bundledSkillCount++
						bundledSkillNames = append(bundledSkillNames, sa.Name)
						if !pEnabled {
							sa.Enabled = false
							sa.AlwaysOnTokens = 0
						} else {
							activeSkillLines = append(activeSkillLines, sa.InjectedPreview)
						}
						pluginAlwaysTok += sa.AlwaysOnTokens
						pluginOnDemandTok += sa.OnDemandTokens
						pluginPreviewParts = append(pluginPreviewParts, sa.InjectedPreview)
					}
				}
			}

			rulesDir := filepath.Join(pDir, "rules")
			if rEntries, rerr := os.ReadDir(rulesDir); rerr == nil {
				for _, re := range rEntries {
					if re.IsDir() || !strings.HasSuffix(strings.ToLower(re.Name()), ".md") {
						continue
					}
					rp := filepath.Join(rulesDir, re.Name())
					if rb, err := os.ReadFile(rp); err == nil {
						rtok := EstimateTokens(string(rb))
						if pEnabled {
							pluginAlwaysTok += rtok
							sections = append(sections, PromptSectionView{
								ID:          "rule:" + dirName + ":" + re.Name(),
								Category:    "rules",
								TitleZh:     fmt.Sprintf("插件规则 · %s (%s)", display, re.Name()),
								TitleEn:     fmt.Sprintf("Plugin Rule · %s (%s)", display, re.Name()),
								SourcePath:  rp,
								Tokens:      rtok,
								Bytes:       len(rb),
								ReadOnly:    false,
								PreviewText: truncatePreview(string(rb), 2400),
							})
						}
						pluginPreviewParts = append(pluginPreviewParts, string(rb))
					}
				}
			}

			var pluginTools []MCPToolSummary
			if mcpBytes, err := os.ReadFile(filepath.Join(pDir, "mcp_config.json")); err == nil {
				var mcpCfg struct {
					MCPServers map[string]json.RawMessage `json:"mcpServers"`
				}
				if json.Unmarshal(StripJSONComments(mcpBytes), &mcpCfg) == nil {
					for srv := range mcpCfg.MCPServers {
						nsName := pName + "_" + srv
						usedMCPCacheDirs[nsName] = true
						usedMCPCacheDirs[srv] = true
						tools, lazyTok, fullTok := scanMCPCacheDir(paths.MCPCacheDir, nsName)
						if len(tools) == 0 {
							tools, lazyTok, fullTok = scanMCPCacheDir(paths.MCPCacheDir, srv)
						}
						if pEnabled {
							if lazyTok == 0 {
								lazyTok = 24
							}
							pluginAlwaysTok += lazyTok
							sections = append(sections, PromptSectionView{
								ID:          "mcp:" + nsName,
								Category:    "mcp",
								TitleZh:     fmt.Sprintf("插件外部工具 · %s (%d 个接口)", nsName, len(tools)),
								TitleEn:     fmt.Sprintf("Plugin MCP · %s (%d tools)", nsName, len(tools)),
								SourcePath:  filepath.Join(pDir, "mcp_config.json"),
								Tokens:      lazyTok,
								Bytes:       len(mcpBytes),
								ReadOnly:    true,
								PreviewText: formatMCPToolsPreview(nsName, tools),
							})
						}
						pluginOnDemandTok += fullTok
						pluginTools = append(pluginTools, tools...)
					}
				}
			}

			pfi, _ := os.Stat(pDir)
			age := 0
			if pfi != nil {
				age = ageDaysFromModTime(pfi.ModTime())
			}

			nameEn := display
			nameZh := display
			descEn := mf.Description
			descZh := mf.Description
			if managedBundle {
				nameEn, nameZh = localizedBundleTitles(dirName, bundledSkillCount)
				descZh = fmt.Sprintf("已合并开关组（包含：%s），可随时一键整组开启或拆回单条。", summarizeNamesZh(bundledSkillNames, 5))
				descEn = fmt.Sprintf("Combined switch group (%s); turn the whole group on or unbundle anytime.", summarizeNamesEn(bundledSkillNames, 5))
			}

			scope := ScopeGlobal
			if !pEnabled && managedBundle {
				scope = ScopeArchived
			}

			assets = append(assets, Asset{
				Key:             pKey,
				ID:              dirName,
				Name:            nameEn,
				NameZh:          nameZh,
				Kind:            KindPlugin,
				Scope:           scope,
				SourceLabel:     pDir,
				ManagedBundle:   managedBundle,
				Path:            pDir,
				Enabled:         pEnabled,
				Allowlisted:     allowlist[pKey] || !managedBundle,
				AlwaysOnTokens:  pluginAlwaysTok,
				OnDemandTokens:  pluginOnDemandTok,
				Description:     descEn,
				DescriptionZh:   descZh,
				InjectedPreview: strings.Join(pluginPreviewParts, "\n\n"),
				ToolCount:       len(pluginTools),
				LazyToolCount:   len(pluginTools),
				TopTools:        limitTopTools(pluginTools, 6),
				CustomLink:      "customization://" + dirName,
				AgeDays:         age,
			})
		}
	}

	// 4. Global Standalone MCP Servers (~/.gemini/config/mcp_config.json + archived in state.db)
	liveMCPMap := make(map[string]json.RawMessage)
	if rawMCP, err := os.ReadFile(paths.GlobalMCPFile); err == nil {
		var parsed struct {
			MCPServers map[string]json.RawMessage `json:"mcpServers"`
		}
		if json.Unmarshal(StripJSONComments(rawMCP), &parsed) == nil && parsed.MCPServers != nil {
			liveMCPMap = parsed.MCPServers
		}
	}
	mcpRegistry, _ := store.ReconcileGlobalMCP(liveMCPMap)
	mcpIDs := make([]string, 0, len(mcpRegistry))
	for id := range mcpRegistry {
		mcpIDs = append(mcpIDs, id)
	}
	sort.Strings(mcpIDs)

	for _, id := range mcpIDs {
		row := mcpRegistry[id]
		usedMCPCacheDirs[id] = true
		tools, lazyTok, fullTok := scanMCPCacheDir(paths.MCPCacheDir, id)
		if lazyTok == 0 {
			lazyTok = 40
		}
		key := "mcp:" + id
		scope := ScopeGlobal
		enabled := !row.Archived
		alwaysTok := lazyTok
		if !enabled {
			scope = ScopeArchived
			alwaysTok = 0
		} else {
			sections = append(sections, PromptSectionView{
				ID:          key,
				Category:    "mcp",
				TitleZh:     fmt.Sprintf("全局外部服务 · %s (%d 个功能)", id, len(tools)),
				TitleEn:     fmt.Sprintf("Global External Service · %s (%d tools)", id, len(tools)),
				SourcePath:  paths.GlobalMCPFile,
				Tokens:      alwaysTok,
				Bytes:       len(row.RawJSON),
				ReadOnly:    false,
				PreviewText: formatMCPToolsPreview(id, tools),
			})
		}
		assets = append(assets, Asset{
			Key:             key,
			ID:              id,
			Name:            id,
			Kind:            KindMCP,
			Scope:           scope,
			SourceLabel:     "~/.gemini/config/mcp_config.json",
			Path:            paths.GlobalMCPFile,
			Enabled:         enabled,
			Allowlisted:     allowlist[key],
			AlwaysOnTokens:  alwaysTok,
			OnDemandTokens:  fullTok,
			Description:     fmt.Sprintf("%d tool endpoints configured", len(tools)),
			DescriptionZh:   fmt.Sprintf("包含 %d 个工具功能接口", len(tools)),
			InjectedPreview: formatMCPToolsPreview(id, tools),
			ToolCount:       len(tools),
			LazyToolCount:   len(tools),
			TopTools:        limitTopTools(tools, 8),
			AgeDays:         int(max64(0, (time.Now().Unix()-row.UpdatedAt)/86400)),
		})
	}

	// 5. Global User Rule (~/.gemini/GEMINI.md)
	if rb, err := os.ReadFile(paths.GlobalGeminiRule); err == nil && len(bytes.TrimSpace(rb)) > 0 {
		rtok := EstimateTokens(string(rb))
		rfi, _ := os.Stat(paths.GlobalGeminiRule)
		age := 0
		if rfi != nil {
			age = ageDaysFromModTime(rfi.ModTime())
		}
		key := "rule:global-gemini"
		summaryLine := firstLineSummary(string(rb))
		assets = append(assets, Asset{
			Key:              key,
			ID:               "global-gemini",
			Name:             "GEMINI.md (Global Custom Rules)",
			NameZh:           "GEMINI.md (全局个人规则)",
			Kind:             KindRule,
			Scope:            ScopeGlobal,
			SourceLabel:      "~/.gemini/GEMINI.md",
			Path:             paths.GlobalGeminiRule,
			Enabled:          true,
			Allowlisted:      true,
			AlwaysOnTokens:   rtok,
			OnDemandTokens:   rtok,
			DescriptionBytes: len(rb),
			Description:      summaryLine,
			DescriptionZh:    summaryLine,
			InjectedPreview:  string(rb),
			AgeDays:          age,
		})
		sections = append(sections, PromptSectionView{
			ID:          key,
			Category:    "rules",
			TitleZh:     "你的全局自定义规则 (GEMINI.md)",
			TitleEn:     "Your Global Custom Rules (GEMINI.md)",
			SourcePath:  paths.GlobalGeminiRule,
			Tokens:      rtok,
			Bytes:       len(rb),
			ReadOnly:    false,
			PreviewText: truncatePreview(string(rb), 3200),
		})
	}

	// 6. Orphaned MCP Schema Cache Directories (~/.gemini/antigravity/mcp/* not linked to any installed plugin or mcp_registry)
	if entries, err := os.ReadDir(paths.MCPCacheDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || usedMCPCacheDirs[e.Name()] {
				continue
			}
			tools, _, fullTok := scanMCPCacheDir(paths.MCPCacheDir, e.Name())
			if len(tools) == 0 {
				continue
			}
			cDir := filepath.Join(paths.MCPCacheDir, e.Name())
			cfi, _ := os.Stat(cDir)
			age := 0
			if cfi != nil {
				age = ageDaysFromModTime(cfi.ModTime())
			}
			key := "orphan-mcp:" + e.Name()
			assets = append(assets, Asset{
				Key:             key,
				ID:              e.Name(),
				Name:            e.Name(),
				Kind:            KindMCP,
				Scope:           ScopeOrphan,
				SourceLabel:     "~/.gemini/antigravity/mcp/" + e.Name(),
				Path:            cDir,
				Enabled:         false,
				Allowlisted:     false,
				AlwaysOnTokens:  0,
				OnDemandTokens:  fullTok,
				Description:     fmt.Sprintf("Leftover local cache from uninstalled tool (%d files)", len(tools)),
				DescriptionZh:   fmt.Sprintf("已卸载工具留下的本地旧缓存（共 %d 个文件）", len(tools)),
				InjectedPreview: formatMCPToolsPreview(e.Name(), tools),
				ToolCount:       len(tools),
				TopTools:        limitTopTools(tools, 6),
				AgeDays:         age,
			})
		}
	}

	// 7. Project Memory / Workspace Resource Bindings (~/.gemini/config/projects/*.json)
	if pEntries, err := os.ReadDir(paths.ProjectsDir); err == nil {
		var projSummaries []string
		totalBytes := 0
		for _, pe := range pEntries {
			if pe.IsDir() || !strings.HasSuffix(pe.Name(), ".json") {
				continue
			}
			pb, rerr := os.ReadFile(filepath.Join(paths.ProjectsDir, pe.Name()))
			if rerr != nil {
				continue
			}
			totalBytes += len(pb)
			var pm struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			_ = json.Unmarshal(pb, &pm)
			label := pm.Name
			if label == "" {
				label = strings.TrimSuffix(pe.Name(), ".json")
			}
			projSummaries = append(projSummaries, fmt.Sprintf("- %s (%s · %d B)", label, pe.Name(), len(pb)))
		}
		if len(projSummaries) > 0 {
			sections = append(sections, PromptSectionView{
				ID:          "memory:projects",
				Category:    "memory",
				TitleZh:     fmt.Sprintf("已记录的本地项目与记忆配置 (%d 个项目)", len(projSummaries)),
				TitleEn:     fmt.Sprintf("Saved Projects & Persistent Memory (%d projects)", len(projSummaries)),
				SourcePath:  paths.ProjectsDir,
				Tokens:      0,
				Bytes:       totalBytes,
				ReadOnly:    true,
				PreviewText: strings.Join(projSummaries, "\n"),
			})
		}
	}

	// 8. Built-in Skills (~/.gemini/antigravity/builtin/skills/*) — Read-Only Reference
	if bEntries, err := os.ReadDir(filepath.Join(paths.BuiltinDir, "skills")); err == nil {
		for _, be := range bEntries {
			if !be.IsDir() || strings.HasPrefix(be.Name(), ".") {
				continue
			}
			full := filepath.Join(paths.BuiltinDir, "skills", be.Name())
			if ba := scanSkillDirEntry(full, be.Name(), ScopeBuiltin, "System Built-in", "", allowlist, &cache, &cacheDirty); ba != nil {
				assets = append(assets, *ba)
				activeSkillLines = append(activeSkillLines, ba.InjectedPreview)
			}
		}
	}

	if len(activeSkillLines) > 0 {
		sort.Strings(activeSkillLines)
		joinedSkills := "Available skills:\n" + strings.Join(activeSkillLines, "\n")
		sections = append(sections, PromptSectionView{
			ID:          "section:skills",
			Category:    "skills",
			TitleZh:     fmt.Sprintf("每次对话发给 AI 的扩展技能目录 (%d 项)", len(activeSkillLines)),
			TitleEn:     fmt.Sprintf("Extension Directory Sent to AI Every Chat (%d items)", len(activeSkillLines)),
			Tokens:      EstimateTokens(joinedSkills),
			Bytes:       len(joinedSkills),
			ReadOnly:    true,
			PreviewText: truncatePreview(joinedSkills, 6000),
		})
	}

	if cacheDirty {
		saveL1Cache(paths, cache)
	}

	return DiskScanResult{
		Assets:         assets,
		PromptSections: sections,
		WorkspaceMap:   wsSkillBindings,
	}
}

func appendUniqueStr(slice []string, val string) []string {
	for _, x := range slice {
		if x == val {
			return slice
		}
	}
	return append(slice, val)
}

func limitTopTools(tools []MCPToolSummary, max int) []MCPToolSummary {
	if len(tools) <= max {
		return tools
	}
	return tools[:max]
}

func formatMCPToolsPreview(server string, tools []MCPToolSummary) string {
	if len(tools) == 0 {
		return fmt.Sprintf("# %s\n(No cached tool schemas on disk)", server)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "# %s (%d tools)\n", server, len(tools))
	for i, t := range tools {
		if i >= 25 {
			fmt.Fprintf(&sb, "... and %d more tools\n", len(tools)-25)
			break
		}
		fmt.Fprintf(&sb, "  %-32s  %5d tok  (%d B)\n", t.Name, t.Tokens, t.Bytes)
	}
	return sb.String()
}

func firstLineSummary(s string) string {
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(strings.TrimLeft(l, "#>-* "))
		if t != "" {
			if len(t) > 120 {
				return t[:120] + "..."
			}
			return t
		}
	}
	return ""
}

func truncatePreview(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := s[:maxBytes]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut + "\n... [truncated]"
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
