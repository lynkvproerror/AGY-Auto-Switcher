package idlegate

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// ProcessInfo represents a running OS process snapshot needed for RAN detection.
type ProcessInfo struct {
	PID         uint32
	PPID        uint32
	ExeName     string
	CommandLine string
}

// State captures a point-in-time evaluation of whether Antigravity is busy, tracking root agents and subagents separately.
type State struct {
	Busy                bool      `json:"busy"`
	Reason              string    `json:"reason"`
	ActiveRanPIDs       []uint32  `json:"active_ran_pids"`
	ActiveRanCount      int       `json:"active_ran_count"`
	ActiveAgentCount    int       `json:"active_agent_count"`
	ActiveSubagentCount int       `json:"active_subagent_count"`
	ActiveTurnCount     int       `json:"active_turn_count"`
	TurnSource          string    `json:"turn_source,omitempty"`
	QuotaStalled        bool      `json:"quota_stalled,omitempty"`
	CheckedAt           time.Time `json:"checked_at"`
}

// ProcessScanner returns the active OS process list.
type ProcessScanner func() ([]ProcessInfo, error)

// TurnQuerier returns the number of active non-killed running conversations modified >= cutoff.
type TurnQuerier func(freshSince time.Time) (int, error)

// HybridTurnQuerier returns active running conversation count plus telemetry source identifier.
type HybridTurnQuerier func(freshSince time.Time) (int, string, error)

// DetailedTurnQuerier returns separate root agent count and child subagent count plus telemetry source identifier.
type DetailedTurnQuerier func(freshSince time.Time) (rootCount int, subagentCount int, source string, err error)

// MidTurnChecker reports conversations currently in a brief pause between tool completion and next planner step.
type MidTurnChecker func(now time.Time) (int, error)

// QuotaStalledChecker reports whether a live conversation halted cleanly due to AI credits/quota exhaustion.
type QuotaStalledChecker func(now time.Time) (bool, error)

// DetectorOption customizes Detector dependencies for production or testing.
type DetectorOption func(*Detector)

// Detector checks Antigravity child processes and live conversation state for active RAN/turns.
type Detector struct {
	scanProcs         ProcessScanner
	queryDetailed     DetailedTurnQuerier
	midTurnCheck      MidTurnChecker
	quotaStalledCheck QuotaStalledChecker
	customTurnQuerier bool
	customMidTurn     bool
	customQuotaStall  bool
	clock             func() time.Time
	turnFreshWindow   time.Duration
}

// WithProcessScanner injects a custom process scanner.
func WithProcessScanner(fn ProcessScanner) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.scanProcs = fn
		}
	}
}

// WithTurnQuerier injects a custom conversation DB turn querier (labelled sqlite_fallback).
func WithTurnQuerier(fn TurnQuerier) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.customTurnQuerier = true
			d.queryDetailed = func(cutoff time.Time) (int, int, string, error) {
				n, err := fn(cutoff)
				return n, 0, TurnSourceSQLiteFallback, err
			}
		}
	}
}

// WithHybridTurnQuerier injects an RPC/fallback turn querier reporting both count and source.
func WithHybridTurnQuerier(fn HybridTurnQuerier) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.customTurnQuerier = true
			d.queryDetailed = func(cutoff time.Time) (int, int, string, error) {
				n, src, err := fn(cutoff)
				return n, 0, src, err
			}
		}
	}
}

// WithDetailedTurnQuerier injects a turn querier reporting separate root agent and subagent counts.
func WithDetailedTurnQuerier(fn DetailedTurnQuerier) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.customTurnQuerier = true
			d.queryDetailed = fn
		}
	}
}

// WithMidTurnChecker injects an inter-step transcript pause checker.
func WithMidTurnChecker(fn MidTurnChecker) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.customMidTurn = true
			d.midTurnCheck = fn
		}
	}
}

// WithQuotaStalledChecker injects a terminal AI-credits/quota stall checker.
func WithQuotaStalledChecker(fn QuotaStalledChecker) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.customQuotaStall = true
			d.quotaStalledCheck = fn
		}
	}
}

// WithClock injects a custom wall-clock source for deterministic testing.
func WithClock(fn func() time.Time) DetectorOption {
	return func(d *Detector) {
		if fn != nil {
			d.clock = fn
		}
	}
}

