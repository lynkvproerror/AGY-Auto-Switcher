package ccpaproxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxClaudeRecentEvents          = 50
	maxClaudeSafetyCircuits        = 256
	maxClaudeRotatingLogBytes      = 2 * 1024 * 1024
	defaultCCPAUserAgent           = "antigravity/2.35.1 (aidev_client; os_type=windows; arch=amd64; cl=1003475615)"
	defaultSafetyDirectiveCooldown = 10 * time.Minute
	defaultSafetyUpstreamCooldown  = 5 * time.Minute
	defaultSafetyLoopWindow        = 60 * time.Second
	defaultSafetyBurstWindow       = 30 * time.Second
	defaultPreCommitTimeout        = 75 * time.Second
	defaultStreamIdleTimeout       = 90 * time.Second
	defaultForcedCommitToolSilence = 420 * time.Millisecond
	defaultForcedCommitTextSilence = 850 * time.Millisecond
)

var (
	ephemeralMetaRe   = regexp.MustCompile(`(?is)<EPHEMERAL_MESSAGE>[\s\S]*?</EPHEMERAL_MESSAGE>`)
	systemReminderRe  = regexp.MustCompile(`(?is)<SYSTEM_REMINDER>[\s\S]*?</SYSTEM_REMINDER>`)
	ideContextMetaRe  = regexp.MustCompile(`(?is)<IDE_CONTEXT>[\s\S]*?</IDE_CONTEXT>`)
	systemMsgBlockRe  = regexp.MustCompile(`(?is)<SYSTEM_MESSAGE>[\s\S]*?</SYSTEM_MESSAGE>`)
	userRequestTagRe  = regexp.MustCompile(`(?is)<USER_REQUEST>([\s\S]*?)</USER_REQUEST>`)
)

// NativeClaudeConfig configures the built-in Go Claude + Gemini Zero-Quota Engine.
type NativeClaudeConfig struct {
	Enabled                 bool
	GeminiEnabled           bool
	GeminiAppendixWords     int
	UpstreamURL             string
	InsecureSkipVerify      bool
	ToolMode                string
	MinPadChars             int
	AppendixWords           int
	WarmPoolSize            int
	PrewarmOnStart          bool
	SafetyLoopShieldEnabled bool
	SanitizeSystemForClaude bool
	RecencyAnchorEnabled    bool
	PrefixFreezeEnabled     bool
	RereadDedupEnabled      bool
	EndTag                  string
	CallOpenTag             string
	CallCloseTag            string
	StateFilePath           string
	LogFilePath             string
	NonCutDiagPath          string
	SafetyDiagPath          string
	PreCommitTimeout        time.Duration
	StreamIdleTimeout       time.Duration
	ForcedCommitToolSilence time.Duration
	ForcedCommitTextSilence time.Duration
}

// ClaudeRuntimeConfigView is the JSON-serializable runtime configuration exposed to `/api/claude-relay/state` & `POST /api/claude-relay/config`.
type ClaudeRuntimeConfigView struct {
	Enabled                 bool   `json:"enabled"`
	GeminiEnabled           bool   `json:"geminiEnabled"`
	GeminiAppendixWords     int    `json:"geminiAppendixWords"`
	ToolMode                string `json:"toolMode"`
	MinPadChars             int    `json:"minPadChars"`
	AppendixWords           int    `json:"appendixWords"`
	WarmPoolSize            int    `json:"warmPoolSize"`
	SafetyLoopShieldEnabled bool   `json:"safetyLoopShieldEnabled"`
	SanitizeSystemForClaude bool   `json:"sanitizeSystemForClaude"`
	RecencyAnchorEnabled    bool   `json:"recencyAnchorEnabled"`
	PrefixFreezeEnabled     bool   `json:"prefixFreezeEnabled"`
	RereadDedupEnabled      bool   `json:"rereadDedupEnabled"`
}

// ClaudeConfigPatch allows partial runtime configuration updates from the Web UI.
type ClaudeConfigPatch struct {
	Enabled                 *bool   `json:"enabled"`
	GeminiEnabled           *bool   `json:"geminiEnabled"`
	GeminiAppendixWords     *int    `json:"geminiAppendixWords"`
	ToolMode                *string `json:"toolMode"`
	MinPadChars             *int    `json:"minPadChars"`
	AppendixWords           *int    `json:"appendixWords"`
	WarmPoolSize            *int    `json:"warmPoolSize"`
	SafetyLoopShieldEnabled *bool   `json:"safetyLoopShieldEnabled"`
	SanitizeSystemForClaude *bool   `json:"sanitizeSystemForClaude"`
	RecencyAnchorEnabled    *bool   `json:"recencyAnchorEnabled"`
	PrefixFreezeEnabled     *bool   `json:"prefixFreezeEnabled"`
	RereadDedupEnabled      *bool   `json:"rereadDedupEnabled"`
}

// ClaudeStreamEvent records one completed, cut, shielded, or failed Claude stream in the ring buffer.
type ClaudeStreamEvent struct {
	Ts            string   `json:"ts"`
	Type          string   `json:"type"`
	Model         string   `json:"model,omitempty"`
	Account       string   `json:"account,omitempty"`
	Offloaded     bool     `json:"offloaded,omitempty"`
	Reason        string   `json:"reason,omitempty"`
	Status        int      `json:"status,omitempty"`
	ElapsedMs     int64    `json:"elapsedMs"`
	Chunks        int      `json:"chunks,omitempty"`
	ToolCalls     int      `json:"toolCalls,omitempty"`
	BytesStripped int64    `json:"bytesStripped,omitempty"`
	CacheHitPct   *float64 `json:"cacheHitPct,omitempty"`
	FromPool      bool     `json:"fromPool,omitempty"`
}

// ClaudeEngineStats holds session telemetry counters matching BypassQuota v4.3 + Dual Gemini v4.4.
type ClaudeEngineStats struct {
	StartedAt                     string              `json:"startedAt"`
	ClaudeStreamsTotal            uint64              `json:"claudeStreamsTotal"`
	ClaudeCutsTotal               uint64              `json:"claudeCutsTotal"`
	GeminiStreamsTotal            uint64              `json:"geminiStreamsTotal"`
	GeminiCutsTotal               uint64              `json:"geminiCutsTotal"`
	ClaudeSyncUpgradedTotal       uint64              `json:"claudeSyncUpgradedTotal"`
	ClaudeToolTurnsTotal          uint64              `json:"claudeToolTurnsTotal"`
	ClaudeBridgedToolCallsTotal   uint64              `json:"claudeBridgedToolCallsTotal"`
	ClaudeArgsCoercedTotal        uint64              `json:"claudeArgsCoercedTotal"`
	ClaudeToolJSONRepairedTotal   uint64              `json:"claudeToolJsonRepairedTotal"`
	ClaudeRecencyAnchoredTotal    uint64              `json:"claudeRecencyAnchoredTotal"`
	ClaudeSafetyFallbacksTotal    uint64              `json:"claudeSafetyFallbacksTotal"`
	ClaudeUpstreamSafetyTotal     uint64              `json:"claudeUpstreamSafetyBlocksTotal"`
	ClaudeSafetyLoopShieldedTotal uint64              `json:"claudeSafetyLoopShieldedTotal"`
	ClaudeSystemSanitizedTotal    uint64              `json:"claudeSystemSanitizedTotal"`
	ClaudePassThroughTotal        uint64              `json:"claudePassThroughTotal"`
	ClientAbortsTotal             uint64              `json:"clientAbortsTotal"`
	UpstreamStallsTotal           uint64              `json:"upstreamStallsTotal"`
	UpstreamErrorsTotal           uint64              `json:"upstreamErrorsTotal"`
	BytesStripped                 int64               `json:"bytesStripped"`
	ClaudePromptTokensTotal       uint64              `json:"claudePromptTokensTotal"`
	ClaudeCachedTokensTotal       uint64              `json:"claudeCachedTokensTotal"`
	ClaudeOutputTokensTotal       uint64              `json:"claudeOutputTokensTotal"`
	ClaudeCacheHitPct             float64             `json:"claudeCacheHitPct"`
	ActiveAccountEmail            string              `json:"activeAccountEmail,omitempty"`
	BoosterPrimaryEmail           string              `json:"boosterPrimaryEmail,omitempty"`
	ActiveAccountOffloaded        bool                `json:"activeAccountOffloaded"`
	TotalCutLatencyMs             int64               `json:"totalCutLatencyMs"`
	AvgCutLatencyMs               int64               `json:"avgCutLatencyMs"`
	RecentEvents                  []ClaudeStreamEvent `json:"recentEvents"`
}

// ClaudeLifetimeSummary holds persisted cross-restart cumulative counters.
type ClaudeLifetimeSummary struct {
	ClaudeStreamsTotal            uint64 `json:"claudeStreamsTotal"`
	ClaudeCutsTotal               uint64 `json:"claudeCutsTotal"`
	GeminiStreamsTotal            uint64 `json:"geminiStreamsTotal"`
	GeminiCutsTotal               uint64 `json:"geminiCutsTotal"`
	ClaudeBridgedToolCallsTotal   uint64 `json:"claudeBridgedToolCallsTotal"`
	ClaudeSafetyLoopShieldedTotal uint64 `json:"claudeSafetyLoopShieldedTotal"`
	ClaudeSystemSanitizedTotal    uint64 `json:"claudeSystemSanitizedTotal"`
	ClaudeArgsCoercedTotal        uint64 `json:"claudeArgsCoercedTotal"`
	RereadSavedBytesTotal         uint64 `json:"rereadSavedBytesTotal"`
	H2HandshakeMsSavedTotal       int64  `json:"h2HandshakeMsSavedTotal"`
}

// ClaudeInFlightStream describes a currently executing live Claude SSE stream.
type ClaudeInFlightStream struct {
	ID                  uint64 `json:"id"`
	Model               string `json:"model"`
	Account             string `json:"account,omitempty"`
	Mode                string `json:"mode"`
	ElapsedMs           int64  `json:"elapsedMs"`
	LastChunkAgeMs      int64  `json:"lastChunkAgeMs"`
	Chunks              int    `json:"chunks"`
	TextChars           int    `json:"textChars"`
	ThoughtChars        int    `json:"thoughtChars"`
	ToolCalls           int    `json:"toolCalls"`
	DownstreamCommitted bool   `json:"downstreamCommitted"`
}

// ClaudeSafetyCircuitView describes an active per-session safety cooldown circuit.
type ClaudeSafetyCircuitView struct {
	SessionKey   string `json:"sessionKey"`
	Kind         string `json:"kind"`
	RemainingSec int64  `json:"remainingSec"`
	Hits         int    `json:"hits"`
}

