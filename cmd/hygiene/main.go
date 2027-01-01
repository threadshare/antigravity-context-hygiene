package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/threadshare/antigravity-context-hygiene/internal/hygiene"
)

//go:embed ui_dist/app.html
var embeddedAppHTML string

const (
	defaultHookTimeoutMS = 3500
	maxJSONRPCLineBytes  = 16 * 1024 * 1024
)

var (
	stdoutMu    sync.Mutex
	hookWritten bool
	errTooLong  = errors.New("json-rpc line exceeds 16 MiB")
)

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `Antigravity Context Hygiene v%s (Pure-Go Static Binary + MCP App UI)

Usage:
  hygiene hook                              Run SessionStart lifecycle hook on stdin JSON
  hygiene mcp [--data-dir=<dir>]            Run zero-leak stdio MCP App UI server
  hygiene status [--json]                   Print context overhead summary & baseline metrics
  hygiene advise [--json]                   Print actionable optimization recommendations
  hygiene reset [--dry-run]                 Converge global items back to baseline allowlist
  hygiene undo                              Undo the most recent context hygiene change
  hygiene version                           Print version
  hygiene help                              Show this help
`, hygiene.Version)
}

func isStdinTTY() bool {
	fd := os.Stdin.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

func stripBOM(b []byte) []byte {
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
}

func runHookMode(dataDir string) int {
	timer := time.AfterFunc(defaultHookTimeoutMS*time.Millisecond, func() {
		stdoutMu.Lock()
		if !hookWritten {
			hookWritten = true
			_, _ = os.Stdout.WriteString("{}\n")
		}
		os.Exit(0)
	})
	defer timer.Stop()

	br := bufio.NewReaderSize(io.LimitReader(os.Stdin, 4*1024*1024), 16*1024)
	if bom, err := br.Peek(3); err == nil && bytes.Equal(bom, []byte{0xEF, 0xBB, 0xBF}) {
		_, _ = br.Discard(3)
	}
	var payload hygiene.HookPayload
	dec := json.NewDecoder(br)
	if err := dec.Decode(&payload); err != nil {
		writeHookOnce([]byte("{}"))
		return 0
	}

	res := hygiene.HandleHook(hygiene.DefaultPaths(dataDir), payload)
	out, err := json.Marshal(res)
	if err != nil {
		writeHookOnce([]byte("{}"))
		return 0
	}
	writeHookOnce(out)
	return 0
}

func writeHookOnce(raw []byte) {
	stdoutMu.Lock()
	defer stdoutMu.Unlock()
	if hookWritten {
		return
	}
	hookWritten = true
	_, _ = os.Stdout.Write(append(raw, '\n'))
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string                `json:"jsonrpc"`
	ID      json.RawMessage       `json:"id"`
	Result  any                   `json:"result,omitempty"`
	Error   *hygiene.JSONRPCError `json:"error,omitempty"`
}

func readBoundedLine(br *bufio.Reader, maxBytes int) ([]byte, error) {
	var out []byte
	for {
		frag, isPrefix, err := br.ReadLine()
		out = append(out, frag...)
		if len(out) > maxBytes {
			for isPrefix && err == nil {
				_, isPrefix, err = br.ReadLine()
			}
			return nil, errTooLong
		}
		if !isPrefix || err != nil {
			return out, err
		}
	}
}

func runMCPServer(dataDir string) int {
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	triggerStop := func() {
		stopOnce.Do(func() { close(stopCh) })
	}
	watchSignalsAndParent(stopCh, triggerStop)

	handler := hygiene.NewMCPHandler(hygiene.DefaultPaths(dataDir), embeddedAppHTML)

	var writeMu sync.Mutex
	writeResp := func(resp rpcResponse) bool {
		b, err := json.Marshal(resp)
		if err != nil {
			return true
		}
		writeMu.Lock()
		_, werr := os.Stdout.Write(append(b, '\n'))
		writeMu.Unlock()
		if werr != nil {
			triggerStop()
			return false
		}
		return true
	}

	reader := bufio.NewReaderSize(os.Stdin, 64*1024)
	var inflight sync.WaitGroup

	for {
		line, err := readBoundedLine(reader, maxJSONRPCLineBytes)
		if errors.Is(err, errTooLong) {
			if !writeResp(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &hygiene.JSONRPCError{Code: -32700, Message: "Request line exceeds 16 MiB"},
			}) {
				break
			}
			continue
		}

		trimmed := bytes.TrimSpace(stripBOM(line))
		if len(trimmed) > 0 {
			var req rpcRequest
			if jerr := json.Unmarshal(trimmed, &req); jerr != nil {
				if !writeResp(rpcResponse{
					JSONRPC: "2.0",
					ID:      json.RawMessage("null"),
					Error:   &hygiene.JSONRPCError{Code: -32700, Message: "Parse error"},
				}) {
					break
				}
			} else if req.Method == "" {
				id := req.ID
				if len(id) == 0 {
					id = json.RawMessage("null")
				}
				if !writeResp(rpcResponse{
					JSONRPC: "2.0",
					ID:      id,
					Error:   &hygiene.JSONRPCError{Code: -32600, Message: "Invalid Request: missing method"},
				}) {
					break
				}
			} else if len(req.ID) > 0 && string(req.ID) != "null" {
				reqCopy := req
				inflight.Add(1)
				go func() {
					defer inflight.Done()
					res, rpcErr := handler.HandleMethod(reqCopy.Method, reqCopy.Params)
					resp := rpcResponse{JSONRPC: "2.0", ID: reqCopy.ID}
					if rpcErr != nil {
						resp.Error = rpcErr
					} else {
						resp.Result = res
					}
					if !writeResp(resp) {
						os.Exit(0)
					}
				}()
			}
		}
		if err != nil {
			break
		}
	}

	inflight.Wait()
	triggerStop()
	return 0
}