// NewDetector creates a Detector wired to Windows process + live RPC (SQLite fallback) defaults unless overridden.
func NewDetector(opts ...DetectorOption) *Detector {
	d := &Detector{
		scanProcs:         defaultScanProcesses,
		queryDetailed:     defaultQueryDetailedLiveTurns,
		midTurnCheck:      defaultQueryMidTurnTurns,
		quotaStalledCheck: defaultQueryQuotaStalled,
		clock:             time.Now,
		turnFreshWindow:   90 * time.Second,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(d)
		}
	}
	if d.customTurnQuerier && !d.customMidTurn {
		d.midTurnCheck = nil
	}
	if d.customTurnQuerier && !d.customQuotaStall {
		d.quotaStalledCheck = nil
	}
	return d
}

// Probe evaluates Antigravity BUSY/IDLE state across process tree and live conversation/subagent state.
func (d *Detector) Probe() State {
	now := d.clock()
	state := State{
		CheckedAt: now,
	}

	if d.scanProcs != nil {
		if procs, err := d.scanProcs(); err == nil {
			state.ActiveRanPIDs = findActiveRanPIDs(procs)
			state.ActiveRanCount = len(state.ActiveRanPIDs)
		}
	}

	if d.queryDetailed != nil {
		cutoff := now.UTC().Add(-d.turnFreshWindow)
		if roots, subs, src, err := d.queryDetailed(cutoff); err == nil {
			state.TurnSource = src
			if roots > 0 {
				state.ActiveAgentCount = roots
			}
			if subs > 0 {
				state.ActiveSubagentCount = subs
			}
			state.ActiveTurnCount = state.ActiveAgentCount + state.ActiveSubagentCount
		}
	}
	if state.ActiveTurnCount == 0 && d.midTurnCheck != nil {
		if mid, err := d.midTurnCheck(now); err == nil && mid > 0 {
			state.ActiveAgentCount = mid
			state.ActiveTurnCount = mid
			if state.TurnSource == "" || state.TurnSource == TurnSourceLanguageServerRPC || state.TurnSource == TurnSourceSQLiteFallback {
				state.TurnSource = TurnSourceTranscriptMidTurn
			}
		}
	}
	if state.ActiveRanCount == 0 && state.ActiveTurnCount == 0 && d.quotaStalledCheck != nil {
		if stalled, err := d.quotaStalledCheck(now); err == nil && stalled {
			state.QuotaStalled = true
		}
	}

	switch {
	case state.ActiveRanCount > 0 && state.ActiveSubagentCount > 0:
		state.Busy = true
		state.Reason = fmt.Sprintf("Đang chạy %d Agent, %d Subagent và %d tiến trình con", state.ActiveAgentCount, state.ActiveSubagentCount, state.ActiveRanCount)
	case state.ActiveRanCount > 0 && state.ActiveTurnCount > 0:
		state.Busy = true
		state.Reason = fmt.Sprintf("Đang chạy %d Agent và %d tiến trình con", state.ActiveAgentCount, state.ActiveRanCount)
	case state.ActiveRanCount > 0:
		state.Busy = true
		state.Reason = fmt.Sprintf("Đang chạy %d tiến trình con trong Antigravity", state.ActiveRanCount)
	case state.ActiveSubagentCount > 0:
		state.Busy = true
		state.Reason = fmt.Sprintf("Đang chạy %d Agent và %d Subagent", state.ActiveAgentCount, state.ActiveSubagentCount)
	case state.ActiveTurnCount > 0 && state.TurnSource == TurnSourceTranscriptMidTurn:
		state.Busy = true
		state.Reason = "Phiên Antigravity đang chuyển tiếp giữa các bước"
	case state.ActiveTurnCount > 0:
		state.Busy = true
		state.Reason = fmt.Sprintf("Đang chạy %d phiên Agent", state.ActiveAgentCount)
	default:
		state.Busy = false
		state.Reason = "Rảnh — sẵn sàng chuyển an toàn"
	}

	return state
}

func isLanguageServerName(exeName string) bool {
	base := strings.ToLower(strings.TrimSpace(filepath.Base(exeName)))
	return strings.HasPrefix(base, "language_server")
}

func isIgnoredHelperName(exeName string) bool {
	base := strings.ToLower(strings.TrimSpace(filepath.Base(exeName)))
	switch base {
	case "conhost.exe", "werfault.exe", "wermgr.exe", "csrss.exe", "openconsole.exe":
		return true
	}
	return isLanguageServerName(base)
}