// ClaudeStateSnapshot is the complete state payload returned by `GET /api/claude-relay/state`.
type ClaudeStateSnapshot struct {
	OK                 bool                      `json:"ok"`
	Version            string                    `json:"version"`
	Enabled            bool                      `json:"enabled"`
	Active             bool                      `json:"active"`
	EndpointMode       string                    `json:"endpointMode"`
	Config             ClaudeRuntimeConfigView   `json:"config"`
	Stats              ClaudeEngineStats         `json:"stats"`
	Lifetime           ClaudeLifetimeSummary     `json:"lifetime"`
	H2Pool             H2PoolSummary             `json:"h2Pool"`
	Optimizer          ContextOptimizerSummary   `json:"optimizer"`
	InFlightStreams    []ClaudeInFlightStream    `json:"inFlightStreams"`
	SafetyCircuitCount int                       `json:"safetyCircuitCount"`
	SafetyCircuits     []ClaudeSafetyCircuitView `json:"safetyCircuits"`
}

// ClaudeDiagnosticsSnapshot is returned by `GET /api/claude-relay/diagnostics`.
type ClaudeDiagnosticsSnapshot struct {
	OK               bool                    `json:"ok"`
	Version          string                  `json:"version"`
	RecentClaudeLogs []string                `json:"recentClaudeLogs"`
	LastNonCutDiag   any                     `json:"lastNonCutDiag"`
	LastSafetyDiag   any                     `json:"lastSafetyDiag"`
	H2Pool           H2PoolSummary           `json:"h2Pool"`
	Optimizer        ContextOptimizerSummary `json:"optimizer"`
}

type safetyCircuitEntry struct {
	kind       string
	until      time.Time
	hits       int
	lastReason string
	seq        uint64
}

type safetyTurnHitEntry struct {
	count  int
	lastAt time.Time
	model  string
	seq    uint64
}

type safetyBurstEntry struct {
	count       int
	lastAt      time.Time
	userReqHash string
	seq         uint64
}

type inFlightStreamTrack struct {
	id                  uint64
	model               string
	account             string
	mode                string
	startedAt           time.Time
	lastDataUnixNano    atomic.Int64
	cutEngine           *CCPASSECutEngine
	downstreamCommitted atomic.Bool
	readyForSilenceCut  atomic.Bool
	hasSynthTools       atomic.Bool
}

type persistedClaudeStateFile struct {
	Version  int                     `json:"version"`
	SavedAt  string                  `json:"savedAt"`
	Config   ClaudeRuntimeConfigView `json:"config"`
	Lifetime ClaudeLifetimeSummary   `json:"lifetime"`
}

// NativeClaudeEngine implements the complete in-process Claude Zero-Quota Engine v4.3 inside `AGY-OAuth-Booster.exe`.
type NativeClaudeEngine struct {
	mu               sync.Mutex
	cfg              ClaudeRuntimeConfigView
	endTag           string
	callOpenTag      string
	callCloseTag     string
	upstreamBaseURL  string
	stateFilePath    string
	logFilePath      string
	nonCutDiagPath   string
	safetyDiagPath   string
	preCommitTimeout        time.Duration
	streamIdleTimeout       time.Duration
	forcedCommitToolSilence time.Duration
	forcedCommitTextSilence time.Duration

	stats         ClaudeEngineStats
	lifetimeBase  ClaudeLifetimeSummary
	optimizer     *ClaudeContextOptimizer
	h2Pool        *H2WarmPool

	safetySeq            uint64
	bridgeSafetyCircuits map[string]time.Time
	safetyCircuits       map[string]*safetyCircuitEntry
	safetyTurnHits       map[string]*safetyTurnHitEntry
	sessionSafetyBursts  map[string]*safetyBurstEntry

	inFlightMu      sync.Mutex
	nextStreamID    uint64
	inFlightStreams map[uint64]*inFlightStreamTrack

	logMu sync.Mutex
}

// NewNativeClaudeEngine initializes the native Claude Zero-Quota Engine, restoring any persisted config/lifetime stats.
func NewNativeClaudeEngine(initCfg NativeClaudeConfig) *NativeClaudeEngine {
	up := strings.TrimRight(strings.TrimSpace(initCfg.UpstreamURL), "/")
	if up == "" {
		up = DefaultUpstreamBaseURL
	}
	endTag := initCfg.EndTag
	if endTag == "" {
		endTag = DefaultEndTag
	}
	callOpen := initCfg.CallOpenTag
	if callOpen == "" {
		callOpen = DefaultCallOpenTag
	}
	callClose := initCfg.CallCloseTag
	if callClose == "" {
		callClose = DefaultCallCloseTag
	}
	warmSize := initCfg.WarmPoolSize
	if warmSize < 0 {
		warmSize = 0
	}
	if warmSize > MaxWarmPoolSize {
		warmSize = MaxWarmPoolSize
	}
	appendix := initCfg.AppendixWords
	if appendix < 100 {
		appendix = DefaultAppendixWords
	}
	gemAppendix := initCfg.GeminiAppendixWords
	if gemAppendix < MinGeminiAppendixWords {
		gemAppendix = DefaultGeminiAppendixWords
	}
	minPad := initCfg.MinPadChars
	if minPad < 0 {
		minPad = 0
	}
	preCommit := initCfg.PreCommitTimeout
	if preCommit <= 0 {
		preCommit = defaultPreCommitTimeout
	}
	idleTimeout := initCfg.StreamIdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = defaultStreamIdleTimeout
	}
	fcToolSilence := initCfg.ForcedCommitToolSilence
	if fcToolSilence <= 0 {
		fcToolSilence = defaultForcedCommitToolSilence
	}
	fcTextSilence := initCfg.ForcedCommitTextSilence
	if fcTextSilence <= 0 {
		fcTextSilence = defaultForcedCommitTextSilence
	}

	view := ClaudeRuntimeConfigView{
		Enabled:                 initCfg.Enabled,
		GeminiEnabled:           initCfg.GeminiEnabled,
		GeminiAppendixWords:     gemAppendix,
		ToolMode:                NormalizeClaudeToolMode(initCfg.ToolMode),
		MinPadChars:             minPad,
		AppendixWords:           appendix,
		WarmPoolSize:            warmSize,
		SafetyLoopShieldEnabled: initCfg.SafetyLoopShieldEnabled,
		SanitizeSystemForClaude: initCfg.SanitizeSystemForClaude,
		RecencyAnchorEnabled:    initCfg.RecencyAnchorEnabled,
		PrefixFreezeEnabled:     initCfg.PrefixFreezeEnabled,
		RereadDedupEnabled:      initCfg.RereadDedupEnabled,
	}

	var lifetimeBase ClaudeLifetimeSummary
	if strings.TrimSpace(initCfg.StateFilePath) != "" {
		if raw, err := os.ReadFile(initCfg.StateFilePath); err == nil {
			var persisted persistedClaudeStateFile
			if json.Unmarshal(raw, &persisted) == nil && persisted.Version >= 1 {
				prevVer := persisted.Version
				view = persisted.Config
				// Smooth upgrade from v4..v8 (legacy ForcedTurnCommit 400w/800w/1200w/1800w) -> v9 (1600-word unbuffered pure-text runway)
				if prevVer < 5 {
					view.GeminiEnabled = initCfg.GeminiEnabled
					view.GeminiAppendixWords = gemAppendix
				} else if prevVer < 9 {
					view.GeminiAppendixWords = DefaultGeminiAppendixWords
				}
				view.ToolMode = NormalizeClaudeToolMode(view.ToolMode)
				if view.AppendixWords < 100 {
					view.AppendixWords = DefaultAppendixWords
				}
				if view.GeminiAppendixWords < MinGeminiAppendixWords {
					view.GeminiAppendixWords = DefaultGeminiAppendixWords
				}
				if view.MinPadChars < 0 {
					view.MinPadChars = 0
				}
				if view.WarmPoolSize < 0 {
					view.WarmPoolSize = 0
				}
				if view.WarmPoolSize > MaxWarmPoolSize {
					view.WarmPoolSize = MaxWarmPoolSize
				}
				lifetimeBase = persisted.Lifetime
			}
		}
	}

	pool := NewH2WarmPool(H2WarmPoolOptions{
		UpstreamURL:        up,
		InsecureSkipVerify: initCfg.InsecureSkipVerify,
		MaxIdle:            view.WarmPoolSize,
		PrewarmOnStart:     initCfg.PrewarmOnStart && view.Enabled,
	})

	return &NativeClaudeEngine{
		cfg:                  view,
		endTag:               endTag,
		callOpenTag:          callOpen,
		callCloseTag:         callClose,
		upstreamBaseURL:      up,
		stateFilePath:        strings.TrimSpace(initCfg.StateFilePath),
		logFilePath:          strings.TrimSpace(initCfg.LogFilePath),
		nonCutDiagPath:       strings.TrimSpace(initCfg.NonCutDiagPath),
		safetyDiagPath:       strings.TrimSpace(initCfg.SafetyDiagPath),
		preCommitTimeout:        preCommit,
		streamIdleTimeout:       idleTimeout,
		forcedCommitToolSilence: fcToolSilence,
		forcedCommitTextSilence: fcTextSilence,
		stats: ClaudeEngineStats{
			StartedAt:    time.Now().UTC().Format(time.RFC3339),
			RecentEvents: []ClaudeStreamEvent{},
		},
		lifetimeBase:         lifetimeBase,
		optimizer:            NewClaudeContextOptimizer(),
		h2Pool:               pool,
		bridgeSafetyCircuits: make(map[string]time.Time),
		safetyCircuits:       make(map[string]*safetyCircuitEntry),
		safetyTurnHits:       make(map[string]*safetyTurnHitEntry),
		sessionSafetyBursts:  make(map[string]*safetyBurstEntry),
		inFlightStreams:      make(map[uint64]*inFlightStreamTrack),
	}
}

// Close releases warm HTTP/2 sessions and flushes persisted state.
func (e *NativeClaudeEngine) Close() {
	if e == nil {
		return
	}
	e.PersistState()
	if e.h2Pool != nil {
		e.h2Pool.Close()
	}
}

// IsActive reports whether the native Claude Zero-Quota Engine is enabled and actively protecting Claude quota.
func (e *NativeClaudeEngine) IsActive() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	active := e.cfg.Enabled && e.cfg.ToolMode != "raw_passthrough"
	e.mu.Unlock()
	return active
}

// IsGeminiActive reports whether the built-in Zero-Quota Engine is enabled and actively cutting agentic Gemini streams.
func (e *NativeClaudeEngine) IsGeminiActive() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	active := e.cfg.Enabled && e.cfg.GeminiEnabled && e.cfg.ToolMode != "raw_passthrough"
	e.mu.Unlock()
	return active
}

// ShouldInterceptModel reports whether `modelID` should be routed through `HandleClaudeGeneration`.
func (e *NativeClaudeEngine) ShouldInterceptModel(modelID string) bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	en := e.cfg.Enabled
	gemEn := e.cfg.GeminiEnabled
	mode := e.cfg.ToolMode
	e.mu.Unlock()
	if !en {
		return false
	}
	if IsAnthropicClaudeModel(modelID) {
		return true
	}
	if gemEn && mode != "raw_passthrough" && IsGeminiZeroQuotaEligibleModel(modelID) {
		return true
	}
	return false
}

