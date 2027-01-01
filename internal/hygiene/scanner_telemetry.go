package hygiene

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/encoding/protowire"
)

type convRollupEntry struct {
	Size      int64          `json:"sz"`
	MtimeUnix int64          `json:"mt"`
	LastTs    int64          `json:"ts"`
	Workspace string         `json:"ws,omitempty"`
	SkillHits map[string]int `json:"sk,omitempty"` // skill dir/name -> read activations
	MCPHits   map[string]int `json:"mc,omitempty"` // mcp serverName -> calls
}

type l2UsageCache struct {
	Conversations map[string]convRollupEntry `json:"v2_conversations"`
}

func loadL2UsageCache(paths EnvPaths) l2UsageCache {
	p := filepath.Join(paths.DataDir, "cache", "l2_usage_rollup.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return l2UsageCache{Conversations: make(map[string]convRollupEntry)}
	}
	var c l2UsageCache
	if json.Unmarshal(b, &c) != nil || c.Conversations == nil {
		return l2UsageCache{Conversations: make(map[string]convRollupEntry)}
	}
	return c
}

func saveL2UsageCache(paths EnvPaths, c l2UsageCache) {
	p := filepath.Join(paths.DataDir, "cache", "l2_usage_rollup.json")
	if b, err := json.Marshal(c); err == nil {
		_ = AtomicWriteFile(p, b, 0o600)
	}
}

func openReadOnlySQLite(ctx context.Context, dbPath string, busyMS int) (*sql.DB, error) {
	if _, err := os.Stat(dbPath); err != nil {
		return nil, err
	}
	tryOpen := func(immutable bool) (*sql.DB, error) {
		db, err := sql.Open("sqlite", FormatSQLiteURI(dbPath, true, busyMS, immutable))
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(0)
		if err := db.PingContext(ctx); err != nil {
			_ = db.Close()
			return nil, err
		}
		return db, nil
	}
	if db, err := tryOpen(false); err == nil {
		return db, nil
	}
	if _, walErr := os.Stat(dbPath + "-wal"); walErr == nil {
		return nil, walErr
	}
	return tryOpen(true)
}

func parseWorkspaceURIList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var uris []string
	if strings.HasPrefix(raw, "[") {
		_ = json.Unmarshal([]byte(raw), &uris)
	} else {
		for _, part := range strings.Split(raw, ",") {
			if t := strings.TrimSpace(part); t != "" {
				uris = append(uris, t)
			}
		}
	}
	var paths []string
	for _, u := range uris {
		if strings.HasPrefix(u, "file://") {
			if parsed, err := url.Parse(u); err == nil && parsed.Path != "" {
				p := parsed.Path
				if len(p) >= 3 && p[0] == '/' && isWindowsDrive(p[1:]) {
					p = p[1:]
				}
				paths = appendUniqueStr(paths, filepath.Clean(p))
			}
		} else if filepath.IsAbs(u) {
			paths = appendUniqueStr(paths, filepath.Clean(u))
		}
	}
	return paths
}

func parseFlexibleTime(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999+00:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.Unix()
		}
	}
	return 0
}

type AssetUsageStat struct {
	Uses14d         int
	Uses30d         int
	LastUsedTs      int64
	TopWorkspace    string
	TopWorkspacePct int
}

type TelemetrySummary struct {
	Workspaces           []WorkspaceInfo
	RecentSessions       []SessionOption
	ActiveRunningCount   int
	LatestTurn1Tokens    int
	UsageBySkill         map[string]AssetUsageStat
	UsageByMCP           map[string]AssetUsageStat
	SessionLoadedKeys    map[string]bool // Non-nil when a specific sessionConversationID is queried
	SessionPromptTags    []string
}

var (
	reSkillPath  = regexp.MustCompile(`\\?"(?:Absolute)?Path\\?"\s*:\s*\\?"[^"\\]*/skills/([A-Za-z0-9._\-]+)/SKILL\.md\\?"`)
	reMCPServer  = regexp.MustCompile(`\\?"ServerName\\?"\s*:\s*\\?"([A-Za-z0-9._\-]+)\\?"`)
	reTurn1Input = regexp.MustCompile(`"type":"PLANNER_RESPONSE"[^\n]*?"input_tokens":(\d+)(?:,"cache_read_tokens":(\d+))?`)
)