func isPermanentHelperExecutable(exeName string) bool {
	base := strings.ToLower(strings.TrimSpace(filepath.Base(exeName)))
	if base == "windows-mcp.exe" || strings.HasSuffix(base, "-mcp.exe") || strings.HasSuffix(base, "_mcp.exe") {
		return true
	}
	return false
}

func isPermanentSidecarCommand(cmdLine string) bool {
	low := strings.ToLower(cmdLine)
	if low == "" {
		return false
	}
	markers := []string{
		"sidecar_sdk",
		"register_loader.js",
		"agy-node.cmd",
		"mcp-server",
		"modelcontextprotocol",
		"chrome-devtools-mcp",
		"language_server",
		"fl_studio_mcp",
		"fl-studio-mcp",
		"windows-mcp",
		"gitnexus",
		"codegraph",
		"serve --mcp",
		".mcp.server",
		"_mcp.server",
	}
	for _, m := range markers {
		if strings.Contains(low, m) {
			return true
		}
	}
	return false
}

func isRanShellName(exeName string) bool {
	base := strings.ToLower(strings.TrimSpace(filepath.Base(exeName)))
	switch base {
	case "pwsh.exe", "powershell.exe", "bash.exe", "sh.exe", "zsh.exe", "wsl.exe":
		return true
	}
	return false
}

func isRanRunnerName(exeName string) bool {
	if isRanShellName(exeName) {
		return true
	}
	base := strings.ToLower(strings.TrimSpace(filepath.Base(exeName)))
	switch base {
	case "cmd.exe",
		"python.exe", "python3.exe", "py.exe",
		"go.exe", "cargo.exe", "rustc.exe", "node.exe", "npm.exe", "npx.exe", "pnpm.exe", "bun.exe",
		"pytest.exe", "dotnet.exe", "msbuild.exe", "make.exe", "cmake.exe", "ninja.exe", "git.exe":
		return true
	}
	return false
}

func findActiveRanPIDs(procs []ProcessInfo) []uint32 {
	if len(procs) == 0 {
		return nil
	}
	byParent := make(map[uint32][]ProcessInfo, len(procs))
	var roots []ProcessInfo
	for _, p := range procs {
		byParent[p.PPID] = append(byParent[p.PPID], p)
		if isLanguageServerName(p.ExeName) {
			roots = append(roots, p)
		}
	}
	if len(roots) == 0 {
		return nil
	}

	// Traverse descendants of each language_server process; prune permanent sidecar/MCP subtrees
	// and unreadable cross-IL non-shell helpers (never misclassify permanent MCP node/python processes as RAN).
	type queueItem struct {
		proc           ProcessInfo
		insideSide     bool
		insideRanShell bool
	}
	visited := make(map[uint32]bool)
	queue := make([]queueItem, 0, 16)
	for _, r := range roots {
		visited[r.PID] = true
		for _, ch := range byParent[r.PID] {
			queue = append(queue, queueItem{proc: ch})
		}
	}

	var ranPIDs []uint32
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		p := cur.proc
		if p.PID == 0 || visited[p.PID] {
			continue
		}
		visited[p.PID] = true

		if isIgnoredHelperName(p.ExeName) {
			for _, ch := range byParent[p.PID] {
				queue = append(queue, queueItem{proc: ch, insideSide: cur.insideSide, insideRanShell: cur.insideRanShell})
			}
			continue
		}

		isSidecar := cur.insideSide || isPermanentHelperExecutable(p.ExeName) || isPermanentSidecarCommand(p.CommandLine)
		isShell := !isSidecar && isRanShellName(p.ExeName)
		nextInsideRan := !isSidecar && (cur.insideRanShell || isShell)

		if !isSidecar && isRanRunnerName(p.ExeName) {
			// Command shells (pwsh/powershell/bash) and their descendants always count as RAN;
			// direct non-shell processes require a readable non-MCP CommandLine.
			if isShell || cur.insideRanShell || strings.TrimSpace(p.CommandLine) != "" {
				ranPIDs = append(ranPIDs, p.PID)
			}
		}
		for _, ch := range byParent[p.PID] {
			queue = append(queue, queueItem{proc: ch, insideSide: isSidecar, insideRanShell: nextInsideRan})
		}
	}
	return ranPIDs
}