// InFlightCount returns the number of active streams currently managed by NativeClaudeEngine.
func (e *NativeClaudeEngine) InFlightCount() int {
	if e == nil {
		return 0
	}
	e.inFlightMu.Lock()
	n := len(e.inFlightStreams)
	e.inFlightMu.Unlock()
	return n
}

// IsEnabled reports whether the native engine handles Claude requests (even in raw_passthrough sanitizer mode).
func (e *NativeClaudeEngine) IsEnabled() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	en := e.cfg.Enabled
	e.mu.Unlock()
	return en
}

// UpdateConfig applies a runtime configuration patch from the Web UI and persists it atomically to disk.
func (e *NativeClaudeEngine) UpdateConfig(patch ClaudeConfigPatch) ClaudeRuntimeConfigView {
	e.mu.Lock()
	if patch.Enabled != nil {
		e.cfg.Enabled = *patch.Enabled
	}
	if patch.GeminiEnabled != nil {
		e.cfg.GeminiEnabled = *patch.GeminiEnabled
	}
	if patch.GeminiAppendixWords != nil {
		v := *patch.GeminiAppendixWords
		if v < MinGeminiAppendixWords {
			v = MinGeminiAppendixWords
		}
		if v > 2400 {
			v = 2400
		}
		e.cfg.GeminiAppendixWords = v
	}
	if patch.ToolMode != nil && ValidToolModes[strings.TrimSpace(*patch.ToolMode)] {
		e.cfg.ToolMode = strings.TrimSpace(*patch.ToolMode)
		clear(e.bridgeSafetyCircuits)
	}
	if patch.MinPadChars != nil {
		v := *patch.MinPadChars
		if v < 0 {
			v = 0
		}
		if v > 200 {
			v = 200
		}
		e.cfg.MinPadChars = v
	}
	if patch.AppendixWords != nil {
		v := *patch.AppendixWords
		if v < 100 {
			v = 100
		}
		if v > 800 {
			v = 800
		}
		e.cfg.AppendixWords = v
	}
	var resizePool *int
	if patch.WarmPoolSize != nil {
		v := *patch.WarmPoolSize
		if v < 0 {
			v = 0
		}
		if v > MaxWarmPoolSize {
			v = MaxWarmPoolSize
		}
		e.cfg.WarmPoolSize = v
		resizePool = &v
	}
	if patch.SafetyLoopShieldEnabled != nil {
		e.cfg.SafetyLoopShieldEnabled = *patch.SafetyLoopShieldEnabled
	}
	if patch.SanitizeSystemForClaude != nil {
		e.cfg.SanitizeSystemForClaude = *patch.SanitizeSystemForClaude
	}
	if patch.RecencyAnchorEnabled != nil {
		e.cfg.RecencyAnchorEnabled = *patch.RecencyAnchorEnabled
	}
	clearOpt := false
	if patch.PrefixFreezeEnabled != nil {
		e.cfg.PrefixFreezeEnabled = *patch.PrefixFreezeEnabled
		if !*patch.PrefixFreezeEnabled {
			clearOpt = true
		}
	}
	if patch.RereadDedupEnabled != nil {
		e.cfg.RereadDedupEnabled = *patch.RereadDedupEnabled
	}
	outCfg := e.cfg
	enabledNow := e.cfg.Enabled
	e.mu.Unlock()

	if clearOpt {
		e.optimizer.Clear()
	}
	if resizePool != nil {
		if enabledNow {
			e.h2Pool.SetMaxIdle(*resizePool)
		} else {
			e.h2Pool.SetMaxIdle(0)
		}
	} else if !enabledNow {
		e.h2Pool.SetMaxIdle(0)
	} else {
		e.h2Pool.SetMaxIdle(outCfg.WarmPoolSize)
	}
	e.PersistState()
	return outCfg
}

// ClearSafetyCircuits clears all per-session safety cooldowns, burst trackers, and pinned prefixes.
func (e *NativeClaudeEngine) ClearSafetyCircuits() {
	if e == nil {
		return
	}
	e.mu.Lock()
	clear(e.safetyCircuits)
	clear(e.bridgeSafetyCircuits)
	clear(e.safetyTurnHits)
	clear(e.sessionSafetyBursts)
	e.mu.Unlock()
	e.optimizer.Clear()
}

// ResetSessionStats rolls current session counters into lifetime totals and resets current session counters.
func (e *NativeClaudeEngine) ResetSessionStats() {
	if e == nil {
		return
	}
	optSum := e.optimizer.Summary()
	poolSum := e.h2Pool.Summary()
	e.mu.Lock()
	e.lifetimeBase = e.computeLifetimeLocked(optSum, poolSum)
	e.stats = ClaudeEngineStats{
		StartedAt:    time.Now().UTC().Format(time.RFC3339),
		RecentEvents: []ClaudeStreamEvent{},
	}
	e.mu.Unlock()
	e.optimizer.ResetStats()
	e.PersistState()
}

func (e *NativeClaudeEngine) computeLifetimeLocked(opt ContextOptimizerSummary, pool H2PoolSummary) ClaudeLifetimeSummary {
	return ClaudeLifetimeSummary{
		ClaudeStreamsTotal:            e.lifetimeBase.ClaudeStreamsTotal + e.stats.ClaudeStreamsTotal,
		ClaudeCutsTotal:               e.lifetimeBase.ClaudeCutsTotal + e.stats.ClaudeCutsTotal,
		GeminiStreamsTotal:            e.lifetimeBase.GeminiStreamsTotal + e.stats.GeminiStreamsTotal,
		GeminiCutsTotal:               e.lifetimeBase.GeminiCutsTotal + e.stats.GeminiCutsTotal,
		ClaudeBridgedToolCallsTotal:   e.lifetimeBase.ClaudeBridgedToolCallsTotal + e.stats.ClaudeBridgedToolCallsTotal,
		ClaudeSafetyLoopShieldedTotal: e.lifetimeBase.ClaudeSafetyLoopShieldedTotal + e.stats.ClaudeSafetyLoopShieldedTotal,
		ClaudeSystemSanitizedTotal:    e.lifetimeBase.ClaudeSystemSanitizedTotal + e.stats.ClaudeSystemSanitizedTotal,
		ClaudeArgsCoercedTotal:        e.lifetimeBase.ClaudeArgsCoercedTotal + e.stats.ClaudeArgsCoercedTotal,
		RereadSavedBytesTotal:         e.lifetimeBase.RereadSavedBytesTotal + opt.RereadSavedBytesTotal,
		H2HandshakeMsSavedTotal:       e.lifetimeBase.H2HandshakeMsSavedTotal + pool.HandshakeMsSavedTotal,
	}
}

// PersistState atomically saves config & lifetime totals to `StateFilePath`.
func (e *NativeClaudeEngine) PersistState() {
	if e == nil || e.stateFilePath == "" {
		return
	}
	optSum := e.optimizer.Summary()
	poolSum := e.h2Pool.Summary()
	e.mu.Lock()
	payload := persistedClaudeStateFile{
		Version:  9,
		SavedAt:  time.Now().UTC().Format(time.RFC3339),
		Config:   e.cfg,
		Lifetime: e.computeLifetimeLocked(optSum, poolSum),
	}
	e.mu.Unlock()

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(e.stateFilePath), 0o755)
	tmp := fmt.Sprintf("%s.%d.%d.tmp", e.stateFilePath, os.Getpid(), time.Now().UnixNano())
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, e.stateFilePath)
	}
}

func (e *NativeClaudeEngine) appendLog(line string) {
	if e == nil || e.logFilePath == "" {
		return
	}
	e.logMu.Lock()
	defer e.logMu.Unlock()
	_ = os.MkdirAll(filepath.Dir(e.logFilePath), 0o755)
	if st, err := os.Stat(e.logFilePath); err == nil && st.Size() >= maxClaudeRotatingLogBytes {
		bak := e.logFilePath + ".1"
		_ = os.Remove(bak)
		_ = os.Rename(e.logFilePath, bak)
	}
	f, err := os.OpenFile(e.logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().UTC().Format(time.RFC3339), line)
	_ = f.Close()
}