// CollectTelemetry reads local Antigravity SQLite summaries & transcripts on a best-effort read-only basis.
// If SQLite files are absent or schemas shift in future releases, it degrades gracefully without failing.
func CollectTelemetry(paths EnvPaths, selectedSessionID string) TelemetrySummary {
	out := TelemetrySummary{
		UsageBySkill: make(map[string]AssetUsageStat),
		UsageByMCP:   make(map[string]AssetUsageStat),
	}

	now := time.Now().Unix()
	cutoff30d := now - 30*86400
	cutoff14d := now - 14*86400

	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	type convMeta struct {
		id         string
		title      string
		workspace  string
		appDataDir string
		lastTs     int64
		isSub      bool
		running    bool
	}
	var recentConvs []convMeta
	convAppDir := make(map[string]string)
	wsAgg := make(map[string]*WorkspaceInfo)

	if db, err := openReadOnlySQLite(ctx, paths.ConvSummariesDB, 250); err == nil {
		hasAppDataDir := true
		rows, qerr := db.QueryContext(ctx, `SELECT conversation_id, title, workspace_uris, last_modified_time, parent_conversation_id, not_fully_idle, app_data_dir
			FROM conversation_summaries ORDER BY last_modified_time DESC LIMIT 220`)
		if qerr != nil {
			hasAppDataDir = false
			rows, qerr = db.QueryContext(ctx, `SELECT conversation_id, title, workspace_uris, last_modified_time, parent_conversation_id, not_fully_idle
				FROM conversation_summaries ORDER BY last_modified_time DESC LIMIT 220`)
		}
		if qerr == nil {
			for rows.Next() {
				var cid, title, wsRaw, lastMod, parentID, appDir string
				var notIdle any
				var serr error
				if hasAppDataDir {
					serr = rows.Scan(&cid, &title, &wsRaw, &lastMod, &parentID, &notIdle, &appDir)
				} else {
					serr = rows.Scan(&cid, &title, &wsRaw, &lastMod, &parentID, &notIdle)
				}
				if serr != nil {
					continue
				}
				ts := parseFlexibleTime(lastMod)
				wsPaths := parseWorkspaceURIList(wsRaw)
				primaryWS := ""
				for _, wp := range wsPaths {
					if strings.Contains(wp, "/.gemini/antigravity/brain/") || strings.Contains(wp, "/.gemini/antigravity-cli/brain/") {
						continue
					}
					if fi, err := os.Stat(wp); err == nil && fi.IsDir() {
						if primaryWS == "" {
							primaryWS = wp
						}
						info, exists := wsAgg[wp]
						if !exists {
							info = &WorkspaceInfo{Path: wp, Name: filepath.Base(wp)}
							wsAgg[wp] = info
						}
						info.SessionCount++
						if ts > info.LastActiveTs {
							info.LastActiveTs = ts
						}
					}
				}
				isRunning := false
				switch v := notIdle.(type) {
				case int64:
					isRunning = v != 0
				case bool:
					isRunning = v
				}
				if isRunning && (now-ts) < 900 {
					out.ActiveRunningCount++
				}
				appDir = strings.TrimSpace(appDir)
				if appDir != "" {
					convAppDir[cid] = appDir
				}
				recentConvs = append(recentConvs, convMeta{
					id:         cid,
					title:      title,
					workspace:  primaryWS,
					appDataDir: appDir,
					lastTs:     ts,
					isSub:      parentID != "",
					running:    isRunning && (now-ts) < 900,
				})
			}
			rows.Close()
		}
		_ = db.Close()
	}

	for _, w := range wsAgg {
		out.Workspaces = append(out.Workspaces, *w)
	}
	sort.Slice(out.Workspaces, func(i, j int) bool {
		if out.Workspaces[i].LastActiveTs != out.Workspaces[j].LastActiveTs {
			return out.Workspaces[i].LastActiveTs > out.Workspaces[j].LastActiveTs
		}
		return out.Workspaces[i].SessionCount > out.Workspaces[j].SessionCount
	})

	// Build RecentSessions list (top 15 root sessions)
	for _, c := range recentConvs {
		if c.isSub {
			continue
		}
		if len(out.RecentSessions) < 15 {
			short := c.id
			if len(short) > 8 {
				short = short[:8]
			}
			title := strings.TrimSpace(c.title)
			if title == "" {
				title = "Untitled Session"
			}
			out.RecentSessions = append(out.RecentSessions, SessionOption{
				ConversationID: c.id,
				ShortID:        short,
				Title:          title,
				Workspace:      c.workspace,
				LastActiveTs:   c.lastTs,
				IsRunning:      c.running,
			})
		}
	}

	// L2 Incremental Rollup of Skill & MCP activations from brain/<cid>/.system_generated/logs/transcript.jsonl
	l2 := loadL2UsageCache(paths)
	l2Dirty := false
	scannedNew := 0

	for _, c := range recentConvs {
		if c.lastTs > 0 && c.lastTs < cutoff30d {
			continue
		}
		trPath, _ := findConversationAssetPaths(paths, c.id, c.appDataDir)
		if trPath == "" {
			continue
		}
		fi, err := os.Stat(trPath)
		if err != nil || fi.IsDir() {
			continue
		}
		prev, ok := l2.Conversations[c.id]
		if !ok || prev.Size != fi.Size() || prev.MtimeUnix != fi.ModTime().Unix() {
			if scannedNew >= 40 {
				// Bound cold scan budget to <25ms per call
				if ok {
					continue
				}
				break
			}
			skHits, mcpHits := extractUsageFromTranscript(trPath)
			ts := c.lastTs
			if ts == 0 {
				ts = fi.ModTime().Unix()
			}
			l2.Conversations[c.id] = convRollupEntry{
				Size:      fi.Size(),
				MtimeUnix: fi.ModTime().Unix(),
				LastTs:    ts,
				Workspace: c.workspace,
				SkillHits: skHits,
				MCPHits:   mcpHits,
			}
			l2Dirty = true
			scannedNew++
		}
	}
	if l2Dirty {
		saveL2UsageCache(paths, l2)
	}

	// Aggregate 14d/30d counts and workspace affinity
	skWS := make(map[string]map[string]int)
	mcpWS := make(map[string]map[string]int)

	for _, entry := range l2.Conversations {
		if entry.LastTs < cutoff30d {
			continue
		}
		in14d := entry.LastTs >= cutoff14d
		for sk, cnt := range entry.SkillHits {
			st := out.UsageBySkill[sk]
			st.Uses30d += cnt
			if in14d {
				st.Uses14d += cnt
			}
			if entry.LastTs > st.LastUsedTs {
				st.LastUsedTs = entry.LastTs
			}
			out.UsageBySkill[sk] = st
			if entry.Workspace != "" {
				if skWS[sk] == nil {
					skWS[sk] = make(map[string]int)
				}
				skWS[sk][entry.Workspace] += cnt
			}
		}
		for srv, cnt := range entry.MCPHits {
			st := out.UsageByMCP[srv]
			st.Uses30d += cnt
			if in14d {
				st.Uses14d += cnt
			}
			if entry.LastTs > st.LastUsedTs {
				st.LastUsedTs = entry.LastTs
			}
			out.UsageByMCP[srv] = st
			if entry.Workspace != "" {
				if mcpWS[srv] == nil {
					mcpWS[srv] = make(map[string]int)
				}
				mcpWS[srv][entry.Workspace] += cnt
			}
		}
	}

	for sk, st := range out.UsageBySkill {
		topW, pct := computeTopShare(skWS[sk])
		st.TopWorkspace = topW
		st.TopWorkspacePct = pct
		out.UsageBySkill[sk] = st
	}
	for srv, st := range out.UsageByMCP {
		topW, pct := computeTopShare(mcpWS[srv])
		st.TopWorkspace = topW
		st.TopWorkspacePct = pct
		out.UsageByMCP[srv] = st
	}

	// Best-effort Turn-1 token telemetry & live session customization manifest from conversations/<id>.db
	targetConv := selectedSessionID
	if targetConv == "" && len(out.RecentSessions) > 0 {
		targetConv = out.RecentSessions[0].ConversationID
	}
	if targetConv != "" {
		trPath, convDB := findConversationAssetPaths(paths, targetConv, convAppDir[targetConv])
		turn1 := extractFirstTurnFromTranscript(trPath)
		out.LatestTurn1Tokens = turn1
		// Only open heavy per-conversation .db when explicitly inspecting a session snapshot or if transcript lacked Turn-1 tokens
		if (selectedSessionID != "" || turn1 == 0) && convDB != "" {
			sqlTurn1, loadedKeys, promptTags := inspectConversationSQLite(convDB)
			if out.LatestTurn1Tokens == 0 {
				out.LatestTurn1Tokens = sqlTurn1
			}
			if selectedSessionID != "" && len(loadedKeys) > 0 {
				out.SessionLoadedKeys = loadedKeys
			}
			out.SessionPromptTags = promptTags
		}
	}

	return out
}