func extractDataDirFlag(args []string) (string, []string) {
	var dataDir string
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--data-dir=") {
			dataDir = strings.TrimPrefix(a, "--data-dir=")
		} else if a == "--data-dir" && i+1 < len(args) {
			dataDir = args[i+1]
			i++
		} else {
			rest = append(rest, a)
		}
	}
	return dataDir, rest
}

func main() {
	dataDir, args := extractDataDirFlag(os.Args[1:])
	if len(args) == 0 {
		if !isStdinTTY() {
			os.Exit(runHookMode(dataDir))
		}
		printUsage(os.Stdout)
		return
	}

	cmd := args[0]
	rest := args[1:]
	paths := hygiene.DefaultPaths(dataDir)

	switch cmd {
	case "hook":
		os.Exit(runHookMode(dataDir))
	case "mcp":
		os.Exit(runMCPServer(dataDir))
	case "version", "--version", "-v":
		fmt.Printf("Context Hygiene v%s\n", hygiene.Version)
	case "help", "--help", "-h":
		printUsage(os.Stdout)

	case "status":
		store, err := hygiene.OpenStateStore(paths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer store.Close()
		snap := hygiene.BuildSnapshot(paths, store, "")
		if hasFlag(rest, "--json") {
			b, _ := json.MarshalIndent(snap, "", "  ")
			fmt.Println(string(b))
			return
		}
		fmt.Printf("=== Antigravity Context Hygiene v%s ===\n", hygiene.Version)
		fmt.Printf("Status           : [%s] %s\n", strings.ToUpper(snap.OverallTone), snap.StatusTextEn)
		fmt.Printf("Scan Latency     : %.2f ms\n", snap.ScanMs)
		fmt.Printf("User Always-On   : %d tok (Baseline target: %d tok | Optimizable: %d tok)\n",
			snap.Metrics.AlwaysOnUserTokens, snap.Metrics.BaselineTargetTokens, snap.Metrics.OptimizableTokens)
		fmt.Printf("Rules Budget     : %d / %d tok (%.1f%%)\n",
			snap.Metrics.RulesTokens, snap.Metrics.RulesBudgetLimit, float64(snap.Metrics.RulesTokens*100)/float64(snap.Metrics.RulesBudgetLimit))
		fmt.Printf("System Built-ins : %d tok (read-only) | Turn-1 Observed: %d tok\n",
			snap.Metrics.BuiltinTokens, snap.Metrics.ObservedTurn1Tokens)
		fmt.Printf("Inventory        : %d unpinned global | %d baseline | %d workspace-scoped | %d archived\n",
			snap.Metrics.UnpinnedGlobalCount, snap.Metrics.AllowlistedCount, snap.Metrics.WorkspaceScopedCount, snap.Metrics.ArchivedCount)
		fmt.Printf("Recommendations  : %d active suggestions\n", len(snap.Recommendations))

	case "advise":
		store, err := hygiene.OpenStateStore(paths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer store.Close()
		snap := hygiene.BuildSnapshot(paths, store, "")
		if hasFlag(rest, "--json") {
			b, _ := json.MarshalIndent(snap.Recommendations, "", "  ")
			fmt.Println(string(b))
			return
		}
		if len(snap.Recommendations) == 0 {
			fmt.Println("No optimization recommendations — baseline is clean.")
			return
		}
		for i, r := range snap.Recommendations {
			fmt.Printf("%d. [%s] %s (saves ~%d tok/turn)\n   %s\n", i+1, r.RuleID, r.TitleEn, r.EstimatedSave, r.ReasonEn)
		}

	case "reset":
		store, err := hygiene.OpenStateStore(paths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer store.Close()
		if hasFlag(rest, "--dry-run") {
			snap := hygiene.BuildSnapshot(paths, store, "")
			fmt.Printf("Dry-run Reset to Baseline: would archive %d unpinned global items (~%d tok/turn saved).\n",
				snap.Metrics.UnpinnedGlobalCount, snap.Metrics.OptimizableTokens)
			for _, a := range snap.Assets {
				if a.Enabled && !a.Builtin && !a.Allowlisted && (a.Kind == hygiene.KindSkill || a.Kind == hygiene.KindMCP) && a.ParentPlugin == "" {
					fmt.Printf("  - [%s] %s (%d tok)\n", a.Kind, a.Name, a.AlwaysOnTokens)
				}
			}
			return
		}
		rec, rerr := hygiene.ApplyTargetActiveSet(paths, store, store.GetAllowlistMap(), "常驻纯净基线", "Clean Baseline")
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", rerr)
			os.Exit(1)
		}
		if rec == nil {
			fmt.Println("Already aligned with Clean Baseline.")
			return
		}
		fmt.Printf("Done: %s (saved ~%d tok/turn, tx=%s)\n", rec.SummaryEn, rec.SavedTokens, rec.TxID)

	case "undo":
		store, err := hygiene.OpenStateStore(paths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer store.Close()
		rec, uerr := hygiene.UndoTransaction(paths, store, "")
		if uerr != nil {
			fmt.Fprintf(os.Stderr, "Undo: %v\n", uerr)
			os.Exit(1)
		}
		fmt.Printf("Reverted: %s (tx=%s)\n", rec.SummaryEn, rec.TxID)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q\n\n", cmd)
		printUsage(os.Stderr)
		os.Exit(2)
	}
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}