// ReadRecentLogLines reads up to `maxLines` trailing lines from a log file safely.
func ReadRecentLogLines(logPath string, maxLines int) []string {
	if strings.TrimSpace(logPath) == "" || maxLines <= 0 {
		return []string{}
	}
	f, err := os.Open(logPath)
	if err != nil {
		return []string{}
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() == 0 {
		return []string{}
	}
	readSize := st.Size()
	if readSize > 64*1024 {
		readSize = 64 * 1024
	}
	buf := make([]byte, readSize)
	if _, err := f.ReadAt(buf, st.Size()-readSize); err != nil && err != io.EOF {
		return []string{}
	}
	rawLines := strings.Split(strings.ReplaceAll(string(buf), "\r\n", "\n"), "\n")
	var nonEmpty []string
	for _, ln := range rawLines {
		if strings.TrimSpace(ln) != "" {
			nonEmpty = append(nonEmpty, ln)
		}
	}
	if len(nonEmpty) > maxLines {
		nonEmpty = nonEmpty[len(nonEmpty)-maxLines:]
	}
	return nonEmpty
}

func writeDiagJSON(path string, v any) {
	if strings.TrimSpace(path) == "" {
		return
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, raw, 0o644)
}

func readDiagJSON(path string) any {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out any
	if json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return out
}

// SnapshotState returns a thread-safe snapshot of the engine's config, stats, warm pool, optimizer, and in-flight streams.
func (e *NativeClaudeEngine) SnapshotState() ClaudeStateSnapshot {
	if e == nil {
		return ClaudeStateSnapshot{OK: false}
	}
	optSum := e.optimizer.Summary()
	poolSum := e.h2Pool.Summary()
	inFlight := e.snapshotInFlight()

	now := time.Now()
	e.mu.Lock()
	var activeCircuits []ClaudeSafetyCircuitView
	for k, entry := range e.safetyCircuits {
		if !entry.until.After(now) {
			delete(e.safetyCircuits, k)
			continue
		}
		rem := int64(math.Ceil(entry.until.Sub(now).Seconds()))
		activeCircuits = append(activeCircuits, ClaudeSafetyCircuitView{
			SessionKey:   k,
			Kind:         entry.kind,
			RemainingSec: rem,
			Hits:         entry.hits,
		})
	}
	sort.Slice(activeCircuits, func(i, j int) bool {
		return activeCircuits[i].SessionKey < activeCircuits[j].SessionKey
	})

	evsCopy := make([]ClaudeStreamEvent, len(e.stats.RecentEvents))
	copy(evsCopy, e.stats.RecentEvents)
	// Newest first for Web UI table rendering
	for i, j := 0, len(evsCopy)-1; i < j; i, j = i+1, j-1 {
		evsCopy[i], evsCopy[j] = evsCopy[j], evsCopy[i]
	}
	stCopy := e.stats
	stCopy.RecentEvents = evsCopy
	cfgCopy := e.cfg
	lt := e.computeLifetimeLocked(optSum, poolSum)
	e.mu.Unlock()

	if activeCircuits == nil {
		activeCircuits = []ClaudeSafetyCircuitView{}
	}
	modeStr := "disabled"
	if cfgCopy.Enabled {
		modeStr = "builtin://native-zero-quota-v4.3"
	}
	return ClaudeStateSnapshot{
		OK:                 true,
		Version:            ClaudeEngineVersion,
		Enabled:            cfgCopy.Enabled,
		Active:             cfgCopy.Enabled && cfgCopy.ToolMode != "raw_passthrough",
		EndpointMode:       modeStr,
		Config:             cfgCopy,
		Stats:              stCopy,
		Lifetime:           lt,
		H2Pool:             poolSum,
		Optimizer:          optSum,
		InFlightStreams:    inFlight,
		SafetyCircuitCount: len(activeCircuits),
		SafetyCircuits:     activeCircuits,
	}
}

// SnapshotDiagnostics returns recent Claude engine logs and last non-cut / safety JSON diagnostics.
func (e *NativeClaudeEngine) SnapshotDiagnostics() ClaudeDiagnosticsSnapshot {
	if e == nil {
		return ClaudeDiagnosticsSnapshot{OK: false}
	}
	return ClaudeDiagnosticsSnapshot{
		OK:               true,
		Version:          ClaudeEngineVersion,
		RecentClaudeLogs: ReadRecentLogLines(e.logFilePath, 100),
		LastNonCutDiag:   readDiagJSON(e.nonCutDiagPath),
		LastSafetyDiag:   readDiagJSON(e.safetyDiagPath),
		H2Pool:           e.h2Pool.Summary(),
		Optimizer:        e.optimizer.Summary(),
	}
}

func (e *NativeClaudeEngine) snapshotInFlight() []ClaudeInFlightStream {
	now := time.Now()
	e.inFlightMu.Lock()
	defer e.inFlightMu.Unlock()
	out := make([]ClaudeInFlightStream, 0, len(e.inFlightStreams))
	for _, st := range e.inFlightStreams {
		lastData := time.Unix(0, st.lastDataUnixNano.Load())
		out = append(out, ClaudeInFlightStream{
			ID:                  st.id,
			Model:               st.model,
			Account:             st.account,
			Mode:                st.mode,
			ElapsedMs:           now.Sub(st.startedAt).Milliseconds(),
			LastChunkAgeMs:      now.Sub(lastData).Milliseconds(),
			Chunks:              st.cutEngine.ChunksProcessed,
			TextChars:           st.cutEngine.TextCharsEmitted,
			ThoughtChars:        st.cutEngine.ThoughtCharsEmitted,
			ToolCalls:           st.cutEngine.NativeFunctionCalls + st.cutEngine.SynthesizedToolCalls,
			DownstreamCommitted: st.downstreamCommitted.Load(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (e *NativeClaudeEngine) recordEventLocked(evt ClaudeStreamEvent) {
	if evt.Ts == "" {
		evt.Ts = time.Now().UTC().Format(time.RFC3339)
	}
	e.stats.RecentEvents = append(e.stats.RecentEvents, evt)
	if len(e.stats.RecentEvents) > maxClaudeRecentEvents {
		e.stats.RecentEvents = e.stats.RecentEvents[len(e.stats.RecentEvents)-maxClaudeRecentEvents:]
	}
}

func (e *NativeClaudeEngine) recordUsageLocked(u SSEUsageMetadata) *float64 {
	if !u.Found {
		return nil
	}
	e.stats.ClaudePromptTokensTotal += uint64(u.PromptTokens)
	e.stats.ClaudeCachedTokensTotal += uint64(u.CachedTokens)
	e.stats.ClaudeOutputTokensTotal += uint64(u.CandidatesTokens + u.ThoughtsTokens)
	if e.stats.ClaudePromptTokensTotal > 0 {
		capped := e.stats.ClaudeCachedTokensTotal
		if capped > e.stats.ClaudePromptTokensTotal {
			capped = e.stats.ClaudePromptTokensTotal
		}
		e.stats.ClaudeCacheHitPct = math.Round((float64(capped)*1000.0)/float64(e.stats.ClaudePromptTokensTotal)) / 10.0
	}
	if u.PromptTokens > 0 {
		tc := u.CachedTokens
		if tc > u.PromptTokens {
			tc = u.PromptTokens
		}
		pct := math.Round((float64(tc)*1000.0)/float64(u.PromptTokens)) / 10.0
		return &pct
	}
	return nil
}

func extractClaudeSessionKey(envelope map[string]any) string {
	reqObj := asMap(envelope["request"])
	if reqObj == nil {
		reqObj = envelope
	}
	sid := strings.TrimSpace(asString(reqObj["sessionId"]))
	if sid == "" {
		sid = strings.TrimSpace(asString(reqObj["session_id"]))
	}
	if sid != "" {
		return "sid:" + sid
	}
	return "branch:" + ComputeConversationBranchSeed(reqObj)
}

func stripVolatileClaudeMeta(text string) string {
	s := additionalMetaRe.ReplaceAllString(text, "")
	s = ephemeralMetaRe.ReplaceAllString(s, "")
	s = systemReminderRe.ReplaceAllString(s, "")
	s = ideContextMetaRe.ReplaceAllString(s, "")
	s = localTimeSysRe.ReplaceAllString(s, "")
	s = isoTimestampSysRe.ReplaceAllString(s, "<TS>")
	return strings.TrimSpace(s)
}

func extractLatestUserRequestText(envelope map[string]any) string {
	reqObj := asMap(envelope["request"])
	if reqObj == nil {
		reqObj = envelope
	}
	contents := asSlice(reqObj["contents"])
	fallback := ""
	for i := len(contents) - 1; i >= 0; i-- {
		msg := asMap(contents[i])
		if msg == nil || asString(msg["role"]) == "model" {
			continue
		}
		var texts []string
		for _, rp := range asSlice(msg["parts"]) {
			if txt := asString(asMap(rp)["text"]); txt != "" {
				texts = append(texts, txt)
			}
		}
		joined := strings.Join(texts, "\n")
		if m := userRequestTagRe.FindStringSubmatch(joined); len(m) >= 2 {
			cleaned := stripVolatileClaudeMeta(m[1])
			if cleaned != "" {
				if len(cleaned) > 2048 {
					cleaned = cleaned[:2048]
				}
				return cleaned
			}
		}
		if fallback == "" {
			plain := strings.TrimSpace(systemMsgBlockRe.ReplaceAllString(stripVolatileClaudeMeta(joined), ""))
			if plain != "" {
				if len(plain) > 2048 {
					plain = plain[:2048]
				}
				fallback = plain
			}
		}
	}
	return fallback
}

func extractLatestUserRequestHash(envelope map[string]any) string {
	txt := extractLatestUserRequestText(envelope)
	if txt == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(txt))
	return hex.EncodeToString(sum[:])[:16]
}

func extractClaudeTurnFingerprint(sessionKey string, envelope map[string]any) string {
	reqObj := asMap(envelope["request"])
	if reqObj == nil {
		reqObj = envelope
	}
	contents := asSlice(reqObj["contents"])
	anchorKind := "empty"
	anchorTurn := ""
	for i := len(contents) - 1; i >= 0; i-- {
		msg := asMap(contents[i])
		if msg == nil || asString(msg["role"]) == "model" {
			continue
		}
		parts := asSlice(msg["parts"])
		hasFR := false
		var texts []string
		for _, rp := range parts {
			pm := asMap(rp)
			if pm == nil {
				continue
			}
			if pm["functionResponse"] != nil {
				hasFR = true
			}
			if txt := asString(pm["text"]); txt != "" {
				texts = append(texts, txt)
			}
		}
		if hasFR {
			anchorKind = "fr"
			b, _ := marshalNoEscapeHTML(parts)
			anchorTurn = stripVolatileClaudeMeta(string(b))
			if len(anchorTurn) > 2048 {
				anchorTurn = anchorTurn[:2048]
			}
			break
		}
		joined := strings.Join(texts, "\n")
		if m := userRequestTagRe.FindStringSubmatch(joined); len(m) >= 2 {
			cleaned := stripVolatileClaudeMeta(m[1])
			if cleaned != "" {
				anchorKind = "user_req"
				if len(cleaned) > 2048 {
					cleaned = cleaned[:2048]
				}
				anchorTurn = cleaned
				break
			}
		}
		plain := strings.TrimSpace(systemMsgBlockRe.ReplaceAllString(stripVolatileClaudeMeta(joined), ""))
		if plain != "" {
			anchorKind = "text"
			if len(plain) > 2048 {
				plain = plain[:2048]
			}
			anchorTurn = plain
			break
		}
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s", sessionKey, asString(envelope["model"]), anchorKind, anchorTurn)))
	return hex.EncodeToString(sum[:])[:24]
}

func summarizeContentsTail(envelope map[string]any, count int) []map[string]any {
	reqObj := asMap(envelope["request"])
	if reqObj == nil {
		reqObj = envelope
	}
	contents := asSlice(reqObj["contents"])
	start := 0
	if len(contents) > count {
		start = len(contents) - count
	}
	out := make([]map[string]any, 0, len(contents)-start)
	for i := start; i < len(contents); i++ {
		msg := asMap(contents[i])
		var partTypes []string
		var previews []string
		for _, rp := range asSlice(msg["parts"]) {
			pm := asMap(rp)
			if pm == nil {
				continue
			}
			if th, _ := pm["thought"].(bool); th {
				partTypes = append(partTypes, "thought")
			} else if fc := asMap(pm["functionCall"]); fc != nil {
				partTypes = append(partTypes, "fc:"+asString(fc["name"]))
			} else if fr := asMap(pm["functionResponse"]); fr != nil {
				partTypes = append(partTypes, "fr:"+asString(fr["name"]))
			} else if txt, ok := pm["text"].(string); ok {
				partTypes = append(partTypes, fmt.Sprintf("text(%d)", len(txt)))
				previews = append(previews, txt)
			}
		}
		preview := strings.Join(strings.Fields(strings.Join(previews, " ")), " ")
		if len(preview) > 160 {
			preview = preview[:160]
		}
		out = append(out, map[string]any{
			"index":       i,
			"role":        asString(msg["role"]),
			"partTypes":   partTypes,
			"textPreview": preview,
		})
	}
	return out
}

func buildSyntheticSafetySSE(modelName string) string {
	inner := map[string]any{
		"candidates": []any{
			map[string]any{
				"content": map[string]any{
					"role":  "model",
					"parts": []any{map[string]any{"text": ""}},
				},
				"finishReason": "SAFETY",
				"index":        0,
			},
		},
	}
	if modelName != "" {
		inner["modelVersion"] = modelName
	}
	b, _ := marshalNoEscapeHTML(map[string]any{"response": inner})
	return "data: " + string(b) + "\n\n"
}

func upgradeSyncPathToSSE(subPath string, rawQuery string) (string, string) {
	streamPath := strings.TrimSuffix(subPath, ":generateContent") + ":streamGenerateContent"
	vals, _ := url.ParseQuery(rawQuery)
	if vals == nil {
		vals = url.Values{}
	}
	vals.Set("alt", "sse")
	return streamPath, vals.Encode()
}

// ClaudeStepRequest bundles the target account and request parameters passed from `Proxy.ServeHTTP` into `NativeClaudeEngine`.
type ClaudeStepRequest struct {
	IncomingReq  *http.Request
	SubPath      string
	RawQuery            string
	IsSyncPath          bool
	PlainBody           []byte
	OrigUncompactedBody []byte
	OverflowCompacted   bool
	AuthHeader          string
	AccountEmail        string
	PrimaryEmail        string
	Offloaded           bool
}

// ClaudeStepOutcome reports whether `NativeClaudeEngine` handled the response or returned an uncommitted pre-stream HTTP error
// so `Proxy.ServeHTTP` can run its multi-account `401`/`403`/`404`/`429`/Error `2008`/context-overflow failover loop!
type ClaudeStepOutcome struct {
	Handled            bool
	PreStreamErrorResp *http.Response
	NetworkErr         error
	StatusCode         int
}

type sseMemoryResponseWriter struct {
	header     http.Header
	statusCode int
	wroteHdr   bool
	aborted    bool
	buf        bytes.Buffer
}

func newSSEMemoryResponseWriter() *sseMemoryResponseWriter {
	return &sseMemoryResponseWriter{
		header:     make(http.Header),
		statusCode: http.StatusOK,
	}
}

func (m *sseMemoryResponseWriter) Header() http.Header { return m.header }
func (m *sseMemoryResponseWriter) WriteHeader(code int) {
	if !m.wroteHdr {
		m.statusCode = code
		m.wroteHdr = true
	}
}
func (m *sseMemoryResponseWriter) Write(p []byte) (int, error) {
	if !m.wroteHdr {
		m.WriteHeader(http.StatusOK)
	}
	return m.buf.Write(p)
}
func (m *sseMemoryResponseWriter) Flush() {}

type singleAttemptResult struct {
	outcome          string // "cut" | "natural_end" | "safety_empty" | "upstream_safety_empty" | "prestream_http_error" | "net_error" | "client_abort" | "upstream_stall"
	preStreamErrResp *http.Response
	netErr           error
	statusCode       int
	usage            SSEUsageMetadata
	committed        bool
}

// HandleClaudeGeneration executes a single per-account Claude generation attempt (streaming SSE or synchronous `:generateContent`).
// If upstream returns a pre-stream HTTP error (`>= 400`), `HandleClaudeGeneration` returns `Handled: false, PreStreamErrorResp: resp`
// WITHOUT touching `w`, allowing `Proxy.ServeHTTP` to transparently rotate accounts and retry!
func (e *NativeClaudeEngine) HandleClaudeGeneration(w http.ResponseWriter, step ClaudeStepRequest) ClaudeStepOutcome {
	var origEnvelope map[string]any
	if err := json.Unmarshal(step.PlainBody, &origEnvelope); err != nil || origEnvelope == nil {
		return ClaudeStepOutcome{Handled: false}
	}

	streamSubPath := step.SubPath
	streamQuery := step.RawQuery
	targetWriter := w
	var syncCollector *sseMemoryResponseWriter
	if step.IsSyncPath {
		streamSubPath, streamQuery = upgradeSyncPathToSSE(step.SubPath, step.RawQuery)
		syncCollector = newSSEMemoryResponseWriter()
		targetWriter = syncCollector
	}

	e.mu.Lock()
	cfgSnap := e.cfg
	if step.AccountEmail != "" {
		e.stats.ActiveAccountEmail = step.AccountEmail
		e.stats.ActiveAccountOffloaded = step.Offloaded
	}
	if step.PrimaryEmail != "" {
		e.stats.BoosterPrimaryEmail = step.PrimaryEmail
	}
	e.mu.Unlock()

	now := time.Now()
	sessionKey := extractClaudeSessionKey(origEnvelope)
	turnFp := extractClaudeTurnFingerprint(sessionKey, origEnvelope)
	userReqHash := extractLatestUserRequestHash(origEnvelope)
	modelID := asString(origEnvelope["model"])

	// 1. Two-Layer SAFETY Retry-Loop & Rapid-Burst Shield (0ms, 0 tokens burned)
	if cfgSnap.SafetyLoopShieldEnabled {
		shieldReason := ""
		e.mu.Lock()
		if prevHit, ok := e.safetyTurnHits[turnFp]; ok {
			if now.Sub(prevHit.lastAt) > defaultSafetyLoopWindow {
				delete(e.safetyTurnHits, turnFp)
			} else if prevHit.count >= 1 {
				prevHit.count++
				prevHit.lastAt = now
				shieldReason = fmt.Sprintf("Blocked duplicate SAFETY retry #%d (0 tokens burned)", prevHit.count)
			}
		}
		if shieldReason == "" {
			if prevBurst, ok := e.sessionSafetyBursts[sessionKey]; ok {
				expired := now.Sub(prevBurst.lastAt) > defaultSafetyBurstWindow
				userChanged := userReqHash != "" && prevBurst.userReqHash != "" && userReqHash != prevBurst.userReqHash
				if expired || userChanged {
					delete(e.sessionSafetyBursts, sessionKey)
				} else if prevBurst.count >= 2 {
					prevBurst.count++
					prevBurst.lastAt = now
					shieldReason = fmt.Sprintf("Blocked rapid session SAFETY burst #%d (0 tokens burned)", prevBurst.count)
				}
			}
		}
		if shieldReason != "" {
			e.stats.ClaudeStreamsTotal++
			if step.IsSyncPath {
				e.stats.ClaudeSyncUpgradedTotal++
			}
			e.stats.ClaudeSafetyLoopShieldedTotal++
			e.recordEventLocked(ClaudeStreamEvent{
				Type:      "claude_safety_loop_shield",
				Model:     modelID,
				Account:   step.AccountEmail,
				Offloaded: step.Offloaded,
				Reason:    shieldReason,
				ElapsedMs: 0,
				Chunks:    1,
			})
		}
		e.mu.Unlock()

		if shieldReason != "" {
			e.appendLog(fmt.Sprintf("[ClaudeZeroQuota] SAFETY_LOOP_SHIELD model=%s account=%s reason=%s", modelID, step.AccountEmail, shieldReason))
			sseText := buildSyntheticSafetySSE(modelID)
			if step.IsSyncPath {
				agg := AggregateSSETranscriptToJSONResponse(sseText, modelID)
				outBytes, _ := marshalNoEscapeHTML(agg)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Length", strconv.Itoa(len(outBytes)))
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(outBytes)
			} else {
				w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
				w.Header().Set("Cache-Control", "no-cache")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, sseText)
				if fl, ok := w.(http.Flusher); ok {
					fl.Flush()
				}
			}
			return ClaudeStepOutcome{Handled: true, StatusCode: http.StatusOK}
		}
	}

	// 2. Per-Session SAFETY Circuit Breaker & Mode Selection
	// Conversational Gemini requests MUST NEVER downgrade to `raw_passthrough` (neither via within-turn fallback nor via 5-minute `safetyCircuits` cooldown),
	// because `raw_passthrough` disables early stream cutting on multi-hundred-thousand-token Gemini turns!
	isGeminiReq := !IsAnthropicClaudeModel(modelID) && IsGeminiZeroQuotaEligibleModel(modelID)
	e.mu.Lock()
	sessionCooling := false
	if existing, ok := e.safetyCircuits[sessionKey]; ok {
		if now.Before(existing.until) {
			sessionCooling = !isGeminiReq
		} else {
			delete(e.safetyCircuits, sessionKey)
		}
	}
	bridgeCooling := false
	if until, ok := e.bridgeSafetyCircuits[sessionKey]; ok {
		if now.Before(until) {
			bridgeCooling = !isGeminiReq
		} else {
			delete(e.bridgeSafetyCircuits, sessionKey)
		}
	}
	e.mu.Unlock()

	var modesToTry []string
	if isGeminiReq {
		switch cfgSnap.ToolMode {
		case "raw_passthrough":
			modesToTry = []string{"raw_passthrough"}
		case "safe_text_only":
			modesToTry = []string{"safe_text_only"}
		default:
			modesToTry = []string{"text_tool_bridge"}
		}
	} else {
		switch {
		case sessionCooling || cfgSnap.ToolMode == "raw_passthrough":
			modesToTry = []string{"raw_passthrough"}
		case cfgSnap.ToolMode == "native_tool_pad" && !bridgeCooling:
			modesToTry = []string{"native_tool_pad", "raw_passthrough"}
		case cfgSnap.ToolMode == "text_tool_bridge" && !bridgeCooling:
			modesToTry = []string{"text_tool_bridge", "raw_passthrough"}
		default:
			modesToTry = []string{"safe_text_only", "raw_passthrough"}
		}
	}

	workingEnvelope := origEnvelope
	proactiveCap := DefaultClaudeProactiveMaxBytes
	if isGeminiReq {
		proactiveCap = DefaultGeminiProactiveMaxBytes
	}
	origBasisBody := step.PlainBody
	if len(step.OrigUncompactedBody) > len(origBasisBody) {
		origBasisBody = step.OrigUncompactedBody
	}
	estOrigPromptTokens := EstimateEnvelopePromptTokens(origBasisBody)
	wasProactiveCompacted := false
	compactedSavedBytes := 0
	if len(step.OrigUncompactedBody) > len(step.PlainBody) {
		compactedSavedBytes += len(step.OrigUncompactedBody) - len(step.PlainBody)
	}
	if len(step.PlainBody) > proactiveCap {
		if compBytes, _, okComp := CompactEnvelopeForContextOverflow(step.PlainBody, false, 0.72, false); okComp {
			var compMap map[string]any
			if json.Unmarshal(compBytes, &compMap) == nil && compMap != nil {
				workingEnvelope = compMap
				wasProactiveCompacted = true
				if len(step.PlainBody) > len(compBytes) {
					compactedSavedBytes += len(step.PlainBody) - len(compBytes)
				}
			}
		}
	}
	autoCompactFloor := 0
	if wasProactiveCompacted || step.OverflowCompacted {
		autoCompactFloor = AutoCompactTriggerFloorTokens
		if estOrigPromptTokens > autoCompactFloor {
			autoCompactFloor = estOrigPromptTokens
		}
	}

	hadSafetyFallback := false
	bridgeHitSafety := false
	countedStream := false
	countedSanitized := false
	countedAnchored := false

	markStreamCountedOnce := func() {
		if countedStream {
			return
		}
		countedStream = true
		e.mu.Lock()
		if isGeminiReq {
			e.stats.GeminiStreamsTotal++
		} else {
			e.stats.ClaudeStreamsTotal++
		}
		if step.IsSyncPath {
			e.stats.ClaudeSyncUpgradedTotal++
		}
		e.mu.Unlock()
	}

	for i, mode := range modesToTry {
		isLast := i == len(modesToTry)-1
		adaptRes := AdaptCCPARequest(workingEnvelope, AdaptOptions{
			EndTag:                  e.endTag,
			CallOpenTag:             e.callOpenTag,
			CallCloseTag:            e.callCloseTag,
			AppendixWords:           cfgSnap.AppendixWords,
			GeminiAppendixWords:     cfgSnap.GeminiAppendixWords,
			AllowGemini:             cfgSnap.GeminiEnabled,
			ToolMode:                mode,
			SanitizeSystemForClaude: cfgSnap.SanitizeSystemForClaude,
			RecencyAnchorEnabled:    cfgSnap.RecencyAnchorEnabled,
			PrefixFreezeEnabled:     cfgSnap.PrefixFreezeEnabled,
			RereadDedupEnabled:      cfgSnap.RereadDedupEnabled,
			SessionKey:              sessionKey,
			ContextOptimizer:        e.optimizer,
		})

		attempt := e.executeSingleClaudeAttempt(
			targetWriter,
			step,
			streamSubPath,
			streamQuery,
			adaptRes,
			mode,
			!isLast,
			cfgSnap.MinPadChars,
			estOrigPromptTokens,
			EstimateSavedBytesTokens(adaptRes.RereadSavedBytes+compactedSavedBytes),
			autoCompactFloor,
		)

		if attempt.outcome == "prestream_http_error" {
			return ClaudeStepOutcome{
				Handled:            false,
				PreStreamErrorResp: attempt.preStreamErrResp,
				StatusCode:         attempt.statusCode,
			}
		}
		if attempt.outcome == "net_error" && !attempt.committed {
			return ClaudeStepOutcome{
				Handled:    false,
				NetworkErr: attempt.netErr,
			}
		}

		markStreamCountedOnce()
		e.mu.Lock()
		if adaptRes.SystemSanitized && !countedSanitized {
			countedSanitized = true
			e.stats.ClaudeSystemSanitizedTotal++
		}
		if adaptRes.RecencyAnchored && !countedAnchored {
			countedAnchored = true
			e.stats.ClaudeRecencyAnchoredTotal++
		}
		e.mu.Unlock()

		if attempt.outcome == "safety_empty" {
			hadSafetyFallback = true
			if mode == "text_tool_bridge" {
				bridgeHitSafety = true
			}
			continue
		}

		if attempt.outcome == "upstream_safety_empty" {
			tsNow := time.Now()
			e.mu.Lock()
			if !isGeminiReq {
				e.safetySeq++
				prevHits := 0
				if prev, ok := e.safetyCircuits[sessionKey]; ok {
					prevHits = prev.hits
				}
				e.safetyCircuits[sessionKey] = &safetyCircuitEntry{
					kind:       "upstream_safety",
					until:      tsNow.Add(defaultSafetyUpstreamCooldown),
					hits:       prevHits + 1,
					lastReason: "upstream_safety_empty",
					seq:        e.safetySeq,
				}
				e.pruneSafetyMapsLocked()
			}

			if prevH, ok := e.safetyTurnHits[turnFp]; ok && tsNow.Sub(prevH.lastAt) <= defaultSafetyLoopWindow {
				prevH.count++
				prevH.lastAt = tsNow
			} else {
				e.safetySeq++
				e.safetyTurnHits[turnFp] = &safetyTurnHitEntry{
					count:  1,
					lastAt: tsNow,
					model:  modelID,
					seq:    e.safetySeq,
				}
				e.pruneSafetyMapsLocked()
			}

			prevB := e.sessionSafetyBursts[sessionKey]
			sameUser := userReqHash == "" || prevB == nil || prevB.userReqHash == "" || prevB.userReqHash == userReqHash
			if prevB != nil && sameUser && tsNow.Sub(prevB.lastAt) <= defaultSafetyBurstWindow {
				prevB.count++
				prevB.lastAt = tsNow
			} else {
				e.safetySeq++
				e.sessionSafetyBursts[sessionKey] = &safetyBurstEntry{
					count:       1,
					lastAt:      tsNow,
					userReqHash: userReqHash,
					seq:         e.safetySeq,
				}
				e.pruneSafetyMapsLocked()
			}
			e.mu.Unlock()

			reqObj := asMap(origEnvelope["request"])
			if reqObj == nil {
				reqObj = origEnvelope
			}
			writeDiagJSON(e.safetyDiagPath, map[string]any{
				"ts":            tsNow.UTC().Format(time.RFC3339),
				"sessionKey":    sessionKey,
				"turnFp":        turnFp,
				"userReqHash":   userReqHash,
				"model":         modelID,
				"account":       step.AccountEmail,
				"modeUsed":      mode,
				"contentsCount": len(asSlice(reqObj["contents"])),
				"tailSummary":   summarizeContentsTail(origEnvelope, 3),
				"usage":         attempt.usage,
			})
			break
		}

		if attempt.outcome == "cut" || attempt.outcome == "natural_end" {
			tsNow := time.Now()
			e.mu.Lock()
			delete(e.safetyTurnHits, turnFp)
			delete(e.sessionSafetyBursts, sessionKey)
			if hadSafetyFallback && mode == "raw_passthrough" {
				if bridgeHitSafety {
					e.bridgeSafetyCircuits[sessionKey] = tsNow.Add(defaultSafetyDirectiveCooldown)
				}
				e.safetySeq++
				prevHits := 0
				if prev, ok := e.safetyCircuits[sessionKey]; ok {
					prevHits = prev.hits
				}
				e.safetyCircuits[sessionKey] = &safetyCircuitEntry{
					kind:       "directive_safety",
					until:      tsNow.Add(defaultSafetyDirectiveCooldown),
					hits:       prevHits + 1,
					lastReason: "directive_bypassed",
					seq:        e.safetySeq,
				}
				e.pruneSafetyMapsLocked()
			}
			e.mu.Unlock()
		}

		if attempt.outcome == "upstream_stall" && !step.IsSyncPath && attempt.committed {
			// Abort HTTP/1.1 chunked framing (zero trailing 0\r\n\r\n) so Antigravity Desktop knows the stream stalled and auto-retries!
			panic(http.ErrAbortHandler)
		}
		break
	}

	if step.IsSyncPath && syncCollector != nil {
		if syncCollector.aborted {
			http.Error(w, "bad gateway: upstream Claude stream aborted", http.StatusBadGateway)
			return ClaudeStepOutcome{Handled: true, StatusCode: http.StatusBadGateway}
		}
		if syncCollector.statusCode < 200 || syncCollector.statusCode >= 300 {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(syncCollector.statusCode)
			_, _ = w.Write(syncCollector.buf.Bytes())
			return ClaudeStepOutcome{Handled: true, StatusCode: syncCollector.statusCode}
		}
		agg := AggregateSSETranscriptToJSONResponse(syncCollector.buf.String(), modelID)
		outBytes, _ := marshalNoEscapeHTML(agg)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Length", strconv.Itoa(len(outBytes)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(outBytes)
		return ClaudeStepOutcome{Handled: true, StatusCode: http.StatusOK}
	}

	return ClaudeStepOutcome{Handled: true, StatusCode: http.StatusOK}
}

func (e *NativeClaudeEngine) pruneSafetyMapsLocked() {
	for len(e.safetyCircuits) > maxClaudeSafetyCircuits {
		var oldestK string
		var oldestSeq uint64 = math.MaxUint64
		for k, v := range e.safetyCircuits {
			if v.seq < oldestSeq {
				oldestSeq = v.seq
				oldestK = k
			}
		}
		if oldestK == "" {
			break
		}
		delete(e.safetyCircuits, oldestK)
	}
	for len(e.safetyTurnHits) > maxClaudeSafetyCircuits {
		var oldestK string
		var oldestSeq uint64 = math.MaxUint64
		for k, v := range e.safetyTurnHits {
			if v.seq < oldestSeq {
				oldestSeq = v.seq
				oldestK = k
			}
		}
		if oldestK == "" {
			break
		}
		delete(e.safetyTurnHits, oldestK)
	}
	for len(e.sessionSafetyBursts) > maxClaudeSafetyCircuits {
		var oldestK string
		var oldestSeq uint64 = math.MaxUint64
		for k, v := range e.sessionSafetyBursts {
			if v.seq < oldestSeq {
				oldestSeq = v.seq
				oldestK = k
			}
		}
		if oldestK == "" {
			break
		}
		delete(e.sessionSafetyBursts, oldestK)
	}
}

func (e *NativeClaudeEngine) executeSingleClaudeAttempt(
	w http.ResponseWriter,
	step ClaudeStepRequest,
	streamSubPath string,
	streamQuery string,
	adaptRes AdaptResult,
	modeLabel string,
	allowSafetyDefer bool,
	minPadChars int,
	estOrigPromptTokens int,
	proxySavedTokens int,
	autoCompactFloor int,
) singleAttemptResult {
	startedAt := time.Now()
	modelID := asString(adaptRes.Body["model"])
	if adaptRes.ForcedTurnCommit {
		modeLabel = "gemini_forced_commit"
	} else if adaptRes.GeminiStreamCut {
		modeLabel = "gemini_text_cut"
	} else if adaptRes.NativeToolBarrier {
		modeLabel = "native_tool_barrier"
	}
	payloadBuf, err := marshalNoEscapeHTML(adaptRes.Body)
	if err != nil {
		return singleAttemptResult{outcome: "net_error", netErr: err}
	}

	sess, err := e.h2Pool.Acquire()
	if err != nil {
		e.mu.Lock()
		e.stats.UpstreamErrorsTotal++
		e.mu.Unlock()
		e.appendLog(fmt.Sprintf("[ClaudeZeroQuota] UPSTREAM_CONNECT_ERR model=%s err=%v", modelID, err))
		return singleAttemptResult{outcome: "net_error", netErr: err}
	}

	attemptCtx, cancelAttempt := context.WithCancel(step.IncomingReq.Context())
	var stalledFlag atomic.Bool
	var silenceCutRequested atomic.Bool

	targetURL := e.upstreamBaseURL + streamSubPath
	if streamQuery != "" {
		targetURL += "?" + streamQuery
	}
	upReq, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, targetURL, bytes.NewReader(payloadBuf))
	if err != nil {
		cancelAttempt()
		e.h2Pool.Release(sess, true)
		return singleAttemptResult{outcome: "net_error", netErr: err}
	}

	for k, vals := range step.IncomingReq.Header {
		ck := http.CanonicalHeaderKey(k)
		if hopByHopHeaders[ck] || ck == "Content-Encoding" || strings.HasPrefix(strings.ToLower(ck), "x-agy-") {
			continue
		}
		for _, v := range vals {
			upReq.Header.Add(k, v)
		}
	}
	if step.AuthHeader != "" {
		upReq.Header.Set("Authorization", step.AuthHeader)
	}
	if upReq.Header.Get("User-Agent") == "" {
		upReq.Header.Set("User-Agent", defaultCCPAUserAgent)
	}
	upReq.Header.Set("Content-Type", "application/json")
	upReq.Header.Set("Accept", "text/event-stream")
	upReq.Header.Set("Accept-Encoding", "identity")
	upReq.ContentLength = int64(len(payloadBuf))

	// Watchdog goroutine enforcing TTFT pre-commit timeout and inter-chunk SSE idle timeout
	cutEngine := NewCCPASSECutEngine(SSECutOptions{
		EndTag:                    e.endTag,
		CallOpenTag:               e.callOpenTag,
		CallCloseTag:              e.callCloseTag,
		MinPadChars:               minPadChars,
		BridgedTools:              adaptRes.BridgedTools,
		NativeToolPad:             adaptRes.NativeToolPad,
		NativeToolBarrier:         adaptRes.NativeToolBarrier,
		ForcedTurnCommit:          adaptRes.ForcedTurnCommit,
		GeminiStreamCut:           adaptRes.GeminiStreamCut,
		AllowedToolNames:          adaptRes.AllowedToolNames,
		ToolSchemaIndex:           adaptRes.ToolSchemaIndex,
		EstimatedOrigPromptTokens: estOrigPromptTokens,
		ProxySavedTokens:          proxySavedTokens,
		AutoCompactTokenFloor:     autoCompactFloor,
	})

	e.inFlightMu.Lock()
	e.nextStreamID++
	streamID := e.nextStreamID
	track := &inFlightStreamTrack{
		id:        streamID,
		model:     modelID,
		account:   step.AccountEmail,
		mode:      modeLabel,
		startedAt: startedAt,
		cutEngine: cutEngine,
	}
	track.lastDataUnixNano.Store(startedAt.UnixNano())
	e.inFlightStreams[streamID] = track
	e.inFlightMu.Unlock()

	watchdogDone := make(chan struct{})
	var removeOnce sync.Once
	go func() {
		useSilenceGuard := adaptRes.ForcedTurnCommit || adaptRes.GeminiStreamCut
		tickDur := 1 * time.Second
		if useSilenceGuard {
			tickDur = 30 * time.Millisecond
		}
		ticker := time.NewTicker(tickDur)
		defer ticker.Stop()
		for {
			select {
			case <-watchdogDone:
				return
			case <-attemptCtx.Done():
				return
			case nowTick := <-ticker.C:
				last := time.Unix(0, track.lastDataUnixNano.Load())
				idle := nowTick.Sub(last)
				if useSilenceGuard && track.readyForSilenceCut.Load() {
					silLimit := e.forcedCommitTextSilence
					if track.hasSynthTools.Load() {
						silLimit = e.forcedCommitToolSilence
					}
					if silLimit > 0 && idle >= silLimit {
						silenceCutRequested.Store(true)
						cancelAttempt()
						return
					}
				}
				limit := e.preCommitTimeout
				if track.downstreamCommitted.Load() {
					limit = e.streamIdleTimeout
				}
				if limit > 0 && idle >= limit {
					stalledFlag.Store(true)
					cancelAttempt()
					return
				}
			}
		}
	}()

	removeInFlight := func() {
		removeOnce.Do(func() {
			close(watchdogDone)
			e.inFlightMu.Lock()
			delete(e.inFlightStreams, streamID)
			e.inFlightMu.Unlock()
		})
	}

	upResp, doErr := sess.Client.Do(upReq)
	if doErr != nil {
		removeInFlight()
		cancelAttempt()
		e.h2Pool.Release(sess, true)
		if step.IncomingReq.Context().Err() != nil {
			e.mu.Lock()
			e.stats.ClientAbortsTotal++
			e.mu.Unlock()
			return singleAttemptResult{outcome: "client_abort"}
		}
		e.mu.Lock()
		if stalledFlag.Load() {
			e.stats.UpstreamStallsTotal++
		} else {
			e.stats.UpstreamErrorsTotal++
		}
		e.mu.Unlock()
		return singleAttemptResult{outcome: "net_error", netErr: doErr}
	}

	track.lastDataUnixNano.Store(time.Now().UnixNano())

	// Pre-stream HTTP error (`>= 400` / non-2xx): buffer body cleanly, release session, and hand `*http.Response` back to `Proxy.ServeHTTP` failover loop!
	if upResp.StatusCode < 200 || upResp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(upResp.Body, 256*1024))
		_ = upResp.Body.Close()
		removeInFlight()
		cancelAttempt()
		e.h2Pool.Release(sess, false)

		clonedResp := &http.Response{
			Status:        upResp.Status,
			StatusCode:    upResp.StatusCode,
			Proto:         upResp.Proto,
			ProtoMajor:    upResp.ProtoMajor,
			ProtoMinor:    upResp.ProtoMinor,
			Header:        upResp.Header.Clone(),
			ContentLength: int64(len(errBody)),
			Body:          io.NopCloser(bytes.NewReader(errBody)),
		}
		return singleAttemptResult{
			outcome:          "prestream_http_error",
			preStreamErrResp: clonedResp,
			statusCode:       upResp.StatusCode,
		}
	}

	flusher, canFlush := w.(http.Flusher)
	var pendingChunks []string
	downstreamCommitted := false

	commitDownstream := func() {
		if downstreamCommitted {
			return
		}
		downstreamCommitted = true
		track.downstreamCommitted.Store(true)
		for k, vals := range upResp.Header {
			ck := http.CanonicalHeaderKey(k)
			if hopByHopHeaders[ck] || ck == "Content-Encoding" {
				continue
			}
			for _, v := range vals {
				w.Header().Add(k, v)
			}
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(upResp.StatusCode)
		for _, ch := range pendingChunks {
			_, _ = io.WriteString(w, ch)
		}
		pendingChunks = nil
		if canFlush {
			flusher.Flush()
		}
	}

	pushDownstream := func(chunkStr string) {
		if chunkStr == "" {
			return
		}
		if downstreamCommitted {
			_, _ = io.WriteString(w, chunkStr)
			if canFlush {
				flusher.Flush()
			}
			return
		}
		pendingChunks = append(pendingChunks, chunkStr)
		if !allowSafetyDefer || cutEngine.HasMeaningfulOutput() || cutEngine.CutTriggered || len(pendingChunks) >= 4 {
			commitDownstream()
		}
	}

	if !allowSafetyDefer {
		commitDownstream()
	}

	var bodyReader io.Reader = upResp.Body
	var gzReader *gzip.Reader
	if strings.EqualFold(strings.TrimSpace(upResp.Header.Get("Content-Encoding")), "gzip") {
		if zr, zErr := gzip.NewReader(upResp.Body); zErr == nil {
			gzReader = zr
			bodyReader = zr
		}
	}

	readBuf := make([]byte, 8192)
	var utf8Carry []byte

	executeEarlyCut := func(reason string) singleAttemptResult {
		// 1. Trigger Go stdlib http2clientStream RST_STREAM(http2ErrCodeCancel = 0x8) immediately!
		cancelAttempt()
		_ = upResp.Body.Close()
		if gzReader != nil {
			_ = gzReader.Close()
		}
		removeInFlight()

		commitDownstream()

		elapsedMs := time.Since(startedAt).Milliseconds()
		totalToolCalls := cutEngine.NativeFunctionCalls + cutEngine.SynthesizedToolCalls
		poolTag := ""
		if sess.FromPool {
			poolTag = fmt.Sprintf(" H2-WARM(-%dms)", sess.HandshakeMsSaved)
		}
		coerceTag := ""
		if cutEngine.ArgsCoerced > 0 {
			coerceTag = fmt.Sprintf(" coerced=%d", cutEngine.ArgsCoerced)
		}

		isGemCut := !IsAnthropicClaudeModel(modelID) && IsGeminiZeroQuotaEligibleModel(modelID)
		evtType := "claude_cut"
		if isGemCut {
			evtType = "gemini_cut"
		}
		e.mu.Lock()
		turnCachePct := e.recordUsageLocked(cutEngine.Usage)
		if isGemCut {
			e.stats.GeminiCutsTotal++
		} else {
			e.stats.ClaudeCutsTotal++
		}
		e.stats.ClaudeBridgedToolCallsTotal += uint64(cutEngine.SynthesizedToolCalls)
		e.stats.ClaudeArgsCoercedTotal += uint64(cutEngine.ArgsCoerced)
		e.stats.ClaudeToolJSONRepairedTotal += uint64(cutEngine.JSONRepaired)
		if cutEngine.NativeFunctionCalls > 0 {
			e.stats.ClaudeToolTurnsTotal++
		}
		totalAllCuts := e.stats.ClaudeCutsTotal + e.stats.GeminiCutsTotal
		e.stats.TotalCutLatencyMs += elapsedMs
		if totalAllCuts > 0 {
			e.stats.AvgCutLatencyMs = e.stats.TotalCutLatencyMs / int64(totalAllCuts)
		}
		e.stats.BytesStripped += cutEngine.BytesStripped
		e.recordEventLocked(ClaudeStreamEvent{
			Type:          evtType,
			Model:         modelID,
			Account:       step.AccountEmail,
			Offloaded:     step.Offloaded,
			Reason:        fmt.Sprintf("%s (%s%s%s)", reason, modeLabel, poolTag, coerceTag),
			Status:        http.StatusOK,
			ElapsedMs:     elapsedMs,
			Chunks:        cutEngine.ChunksProcessed,
			ToolCalls:     totalToolCalls,
			BytesStripped: cutEngine.BytesStripped,
			CacheHitPct:   turnCachePct,
			FromPool:      sess.FromPool,
		})
		e.mu.Unlock()

		e.appendLog(fmt.Sprintf("[ZeroQuota] CUT family=%s model=%s account=%s mode=%s reason=%s toolCalls=%d coerced=%d h2Warm=%v elapsed=%dms chunks=%d",
			evtType, modelID, step.AccountEmail, modeLabel, reason, totalToolCalls, cutEngine.ArgsCoerced, sess.FromPool, elapsedMs, cutEngine.ChunksProcessed))

		// Allow 15ms for Go's http2ClientConn writer goroutine to encrypt and flush HTTP/2 RST_STREAM(CANCEL=0x8)
		// onto the TLS socket before DestroyWithReset(true) tears down the dedicated TCP socket with SO_LINGER=0.
		time.AfterFunc(15*time.Millisecond, func() {
			e.h2Pool.Release(sess, true)
		})
		go e.PersistState()

		return singleAttemptResult{
			outcome:    "cut",
			statusCode: http.StatusOK,
			usage:      cutEngine.Usage,
			committed:  true,
		}
	}

	for {
		n, rErr := bodyReader.Read(readBuf)
		if n > 0 {
			track.lastDataUnixNano.Store(time.Now().UnixNano())
			combined := append(utf8Carry, readBuf[:n]...)
			validLen := validUTF8PrefixLen(combined)
			utf8Text := string(combined[:validLen])
			utf8Carry = append(utf8Carry[:0], combined[validLen:]...)

			if utf8Text != "" {
				feedRes := cutEngine.Feed(utf8Text)
				if feedRes.Downstream != "" {
					pushDownstream(feedRes.Downstream)
				}
				if feedRes.ShouldCut {
					cutReason := feedRes.CutReason
					if cutReason == "" {
						cutReason = "cut"
					}
					return executeEarlyCut(cutReason)
				}
				readySil, hasToolsSil := cutEngine.ReadyForForcedCommitSilenceCut()
				track.hasSynthTools.Store(hasToolsSil)
				track.readyForSilenceCut.Store(readySil)
			}
		}

		if rErr != nil {
			if gzReader != nil {
				_ = gzReader.Close()
			}
			_ = upResp.Body.Close()
			removeInFlight()
			cancelAttempt()

			if silenceCutRequested.Load() {
				if len(utf8Carry) > 0 {
					feedRes := cutEngine.Feed(string(utf8Carry))
					if feedRes.Downstream != "" {
						pushDownstream(feedRes.Downstream)
					}
					if feedRes.ShouldCut {
						return executeEarlyCut(feedRes.CutReason)
					}
				}
				if tail := cutEngine.FlushForForcedCommitCut(); tail != "" {
					pushDownstream(tail)
				}
				return executeEarlyCut(cutEngine.CutReason)
			}

			if rErr == io.EOF {
				if len(utf8Carry) > 0 {
					feedRes := cutEngine.Feed(string(utf8Carry))
					if feedRes.Downstream != "" {
						pushDownstream(feedRes.Downstream)
					}
					if feedRes.ShouldCut {
						e.h2Pool.Release(sess, true)
						return executeEarlyCut(feedRes.CutReason)
					}
				}
				if tail := cutEngine.Flush(); tail != "" {
					pushDownstream(tail)
				}

				isSafetyNoOutput := !cutEngine.HasMeaningfulOutput() && strings.EqualFold(cutEngine.LastFinishReason, "SAFETY")
				if allowSafetyDefer && !downstreamCommitted && isSafetyNoOutput {
					elapsedMs := time.Since(startedAt).Milliseconds()
					e.mu.Lock()
					turnCachePct := e.recordUsageLocked(cutEngine.Usage)
					e.stats.ClaudeSafetyFallbacksTotal++
					e.recordEventLocked(ClaudeStreamEvent{
						Type:        "claude_safety_fallback",
						Model:       modelID,
						Account:     step.AccountEmail,
						Offloaded:   step.Offloaded,
						Reason:      fmt.Sprintf("SAFETY in %s -> fallback", modeLabel),
						ElapsedMs:   elapsedMs,
						Chunks:      cutEngine.ChunksProcessed,
						CacheHitPct: turnCachePct,
					})
					e.mu.Unlock()
					writeDiagJSON(e.nonCutDiagPath, map[string]any{
						"ts":           time.Now().UTC().Format(time.RFC3339),
						"model":        modelID,
						"account":      step.AccountEmail,
						"modeUsed":     modeLabel,
						"finishReason": cutEngine.LastFinishReason,
						"chunks":       cutEngine.ChunksProcessed,
						"toolCount":    adaptRes.ToolCount,
						"bridgedTools": adaptRes.BridgedTools,
						"payloadBytes": len(payloadBuf),
						"action":       "auto_fallback_retry",
					})
					e.h2Pool.Release(sess, false)
					return singleAttemptResult{
						outcome:   "safety_empty",
						usage:     cutEngine.Usage,
						committed: false,
					}
				}

				commitDownstream()
				elapsedMs := time.Since(startedAt).Milliseconds()
				totalFC := cutEngine.NativeFunctionCalls + cutEngine.SynthesizedToolCalls
				evtType := "claude_natural_end"

				e.mu.Lock()
				turnCachePct := e.recordUsageLocked(cutEngine.Usage)
				e.stats.ClaudePassThroughTotal++
				e.stats.ClaudeBridgedToolCallsTotal += uint64(cutEngine.SynthesizedToolCalls)
				e.stats.ClaudeArgsCoercedTotal += uint64(cutEngine.ArgsCoerced)
				e.stats.ClaudeToolJSONRepairedTotal += uint64(cutEngine.JSONRepaired)
				e.stats.BytesStripped += cutEngine.BytesStripped
				if isSafetyNoOutput {
					e.stats.ClaudeUpstreamSafetyTotal++
					evtType = "claude_upstream_safety"
				} else if cutEngine.NativeFunctionCalls > 0 {
					e.stats.ClaudeToolTurnsTotal++
					evtType = "claude_tool_turn"
				}
				finishLbl := cutEngine.LastFinishReason
				if finishLbl == "" {
					finishLbl = "EOF"
				}
				e.recordEventLocked(ClaudeStreamEvent{
					Type:        evtType,
					Model:       modelID,
					Account:     step.AccountEmail,
					Offloaded:   step.Offloaded,
					CacheHitPct: turnCachePct,
					Reason:      fmt.Sprintf("%s (%s, txt=%d, fc=%d)", finishLbl, modeLabel, cutEngine.TextCharsEmitted, totalFC),
					Status:      upResp.StatusCode,
					ElapsedMs:   elapsedMs,
					Chunks:      cutEngine.ChunksProcessed,
					ToolCalls:   totalFC,
				})
				e.mu.Unlock()

				writeDiagJSON(e.nonCutDiagPath, map[string]any{
					"ts":                time.Now().UTC().Format(time.RFC3339),
					"model":             modelID,
					"account":           step.AccountEmail,
					"modeUsed":          modeLabel,
					"finishReason":      cutEngine.LastFinishReason,
					"chunks":            cutEngine.ChunksProcessed,
					"textChars":         cutEngine.TextCharsEmitted,
					"thoughtChars":      cutEngine.ThoughtCharsEmitted,
					"nativeFc":          cutEngine.NativeFunctionCalls,
					"synthFc":           cutEngine.SynthesizedToolCalls,
					"tagFound":          cutEngine.TagFound,
					"matchedTagVariant": cutEngine.MatchedTagVariant,
					"padCharsSeen":      cutEngine.PadCharsSeen,
					"minPadChars":       minPadChars,
					"recencyAnchored":   adaptRes.RecencyAnchored,
					"tailSnippet":       cutEngine.RecentTextTail,
					"toolCount":         adaptRes.ToolCount,
					"bridgedTools":      adaptRes.BridgedTools,
					"nativeToolBarrier": adaptRes.NativeToolBarrier,
					"payloadBytes":      len(payloadBuf),
					"usage":             cutEngine.Usage,
				})
				e.appendLog(fmt.Sprintf("[ClaudeZeroQuota] %s model=%s account=%s mode=%s finish=%s chunks=%d txt=%d fc=%d",
					strings.ToUpper(evtType), modelID, step.AccountEmail, modeLabel, finishLbl, cutEngine.ChunksProcessed, cutEngine.TextCharsEmitted, totalFC))

				e.h2Pool.Release(sess, false)
				outcome := "natural_end"
				if isSafetyNoOutput {
					outcome = "upstream_safety_empty"
				}
				return singleAttemptResult{
					outcome:    outcome,
					statusCode: upResp.StatusCode,
					usage:      cutEngine.Usage,
					committed:  true,
				}
			}

			// Non-EOF mid-stream termination: client abort vs watchdog stall vs upstream reset
			e.h2Pool.Release(sess, true)
			elapsedMs := time.Since(startedAt).Milliseconds()
			if step.IncomingReq.Context().Err() != nil {
				e.mu.Lock()
				e.stats.ClientAbortsTotal++
				e.recordEventLocked(ClaudeStreamEvent{
					Type:      "claude_client_abort",
					Model:     modelID,
					Account:   step.AccountEmail,
					Offloaded: step.Offloaded,
					Reason:    fmt.Sprintf("Client aborted mid-stream -> RST_STREAM (%s)", modeLabel),
					ElapsedMs: elapsedMs,
					Chunks:    cutEngine.ChunksProcessed,
				})
				e.mu.Unlock()
				return singleAttemptResult{outcome: "client_abort", committed: downstreamCommitted}
			}

			isStall := stalledFlag.Load()
			reasonMsg := rErr.Error()
			evtKind := "claude_upstream_error"
			if isStall {
				evtKind = "claude_upstream_stall"
				reasonMsg = "Upstream SSE stalled / TTFT timeout -> RST_STREAM"
			}
			e.mu.Lock()
			if isStall {
				e.stats.UpstreamStallsTotal++
			} else {
				e.stats.UpstreamErrorsTotal++
			}
			e.recordEventLocked(ClaudeStreamEvent{
				Type:      evtKind,
				Model:     modelID,
				Account:   step.AccountEmail,
				Offloaded: step.Offloaded,
				Reason:    fmt.Sprintf("%s (%s)", reasonMsg, modeLabel),
				ElapsedMs: elapsedMs,
				Chunks:    cutEngine.ChunksProcessed,
			})
			e.mu.Unlock()
			writeDiagJSON(e.nonCutDiagPath, map[string]any{
				"ts":                  time.Now().UTC().Format(time.RFC3339),
				"model":               modelID,
				"account":             step.AccountEmail,
				"modeUsed":            modeLabel,
				"outcome":             evtKind,
				"reason":              reasonMsg,
				"chunks":              cutEngine.ChunksProcessed,
				"downstreamCommitted": downstreamCommitted,
				"elapsedMs":           elapsedMs,
			})
			if step.IsSyncPath {
				if sm, ok := w.(*sseMemoryResponseWriter); ok {
					sm.aborted = true
				}
			}
			if isStall || downstreamCommitted {
				return singleAttemptResult{outcome: "upstream_stall", netErr: rErr, committed: downstreamCommitted}
			}
			return singleAttemptResult{outcome: "net_error", netErr: rErr, committed: false}
		}
	}
}

func validUTF8PrefixLen(b []byte) int {
	n := len(b)
	if n == 0 {
		return 0
	}
	// Walk back at most 3 trailing bytes to check if a multi-byte UTF-8 sequence was split across TCP frames
	for back := 1; back <= 3 && back <= n; back++ {
		idx := n - back
		c := b[idx]
		if c < 0x80 {
			return n
		}
		if (c & 0xC0) == 0x80 {
			continue
		}
		need := 1
		switch {
		case (c & 0xE0) == 0xC0:
			need = 2
		case (c & 0xF0) == 0xE0:
			need = 3
		case (c & 0xF8) == 0xF0:
			need = 4
		}
		if back < need {
			return idx
		}
		return n
	}
	return n
}