func surfaceDataRoots(paths EnvPaths, appDataDir string) []string {
	var roots []string
	addRoot := func(dir string) {
		if dir == "" {
			return
		}
		clean := filepath.Clean(dir)
		for _, r := range roots {
			if r == clean {
				return
			}
		}
		roots = append(roots, clean)
	}

	dir := strings.TrimSpace(appDataDir)
	if dir != "" && !strings.ContainsAny(dir, `/\`) && dir != "." && dir != ".." && paths.GeminiDir != "" {
		if dir == "antigravity" && paths.AntigravityDir != "" {
			addRoot(paths.AntigravityDir)
		} else {
			addRoot(filepath.Join(paths.GeminiDir, dir))
		}
	}
	if paths.AntigravityDir != "" {
		addRoot(paths.AntigravityDir)
	}
	if paths.GeminiDir != "" {
		for _, sub := range []string{"antigravity", "antigravity-cli", "antigravity-ide"} {
			addRoot(filepath.Join(paths.GeminiDir, sub))
		}
	}
	return roots
}

func findConversationAssetPaths(paths EnvPaths, convID, appDataDir string) (transcriptPath, convDBPath string) {
	if convID == "" || strings.ContainsAny(convID, `/\`) || strings.Contains(convID, "..") {
		return "", ""
	}
	for _, root := range surfaceDataRoots(paths, appDataDir) {
		if transcriptPath == "" {
			cand := filepath.Join(root, "brain", convID, ".system_generated", "logs", "transcript.jsonl")
			if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
				transcriptPath = cand
			}
		}
		if convDBPath == "" {
			cand := filepath.Join(root, "conversations", convID+".db")
			if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
				convDBPath = cand
			}
		}
		if transcriptPath != "" && convDBPath != "" {
			break
		}
	}
	return transcriptPath, convDBPath
}

func extractFirstTurnFromTranscript(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	buf := make([]byte, 32*1024)
	n, _ := f.Read(buf)
	if n <= 0 {
		return 0
	}
	if m := reTurn1Input.FindStringSubmatch(string(buf[:n])); len(m) >= 2 {
		inTok, _ := strconv.Atoi(m[1])
		cacheTok := 0
		if len(m) >= 3 && m[2] != "" {
			cacheTok, _ = strconv.Atoi(m[2])
		}
		return inTok + cacheTok
	}
	return 0
}

func extractUsageFromTranscript(path string) (skills map[string]int, mcps map[string]int) {
	// Read up to 512 KiB of transcript.jsonl to keep latency sub-millisecond per file
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	buf := make([]byte, 512*1024)
	n, _ := f.Read(buf)
	if n <= 0 {
		return nil, nil
	}
	content := string(buf[:n])

	for _, m := range reSkillPath.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			if skills == nil {
				skills = make(map[string]int)
			}
			skills[m[1]]++
		}
	}
	for _, m := range reMCPServer.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 {
			if mcps == nil {
				mcps = make(map[string]int)
			}
			mcps[m[1]]++
		}
	}
	return skills, mcps
}

func computeTopShare(m map[string]int) (string, int) {
	if len(m) == 0 {
		return "", 0
	}
	total := 0
	bestW := ""
	bestC := 0
	for w, c := range m {
		total += c
		if c > bestC {
			bestC = c
			bestW = w
		}
	}
	if total == 0 {
		return "", 0
	}
	return bestW, (bestC * 100) / total
}

// inspectConversationSQLite extracts Turn-1 input token telemetry and resolved customizations
// from conversations/<id>.db using official protowire on a strictly best-effort read-only basis.
func inspectConversationSQLite(dbPath string) (turn1Tokens int, loadedKeys map[string]bool, promptTags []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	db, err := openReadOnlySQLite(ctx, dbPath, 150)
	if err != nil {
		return 0, nil, nil
	}
	defer db.Close()

	// 1. Decode gen_metadata idx=0 for Turn-1 input tokens
	var genBlob []byte
	if db.QueryRowContext(ctx, `SELECT data FROM gen_metadata ORDER BY idx ASC LIMIT 1`).Scan(&genBlob) == nil && len(genBlob) > 0 {
		turn1Tokens = extractFirstTurnInputTokens(genBlob)
	}

	// 2. Decode executor_metadata idx=0 for field 18.1 (resolved customizations) & 10.1.46.2 (prompt section tags)
	var execBlob []byte
	if db.QueryRowContext(ctx, `SELECT data FROM executor_metadata ORDER BY idx DESC LIMIT 1`).Scan(&execBlob) == nil && len(execBlob) > 0 {
		loadedKeys, promptTags = decodeExecutorMetadataSnapshot(execBlob)
	}
	return turn1Tokens, loadedKeys, promptTags
}

func extractFirstTurnInputTokens(blob []byte) int {
	// Walk protobuf recursively looking for usage message with plausible Turn-1 prompt tokens (1500..250000)
	best := 0
	var walk func(b []byte, depth int)
	walk = func(b []byte, depth int) {
		if depth > 5 {
			return
		}
		var f1, f2, f3 uint64
		has1, has2 := false, false
		rem := b
		for len(rem) > 0 {
			num, typ, n := protowire.ConsumeTag(rem)
			if n < 0 {
				return
			}
			rem = rem[n:]
			switch typ {
			case protowire.VarintType:
				v, vn := protowire.ConsumeVarint(rem)
				if vn < 0 {
					return
				}
				rem = rem[vn:]
				if num == 1 {
					f1, has1 = v, true
				} else if num == 2 {
					f2, has2 = v, true
				} else if num == 3 {
					f3 = v
				}
			case protowire.BytesType:
				sub, bn := protowire.ConsumeBytes(rem)
				if bn < 0 {
					return
				}
				rem = rem[bn:]
				if !utf8.Valid(sub) || bytesContainsNonPrintable(sub) {
					walk(sub, depth+1)
				}
			case protowire.Fixed32Type:
				_, fn := protowire.ConsumeFixed32(rem)
				if fn < 0 {
					return
				}
				rem = rem[fn:]
			case protowire.Fixed64Type:
				_, fn := protowire.ConsumeFixed64(rem)
				if fn < 0 {
					return
				}
				rem = rem[fn:]
			default:
				return
			}
		}
		if has1 && has2 && f1 >= 1500 && f1 <= 300000 && f2 <= 100000 {
			cand := int(f1)
			if f3 >= f1 && f3 <= 400000 && f3 == f1+f2 {
				cand = int(f1)
			}
			if cand > best {
				best = cand
			}
		}
	}
	walk(blob, 0)
	return best
}

func bytesContainsNonPrintable(b []byte) bool {
	for _, c := range b {
		if c < 9 || (c > 13 && c < 32) {
			return true
		}
	}
	return false
}

func decodeExecutorMetadataSnapshot(blob []byte) (loaded map[string]bool, tags []string) {
	loaded = make(map[string]bool)
	rem := blob
	for len(rem) > 0 {
		num, typ, n := protowire.ConsumeTag(rem)
		if n < 0 {
			break
		}
		rem = rem[n:]
		if typ == protowire.BytesType {
			sub, bn := protowire.ConsumeBytes(rem)
			if bn < 0 {
				break
			}
			rem = rem[bn:]
			if num == 18 {
				decodeField18Manifest(sub, loaded)
			} else if num == 10 {
				tags = decodeField10PromptTags(sub)
			}
		} else {
			vn := protowire.ConsumeFieldValue(num, typ, rem)
			if vn < 0 {
				break
			}
			rem = rem[vn:]
		}
	}
	return loaded, tags
}

func decodeField18Manifest(b []byte, loaded map[string]bool) {
	for len(b) > 0 {
		num, typ, n := protowire.ConsumeTag(b)
		if n < 0 {
			return
		}
		b = b[n:]
		if num == 1 && typ == protowire.BytesType {
			item, bn := protowire.ConsumeBytes(b)
			if bn < 0 {
				return
			}
			b = b[bn:]
			var cType, scope uint64
			var name, path string
			ir := item
			for len(ir) > 0 {
				fn, ft, in := protowire.ConsumeTag(ir)
				if in < 0 {
					break
				}
				ir = ir[in:]
				if ft == protowire.VarintType {
					v, vn := protowire.ConsumeVarint(ir)
					if vn < 0 {
						break
					}
					ir = ir[vn:]
					if fn == 1 {
						cType = v
					} else if fn == 4 {
						scope = v
					}
				} else if ft == protowire.BytesType {
					sv, sn := protowire.ConsumeBytes(ir)
					if sn < 0 {
						break
					}
					ir = ir[sn:]
					if fn == 2 {
						name = string(sv)
					} else if fn == 3 {
						path = string(sv)
					}
				} else {
					vn := protowire.ConsumeFieldValue(fn, ft, ir)
					if vn < 0 {
						break
					}
					ir = ir[vn:]
				}
			}
			switch cType {
			case 3: // Skill
				dirBase := filepath.Base(filepath.Dir(path))
				if scope == 1 {
					loaded["builtin-skill:"+dirBase] = true
				} else {
					loaded["skill:"+dirBase] = true
				}
				if name != "" {
					loaded["skill:"+name] = true
				}
			case 5: // Plugin
				dirBase := filepath.Base(path)
				if dirBase != "" && dirBase != "." {
					loaded["plugin:"+dirBase] = true
				}
				if name != "" {
					loaded["plugin:"+name] = true
				}
			case 7: // MCP
				if name != "" {
					loaded["mcp:"+name] = true
				}
			case 1: // Rule
				if strings.HasSuffix(path, "/.gemini/GEMINI.md") {
					loaded["rule:global-gemini"] = true
				}
			}
		} else {
			vn := protowire.ConsumeFieldValue(num, typ, b)
			if vn < 0 {
				return
			}
			b = b[vn:]
		}
	}
}

func decodeField10PromptTags(f10 []byte) []string {
	var f10_1 []byte
	for len(f10) > 0 {
		num, typ, n := protowire.ConsumeTag(f10)
		if n < 0 {
			return nil
		}
		f10 = f10[n:]
		if num == 1 && typ == protowire.BytesType {
			v, bn := protowire.ConsumeBytes(f10)
			if bn < 0 {
				return nil
			}
			f10_1 = v
			break
		}
		vn := protowire.ConsumeFieldValue(num, typ, f10)
		if vn < 0 {
			return nil
		}
		f10 = f10[vn:]
	}
	var f46 []byte
	for len(f10_1) > 0 {
		num, typ, n := protowire.ConsumeTag(f10_1)
		if n < 0 {
			return nil
		}
		f10_1 = f10_1[n:]
		if num == 46 && typ == protowire.BytesType {
			v, bn := protowire.ConsumeBytes(f10_1)
			if bn < 0 {
				return nil
			}
			f46 = v
			break
		}
		vn := protowire.ConsumeFieldValue(num, typ, f10_1)
		if vn < 0 {
			return nil
		}
		f10_1 = f10_1[vn:]
	}
	var tags []string
	for len(f46) > 0 {
		num, typ, n := protowire.ConsumeTag(f46)
		if n < 0 {
			break
		}
		f46 = f46[n:]
		if num == 2 && typ == protowire.BytesType {
			msg, bn := protowire.ConsumeBytes(f46)
			if bn < 0 {
				break
			}
			f46 = f46[bn:]
			for len(msg) > 0 {
				mn, mt, in := protowire.ConsumeTag(msg)
				if in < 0 {
					break
				}
				msg = msg[in:]
				if mn == 1 && mt == protowire.BytesType {
					sv, sn := protowire.ConsumeBytes(msg)
					if sn < 0 {
						break
					}
					tags = append(tags, string(sv))
					break
				}
				vn := protowire.ConsumeFieldValue(mn, mt, msg)
				if vn < 0 {
					break
				}
				msg = msg[vn:]
			}
		} else {
			vn := protowire.ConsumeFieldValue(num, typ, f46)
			if vn < 0 {
				break
			}
			f46 = f46[vn:]
		}
	}
	return tags
}
