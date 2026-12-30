package switcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/vault"
)

// EngineState describes the live operational phase of the Pure-Go switcher.
const (
	StateIdle            = "IDLE"
	StateWaitingIdle     = "WAITING_IDLE"
	StateSwitching       = "SWITCHING"
	StateRefreshingQuota = "REFRESHING_QUOTA"
)

// SwitchResult summarizes a completed manual or automatic switch operation.
type SwitchResult struct {
	FromEmail          string        `json:"from_email"`
	ToEmail            string        `json:"to_email"`
	Mode               string        `json:"mode"`
	Reason             string        `json:"reason,omitempty"`
	DurationMs         int64         `json:"duration_ms"`
	SnapshottedThreads int           `json:"snapshotted_threads"`
	HotSwapped         bool          `json:"hot_swapped,omitempty"`
	SwitchedAt         time.Time     `json:"switched_at"`
	Duration           time.Duration `json:"-"`
}

// SwitchEvent records recent switch transitions for telemetry and UI history.
type SwitchEvent struct {
	Timestamp  time.Time `json:"timestamp"`
	Mode       string    `json:"mode"`
	FromEmail  string    `json:"from_email"`
	ToEmail    string    `json:"to_email"`
	Success    bool      `json:"success"`
	Message    string    `json:"message"`
	DurationMs int64     `json:"duration_ms"`
}

// EngineStatus exposes live configuration, state, active account, active model pool, ranked candidates, and recent events.
type EngineStatus struct {
	State                  string          `json:"state"`
	StatusMessage          string          `json:"status_message"`
	PendingTargetEmail     string          `json:"pending_target_email,omitempty"`
	PendingMode            string          `json:"pending_mode,omitempty"`
	WaitingSince           time.Time       `json:"waiting_since,omitempty"`
	PerStepProxyActive     bool            `json:"per_step_proxy_active,omitempty"`
	DeferredWinCredPending bool            `json:"deferred_wincred_pending,omitempty"`
	ProxyStats             ccpaproxy.Stats `json:"proxy_stats,omitempty"`
	ActiveEmail            string          `json:"active_email"`
	ActiveModelLabel string        `json:"active_model_label,omitempty"`
	ActiveModelPool  string        `json:"active_model_pool,omitempty"`
	EffectivePool    string        `json:"effective_pool,omitempty"`
	RefreshDone      int           `json:"refresh_done,omitempty"`
	RefreshTotal     int           `json:"refresh_total,omitempty"`
	LastError        string        `json:"last_error,omitempty"`
	LastSwitchedAt   time.Time     `json:"last_switched_at,omitempty"`
	Config              Config        `json:"config"`
	Accounts            []Candidate   `json:"accounts"`
	TosRestrictedCount  int           `json:"tos_restricted_count,omitempty"`
	TosRestrictedEmails []string      `json:"tos_restricted_emails,omitempty"`
	PoolTotals          PoolTotals    `json:"pool_totals"`
	Events              []SwitchEvent `json:"events"`
}

// EngineDeps wires external dependencies into the Pure-Go Switcher Engine (allowing full unit-test injection).
type EngineDeps struct {
	Store                 *vault.MultiStore
	Config                *ConfigStore
	Quotas                *QuotaStore
	IdleGate              *idlegate.Gate
	Health                *vault.HealthMonitor
	TimelineDirs          []string
	MaxAutoWaitIdle       time.Duration
	Refresher             TokenRefresher
	PreSwapLogoutLS       func(ctx context.Context)
	WriteCredentials      func(cred vault.StoredCredential) error
	HotSwapLS             func(ctx context.Context, targetEmail string) (verifiedEmail string, swapped bool, err error)
	RecycleLS             func(ctx context.Context, targetEmail string) (string, error)
	RecycleLSWithReassert func(ctx context.Context, targetEmail string, reassert func() error) (string, error)
	ReadStoredAccessToken func() string
	ReadStoredEmail       func() string
	ReadStoredWriterID    func() string
	QueryActiveSummary    func() *idlegate.UserQuotaCreditsSummary
	QueryActiveModels     func() []string
	QueryMaxContextTokens func() int
	CapturePreSwitch      func(ctx context.Context) int
	CapturePreHotSwap     func(ctx context.Context)
	OnSwitched            func(targetEmail string)
	OnHotSwitched         func(targetEmail string)
	OnUISync              func(targetEmail string)
	OnUISyncWithOverride  func(targetEmail string, proxyOverride bool)
	OnUIProfile           func(email string, displayName string, avatarURL string)
	UserInfoURL           string
	CloudCodeProxy           *ccpaproxy.Proxy
	BindCloudCodeURL         func(ctx context.Context, cloudCodeURL string) ([]uint32, error)
	ForceBindCloudCodeURL    func(ctx context.Context, cloudCodeURL string) ([]uint32, error)
	RefreshHubModels         func(ctx context.Context)
	CheckHubsAuthValid       func(ctx context.Context) (allValid bool, checked int)
	ReadWinCredState         func() (WinCredLeaseState, bool)
	ExtendWinCredLease       func(email string, newAccessToken string, newExpiry time.Time) error
	SyncSameAccountSessionLS func(ctx context.Context) int
	ProxyStatePath           string
	AppStoragePath           string
	EnableNativeClaudeCut    bool
	NativeClaudeInsecure     bool
	NativeClaudeLogsDir      string
	LogDriftPath          string
	DismissOnboarding     func(ctx context.Context) (int, error)
	PrimeStepDelay        time.Duration
}

type refreshBatchFlight struct {
	done    chan struct{}
	updated int
	err     error
}

// Engine coordinates manual switches, threshold-driven auto-switches, and parallel background quota refreshes.
type Engine struct {
	deps EngineDeps

	switchMu         sync.Mutex
	autoMu           sync.Mutex
	batchRefreshMu   sync.Mutex
	batchFlight      *refreshBatchFlight
	resetRefreshMu   sync.Mutex
	lastResetRefresh map[string]time.Time
	primeMu          sync.Mutex
	primeWorkerMu    sync.Mutex
	primeRunning     bool
	primeRerun       bool
	primeCooldownMu  sync.Mutex
	lastPrimeAttempt map[string]time.Time

	stateMu             sync.RWMutex
	state               string
	statusMsg           string
	lastErr             string
	lastSwitchedAt      time.Time
	lastSwitchMode      string
	switchSeq           uint64
	pinnedEmail         string
	pinnedBySwitcher    bool
	lastOnboardingEmail string
	refreshDone           int
	refreshTotal          int
	events                []SwitchEvent
	freeConfirmInFlight   map[string]uint64
	freeConfirmedReady    map[string]bool
	observedPaidInSession map[string]bool
	manualWaitMu          sync.Mutex
	manualWaitCancel      context.CancelFunc
	manualWaitSeq         uint64
	manualCanceledSeq     uint64
	pendingTargetEmail    string
	pendingMode           string
	waitingSince          time.Time
	proxyMu               sync.Mutex
	cloudCodeProxy        *ccpaproxy.Proxy
	proxyEndpointURL      string
	boundHubPIDs          map[uint32]string
	proxyActiveEmail      string
	pendingWinCredCommit  bool
	geminiStepNano        atomic.Int64
	claudeStepNano        atomic.Int64
	nonRelay3PStepNano    atomic.Int64
	pendingStepIdleRebind       atomic.Bool
	hotSwapInFlight             atomic.Bool
	uiSyncRelockSeq             atomic.Uint64
	urgentRelockPending         atomic.Bool
	lastProxyBindUnixNano       atomic.Int64
	rebindLoadCAPermits         atomic.Int32
	rebindLoadCAPermitUntilNano atomic.Int64
	postLoadCARelockPending     atomic.Bool
	lastPostLoadCARelockNano    atomic.Int64
	logDriftMu                  sync.Mutex
	logDriftOffsets       map[string]int64
	settlementMu             sync.Mutex
	settlementSeq            map[string]uint64
	settlementFirstPendingAt map[string]time.Time
	lastAuthValidCheck    time.Time
	lastFailedCommitAt    time.Time
	lastKnownSummary      *idlegate.UserQuotaCreditsSummary
	deferredStatusActive  bool
	deferredWaitMsg       string
	leaseMu               sync.Mutex
	leaseRunMu            sync.Mutex
	lastLeaseEmail        string
	lastLeaseRefreshAt    time.Time

	fastQuotaMu       sync.Mutex
	fastQuotaInFlight map[string]bool
	fastQuotaPending  map[string]bool
	lastFastQuotaAt   map[string]time.Time
	lastFastDoneAt    map[string]time.Time
	lastFastQuotaSave time.Time
	quotaNotifyCh     chan struct{}

	summaryQueryMu       sync.Mutex
	summaryQueryInFlight chan *idlegate.UserQuotaCreditsSummary
	lastLeaseCommittedExp time.Time
	leaseNonceSeq         uint64
	profileMu             sync.RWMutex
	profileCache          map[string]cachedAccountProfile
	profileInFlight       map[string]bool
}

type cachedAccountProfile struct {
	DisplayName string
	AvatarURL   string
	FetchedAt   time.Time
}

// NewEngine constructs a Pure-Go Switcher Engine with production defaults for any omitted OS callbacks.
func NewEngine(deps EngineDeps) *Engine {
	hasMockedOS := deps.WriteCredentials != nil || deps.RecycleLS != nil || deps.RecycleLSWithReassert != nil || deps.HotSwapLS != nil
	if deps.Config == nil {
		deps.Config = NewConfigStore("")
	}
	if deps.Quotas == nil {
		deps.Quotas = NewQuotaStore("", "")
	}
	if deps.WriteCredentials == nil {
		deps.WriteCredentials = DefaultWriteCompositeCredentials
	}
	if !hasMockedOS && deps.ReadStoredAccessToken == nil {
		deps.ReadStoredAccessToken = DefaultReadWinCredAccessToken
	}
	if !hasMockedOS && deps.ReadStoredEmail == nil {
		deps.ReadStoredEmail = DefaultReadWinCredEmail
	}
	if !hasMockedOS && deps.ReadStoredWriterID == nil {
		deps.ReadStoredWriterID = DefaultReadWinCredWriterID
	}
	if !hasMockedOS && deps.PreSwapLogoutLS == nil {
		deps.PreSwapLogoutLS = DefaultPreSwapLogoutLanguageServer
	}
	if deps.RecycleLSWithReassert == nil {
		if deps.RecycleLS != nil {
			legacyRecycle := deps.RecycleLS
			deps.RecycleLSWithReassert = func(ctx context.Context, targetEmail string, _ func() error) (string, error) {
				return legacyRecycle(ctx, targetEmail)
			}
		} else {
			if deps.HotSwapLS == nil {
				deps.HotSwapLS = DefaultTryHotSwapLanguageServer
			}
			deps.RecycleLSWithReassert = DefaultRecycleLanguageServerWithReassert
			deps.RecycleLS = DefaultRecycleLanguageServer
		}
	}
	if deps.QueryActiveSummary == nil {
		deps.QueryActiveSummary = idlegate.QueryDefaultUserStatusSummary
	}
	if !hasMockedOS && deps.QueryActiveModels == nil {
		deps.QueryActiveModels = idlegate.QueryDefaultActiveConversationModels
	}
	if !hasMockedOS && deps.QueryMaxContextTokens == nil {
		deps.QueryMaxContextTokens = idlegate.QueryDefaultMaxActiveContextTokens
	}
	if !hasMockedOS && strings.TrimSpace(deps.AppStoragePath) == "" {
		deps.AppStoragePath = DefaultAppStoragePath()
	}
	if !hasMockedOS && strings.TrimSpace(deps.LogDriftPath) == "" {
		deps.LogDriftPath = DefaultLanguageServerLogPath()
	}
	if !hasMockedOS && deps.DismissOnboarding == nil {
		deps.DismissOnboarding = DismissOnboardingModal
	}
	if !hasMockedOS && deps.BindCloudCodeURL == nil {
		deps.BindCloudCodeURL = DefaultBindCloudCodeURLAcrossHubs
	}
	if !hasMockedOS && deps.ForceBindCloudCodeURL == nil {
		deps.ForceBindCloudCodeURL = DefaultForceBindCloudCodeURLAcrossHubs
	}
	if !hasMockedOS && deps.RefreshHubModels == nil {
		deps.RefreshHubModels = DefaultRefreshModelCatalogAcrossHubs
	}
	if !hasMockedOS && deps.CheckHubsAuthValid == nil {
		deps.CheckHubsAuthValid = DefaultCheckHubsAuthValid
	}
	if !hasMockedOS && deps.ReadWinCredState == nil {
		deps.ReadWinCredState = DefaultReadWinCredState
	}
	if !hasMockedOS && deps.ExtendWinCredLease == nil {
		deps.ExtendWinCredLease = DefaultExtendSameAccountWinCredLease
	}
	if !hasMockedOS && deps.SyncSameAccountSessionLS == nil {
		deps.SyncSameAccountSessionLS = DefaultSyncSameAccountSessionLanguageServer
	}
	eng := &Engine{
		deps:                  deps,
		state:                 StateIdle,
		statusMsg:             "Sẵn sàng tự động luân chuyển",
		switchSeq:             1,
		lastResetRefresh:      make(map[string]time.Time),
		freeConfirmInFlight:   make(map[string]uint64),
		freeConfirmedReady:    make(map[string]bool),
		observedPaidInSession: make(map[string]bool),
		cloudCodeProxy:        deps.CloudCodeProxy,
		boundHubPIDs:          make(map[uint32]string),
		profileCache:          make(map[string]cachedAccountProfile),
		profileInFlight:       make(map[string]bool),
		fastQuotaInFlight:     make(map[string]bool),
		fastQuotaPending:      make(map[string]bool),
		lastFastQuotaAt:       make(map[string]time.Time),
		lastFastDoneAt:        make(map[string]time.Time),
		quotaNotifyCh:         make(chan struct{}, 1),
		logDriftOffsets:          make(map[string]int64),
		settlementSeq:            make(map[string]uint64),
		settlementFirstPendingAt: make(map[string]time.Time),
	}
	if eng.cloudCodeProxy != nil {
		eng.cloudCodeProxy.SetOnStepIdle(eng.flushPendingStepIdleRebind)
		eng.cloudCodeProxy.SetOnGenerationStep(eng.handleProxyGenerationStep)
	}
	eng.restoreProxyBreadcrumb()
	if deps.Store != nil {
		if creds, err := deps.Store.ListAccountCredentials(); err == nil {
			for _, c := range creds {
				em := strings.ToLower(strings.TrimSpace(c.Email))
				t := strings.ToUpper(strings.TrimSpace(c.Tier))
				if em != "" && t != "" && t != "FREE" {
					eng.observedPaidInSession[em] = true
				}
			}
		}
	}
	return eng
}

func (e *Engine) setState(state string, msg string, lastErr string) {
	e.stateMu.Lock()
	e.state = state
	e.statusMsg = msg
	e.lastErr = lastErr
	if state != StateWaitingIdle {
		e.pendingTargetEmail = ""
		e.pendingMode = ""
		e.waitingSince = time.Time{}
	}
	e.stateMu.Unlock()
}

func (e *Engine) appendEvent(ev SwitchEvent) {
	e.stateMu.Lock()
	if ev.Success {
		e.lastSwitchedAt = ev.Timestamp
		e.lastSwitchMode = ev.Mode
	}
	e.events = append(e.events, ev)
	if len(e.events) > 25 {
		e.events = e.events[len(e.events)-25:]
	}
	e.stateMu.Unlock()
}

// InitialActiveEmail resolves the currently active IDE account email on daemon boot,
// preferring any deferred per-step proxy target, then live Language Server RAM, and falling back to stored WinCred metadata.
func (e *Engine) InitialActiveEmail() string {
	if e == nil {
		return ""
	}
	e.stateMu.RLock()
	deferred := e.pendingWinCredCommit
	proxyEm := e.proxyActiveEmail
	e.stateMu.RUnlock()
	if deferred && proxyEm != "" {
		return proxyEm
	}
	if e.deps.QueryActiveSummary != nil {
		if sum := e.deps.QueryActiveSummary(); sum != nil {
			if em := strings.ToLower(strings.TrimSpace(sum.Email)); em != "" {
				return em
			}
		}
	}
	if e.deps.ReadStoredEmail != nil {
		if em := strings.ToLower(strings.TrimSpace(e.deps.ReadStoredEmail())); em != "" {
			return em
		}
	}
	if em := ReadAppStorageOnboardingEmail(e.deps.AppStoragePath); em != "" {
		return em
	}
	return ""
}

// IsDeferredWinCredPending reports whether an active per-step CloudCode proxy target is awaiting an idle boundary
// to commit its credentials down to WinCred and language_server RAM.
func (e *Engine) IsDeferredWinCredPending() bool {
	if e == nil {
		return false
	}
	e.stateMu.RLock()
	defer e.stateMu.RUnlock()
	return e.pendingWinCredCommit && strings.TrimSpace(e.proxyActiveEmail) != ""
}

// AccountProfile returns any cached Google UserInfo display name and avatar URL for email.
func (e *Engine) AccountProfile(email string) (displayName, avatarURL string) {
	if e == nil {
		return "", ""
	}
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" {
		return "", ""
	}
	e.profileMu.RLock()
	defer e.profileMu.RUnlock()
	p := e.profileCache[norm]
	return p.DisplayName, p.AvatarURL
}

func (e *Engine) resolveAccountProfileAsync(email string, accessToken string) {
	if e == nil {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(email))
	tok := strings.TrimSpace(accessToken)
	if norm == "" {
		return
	}
	e.profileMu.Lock()
	if cached, ok := e.profileCache[norm]; ok && !cached.FetchedAt.IsZero() && time.Since(cached.FetchedAt) < 12*time.Hour {
		e.profileMu.Unlock()
		if e.deps.OnUIProfile != nil && (cached.DisplayName != "" || cached.AvatarURL != "") {
			e.deps.OnUIProfile(norm, cached.DisplayName, cached.AvatarURL)
		}
		return
	}
	if e.profileInFlight[norm] {
		e.profileMu.Unlock()
		return
	}
	e.profileInFlight[norm] = true
	e.profileMu.Unlock()

	go func() {
		defer func() {
			e.profileMu.Lock()
			delete(e.profileInFlight, norm)
			e.profileMu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 3500*time.Millisecond)
		defer cancel()

		useTok := tok
		var cred vault.StoredCredential
		var hasCred bool
		if e.deps.Store != nil {
			if c, err := e.deps.Store.GetAccountCredential(norm); err == nil {
				cred = c
				hasCred = true
				if useTok == "" {
					useTok = strings.TrimSpace(c.AccessToken)
				}
				if (useTok == "" || (!c.Expiry.IsZero() && time.Until(c.Expiry) < time.Minute)) && strings.TrimSpace(c.RefreshToken) != "" && e.deps.Refresher != nil {
					if fresh, rErr := e.deps.Refresher(ctx, c.RefreshToken); rErr == nil && strings.TrimSpace(fresh.AccessToken) != "" {
						useTok = strings.TrimSpace(fresh.AccessToken)
					}
				}
			}
		}
		if useTok == "" {
			return
		}
		endpoint := strings.TrimSpace(e.deps.UserInfoURL)
		if endpoint == "" {
			endpoint = oauthflow.DefaultUserInfoURL
		}
		fetchOnce := func(bearer string) (string, string, int, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
			if err != nil {
				return "", "", 0, err
			}
			req.Header.Set("Authorization", "Bearer "+bearer)
			req.Header.Set("Accept", "application/json")
			req.Header.Set("User-Agent", oauthflow.NativeOAuthUA)
			client := &http.Client{Timeout: 3 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				return "", "", 0, err
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
			if resp.StatusCode != http.StatusOK {
				return "", "", resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
			}
			var info struct {
				Name    string `json:"name"`
				Picture string `json:"picture"`
			}
			if jErr := json.Unmarshal(body, &info); jErr != nil {
				return "", "", resp.StatusCode, jErr
			}
			return strings.TrimSpace(info.Name), strings.TrimSpace(info.Picture), http.StatusOK, nil
		}

		name, pic, code, fErr := fetchOnce(useTok)
		if fErr != nil && code == http.StatusUnauthorized && hasCred && strings.TrimSpace(cred.RefreshToken) != "" && e.deps.Refresher != nil {
			if fresh, rErr := e.deps.Refresher(ctx, cred.RefreshToken); rErr == nil && strings.TrimSpace(fresh.AccessToken) != "" {
				name, pic, _, fErr = fetchOnce(strings.TrimSpace(fresh.AccessToken))
			}
		}
		if fErr != nil {
			return
		}
		e.profileMu.Lock()
		e.profileCache[norm] = cachedAccountProfile{
			DisplayName: name,
			AvatarURL:   pic,
			FetchedAt:   time.Now(),
		}
		e.profileMu.Unlock()
		if e.deps.OnUIProfile != nil {
			e.deps.OnUIProfile(norm, name, pic)
		}
	}()
}

// Status returns a complete live snapshot of the switcher engine and ranked account list.
func (e *Engine) Status() EngineStatus {
	st, _ := e.StatusAndActiveSummary()
	return st
}

// StatusAndActiveSummary returns both the complete live EngineStatus snapshot and the deduplicated
// effective active UserQuotaCreditsSummary computed in a single QueryActiveSummary pass.
func (e *Engine) StatusAndActiveSummary() (EngineStatus, *idlegate.UserQuotaCreditsSummary) {
	return e.StatusAndActiveSummaryBounded(0)
}

// StatusAndActiveSummaryBounded returns both the complete live EngineStatus snapshot and the deduplicated
// effective active UserQuotaCreditsSummary while bounding any cold-cache QueryActiveSummary RPC wait to maxSummaryWait
// (0 = wait unconditionally). When maxSummaryWait elapses while language_server.exe is warming GetUserStatus caches,
// it falls back immediately to lastKnownSummary / proxyActiveEmail / stored WinCred email + QuotaStore synthesis.
func (e *Engine) StatusAndActiveSummaryBounded(maxSummaryWait time.Duration) (EngineStatus, *idlegate.UserQuotaCreditsSummary) {
	cfg := e.deps.Config.Get()
	var creds []vault.StoredCredential
	if e.deps.Store != nil {
		creds, _ = e.deps.Store.ListAccountCredentials()
	}
	var activeEmail, activeModelLabel, activeModelPool string
	sum := e.effectiveActiveSummaryBounded(maxSummaryWait)
	if sum != nil {
		activeEmail = strings.ToLower(strings.TrimSpace(sum.Email))
		activeModelLabel = sum.ActiveModelLabel
		activeModelPool = sum.ActiveModelPool
		e.stateMu.RLock()
		isDeferred := e.pendingWinCredCommit && strings.EqualFold(e.proxyActiveEmail, activeEmail)
		e.stateMu.RUnlock()
		if !isDeferred {
			if e.deps.Store == nil {
				e.deps.Quotas.UpdateFromLiveSummary(sum)
			} else {
				for _, c := range creds {
					if strings.EqualFold(c.Email, activeEmail) {
						e.deps.Quotas.UpdateFromLiveSummaryWithFallbackTier(sum, c.Tier)
						break
					}
				}
			}
		}
	}
	effectivePool := e.ResolveRuntimeEffectivePool(cfg, activeModelPool)

	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	evalCfg := cfg
	if normalizePoolMode(cfg.QuotaPoolMode) == PoolModeAuto {
		evalCfg.QuotaPoolMode = effectivePool
	}
	views := BuildAccountViewsForPool(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, evalCfg, activeModelPool)
	if cfg.QuotaPoolMode == PoolModeSplit {
		effectivePool = PoolModeSplit
		views = e.splitAccountViews(creds, e.deps.Quotas.Snapshot(), healthSnap, activeEmail, cfg, activeModelPool)
	}

	var tosEmails []string
	for _, v := range views {
		if IsTosRestrictedCandidate(v) {
			tosEmails = append(tosEmails, v.Email)
		}
	}
	sort.Strings(tosEmails)

	pActive, pStats := e.proxyTelemetrySnapshot()
	e.stateMu.RLock()
	st := EngineStatus{
		State:                  e.state,
		StatusMessage:          e.statusMsg,
		PendingTargetEmail:     e.pendingTargetEmail,
		PendingMode:            e.pendingMode,
		WaitingSince:           e.waitingSince,
		PerStepProxyActive:     pActive,
		DeferredWinCredPending: e.pendingWinCredCommit,
		ProxyStats:             pStats,
		ActiveEmail:            activeEmail,
		ActiveModelLabel:       activeModelLabel,
		ActiveModelPool:        activeModelPool,
		EffectivePool:          effectivePool,
		RefreshDone:            e.refreshDone,
		RefreshTotal:           e.refreshTotal,
		LastError:              e.lastErr,
		LastSwitchedAt:         e.lastSwitchedAt,
		Config:                 cfg,
		Accounts:               views,
		TosRestrictedCount:     len(tosEmails),
		TosRestrictedEmails:    tosEmails,
		PoolTotals:             ComputePoolTotals(views),
		Events:                 append([]SwitchEvent(nil), e.events...),
	}
	e.stateMu.RUnlock()
	return st, sum
}

// ManualSwitchOptions customizes manual account switch execution.
type ManualSwitchOptions struct {
	Force bool   `json:"force,omitempty"`
	Pool  string `json:"pool,omitempty"`
}

func isLiveRPCTurnBusy(gst idlegate.GateStatus) bool {
	if !gst.Enabled || gst.QuotaStalled {
		return false
	}
	if gst.TurnSource != idlegate.TurnSourceLanguageServerRPC && gst.TurnSource != idlegate.TurnSourceTranscriptMidTurn {
		return false
	}
	return gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
}

// isEffectiveQuotaStalled ignores pre-switch transcript quota errors whose file ModTime predates the most recent
// completed account switch (preventing stale 60s transcript errors from firing repeated 12s auto-switches or bypassing
// live turn protection on a newly switched healthy account when auto_resume_stalled is disabled).
func (e *Engine) isEffectiveQuotaStalled(gst idlegate.GateStatus) bool {
	if !gst.QuotaStalled {
		return false
	}
	if e == nil {
		return true
	}
	e.stateMu.RLock()
	lastSw := e.lastSwitchedAt
	e.stateMu.RUnlock()
	if !lastSw.IsZero() && !gst.QuotaStalledAt.IsZero() && !gst.QuotaStalledAt.After(lastSw) {
		return false
	}
	return true
}

func (e *Engine) isEffectiveLiveRPCTurnBusy(gst idlegate.GateStatus) bool {
	if !gst.Enabled || e.isEffectiveQuotaStalled(gst) {
		return false
	}
	if gst.TurnSource != idlegate.TurnSourceLanguageServerRPC && gst.TurnSource != idlegate.TurnSourceTranscriptMidTurn {
		return false
	}
	return gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
}

func (e *Engine) currentSwitchSeq() uint64 {
	if e == nil {
		return 0
	}
	e.stateMu.RLock()
	seq := e.switchSeq
	e.stateMu.RUnlock()
	return seq
}

func (e *Engine) cancelPendingManualWait() {
	if e == nil {
		return
	}
	e.manualWaitMu.Lock()
	if e.manualWaitCancel != nil {
		e.manualWaitCancel()
		e.manualWaitCancel = nil
	}
	e.manualWaitMu.Unlock()
}

// CancelPendingManualSwitch cancels any queued manual switch currently waiting in WAITING_IDLE
// for active Agent/Subagent turns to finish, restoring IDLE state cleanly with zero interruption.
func (e *Engine) CancelPendingManualSwitch() bool {
	if e == nil {
		return false
	}
	e.manualWaitMu.Lock()
	cancelFn := e.manualWaitCancel
	if cancelFn != nil {
		e.manualWaitCancel = nil
		e.manualCanceledSeq = e.manualWaitSeq
	}
	e.manualWaitMu.Unlock()
	if cancelFn == nil {
		return false
	}
	cancelFn()
	e.stateMu.Lock()
	if e.state == StateWaitingIdle && e.pendingMode == "manual" {
		e.state = StateIdle
		e.statusMsg = "Sẵn sàng tự động luân chuyển"
		e.pendingTargetEmail = ""
		e.pendingMode = ""
		e.waitingSince = time.Time{}
	}
	e.stateMu.Unlock()
	return true
}

func (e *Engine) waitLiveRPCTurnBoundary(ctx context.Context, reason string, supersedeManual bool) error {
	mode := "auto"
	if supersedeManual {
		mode = "manual"
	}
	return e.waitLiveRPCTurnBoundaryWithMeta(ctx, reason, supersedeManual, "", mode)
}

func formatWaitingTurnStatus(agents, subs int, reason string) string {
	return fmt.Sprintf("⏳ Đang chờ lượt Agent hoàn tất (%d Agent, %d Subagent · %s) để chuyển không ngắt chat...", agents, subs, reason)
}

func (e *Engine) waitLiveRPCTurnBoundaryWithMeta(ctx context.Context, reason string, supersedeManual bool, pendingTarget string, pendingMode string) error {
	if e == nil || e.deps.IdleGate == nil {
		if supersedeManual {
			e.cancelPendingManualWait()
		}
		return nil
	}
	e.deps.IdleGate.EvaluateOnce()
	gst := e.deps.IdleGate.Status()
	if !e.isEffectiveLiveRPCTurnBusy(gst) {
		if supersedeManual {
			e.cancelPendingManualWait()
		}
		return nil
	}

	var waitCtx context.Context
	var cancelSelf context.CancelFunc
	var mySeq uint64
	if supersedeManual {
		e.manualWaitMu.Lock()
		if e.manualWaitCancel != nil {
			e.manualWaitCancel()
		}
		e.manualWaitSeq++
		mySeq = e.manualWaitSeq
		waitCtx, cancelSelf = context.WithCancel(ctx)
		e.manualWaitCancel = cancelSelf
		e.manualWaitMu.Unlock()
	} else {
		waitCtx, cancelSelf = context.WithTimeout(ctx, MaxBusyActiveTurnHardCap)
	}
	defer func() {
		cancelSelf()
		if supersedeManual {
			e.manualWaitMu.Lock()
			if e.manualWaitSeq == mySeq {
				e.manualWaitCancel = nil
			}
			e.manualWaitMu.Unlock()
		}
	}()

	isStillOwner := func() bool {
		if !supersedeManual {
			return true
		}
		e.manualWaitMu.Lock()
		ok := e.manualWaitSeq == mySeq
		e.manualWaitMu.Unlock()
		return ok
	}
	wasExplicitlyCanceled := func() bool {
		if !supersedeManual {
			return false
		}
		e.manualWaitMu.Lock()
		ok := e.manualCanceledSeq == mySeq
		e.manualWaitMu.Unlock()
		return ok
	}

	waitStart := time.Now()
	if strings.TrimSpace(pendingMode) == "" {
		if supersedeManual {
			pendingMode = "manual"
		} else {
			pendingMode = "auto"
		}
	}
	e.stateMu.Lock()
	e.state = StateWaitingIdle
	e.statusMsg = formatWaitingTurnStatus(gst.ActiveAgentCount, gst.ActiveSubagentCount, reason)
	e.lastErr = ""
	e.pendingTargetEmail = strings.ToLower(strings.TrimSpace(pendingTarget))
	e.pendingMode = pendingMode
	e.waitingSince = waitStart
	e.stateMu.Unlock()
	e.logTimeline(waitStart, 0, "WAIT_IDLE_START", fmt.Sprintf("Xếp hàng chờ phiên rảnh (%d Agent, %d Subagent · %s)", gst.ActiveAgentCount, gst.ActiveSubagentCount, reason))

	shownAgents := gst.ActiveAgentCount
	shownSubs := gst.ActiveSubagentCount
	lastSteps := gst.ActiveStepCount
	lastAgents := gst.ActiveAgentCount
	lastSubs := gst.ActiveSubagentCount
	stallDeadline := time.Now().Add(MaxBusyLiveRPCStallDeferral)

	clearWaitingStateIfOwner := func(idleMsg string) {
		if !isStillOwner() {
			return
		}
		e.stateMu.Lock()
		if e.state == StateWaitingIdle {
			e.state = StateIdle
			if idleMsg != "" {
				e.statusMsg = idleMsg
			}
		}
		e.pendingTargetEmail = ""
		e.pendingMode = ""
		e.waitingSince = time.Time{}
		e.stateMu.Unlock()
	}

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-waitCtx.Done():
			explicitCancel := wasExplicitlyCanceled()
			if isStillOwner() {
				msg := "Đã hủy chờ lượt Agent kết thúc"
				if explicitCancel {
					msg = "Sẵn sàng tự động luân chuyển"
				}
				clearWaitingStateIfOwner(msg)
				e.logTimeline(waitStart, time.Since(waitStart), "WAIT_IDLE_CANCEL", fmt.Sprintf("Đã hủy hàng đợi chuyển tài khoản (%s)", reason))
			} else {
				e.logTimeline(waitStart, time.Since(waitStart), "WAIT_IDLE_SUPERSEDED", fmt.Sprintf("Thay thế hàng đợi cũ (%s) bằng yêu cầu mới", reason))
			}
			if explicitCancel {
				return errors.New("đã hủy yêu cầu chờ chuyển tài khoản")
			}
			if supersedeManual && ctx.Err() == nil {
				return errors.New("đã thay thế bởi yêu cầu chuyển tài khoản mới hơn")
			}
			return waitCtx.Err()
		case <-ticker.C:
			e.deps.IdleGate.EvaluateOnce()
			cur := e.deps.IdleGate.Status()
			if e.isEffectiveLiveRPCTurnBusy(cur) {
				if (cur.ActiveAgentCount != shownAgents || cur.ActiveSubagentCount != shownSubs) && isStillOwner() {
					shownAgents = cur.ActiveAgentCount
					shownSubs = cur.ActiveSubagentCount
					e.stateMu.Lock()
					if e.state == StateWaitingIdle {
						e.statusMsg = formatWaitingTurnStatus(shownAgents, shownSubs, reason)
					}
					e.stateMu.Unlock()
				}
				if !supersedeManual {
					now := time.Now()
					if cur.ActiveStepCount != lastSteps || cur.ActiveAgentCount != lastAgents || cur.ActiveSubagentCount != lastSubs {
						lastSteps = cur.ActiveStepCount
						lastAgents = cur.ActiveAgentCount
						lastSubs = cur.ActiveSubagentCount
						stallDeadline = now.Add(MaxBusyLiveRPCStallDeferral)
					} else if !now.Before(stallDeadline) {
						clearWaitingStateIfOwner("")
						e.logTimeline(waitStart, time.Since(waitStart), "WAIT_IDLE_READY", fmt.Sprintf("Giải phóng chờ do quá hạn treo phiên (%s)", reason))
						return nil
					}
				}
				continue
			}
			if cur.Enabled && cur.GateLocked && !e.isEffectiveQuotaStalled(cur) {
				settleDeadline := time.Now().Add(1200 * time.Millisecond)
				for time.Now().Before(settleDeadline) {
					e.deps.IdleGate.EvaluateOnce()
					st2 := e.deps.IdleGate.Status()
					if !st2.GateLocked || e.isEffectiveQuotaStalled(st2) || e.isEffectiveLiveRPCTurnBusy(st2) {
						break
					}
					select {
					case <-waitCtx.Done():
						break
					case <-time.After(35 * time.Millisecond):
					}
				}
				if waitCtx.Err() != nil {
					continue
				}
				if e.isEffectiveLiveRPCTurnBusy(e.deps.IdleGate.Status()) {
					continue
				}
			}
			clearWaitingStateIfOwner("")
			e.logTimeline(waitStart, time.Since(waitStart), "WAIT_IDLE_READY", fmt.Sprintf("Phiên đã rảnh sau %dms (%s) — tiến hành chuyển nóng", time.Since(waitStart).Milliseconds(), reason))
			return nil
		}
	}
}

func (e *Engine) validateManualTargetAccount(target string) error {
	if target == "" || e.deps.Store == nil {
		return nil
	}
	existingCred, gErr := e.deps.Store.GetAccountCredential(target)
	if gErr != nil {
		return nil
	}
	if strings.EqualFold(existingCred.Status, "off") {
		err := fmt.Errorf("tài khoản %s đang ở trạng thái TẮT (hãy bấm Bật trước khi chuyển)", target)
		e.setState(StateIdle, err.Error(), err.Error())
		return err
	}
	resolvedTier := e.resolveAccountTier(target)
	if e.deps.Config != nil && !e.deps.Config.Get().IsTierEnabled(resolvedTier) {
		grp := CanonicalTierGroup(resolvedTier)
		err := fmt.Errorf("loại gói %s của %s đang TẮT trong cấu hình (hãy bật lại gói %s trước khi chuyển)", grp, target, grp)
		e.setState(StateIdle, err.Error(), err.Error())
		return err
	}
	return nil
}

// SwitchManual immediately switches to targetEmail (or smart-picks the #1 Weekly+5h candidate with automatic failover
// across backup candidates if a candidate's token is revoked), waiting safely for live RPC active turns unless forced.
func (e *Engine) SwitchManual(ctx context.Context, targetEmail string) (SwitchResult, error) {
	return e.SwitchManualWithOptions(ctx, targetEmail, ManualSwitchOptions{})
}

// SwitchManualWithOptions switches manually to targetEmail, waiting for live RPC active turns unless opts.Force is true.
// In split-pool mode:
//   - opts.Pool == "claude" rotates ONLY the dedicated Claude·GPT proxy slot in 0ms without touching the IDE session;
//   - opts.Pool == "gemini" switches ONLY the IDE/Gemini account while keeping/anchoring the Claude·GPT stream;
//   - opts.Pool == "" converges Claude onto res.ToEmail when res.ToEmail is Claude-capable, and preserves any healthy
//     Claude·GPT slot when res.ToEmail cannot serve Claude (e.g. FREE / TRIAL / Claude-exhausted).
func (e *Engine) SwitchManualWithOptions(ctx context.Context, targetEmail string, opts ManualSwitchOptions) (SwitchResult, error) {
	if strings.EqualFold(strings.TrimSpace(opts.Pool), PoolModeClaude) && e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit {
		return e.SwitchClaudePoolManual(ctx, targetEmail)
	}
	res, err := e.switchManualWithOptionsInner(ctx, targetEmail, opts)
	if err == nil && strings.TrimSpace(res.ToEmail) != "" && e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit {
		e.reconcileSplitClaudeSlotAfterPrimarySwitch(ctx, res.FromEmail, res.ToEmail, opts.Pool)
	}
	return res, err
}

func (e *Engine) switchManualWithOptionsInner(ctx context.Context, targetEmail string, opts ManualSwitchOptions) (SwitchResult, error) {
	target := strings.ToLower(strings.TrimSpace(targetEmail))
	if err := e.validateManualTargetAccount(target); err != nil {
		return SwitchResult{}, err
	}
	preActive, prePool := e.currentActiveContext()
	if target != "" && preActive != "" && strings.EqualFold(target, preActive) {
		e.cancelPendingManualWait()
		msg := fmt.Sprintf("✅ Tài khoản %s hiện đang hoạt động", target)
		e.setState(StateIdle, msg, "")
		return SwitchResult{
			FromEmail:  preActive,
			ToEmail:    target,
			Mode:       "manual",
			Reason:     "already_active",
			SwitchedAt: time.Now(),
		}, nil
	}

	pendingTarget := target
	if pendingTarget == "" {
		ranked, rErr := e.manualPickRanking(preActive, prePool, opts.Pool)
		if rErr != nil && strings.EqualFold(strings.TrimSpace(opts.Pool), PoolModeBoth) && e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit {
			ranked, rErr = e.manualPickRanking(preActive, prePool, PoolModeGemini)
		}
		if rErr == nil {
			for _, cand := range ranked {
				if cand.Eligible {
					pendingTarget = strings.ToLower(strings.TrimSpace(cand.Email))
					break
				}
			}
		}
	}

	if opts.Force {
		e.cancelPendingManualWait()
	} else if e.canUsePerStepProxy(ctx) {
		e.cancelPendingManualWait()
	} else {
		waitLabel := "chuyển tay"
		if pendingTarget != "" {
			waitLabel = "chuyển sang " + pendingTarget
		}
		if err := e.waitLiveRPCTurnBoundaryWithMeta(ctx, waitLabel, true, pendingTarget, "manual"); err != nil {
			return SwitchResult{}, err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	activeEmail, activePool := e.currentActiveContext()
	if err := e.validateManualTargetAccount(target); err != nil {
		return SwitchResult{}, err
	}

	// Safe fast no-op if clicking "Chuyển" on the account already running in RAM
	if target != "" && activeEmail != "" && strings.EqualFold(target, activeEmail) {
		msg := fmt.Sprintf("✅ Tài khoản %s hiện đang hoạt động", target)
		e.setState(StateIdle, msg, "")
		return SwitchResult{
			FromEmail:  activeEmail,
			ToEmail:    target,
			Mode:       "manual",
			Reason:     "already_active",
			SwitchedAt: time.Now(),
		}, nil
	}

	if target == "" {
		cred, err := e.selectAndPrepareManualCandidate(ctx, activeEmail, activePool, opts.Pool)
		if err != nil {
			e.setState(StateIdle, "Không tìm thấy tài khoản dự phòng hợp lệ", err.Error())
			return SwitchResult{}, err
		}
		return e.executePreparedSwitchLockedWithOptions(ctx, activeEmail, cred, "manual", "manual_smart_pick", opts.Force)
	}

	cred, err := e.prepareCredential(ctx, target)
	if err != nil {
		e.failSwitch(time.Now(), activeEmail, target, "manual", err)
		return SwitchResult{}, err
	}
	return e.executePreparedSwitchLockedWithOptions(ctx, activeEmail, cred, "manual", "manual_click", opts.Force)
}

// QueueOrExecuteManualSwitch executes SwitchManualWithOptions immediately when Antigravity is IDLE (or opts.Force is true),
// and otherwise queues the manual switch in a detached background goroutine (bounded by MaxBusyActiveTurnHardCap = 2h)
// returning queued=true in <150ms so UI callers never freeze during multi-agent WAITING_IDLE periods.
func (e *Engine) QueueOrExecuteManualSwitch(ctx context.Context, targetEmail string, opts ManualSwitchOptions, fastGrace time.Duration) (SwitchResult, bool, error) {
	if strings.EqualFold(strings.TrimSpace(opts.Pool), PoolModeClaude) && e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit {
		res, err := e.SwitchClaudePoolManual(ctx, targetEmail)
		return res, false, err
	}
	target := strings.ToLower(strings.TrimSpace(targetEmail))
	if err := e.validateManualTargetAccount(target); err != nil {
		return SwitchResult{}, false, err
	}
	preActive, prePool := e.currentActiveContext()
	if target != "" && preActive != "" && strings.EqualFold(target, preActive) {
		res, err := e.SwitchManualWithOptions(ctx, target, opts)
		return res, false, err
	}
	previewTarget := target
	if previewTarget == "" {
		ranked, rErr := e.manualPickRanking(preActive, prePool, opts.Pool)
		if rErr != nil && strings.EqualFold(strings.TrimSpace(opts.Pool), PoolModeBoth) && e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit {
			ranked, rErr = e.manualPickRanking(preActive, prePool, PoolModeGemini)
		}
		hasUsable := false
		if rErr == nil {
			for _, cand := range ranked {
				if cand.Eligible {
					previewTarget = strings.ToLower(strings.TrimSpace(cand.Email))
					hasUsable = true
					break
				}
			}
			if !hasUsable && len(ranked) > 0 {
				hasUsable = true
				previewTarget = strings.ToLower(strings.TrimSpace(ranked[0].Email))
			}
		}
		if !hasUsable {
			res, err := e.SwitchManualWithOptions(ctx, target, opts)
			return res, false, err
		}
	}

	if opts.Force || e.deps.IdleGate == nil || e.canUsePerStepProxy(ctx) {
		res, err := e.SwitchManualWithOptions(ctx, target, opts)
		return res, false, err
	}
	e.deps.IdleGate.EvaluateOnce()
	if !e.isEffectiveLiveRPCTurnBusy(e.deps.IdleGate.Status()) {
		res, err := e.SwitchManualWithOptions(ctx, target, opts)
		return res, false, err
	}

	if fastGrace <= 0 {
		fastGrace = 120 * time.Millisecond
	}
	type manualOutcome struct {
		res SwitchResult
		err error
	}
	doneCh := make(chan manualOutcome, 1)
	bgCtx, bgCancel := context.WithTimeout(context.WithoutCancel(ctx), MaxBusyActiveTurnHardCap)
	go func() {
		defer bgCancel()
		r, err := e.SwitchManualWithOptions(bgCtx, target, opts)
		doneCh <- manualOutcome{res: r, err: err}
	}()

	// Ensure background goroutine has registered WAITING_IDLE before returning queued=true.
	enterDeadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(enterDeadline) {
		select {
		case out := <-doneCh:
			return out.res, false, out.err
		default:
		}
		e.stateMu.RLock()
		isWaiting := e.state == StateWaitingIdle && e.pendingMode == "manual"
		e.stateMu.RUnlock()
		if isWaiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	select {
	case out := <-doneCh:
		return out.res, false, out.err
	case <-time.After(fastGrace):
		return SwitchResult{
			FromEmail: preActive,
			ToEmail:   previewTarget,
			Mode:      "manual",
			Reason:    "queued_waiting_idle",
		}, true, nil
	}
}

// IsActiveEmail reports whether email matches the currently running Antigravity IDE account.
func (e *Engine) IsActiveEmail(email string) bool {
	target := strings.ToLower(strings.TrimSpace(email))
	if target == "" {
		return false
	}
	activeEmail, _ := e.currentActiveContext()
	return activeEmail != "" && strings.EqualFold(activeEmail, target)
}

// GetAccountQuota retrieves the latest cached AccountQuota entry for email from QuotaStore.
func (e *Engine) GetAccountQuota(email string) (AccountQuota, bool) {
	if e == nil || e.deps.Quotas == nil {
		return AccountQuota{}, false
	}
	return e.deps.Quotas.Get(email)
}

// RemoveAccountQuota removes an account's cached quota entry from RAM, persists the pruned matrix to disk,
// and immediately evacuates the split-mode Claude·GPT proxy slot if the deleted account was holding it.
func (e *Engine) RemoveAccountQuota(email string) {
	if e == nil {
		return
	}
	if e.deps.Quotas != nil {
		if e.deps.Quotas.Delete(email) {
			_ = e.deps.Quotas.SaveToDisk()
		}
	}
	evCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_, _ = e.EvacuateSplitClaudeSlotIfInvalid(evCtx, "account_deleted")
}

func (e *Engine) resolveAccountTier(email string) string {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return "PRO"
	}
	if e != nil && e.deps.Quotas != nil {
		if q, ok := e.deps.Quotas.Get(em); ok && strings.TrimSpace(q.Tier) != "" {
			return strings.ToUpper(strings.TrimSpace(q.Tier))
		}
	}
	if e != nil && e.deps.Store != nil {
		if cred, err := e.deps.Store.GetAccountCredential(em); err == nil && strings.TrimSpace(cred.Tier) != "" {
			return strings.ToUpper(strings.TrimSpace(cred.Tier))
		}
	}
	return "PRO"
}

// EvacuateIfActiveTierDisabled safely evacuates the currently running Antigravity IDE session onto the #1 ranked
// enabled-tier backup candidate whenever the active account's subscription tier group has been toggled OFF in Config.
func (e *Engine) EvacuateIfActiveTierDisabled(ctx context.Context) (bool, string, error) {
	if e == nil || e.deps.Config == nil || e.deps.Store == nil {
		return false, "", nil
	}
	if !e.autoMu.TryLock() {
		return false, "", nil
	}
	defer e.autoMu.Unlock()

	activeEmail, curPool := e.currentActiveContext()
	activeEmail = strings.ToLower(strings.TrimSpace(activeEmail))
	if activeEmail == "" {
		return false, "", nil
	}
	activeTier := e.resolveAccountTier(activeEmail)
	if CanonicalTierGroup(activeTier) == TierGroupFree {
		if sum := e.deps.QueryActiveSummary(); sum != nil && strings.EqualFold(strings.TrimSpace(sum.Email), activeEmail) {
			if ClassifyLivePaidTier(sum.UserTierName, sum.UserTierID) != "" || sum.HasClaudeQuota {
				e.updateActiveQuotaSummaryIfManaged(sum)
				return false, "", nil
			}
		}
		if q, hasQ := e.deps.Quotas.Get(activeEmail); hasQ && q.HasClaudeQuota {
			return false, "", nil
		}
		if !e.deps.Config.Get().IsTierEnabled(activeTier) {
			e.stateMu.RLock()
			wasPaid := e.observedPaidInSession[activeEmail]
			e.stateMu.RUnlock()
			if wasPaid {
				qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
				n, rErr := e.RefreshQuotas(qCtx, activeEmail)
				cancelQ()
				confirmedFree := false
				if (rErr == nil && n > 0) || errors.Is(rErr, ErrQuotaForbidden) {
					if qAfter, okAfter := e.deps.Quotas.Get(activeEmail); okAfter && CanonicalTierGroup(qAfter.Tier) == TierGroupFree && !qAfter.HasClaudeQuota {
						confirmedFree = true
					}
				}
				if !confirmedFree {
					return false, "", nil
				}
			}
		}
	}
	if e.isEffectiveTierAllowedForActive(activeTier, curPool, e.deps.Config.Get()) {
		return false, "", nil
	}

	ranked, err := e.rankCandidates(activeEmail, curPool)
	if err != nil || len(ranked) == 0 {
		return false, "", nil
	}

	e.stateMu.Lock()
	if strings.EqualFold(e.pinnedEmail, activeEmail) {
		e.pinnedEmail = ""
		e.pinnedBySwitcher = false
	}
	e.stateMu.Unlock()

	if e.deps.HotSwapLS == nil {
		if err := e.waitAutoIdleIfBusy(ctx, "tier_disabled_evacuation"); err != nil {
			return false, "", err
		}
	} else if !e.canUsePerStepProxy(ctx) {
		if err := e.waitLiveRPCTurnBoundary(ctx, "tier_disabled_evacuation", false); err != nil {
			return false, "", err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	nowActive, nowPool := e.currentActiveContext()
	nowActive = strings.ToLower(strings.TrimSpace(nowActive))
	if nowActive == "" {
		return false, "", nil
	}
	nowTier := e.resolveAccountTier(nowActive)
	if e.isEffectiveTierAllowedForActive(nowTier, nowPool, e.deps.Config.Get()) {
		return false, nowActive, nil
	}
	cred, prepErr := e.selectAndPrepareCandidate(ctx, nowActive, nowPool)
	if prepErr != nil {
		return false, "", prepErr
	}
	res, swErr := e.executePreparedSwitchLocked(ctx, nowActive, cred, "auto", "tier_disabled_evacuation")
	if swErr != nil {
		return false, "", swErr
	}
	return true, res.ToEmail, nil
}

// isEffectiveTierAllowedForActive reports whether activeTier is allowed to remain active, including when
// PreferUltra ("Ưu tiên gói Ultra -> Dùng hết Ultra sang Pro") has stepped down onto a PRO backup while all
// enabled ULTRA accounts are below threshold.
func (e *Engine) isEffectiveTierAllowedForActive(activeTier string, activePool string, cfg Config) bool {
	if cfg.IsTierEnabled(activeTier) {
		return true
	}
	if CanonicalTierGroup(activeTier) == TierGroupPro && cfg.PreferUltra && cfg.IsTierEnabled(TierGroupUltra) {
		if e != nil && e.deps.Store != nil && e.deps.Quotas != nil {
			if creds, err := e.deps.Store.ListAccountCredentials(); err == nil {
				views := BuildAccountViewsForPool(creds, e.deps.Quotas.Snapshot(), nil, "", cfg, activePool)
				for _, v := range views {
					if CanonicalTierGroup(v.Tier) == TierGroupUltra && v.Eligible {
						return false
					}
				}
				return true
			}
		}
	}
	return false
}

// EvacuateIfActiveDisabled clears any pinned reference to disabledEmail and, if disabledEmail is currently
// active in Antigravity, safely evacuates the session onto the #1 ranked enabled ("on") account.
func (e *Engine) EvacuateIfActiveDisabled(ctx context.Context, disabledEmail string) (bool, string, error) {
	target := strings.ToLower(strings.TrimSpace(disabledEmail))
	if target == "" {
		return false, "", nil
	}
	if !e.autoMu.TryLock() {
		return false, "", nil
	}
	defer e.autoMu.Unlock()

	e.stateMu.Lock()
	if strings.EqualFold(e.pinnedEmail, target) {
		e.pinnedEmail = ""
		e.pinnedBySwitcher = false
	}
	e.stateMu.Unlock()

	activeEmail, _ := e.currentActiveContext()
	if activeEmail == "" || !strings.EqualFold(activeEmail, target) {
		return false, "", nil
	}

	if e.deps.IdleGate != nil && e.deps.HotSwapLS == nil {
		gst := e.deps.IdleGate.Status()
		if gst.Enabled && gst.GateLocked {
			e.setState(StateWaitingIdle, fmt.Sprintf("⏸️ Đã tắt %s — đang chờ nhịp an toàn để sơ tán sang tài khoản dự phòng...", target), "")
			waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			_, _ = e.deps.IdleGate.WaitUntilIdle(waitCtx)
			cancel()
		}
	} else if !e.canUsePerStepProxy(ctx) {
		if err := e.waitLiveRPCTurnBoundary(ctx, "disabled_evacuation", false); err != nil {
			return false, "", err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	curActive, curPool := e.currentActiveContext()
	if curActive != "" && !strings.EqualFold(curActive, target) {
		return false, curActive, nil
	}
	cred, err := e.selectAndPrepareCandidate(ctx, target, curPool)
	if err != nil {
		e.setState(StateIdle, fmt.Sprintf("Đã tắt %s nhưng không tìm thấy tài khoản BẬT thay thế", target), err.Error())
		return false, "", err
	}
	res, err := e.executePreparedSwitchLocked(ctx, target, cred, "auto", "disabled_evacuation")
	if err != nil {
		return false, "", err
	}
	return true, res.ToEmail, nil
}

// EvacuateIfActiveTosRestricted clears any pinned reference to restrictedEmail and, if restrictedEmail is currently
// active in Antigravity (or occupying the split Claude·GPT slot), safely evacuates the session onto a healthy backup.
func (e *Engine) EvacuateIfActiveTosRestricted(ctx context.Context, restrictedEmail string) (bool, string, error) {
	target := strings.ToLower(strings.TrimSpace(restrictedEmail))
	if e == nil || target == "" {
		return false, "", nil
	}
	_, _ = e.EvacuateSplitClaudeSlotIfInvalid(ctx, "tos_restricted")
	if !e.autoMu.TryLock() {
		return false, "", nil
	}
	defer e.autoMu.Unlock()

	e.stateMu.Lock()
	if strings.EqualFold(e.pinnedEmail, target) {
		e.pinnedEmail = ""
		e.pinnedBySwitcher = false
	}
	e.stateMu.Unlock()

	activeEmail, _ := e.currentActiveContext()
	if activeEmail == "" || !strings.EqualFold(activeEmail, target) {
		return false, "", nil
	}

	if e.deps.IdleGate != nil && e.deps.HotSwapLS == nil {
		gst := e.deps.IdleGate.Status()
		if gst.Enabled && gst.GateLocked {
			e.setState(StateWaitingIdle, fmt.Sprintf("🚫 %s bị hạn chế ToS Antigravity — đang sơ tán sang tài khoản khỏe mạnh...", target), "")
			waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			_, _ = e.deps.IdleGate.WaitUntilIdle(waitCtx)
			cancel()
		}
	} else if !e.canUsePerStepProxy(ctx) {
		if err := e.waitLiveRPCTurnBoundary(ctx, "tos_restricted_evacuation", false); err != nil {
			return false, "", err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	curActive, curPool := e.currentActiveContext()
	if curActive != "" && !strings.EqualFold(curActive, target) {
		return false, curActive, nil
	}
	cred, err := e.selectAndPrepareCandidate(ctx, target, curPool)
	if err != nil {
		e.setState(StateIdle, fmt.Sprintf("🚫 %s bị hạn chế ToS nhưng chưa có tài khoản khỏe mạnh thay thế", target), err.Error())
		return false, "", err
	}
	res, err := e.executePreparedSwitchLocked(ctx, target, cred, "auto", "tos_restricted_evacuation")
	if err != nil {
		return false, "", err
	}
	return true, res.ToEmail, nil
}

// EvacuateIfActiveDowngraded evacuates the currently running Antigravity IDE session onto a paid PRO/ULTRA
// backup account whenever the active account's subscription has downgraded to FREE while paid accounts exist.
func (e *Engine) EvacuateIfActiveDowngraded(ctx context.Context, downgradedEmail string) (bool, string, error) {
	target := strings.ToLower(strings.TrimSpace(downgradedEmail))
	if target == "" || e.deps.Store == nil {
		return false, "", nil
	}
	if !e.autoMu.TryLock() {
		return false, "", nil
	}
	defer e.autoMu.Unlock()

	sum := e.deps.QueryActiveSummary()
	var activeEmail, curPool string
	if sum != nil {
		// Reject evacuation immediately if live language_server GetUserStatus still confirms a paid subscription or Claude pool!
		if strings.EqualFold(strings.TrimSpace(sum.Email), target) &&
			(ClassifyLivePaidTier(sum.UserTierName, sum.UserTierID) != "" || sum.HasClaudeQuota) {
			e.updateActiveQuotaSummaryIfManaged(sum)
			return false, "", nil
		}
		e.updateActiveQuotaSummaryIfManaged(sum)
		activeEmail = strings.ToLower(strings.TrimSpace(sum.Email))
		curPool = sum.ActiveModelPool
	}
	if activeEmail == "" || !strings.EqualFold(activeEmail, target) {
		return false, "", nil
	}
	if q, hasQ := e.deps.Quotas.Get(target); hasQ && (!strings.EqualFold(strings.TrimSpace(q.Tier), "FREE") || q.HasClaudeQuota) {
		return false, "", nil
	}
	// Once 2 consecutive Cloud Code polls (with zero live language_server contradiction) confirm FREE,
	// clear observedPaidInSession up front so WatchLoop never loops in an infinite 3s RefreshQuotas storm
	// when no above-threshold paid backup is currently available.
	e.stateMu.Lock()
	delete(e.observedPaidInSession, target)
	e.stateMu.Unlock()

	ranked, err := e.rankCandidates(target, curPool)
	if err != nil || len(ranked) == 0 {
		return false, "", nil
	}
	hasPaidCand := false
	freeAllowed := e.deps.Config == nil || e.deps.Config.Get().IsTierEnabled(TierGroupFree)
	for _, r := range ranked {
		if tierRank(r.Tier) >= 2 && (!freeAllowed || r.SkipReason == "") {
			hasPaidCand = true
			break
		}
	}
	if !hasPaidCand {
		return false, "", nil
	}

	e.stateMu.Lock()
	if strings.EqualFold(e.pinnedEmail, target) {
		e.pinnedEmail = ""
		e.pinnedBySwitcher = false
	}
	e.stateMu.Unlock()

	if e.deps.HotSwapLS == nil {
		if err := e.waitAutoIdleIfBusy(ctx, "downgraded_free_evacuation"); err != nil {
			return false, "", err
		}
	} else if !e.canUsePerStepProxy(ctx) {
		if err := e.waitLiveRPCTurnBoundary(ctx, "downgraded_free_evacuation", false); err != nil {
			return false, "", err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	nowSum := e.deps.QueryActiveSummary()
	var nowActive, nowPool string
	if nowSum != nil {
		if strings.EqualFold(strings.TrimSpace(nowSum.Email), target) &&
			(ClassifyLivePaidTier(nowSum.UserTierName, nowSum.UserTierID) != "" || nowSum.HasClaudeQuota) {
			e.updateActiveQuotaSummaryIfManaged(nowSum)
			return false, "", nil
		}
		e.updateActiveQuotaSummaryIfManaged(nowSum)
		nowActive = strings.ToLower(strings.TrimSpace(nowSum.Email))
		nowPool = nowSum.ActiveModelPool
	}
	if nowActive != "" && !strings.EqualFold(nowActive, target) {
		return false, nowActive, nil
	}
	cred, prepErr := e.selectAndPrepareCandidate(ctx, target, nowPool)
	if prepErr != nil {
		return false, "", prepErr
	}
	res, swErr := e.executePreparedSwitchLocked(ctx, target, cred, "auto", "downgraded_free_evacuation")
	if swErr != nil {
		return false, "", swErr
	}
	return true, res.ToEmail, nil
}

// AdaptiveSwitchPlan captures concurrency-aware proactive threshold headroom and safe switch timing budgets.
type AdaptiveSwitchPlan struct {
	EffectiveThreshold   float64
	MaxIdleWait          time.Duration
	SubagentSettleBudget time.Duration
}

// ComputeAdaptiveSwitchPlan dynamically adapts the proactive quota threshold and safe boundary wait window
// according to how many root agents and child subagents are concurrently active.
func ComputeAdaptiveSwitchPlan(cfg Config, activeAgents int, activeSubagents int, currentFrac float64) AdaptiveSwitchPlan {
	base := cfg.EffectiveFiveHourThreshold()
	extraAgents := 0
	if activeAgents > 1 {
		extraAgents = activeAgents - 1
	}
	headroom := float64(extraAgents)*0.015 + float64(activeSubagents)*0.020
	if headroom > 0.08 {
		headroom = 0.08
	}
	eff := base + headroom
	if eff > 0.95 {
		eff = 0.95
	}

	var maxWait time.Duration
	switch {
	case currentFrac > 0 && currentFrac <= 0.06:
		maxWait = 8 * time.Second
	case activeAgents <= 1 && activeSubagents == 0:
		maxWait = 30 * time.Second
	default:
		maxWait = 18 * time.Second
	}

	subBudget := 25 * time.Second
	if currentFrac > 0 && currentFrac <= 0.07 {
		subBudget = 4 * time.Second
	}
	return AdaptiveSwitchPlan{
		EffectiveThreshold:   eff,
		MaxIdleWait:          maxWait,
		SubagentSettleBudget: subBudget,
	}
}

func (e *Engine) realActivePoolFraction() float64 {
	curFrac := 0.20
	has := false
	sum := e.deps.QueryActiveSummary()
	if sum != nil {
		if sum.HasActiveModelQuota {
			curFrac = sum.ActiveModelFraction
			has = true
		} else if sum.HasModelQuota {
			curFrac = sum.MinModelFraction
			has = true
		}
		if e.deps.Quotas != nil && strings.TrimSpace(sum.Email) != "" {
			if q, ok := e.deps.Quotas.Get(sum.Email); ok && !q.FromLiveSummaryOnly && (q.ProjectID != "" || q.WeeklyReset != "" || q.FiveHourReset != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "") {
				effPool := ResolveEffectivePool(e.deps.Config.Get().QuotaPoolMode, sum.ActiveModelPool)
				var qFrac float64
				switch effPool {
				case PoolModeClaude:
					qFrac = math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction)
				case PoolModeBoth:
					qFrac = math.Min(math.Min(q.WeeklyFraction, q.FiveHourFraction), math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction))
				default:
					qFrac = math.Min(q.WeeklyFraction, q.FiveHourFraction)
				}
				if !has || qFrac < curFrac {
					curFrac = qFrac
				}
			}
		}
	}
	return curFrac
}

func (e *Engine) waitAutoIdleIfBusy(ctx context.Context, reason string) error {
	if e.deps.IdleGate == nil {
		return nil
	}
	gst := e.deps.IdleGate.Status()
	if !gst.Enabled || (!gst.Busy && !gst.GateLocked) || e.isEffectiveQuotaStalled(gst) {
		return nil
	}
	curFrac := e.realActivePoolFraction()
	plan := ComputeAdaptiveSwitchPlan(e.deps.Config.Get(), gst.ActiveAgentCount, gst.ActiveSubagentCount, curFrac)
	waitBudget := plan.MaxIdleWait
	if e.deps.MaxAutoWaitIdle > 0 {
		waitBudget = e.deps.MaxAutoWaitIdle
	}
	e.setState(
		StateWaitingIdle,
		fmt.Sprintf("⏳ Đang canh điểm chuyển an toàn (%d Agent, %d Subagent · %s)...", gst.ActiveAgentCount, gst.ActiveSubagentCount, reason),
		"",
	)
	waitCtx, cancelWait := context.WithTimeout(ctx, waitBudget)
	_, ok := e.deps.IdleGate.WaitUntilIdle(waitCtx)
	cancelWait()
	if !ok && ctx.Err() != nil {
		e.setState(StateIdle, "Đã hủy chờ tự động chuyển", "")
		return ctx.Err()
	}
	return nil
}

// TriggerAutoSwitch executes zero-interruption RAM Hot-Swap immediately when HotSwapLS is configured (avoiding
// unnecessary 18s-30s delays behind background workers like FL64.exe), falling back to bounded Idle-Gate waiting
// only when language_server must be recycled.
func (e *Engine) TriggerAutoSwitch(ctx context.Context, reason string) (SwitchResult, error) {
	if !e.autoMu.TryLock() {
		return SwitchResult{}, nil
	}
	defer e.autoMu.Unlock()

	startSeq := e.currentSwitchSeq()

	// When HotSwapLS is unavailable (legacy RecycleLS-only mode), wait on full IdleGate (including RAN processes);
	// when HotSwapLS is available, wait safely for any live Language Server / mid-turn agent or subagent run to finish
	// (without blocking on unrelated background child processes like FL64.exe) so CancelAllActive() never fires mid-turn.
	if e.deps.HotSwapLS == nil {
		if err := e.waitAutoIdleIfBusy(ctx, reason); err != nil {
			return SwitchResult{}, err
		}
	} else if !e.canUsePerStepProxy(ctx) {
		if err := e.waitLiveRPCTurnBoundary(ctx, reason, false); err != nil {
			return SwitchResult{}, err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	// If another switch (e.g. user manual switch) already completed while waiting for turn boundary / switchMu, bow out cleanly.
	if e.currentSwitchSeq() != startSeq {
		return SwitchResult{}, nil
	}

	activeEmail, activePool := e.currentActiveContext()
	cred, err := e.selectAndPrepareCandidate(ctx, activeEmail, activePool)
	if err != nil {
		e.setState(StateIdle, "Không còn tài khoản dự phòng đủ điều kiện để tự động chuyển", "")
		return SwitchResult{}, err
	}

	return e.executePreparedSwitchLocked(ctx, activeEmail, cred, "auto", reason)
}

func (e *Engine) updateActiveQuotaSummaryIfManaged(sum *idlegate.UserQuotaCreditsSummary) {
	if e == nil || e.deps.Quotas == nil || sum == nil || strings.TrimSpace(sum.Email) == "" {
		return
	}
	var fallbackTier string
	if e.deps.Store != nil {
		if !e.deps.Store.HasAuthenticatedAccount(sum.Email) {
			return
		}
		if cred, err := e.deps.Store.GetAccountCredential(sum.Email); err == nil {
			fallbackTier = cred.Tier
		}
	}
	e.deps.Quotas.UpdateFromLiveSummaryWithFallbackTier(sum, fallbackTier)
}

func (e *Engine) currentActiveContext() (string, string) {
	if sum := e.effectiveActiveSummary(); sum != nil {
		e.stateMu.RLock()
		isDeferred := e.pendingWinCredCommit && strings.EqualFold(e.proxyActiveEmail, sum.Email)
		e.stateMu.RUnlock()
		if !isDeferred {
			e.updateActiveQuotaSummaryIfManaged(sum)
		}
		return strings.ToLower(strings.TrimSpace(sum.Email)), sum.ActiveModelPool
	}
	return "", ""
}

func (e *Engine) rankCandidates(activeEmail string, activePool string, extraRequiredModels ...string) ([]Candidate, error) {
	return e.rankCandidatesWithConfig(e.deps.Config.Get(), activeEmail, activePool, extraRequiredModels...)
}

func (e *Engine) rankCandidatesWithConfig(cfg Config, activeEmail string, activePool string, extraRequiredModels ...string) ([]Candidate, error) {
	if e.deps.Store == nil {
		return nil, errors.New("chưa cấu hình kho tài khoản")
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return nil, err
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	evalCfg := cfg
	if normalizePoolMode(cfg.QuotaPoolMode) == PoolModeAuto {
		evalCfg.QuotaPoolMode = e.ResolveRuntimeEffectivePool(cfg, activePool)
	}
	evalPool := ResolveEffectivePool(evalCfg.QuotaPoolMode, activePool)
	var reqModels []string
	if e.deps.QueryActiveModels != nil {
		rawActive := e.deps.QueryActiveModels()
		isSplitScoped := (e.deps.Config != nil && normalizePoolMode(e.deps.Config.Get().QuotaPoolMode) == PoolModeSplit) ||
			normalizePoolMode(cfg.QuotaPoolMode) == PoolModeSplit
		for _, m := range rawActive {
			mTrim := strings.TrimSpace(m)
			if mTrim == "" {
				continue
			}
			if isSplitScoped && (evalPool == PoolModeGemini || evalPool == PoolModeClaude) {
				inferred := inferPoolFromRequestModel(mTrim, "")
				if evalPool == PoolModeGemini && inferred == PoolModeClaude {
					continue
				}
				if evalPool == PoolModeClaude && inferred != PoolModeClaude {
					continue
				}
			}
			reqModels = append(reqModels, mTrim)
		}
	}
	for _, em := range extraRequiredModels {
		if m := strings.TrimSpace(em); m != "" {
			reqModels = append(reqModels, m)
		}
	}
	qSnap := e.deps.Quotas.Snapshot()
	ranked := RankCandidatesForPoolAndModels(creds, qSnap, healthSnap, activeEmail, evalCfg, activePool, reqModels)
	if len(ranked) == 0 {
		return nil, errors.New("không có tài khoản dự phòng nào đang BẬT và hợp lệ")
	}
	activeAgents, activeSubs := 1, 0
	agentBusy := true
	if e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		activeAgents = gst.ActiveAgentCount
		activeSubs = gst.ActiveSubagentCount
		agentBusy = gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
	}
	maxCtxTokens := 0
	if (e.deps.IdleGate == nil || agentBusy) && e.deps.QueryMaxContextTokens != nil {
		maxCtxTokens = e.deps.QueryMaxContextTokens()
	}
	rawRanked := ranked
	ranked = FilterCandidatesAboveRuntimeExitForModels(ranked, qSnap, evalCfg, activePool, reqModels, activeAgents, activeSubs, maxCtxTokens, time.Now().UTC())
	if len(ranked) == 0 && len(rawRanked) > 0 && e.isClaudePoolImmortalViaRelay() && (evalPool == PoolModeClaude || evalPool == PoolModeBoth) {
		// When BypassQuota Relay protects Claude at 0.00% drop, accept positive (> 0%) Claude backups if none clears the 10-15% Claude threshold.
		if evalPool == PoolModeClaude {
			relaxCfg := evalCfg
			relaxCfg.QuotaThreshold = 0.0001
			relaxCfg.WeeklyQuotaThreshold = 0.0001
			ranked = FilterCandidatesAboveRuntimeExitForModels(rawRanked, qSnap, relaxCfg, activePool, reqModels, 1, 0, 0, time.Now().UTC())
		} else {
			gemCfg := evalCfg
			gemCfg.QuotaPoolMode = PoolModeGemini
			gemPass := FilterCandidatesAboveRuntimeExitForModels(rawRanked, qSnap, gemCfg, PoolModeGemini, reqModels, activeAgents, activeSubs, maxCtxTokens, time.Now().UTC())
			for _, cand := range gemPass {
				if q, okQ := qSnap[strings.ToLower(strings.TrimSpace(cand.Email))]; !okQ || (q.HasClaudeQuota && q.ClaudeWeeklyFraction > 0 && q.ClaudeFiveHourFraction > 0) {
					ranked = append(ranked, cand)
				}
			}
		}
	}
	return ranked, nil
}

// selectAndPrepareCandidate iterates ranked candidates and automatically fails over to the next candidate
// if the top candidate's refresh_token fails validation/refresh.
func (e *Engine) selectAndPrepareCandidate(ctx context.Context, activeEmail string, activePool string, extraRequiredModels ...string) (vault.StoredCredential, error) {
	ranked, err := e.rankCandidates(activeEmail, activePool, extraRequiredModels...)
	if err != nil {
		return vault.StoredCredential{}, err
	}
	evalPool := activePool
	if e.deps.Config != nil {
		cfgNow := e.deps.Config.Get()
		effMode := cfgNow.QuotaPoolMode
		if normalizePoolMode(effMode) == PoolModeAuto {
			effMode = e.ResolveRuntimeEffectivePool(cfgNow, activePool)
		}
		evalPool = ResolveEffectivePool(effMode, activePool)
	}
	limit := len(ranked)
	if limit > 8 {
		limit = 8
	}
	var lastErr error
	for i := 0; i < limit; i++ {
		if e.isCandidateVerifiedPoolZero(ranked[i].Email, evalPool) {
			continue
		}
		cred, pErr := e.prepareCredential(ctx, ranked[i].Email)
		if pErr == nil {
			return cred, nil
		}
		lastErr = pErr
	}
	if lastErr == nil {
		lastErr = errors.New("không còn tài khoản dự phòng nào còn hạn mức dương (> 0%) cho luồng đang chạy")
	}
	return vault.StoredCredential{}, lastErr
}

func (e *Engine) isCandidateVerifiedPoolZero(email string, pool string) bool {
	if e == nil || e.deps.Quotas == nil {
		return false
	}
	q, ok := e.deps.Quotas.Get(strings.ToLower(strings.TrimSpace(email)))
	if !ok || q.FromLiveSummaryOnly {
		return false
	}
	switch pool {
	case PoolModeClaude:
		hydrated := q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "" || q.ProjectID != ""
		return hydrated && (!q.HasClaudeQuota || q.ClaudeWeeklyFraction <= 0 || q.ClaudeFiveHourFraction <= 0)
	case PoolModeBoth:
		gemHydrated := q.WeeklyReset != "" || q.FiveHourReset != "" || q.ProjectID != ""
		cldHydrated := q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "" || q.ProjectID != ""
		gemZero := gemHydrated && (q.WeeklyFraction <= 0 || (!IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset) && q.FiveHourFraction <= 0))
		cldZero := cldHydrated && (!q.HasClaudeQuota || q.ClaudeWeeklyFraction <= 0 || q.ClaudeFiveHourFraction <= 0)
		return gemZero || cldZero
	default:
		hydrated := q.WeeklyReset != "" || q.FiveHourReset != "" || q.ProjectID != ""
		if !hydrated {
			return false
		}
		if IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset) {
			return q.WeeklyFraction <= 0
		}
		return q.WeeklyFraction <= 0 || q.FiveHourFraction <= 0
	}
}

func (e *Engine) hasPositiveQuotaModelCompatibleBackup(excludeEmail string, cfg Config, pool string, modelID string) bool {
	if e == nil || e.deps.Store == nil || e.deps.Quotas == nil {
		return false
	}
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil || len(creds) == 0 {
		return false
	}
	var healthSnap map[string]vault.TokenHealth
	if e.deps.Health != nil {
		healthSnap = e.deps.Health.Snapshot()
	}
	exNorm := strings.ToLower(strings.TrimSpace(excludeEmail))
	req := []string{strings.TrimSpace(modelID)}
	qSnap := e.deps.Quotas.Snapshot()
	for _, c := range creds {
		em := strings.ToLower(strings.TrimSpace(c.Email))
		if em == "" || em == exNorm || strings.EqualFold(strings.TrimSpace(c.Status), "off") {
			continue
		}
		if !cfg.IsTierEnabled(e.resolveAccountTier(em)) {
			continue
		}
		if healthSnap != nil {
			if th, ok := healthSnap[em]; ok && strings.EqualFold(strings.TrimSpace(th.Status), "revoked") {
				continue
			}
		}
		if e.isCandidateVerifiedPoolZero(em, pool) {
			continue
		}
		if q, ok := qSnap[em]; ok {
			if q.IsForbidden || q.TosBlocked || strings.EqualFold(strings.TrimSpace(q.Status), "forbidden") {
				continue
			}
			if !q.SupportsRequiredModels(req) {
				continue
			}
		}
		return true
	}
	return false
}

func (e *Engine) prepareCredential(ctx context.Context, targetEmail string) (vault.StoredCredential, error) {
	if e.deps.Store == nil {
		return vault.StoredCredential{}, errors.New("chưa cấu hình kho tài khoản")
	}
	cred, err := e.deps.Store.GetAccountCredential(targetEmail)
	if err != nil {
		return vault.StoredCredential{}, err
	}

	needsRefresh := strings.TrimSpace(cred.AccessToken) == "" || cred.Expiry.IsZero() || time.Until(cred.Expiry) < 25*time.Minute
	if needsRefresh && e.deps.Refresher != nil {
		refCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		refAcc, refErr := e.deps.Refresher(refCtx, cred.RefreshToken)
		cancel()
		if refErr == nil && strings.TrimSpace(refAcc.AccessToken) != "" {
			cred.AccessToken = strings.TrimSpace(refAcc.AccessToken)
			if strings.TrimSpace(refAcc.RefreshToken) != "" {
				cred.RefreshToken = strings.TrimSpace(refAcc.RefreshToken)
			}
			cred.Expiry = refAcc.Expiry
			wasOff := strings.EqualFold(cred.Status, "off")
			_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        cred.Email,
				AccessToken:  cred.AccessToken,
				RefreshToken: cred.RefreshToken,
				ExpiresIn:    refAcc.ExpiresIn,
				Expiry:       cred.Expiry,
				Tier:         cred.Tier,
				ProjectID:    cred.ProjectID,
			})
			if wasOff {
				_ = e.deps.Store.SetAccountStatus(cred.Email, "off")
			}
			if e.deps.Health != nil {
				e.deps.Health.RecordOutcome(cred.Email, cred.Expiry, true, nil)
			}
		} else if refErr != nil {
			if e.deps.Health != nil {
				e.deps.Health.RecordOutcome(cred.Email, cred.Expiry, false, refErr)
			}
			lowErr := strings.ToLower(refErr.Error())
			if strings.Contains(lowErr, "invalid_grant") {
				return vault.StoredCredential{}, fmt.Errorf("token của %s đã hết hạn/bị thu hồi (cần Re-OAuth): %w", targetEmail, refErr)
			}
			// Fallback to cached AccessToken if still valid (> 2m) during transient network hiccups
			if strings.TrimSpace(cred.AccessToken) == "" || cred.Expiry.IsZero() || time.Until(cred.Expiry) <= 2*time.Minute {
				return vault.StoredCredential{}, fmt.Errorf("làm mới token của %s thất bại: %w", targetEmail, refErr)
			}
		}
	}
	return cred, nil
}

// waitOptimalSwitchBoundary waits for active subagents (highest protection priority) and fast child commands
// (git/go/pwsh) to finish cleanly before recycling language_server.
func (e *Engine) waitOptimalSwitchBoundary(ctx context.Context, mode string) {
	if e.deps.IdleGate == nil {
		return
	}
	gst := e.deps.IdleGate.Status()
	if e.isEffectiveQuotaStalled(gst) || (gst.ActiveRanCount <= 0 && gst.ActiveSubagentCount <= 0) {
		return
	}

	subBudget := 25 * time.Second
	if mode == "manual" {
		subBudget = 6 * time.Second
	}
	if e.deps.MaxAutoWaitIdle > 0 && e.deps.MaxAutoWaitIdle < time.Second {
		subBudget = 600 * time.Millisecond
	}
	if e.realActivePoolFraction() <= 0.06 && subBudget > 4*time.Second {
		subBudget = 4 * time.Second
	}

	ranDeadline := time.Now().Add(3000 * time.Millisecond)
	subDeadline := time.Now().Add(subBudget)
	pollStep := 150 * time.Millisecond
	if e.deps.MaxAutoWaitIdle > 0 && e.deps.MaxAutoWaitIdle < time.Second {
		pollStep = 20 * time.Millisecond
	}

	for {
		cur := e.deps.IdleGate.Status()
		if e.isEffectiveQuotaStalled(cur) {
			return
		}
		now := time.Now()
		needSub := cur.ActiveSubagentCount > 0 && now.Before(subDeadline)
		needRan := cur.ActiveRanCount > 0 && now.Before(ranDeadline)
		if !needSub && !needRan {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pollStep):
		}
	}
}

func (e *Engine) executePreparedSwitchLocked(ctx context.Context, fromEmail string, cred vault.StoredCredential, mode string, reason string) (SwitchResult, error) {
	return e.executePreparedSwitchLockedWithOptions(ctx, fromEmail, cred, mode, reason, false)
}

func (e *Engine) executePreparedSwitchLockedWithOptions(ctx context.Context, fromEmail string, cred vault.StoredCredential, mode string, reason string, force bool) (SwitchResult, error) {
	targetEmail := strings.ToLower(strings.TrimSpace(cred.Email))
	usePerStepProxy := !force && e.canUsePerStepProxy(ctx)
	if usePerStepProxy && e.isBusyForWinCredCommit() {
		return e.executePerStepProxySwitchLocked(ctx, fromEmail, cred, mode, reason)
	}
	// Final zero-TOCTOU turn boundary check immediately after OAuth token refresh (prepareCredential / selectAndPrepareCandidate)
	// and right before mutating AppStorage / WinCred / HotSwapLS so a turn that started during remote token refresh is never canceled.
	if !force && e.deps.HotSwapLS != nil && e.deps.IdleGate != nil {
		if e.canUsePerStepProxy(ctx) && e.isBusyForWinCredCommit() {
			return e.executePerStepProxySwitchLocked(ctx, fromEmail, cred, mode, reason)
		}
		waitLabel := reason
		if mode == "manual" && targetEmail != "" {
			waitLabel = "chuyển sang " + targetEmail
		}
		if err := e.waitLiveRPCTurnBoundaryWithMeta(ctx, waitLabel, mode == "manual", targetEmail, mode); err != nil {
			return SwitchResult{}, err
		}
		if curAct, _ := e.currentActiveContext(); curAct != "" {
			fromEmail = curAct
			if strings.EqualFold(curAct, targetEmail) {
				msg := fmt.Sprintf("✅ Tài khoản %s hiện đang hoạt động", targetEmail)
				e.setState(StateIdle, msg, "")
				return SwitchResult{
					FromEmail:  curAct,
					ToEmail:    targetEmail,
					Mode:       mode,
					Reason:     "already_active",
					SwitchedAt: time.Now(),
				}, nil
			}
		}
	}
	e.syncProxyTargetForCredential(ctx, cred)
	fromNorm := strings.ToLower(strings.TrimSpace(fromEmail))
	start := time.Now()
	e.setState(StateSwitching, fmt.Sprintf("⚡ Đang chuyển sang %s...", targetEmail), "")
	e.logTimeline(start, 0, "SWITCH_START", fmt.Sprintf("Bắt đầu chuyển tài khoản (%s) từ %s sang %s", mode, nonEmptyEmail(fromEmail), targetEmail))

	var fromCred vault.StoredCredential
	var hasFromCred bool
	if fromNorm != "" && e.deps.Store != nil {
		if fc, fErr := e.deps.Store.GetAccountCredential(fromNorm); fErr == nil && strings.TrimSpace(fc.AccessToken) != "" {
			fromCred = fc
			hasFromCred = true
		}
	}
	e.stateMu.RLock()
	prevPinned := e.pinnedEmail
	prevPinnedBySw := e.pinnedBySwitcher
	prevOnboarding := e.lastOnboardingEmail
	e.stateMu.RUnlock()

	rollbackAbortedPinAndCred := func() {
		e.stateMu.Lock()
		e.pinnedEmail = prevPinned
		e.pinnedBySwitcher = prevPinnedBySw
		e.lastOnboardingEmail = prevOnboarding
		e.stateMu.Unlock()
		if prevOnboarding != "" && strings.TrimSpace(e.deps.AppStoragePath) != "" {
			_, _ = SyncAppStorageOnboardingEmail(e.deps.AppStoragePath, prevOnboarding)
		}
		if hasFromCred && e.deps.WriteCredentials != nil {
			_ = e.deps.WriteCredentials(fromCred)
		}
	}

	// 0. Capture active RUNNING conversations in RAM when AutoResumeStalled is enabled so HandleHotSwapTransition
	// can automatically rescue any mid-turn stream dropped by UI reloads without writing disk snapshots.
	if e.deps.HotSwapLS != nil && e.deps.Config != nil && e.deps.Config.Get().AutoResumeStalled && e.deps.CapturePreHotSwap != nil {
		e.deps.CapturePreHotSwap(ctx)
	}

	// 1. Pre-sync Antigravity's app_storage.json onboarding email BEFORE swapping credentials / recycling LS
	// so window reloads never trigger the "One last thing before getting started…" modal.
	e.syncOnboardingState(targetEmail, false)

	// 1b. Write target credential to WinCred + standalone/CLI fallbacks BEFORE attempting zero-logout atomic RAM hot-swap.
	// Skipping up-front AuthLogoutRPC allows language_server v2.40+ syncWithStoredToken -> applyStoredTokenWithNotify
	// -> hydrateStoredToken to swap credentials atomically in RAM with 0ms nil-token blackout (so active streaming turns
	// are never killed by a transient logged-out state). PreSwapLogoutLS is invoked strictly as a fallback below if
	// direct WinCred synchronization declines to adopt targetEmail.
	if err := e.deps.WriteCredentials(cred); err != nil {
		rollbackAbortedPinAndCred()
		e.failSwitch(start, fromEmail, targetEmail, mode, err)
		return SwitchResult{}, err
	}
	e.noteFullWinCredWrite(targetEmail, cred.Expiry)
	e.stateMu.Lock()
	e.switchSeq++
	e.pinnedEmail = targetEmail
	e.pinnedBySwitcher = true
	e.proxyActiveEmail = targetEmail
	e.pendingWinCredCommit = false
	e.lastFailedCommitAt = time.Time{}
	if e.lastKnownSummary != nil && !strings.EqualFold(strings.TrimSpace(e.lastKnownSummary.Email), targetEmail) {
		e.lastKnownSummary = nil
	}
	if CanonicalTierGroup(e.resolveAccountTier(targetEmail)) == TierGroupFree {
		delete(e.observedPaidInSession, targetEmail)
	}
	delete(e.freeConfirmInFlight, targetEmail)
	delete(e.freeConfirmedReady, targetEmail)
	if fromNorm != "" {
		delete(e.freeConfirmInFlight, fromNorm)
		delete(e.freeConfirmedReady, fromNorm)
	}
	e.stateMu.Unlock()
	e.clearProxyBreadcrumb()
	e.logTimeline(start, time.Since(start), "WINCRED_WRITE", fmt.Sprintf("Đã ghi token mới của %s vào WinCred", targetEmail))

	// 2. Try zero-restart RAM Hot-Swap immediately (no need to wait on child commands since LS is NOT killed!)
	hotSwapped := false
	uiSyncedEarly := false
	snapCount := 0
	var verifiedEmail string
	if e.deps.HotSwapLS != nil {
		em, ok, _ := e.deps.HotSwapLS(ctx, targetEmail)
		if (!ok || strings.TrimSpace(em) == "") && e.deps.PreSwapLogoutLS != nil {
			if !force && e.deps.IdleGate != nil {
				waitLabel := reason
				if mode == "manual" && targetEmail != "" {
					waitLabel = "chuyển sang " + targetEmail
				}
				if wErr := e.waitLiveRPCTurnBoundary(ctx, waitLabel, mode == "manual"); wErr != nil {
					rollbackAbortedPinAndCred()
					e.failSwitch(start, fromEmail, targetEmail, mode, wErr)
					return SwitchResult{}, wErr
				}
				e.setState(StateSwitching, fmt.Sprintf("⚡ Đang chuyển sang %s...", targetEmail), "")
			}
			e.deps.PreSwapLogoutLS(ctx)
			if wErr := e.deps.WriteCredentials(cred); wErr == nil {
				em, ok, _ = e.deps.HotSwapLS(ctx, targetEmail)
			}
		}
		if ok && strings.TrimSpace(em) != "" {
			hotSwapped = true
			verifiedEmail = em
			e.logTimeline(start, time.Since(start), "HOT_SWAP_RAM", fmt.Sprintf("Đổi nóng trực tiếp trên RAM không tắt Language Server: %s", verifiedEmail))
			// Immediately sync onboarding storage + notify UI Sync Hub before secondary summary RPCs so renderer
			// updates fze.cache in 0ms ahead of any focus or status refresh event.
			e.syncOnboardingState(targetEmail, true)
			e.notifyUISync(targetEmail, false)
			uiSyncedEarly = true
			if sum := e.deps.QueryActiveSummary(); sum != nil {
				e.updateActiveQuotaSummaryIfManaged(sum)
			}
		}
	}

	// 3. Fallback to clean Language Server recycle ONLY if RAM session refused live external sync
	if !hotSwapped {
		if !force && e.deps.HotSwapLS != nil && e.deps.IdleGate != nil && (mode != "auto" || e.deps.MaxAutoWaitIdle <= 0) {
			waitLabel := reason
			if mode == "manual" && targetEmail != "" {
				waitLabel = "chuyển sang " + targetEmail
			}
			if wErr := e.waitLiveRPCTurnBoundary(ctx, waitLabel, mode == "manual"); wErr != nil {
				rollbackAbortedPinAndCred()
				e.failSwitch(start, fromEmail, targetEmail, mode, wErr)
				return SwitchResult{}, wErr
			}
			e.setState(StateSwitching, fmt.Sprintf("⚡ Đang chuyển sang %s...", targetEmail), "")
		}
		if mode == "auto" && e.deps.HotSwapLS != nil {
			if wErr := e.waitAutoIdleIfBusy(ctx, reason); wErr != nil {
				rollbackAbortedPinAndCred()
				e.failSwitch(start, fromEmail, targetEmail, mode, wErr)
				return SwitchResult{}, wErr
			}
		}
		e.waitOptimalSwitchBoundary(ctx, mode)
		if ctxErr := ctx.Err(); ctxErr != nil {
			rollbackAbortedPinAndCred()
			e.failSwitch(start, fromEmail, targetEmail, mode, ctxErr)
			return SwitchResult{}, ctxErr
		}
		if e.deps.CapturePreSwitch != nil {
			snapCount = e.deps.CapturePreSwitch(ctx)
		}
		e.logTimeline(start, time.Since(start), "SNAPSHOT_DONE", fmt.Sprintf("Đã snapshot desktop=%d thread(s)", snapCount))

		var err error
		verifiedEmail, err = e.deps.RecycleLSWithReassert(ctx, targetEmail, func() error {
			return e.deps.WriteCredentials(cred)
		})
		if err != nil {
			rollbackAbortedPinAndCred()
			e.failSwitch(start, fromEmail, targetEmail, mode, err)
			return SwitchResult{}, err
		}
		e.logTimeline(start, time.Since(start), "KILL_LS", "Language Server đã được khởi động lại sạch")
	}
	e.logTimeline(start, time.Since(start), "RAM_CHECK_DONE", fmt.Sprintf("Xác thực RAM thành công: %s", verifiedEmail))
	e.syncProxyTargetAndForceRebind(ctx, cred)

	// Auto-dismiss post-onboarding terms modal in background if in-memory UI cache triggered it during switch
	if !uiSyncedEarly {
		e.syncOnboardingState(targetEmail, true)
	}

	dur := time.Since(start)
	e.logTimeline(start, dur, "SWITCH_SUCCESS", fmt.Sprintf("Chuyển sang %s thành công hoàn tất", targetEmail))

	var msg string
	switch {
	case hotSwapped:
		msg = fmt.Sprintf("✅ Đã đổi nóng trên RAM sang %s (%dms) · 0 ngắt quãng", targetEmail, dur.Milliseconds())
	case snapCount > 0 && e.deps.Config.Get().AutoResumeStalled:
		msg = fmt.Sprintf("✅ Đã chuyển sang %s (%dms) · tiếp tục %d phiên agent", targetEmail, dur.Milliseconds(), snapCount)
	default:
		msg = fmt.Sprintf("✅ Đã chuyển sang %s (%dms)", targetEmail, dur.Milliseconds())
	}
	// Record lastSwitchedAt BEFORE returning state to StateIdle so no concurrent 1.5s Engine.Run tick observes
	// StateIdle with a stale pre-switch lastSwitchedAt timestamp (eliminating 19ms TOCTOU double-switches)!
	switchedNow := time.Now()
	e.appendEvent(SwitchEvent{
		Timestamp:  switchedNow,
		Mode:       mode,
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Success:    true,
		Message:    msg,
		DurationMs: dur.Milliseconds(),
	})
	if e.deps.IdleGate != nil {
		e.deps.IdleGate.MarkQuotaStallHandled(switchedNow)
	}
	e.setState(StateIdle, msg, "")

	if e.deps.Config.Get().AutoResumeStalled {
		if hotSwapped {
			if e.deps.OnHotSwitched != nil {
				e.deps.OnHotSwitched(targetEmail)
			}
		} else if e.deps.OnSwitched != nil {
			e.deps.OnSwitched(targetEmail)
		}
	}

	if !uiSyncedEarly {
		e.notifyUISync(targetEmail, false)
	}

	// Automatically pre-warm any newly promoted Top-N standby 5h candidate in the background
	e.TriggerAutoPrimeAsync()
	if mode == "auto" {
		e.reconcileSplitClaudeSlotAfterAutoPrimarySwitch(ctx, fromEmail, targetEmail)
	}

	return SwitchResult{
		FromEmail:          fromEmail,
		ToEmail:            targetEmail,
		Mode:               mode,
		Reason:             reason,
		DurationMs:         dur.Milliseconds(),
		SnapshottedThreads: snapCount,
		HotSwapped:         hotSwapped,
		SwitchedAt:         time.Now(),
		Duration:           dur,
	}, nil
}

func (e *Engine) failSwitch(start time.Time, fromEmail, targetEmail, mode string, err error) {
	dur := time.Since(start)
	e.logTimeline(start, dur, "SWITCH_FAILED", fmt.Sprintf("Thất bại: %v", err))
	e.setState(StateIdle, fmt.Sprintf("Chuyển sang %s chưa thành công", targetEmail), err.Error())
	e.appendEvent(SwitchEvent{
		Timestamp:  time.Now(),
		Mode:       mode,
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Success:    false,
		Message:    err.Error(),
		DurationMs: dur.Milliseconds(),
	})
}

func nonEmptyEmail(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(unknown)"
	}
	return s
}

func (e *Engine) logTimeline(now time.Time, elapsed time.Duration, tag string, msg string) {
	if len(e.deps.TimelineDirs) == 0 {
		return
	}
	ts := time.Now().Format("15:04:05.000")
	var line string
	if tag == "SWITCH_START" {
		line = fmt.Sprintf("[%s] [%-16s] %s\n", ts, tag, msg)
	} else {
		line = fmt.Sprintf("[%s] [+%7dms] [%-16s] %s\n", ts, elapsed.Milliseconds(), tag, msg)
	}
	fname := now.Format("2006-01-02") + "_switch_timeline.log"
	for _, dir := range e.deps.TimelineDirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		if os.MkdirAll(dir, 0o700) != nil {
			continue
		}
		f, err := os.OpenFile(filepath.Join(dir, fname), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			continue
		}
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

func (e *Engine) syncAccountTierToStore(cred vault.StoredCredential, q AccountQuota) {
	if e.deps.Store == nil {
		return
	}
	liveTier := strings.ToUpper(strings.TrimSpace(q.Tier))
	if !q.TierVerified {
		liveTier = strings.ToUpper(strings.TrimSpace(cred.Tier))
	}
	if liveTier != "" && liveTier != "FREE" {
		em := strings.ToLower(strings.TrimSpace(cred.Email))
		if em != "" {
			e.stateMu.Lock()
			e.observedPaidInSession[em] = true
			e.stateMu.Unlock()
		}
	}
	liveProj := strings.TrimSpace(q.ProjectID)
	if liveTier == "" && liveProj == "" {
		return
	}
	tierChanged := liveTier != "" && !strings.EqualFold(strings.TrimSpace(cred.Tier), liveTier)
	projChanged := liveProj != "" && strings.TrimSpace(cred.ProjectID) != liveProj
	if tierChanged || projChanged {
		_ = e.deps.Store.UpdateAccountTierAndProject(cred.Email, liveTier, liveProj)
	}
}

// RefreshQuotas performs the unified account refresh pipeline:
// 1) Synchronizes accounts across mirrored stores (when email == ""),
// 2) Validates/refreshes OAuth tokens (updating HealthMonitor for both ON and OFF accounts, including 401 retry),
// 3) Fetches live Tier + Gemini/Claude·GPT quotas + AI Credits for ALL accounts (both ON and OFF) and syncs Tier changes to disk.
func (e *Engine) RefreshQuotas(ctx context.Context, email string) (int, error) {
	if e.deps.Store == nil {
		return 0, errors.New("chưa cấu hình kho tài khoản")
	}
	makeRefresher := func(cred vault.StoredCredential, didRefresh *bool, latestExpiry *time.Time) TokenRefresher {
		if e.deps.Refresher == nil {
			return nil
		}
		return func(rCtx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			acc, err := e.deps.Refresher(rCtx, rt)
			if err == nil && strings.TrimSpace(acc.AccessToken) != "" {
				*didRefresh = true
				*latestExpiry = acc.Expiry
				bestTier := cred.Tier
				if e.deps.Quotas != nil {
					if qExisting, ok := e.deps.Quotas.Get(cred.Email); ok && strings.TrimSpace(qExisting.Tier) != "" &&
						(qExisting.TierVerified || strings.TrimSpace(cred.Tier) == "") {
						bestTier = qExisting.Tier
					}
				}
				_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
					Email:        cred.Email,
					AccessToken:  acc.AccessToken,
					RefreshToken: firstNonEmpty(acc.RefreshToken, cred.RefreshToken),
					ExpiresIn:    acc.ExpiresIn,
					Expiry:       acc.Expiry,
					Tier:         bestTier,
					ProjectID:    cred.ProjectID,
				})
				if strings.EqualFold(cred.Status, "off") {
					_ = e.deps.Store.SetAccountStatus(cred.Email, "off")
				}
			}
			return acc, err
		}
	}

	target := strings.ToLower(strings.TrimSpace(email))
	if target != "" {
		cred, err := e.deps.Store.GetAccountCredential(target)
		if err != nil {
			return 0, err
		}
		if activeSum := e.deps.QueryActiveSummary(); activeSum != nil && strings.EqualFold(strings.TrimSpace(activeSum.Email), target) {
			e.deps.Quotas.UpdateFromLiveSummaryWithFallbackTier(activeSum, cred.Tier)
		}
		didRefresh := false
		latestExpiry := cred.Expiry
		q, err := e.deps.Quotas.FetchAccountQuota(ctx, cred, makeRefresher(cred, &didRefresh, &latestExpiry))
		if e.deps.Health != nil {
			healthErr := err
			if err != nil && errors.Is(err, ErrQuotaForbidden) {
				healthErr = nil
			}
			e.deps.Health.RecordOutcome(cred.Email, latestExpiry, didRefresh, healthErr)
		}
		if err != nil {
			if q.Tier != "" {
				e.syncAccountTierToStore(cred, q)
			}
			if q.IsForbidden || q.TosBlocked {
				_, _ = e.EvacuateSplitClaudeSlotIfInvalid(ctx, "quota_refresh_forbidden")
			}
			return 0, err
		}
		e.syncAccountTierToStore(cred, q)
		return 1, nil
	}

	return e.runCoalescedBatchRefresh(ctx, makeRefresher)
}

func (e *Engine) runCoalescedBatchRefresh(
	ctx context.Context,
	makeRefresher func(cred vault.StoredCredential, didRefresh *bool, latestExpiry *time.Time) TokenRefresher,
) (int, error) {
	e.batchRefreshMu.Lock()
	if e.batchFlight != nil {
		flight := e.batchFlight
		e.batchRefreshMu.Unlock()
		select {
		case <-flight.done:
			return flight.updated, flight.err
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	flight := &refreshBatchFlight{done: make(chan struct{})}
	e.batchFlight = flight
	e.batchRefreshMu.Unlock()

	defer func() {
		close(flight.done)
		e.batchRefreshMu.Lock()
		if e.batchFlight == flight {
			e.batchFlight = nil
		}
		e.batchRefreshMu.Unlock()
	}()

	flight.updated, flight.err = e.executeParallelRefreshBatch(ctx, makeRefresher)
	return flight.updated, flight.err
}

func (e *Engine) executeParallelRefreshBatch(
	ctx context.Context,
	makeRefresher func(cred vault.StoredCredential, didRefresh *bool, latestExpiry *time.Time) TokenRefresher,
) (int, error) {
	e.stateMu.Lock()
	prevMsg := e.statusMsg
	if e.state == StateIdle {
		e.state = StateRefreshingQuota
		e.statusMsg = "🔄 Đang đồng bộ kho & cập nhật nhanh..."
	}
	e.refreshDone = 0
	e.refreshTotal = 0
	e.stateMu.Unlock()

	defer func() {
		e.stateMu.Lock()
		e.refreshDone = 0
		e.refreshTotal = 0
		if e.state == StateRefreshingQuota {
			e.state = StateIdle
			if e.deferredStatusActive && e.deferredWaitMsg != "" {
				e.statusMsg = e.deferredWaitMsg
			} else {
				e.statusMsg = prevMsg
			}
		}
		e.stateMu.Unlock()
	}()

	_, _ = e.deps.Store.SyncExistingAccountsAcrossStores()
	creds, err := e.deps.Store.ListAccountCredentials()
	if err != nil {
		return 0, err
	}

	var activeEmail string
	activeSum := e.deps.QueryActiveSummary()
	if activeSum != nil {
		activeEmail = strings.ToLower(strings.TrimSpace(activeSum.Email))
	}
	if activeEmail != "" && len(creds) > 0 {
		for idx, c := range creds {
			if strings.EqualFold(c.Email, activeEmail) {
				e.deps.Quotas.UpdateFromLiveSummaryWithFallbackTier(activeSum, c.Tier)
				if idx > 0 {
					reordered := make([]vault.StoredCredential, 0, len(creds))
					reordered = append(reordered, c)
					reordered = append(reordered, creds[:idx]...)
					reordered = append(reordered, creds[idx+1:]...)
					creds = reordered
				}
				break
			}
		}
	}

	total := len(creds)
	e.stateMu.Lock()
	e.refreshTotal = total
	e.refreshDone = 0
	if e.state == StateRefreshingQuota {
		e.statusMsg = fmt.Sprintf("🔄 Đang cập nhật nhanh (0/%d tài khoản)...", total)
	}
	e.stateMu.Unlock()

	if total == 0 {
		if e.deps.Quotas.PruneCredentials(creds) > 0 {
			_ = e.deps.Quotas.SaveToDisk()
		}
		if e.deps.Health != nil {
			e.deps.Health.PruneCredentials(creds)
		}
		return 0, nil
	}

	const maxRefreshWorkers = 12
	workers := maxRefreshWorkers
	if total < workers {
		workers = total
	}
	jobs := make(chan vault.StoredCredential, total)
	for _, c := range creds {
		jobs <- c
	}
	close(jobs)

	var (
		wg        sync.WaitGroup
		counterMu sync.Mutex
		updated   int
		doneCount int
	)

	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for c := range jobs {
				if ctx.Err() != nil {
					return
				}
				// Refresh live Tier + Quotas + Credits for BOTH enabled ("on") and disabled ("off") accounts,
				// preserving "off" status while keeping tier downgrades and quota recovery timers 100% up-to-date!
				didRefresh := false
				latestExpiry := c.Expiry
				q, fErr := e.deps.Quotas.FetchAccountQuotaNoSave(ctx, c, makeRefresher(c, &didRefresh, &latestExpiry))
				if e.deps.Health != nil {
					healthErr := fErr
					if fErr != nil && errors.Is(fErr, ErrQuotaForbidden) {
						healthErr = nil
					}
					e.deps.Health.RecordOutcome(c.Email, latestExpiry, didRefresh, healthErr)
				}
				if fErr == nil {
					e.syncAccountTierToStore(c, q)
					counterMu.Lock()
					updated++
					counterMu.Unlock()
				} else if q.Tier != "" {
					e.syncAccountTierToStore(c, q)
				}

				counterMu.Lock()
				doneCount++
				curDone := doneCount
				counterMu.Unlock()

				e.stateMu.Lock()
				e.refreshDone = curDone
				if e.state == StateRefreshingQuota {
					e.statusMsg = fmt.Sprintf("🔄 Đang cập nhật nhanh (%d/%d tài khoản)...", curDone, total)
				}
				e.stateMu.Unlock()
			}
		}()
	}

	wg.Wait()
	pruneCreds := creds
	if freshCreds, fErr := e.deps.Store.ListAccountCredentials(); fErr == nil {
		pruneCreds = freshCreds
	}
	e.deps.Quotas.PruneCredentials(pruneCreds)
	if e.deps.Health != nil {
		e.deps.Health.PruneCredentials(pruneCreds)
	}
	_ = e.deps.Quotas.SaveToDisk()
	_, _ = e.EvacuateSplitClaudeSlotIfInvalid(ctx, "batch_refresh")
	return updated, nil
}

// RefreshExpiredResetBuckets detects enabled accounts whose active Weekly or 5h resetTime has passed (reached 00:00)
// and refreshes those specific accounts in the background (with a 45s per-account cooldown) so restored 100% quotas
// and candidate rankings take effect immediately.
func (e *Engine) RefreshExpiredResetBuckets(ctx context.Context) int {
	if e.deps.Store == nil || e.deps.Quotas == nil {
		return 0
	}
	snap := e.deps.Quotas.Snapshot()
	if len(snap) == 0 {
		return 0
	}
	now := time.Now().UTC()
	var dueEmails []string

	e.resetRefreshMu.Lock()
	if e.lastResetRefresh == nil {
		e.lastResetRefresh = make(map[string]time.Time)
	}
	for email, q := range snap {
		if q.IsForbidden || q.TosBlocked {
			continue
		}
		if last, ok := e.lastResetRefresh[email]; ok && now.Sub(last) < 45*time.Second {
			continue
		}
		expired := false
		for _, rst := range []string{q.WeeklyReset, q.FiveHourReset, q.ClaudeWeeklyReset, q.ClaudeFiveHourReset} {
			if t, ok := ParseResetTimestamp(rst); ok && !now.Before(t.Add(1500*time.Millisecond)) {
				expired = true
				break
			}
		}
		if expired {
			dueEmails = append(dueEmails, email)
		}
	}
	e.resetRefreshMu.Unlock()

	if len(dueEmails) == 0 {
		return 0
	}

	refreshed := 0
	for _, email := range dueEmails {
		if ctx.Err() != nil {
			break
		}
		if _, err := e.deps.Store.GetAccountCredential(email); err != nil {
			continue
		}
		e.resetRefreshMu.Lock()
		e.lastResetRefresh[email] = time.Now().UTC()
		e.resetRefreshMu.Unlock()

		qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		n, rErr := e.RefreshQuotas(qCtx, email)
		cancel()
		if rErr == nil && n > 0 {
			refreshed += n
		}
	}
	if refreshed > 0 {
		e.TriggerAutoPrimeAsync()
	}
	return refreshed
}

// EvaluateAutoSwitchTrigger determines the effective model pool ("gemini" | "claude" | "both") and whether automatic switching should fire.
func EvaluateAutoSwitchTrigger(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
) (effectivePool string, reason string) {
	return EvaluateAutoSwitchTriggerWithCounts(sum, quota, hasQuota, cfg, quotaStalled, 1, 0)
}

// ComputeContextTokenHeadroom computes additional proactive quota headroom and minimum Last-Mile Drain floor
// when an active conversation carries a massive prompt context (e.g. >300k tokens burning ~10%-13% per uncached turn).
func ComputeContextTokenHeadroom(maxPromptTokens int) (extraHeadroom float64, minThreshold float64, minDrainFloor float64) {
	switch {
	case maxPromptTokens >= 300000:
		return 0.10, 0.20, 0.15
	case maxPromptTokens >= 150000:
		return 0.05, 0.15, 0.12
	default:
		return 0.0, 0.0, 0.06
	}
}

// EvaluateAutoSwitchTriggerWithCounts evaluates automatic switch triggers while scaling proactive threshold headroom
// dynamically based on the live number of running root agents and child subagents.
func EvaluateAutoSwitchTriggerWithCounts(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
	activeAgents int,
	activeSubagents int,
) (effectivePool string, reason string) {
	return EvaluateAutoSwitchTriggerWithContext(sum, quota, hasQuota, cfg, quotaStalled, activeAgents, activeSubagents, 0)
}

func isPoolInWeeklyLastMileAt(quota AccountQuota, effectivePool string, cfg Config, now time.Time) bool {
	if !cfg.LastMileDrain {
		return false
	}
	checkWk := func(wkReset string) bool {
		if tWk, ok := ParseResetTimestamp(wkReset); ok {
			rem := tWk.Sub(now)
			return rem > 0 && rem <= 6*time.Hour
		}
		return false
	}
	switch effectivePool {
	case PoolModeClaude:
		return checkWk(quota.ClaudeWeeklyReset)
	case PoolModeBoth:
		return checkWk(quota.WeeklyReset) && checkWk(quota.ClaudeWeeklyReset)
	default:
		return checkWk(quota.WeeklyReset)
	}
}

func isPoolInFiveHourLastMileAt(quota AccountQuota, effectivePool string, cfg Config, now time.Time) bool {
	if !cfg.LastMileDrain {
		return false
	}
	wkBase := cfg.EffectiveWeeklyThreshold()
	checkFh := func(wk float64, fhReset string) bool {
		if tFh, ok := ParseResetTimestamp(fhReset); ok {
			remFh := tFh.Sub(now)
			return remFh > 0 && remFh <= 45*time.Minute && wk >= math.Max(wkBase+0.15, 0.35)
		}
		return false
	}
	switch effectivePool {
	case PoolModeClaude:
		return checkFh(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourReset)
	case PoolModeBoth:
		return checkFh(quota.WeeklyFraction, quota.FiveHourReset) &&
			checkFh(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourReset)
	default:
		return checkFh(quota.WeeklyFraction, quota.FiveHourReset)
	}
}

// ComputePoolWindowThresholds computes separated auto-switch exit thresholds for the 7-day Weekly bucket vs the
// short-term 5-hour bucket uniformly across all accounts. Single-turn prompt context headroom (+5%..+10%) and multi-agent
// burst headroom apply ONLY to the 5-hour window (and are scaled down proportionally on massive ULTRA 5h pools), whereas
// the Weekly bucket strictly honors EffectiveWeeklyThreshold() (or a lower Last-Mile Drain floor <= EffectiveWeeklyThreshold()).
func ComputePoolWindowThresholds(
	tier string,
	quota AccountQuota,
	hasQuota bool,
	effectivePool string,
	cfg Config,
	activeAgents int,
	activeSubagents int,
	maxPromptTokens int,
	now time.Time,
) (weeklyThreshold float64, fiveHourThreshold float64) {
	wkBase := cfg.EffectiveWeeklyThreshold()
	fhBase := cfg.EffectiveFiveHourThreshold()
	plan := ComputeAdaptiveSwitchPlan(cfg, activeAgents, activeSubagents, 1.0)
	extraAgents := 0
	if activeAgents > 1 {
		extraAgents = activeAgents - 1
	}
	concurrencyHeadroom := math.Min(0.08, math.Max(0, float64(extraAgents)*0.015+float64(activeSubagents)*0.020))
	ctxExtra, ctxMinThr, ctxMinDrain := ComputeContextTokenHeadroom(maxPromptTokens)

	weeklyThreshold = wkBase
	if hasQuota && isPoolInWeeklyLastMileAt(quota, effectivePool, cfg, now) {
		wkFloorBase := 0.06
		wkConc := concurrencyHeadroom
		if wkBase < 0.10 {
			wkFloorBase = math.Max(0.01, math.Min(0.06, wkBase*0.4))
			wkConc = math.Min(0.02, concurrencyHeadroom*0.25)
		}
		wkDrainFloor := math.Min(wkBase, math.Min(0.22, wkFloorBase+wkConc))
		if wkDrainFloor < weeklyThreshold {
			weeklyThreshold = wkDrainFloor
		}
	}

	if hasQuota && effectivePool == PoolModeGemini && IsFreeWeeklyOnlyGemini(tier, quota.WeeklyFraction, quota.FiveHourFraction, quota.FiveHourReset) {
		return weeklyThreshold, weeklyThreshold
	}

	// Decoupled 5h + Weekly mode (cfg.WeeklyQuotaThreshold > 0): strictly honor the user's configured Giờ (5h) <= fhBase
	// and Tuần <= wkBase without silently inflating the 5h threshold above fhBase via concurrency or prompt-context headroom.
	if cfg.WeeklyQuotaThreshold > 0 {
		return weeklyThreshold, fhBase
	}

	if isUltraTier(tier) {
		ultraConc := math.Min(0.02, concurrencyHeadroom*0.25)
		ultraCtx := math.Min(0.02, ctxExtra*0.20)
		fiveHourThreshold = math.Min(0.95, fhBase+ultraConc+ultraCtx)
		if hasQuota && isPoolInFiveHourLastMileAt(quota, effectivePool, cfg, now) {
			drainFloor := math.Min(fiveHourThreshold, math.Min(fhBase, 0.06)+ultraConc)
			if cfg.WeeklyQuotaThreshold > 0 && drainFloor < fhBase {
				drainFloor = fhBase
			}
			if drainFloor < fiveHourThreshold {
				fiveHourThreshold = drainFloor
			}
		}
		return weeklyThreshold, fiveHourThreshold
	}

	fiveHourThreshold = plan.EffectiveThreshold
	if ctxExtra > 0 {
		fiveHourThreshold = math.Min(0.95, math.Max(fiveHourThreshold+ctxExtra, ctxMinThr))
	}
	if hasQuota && isPoolInFiveHourLastMileAt(quota, effectivePool, cfg, now) {
		// Preserve 100% of multi-agent/subagent headroom, mega-context single-turn safety floor, AND explicit decoupled
		// 5-hour slider (cfg.WeeklyQuotaThreshold > 0 must never undercut the user's configured 5h threshold below fhBase).
		drainFloor := math.Min(0.22, math.Max(ctxMinDrain, 0.06)+concurrencyHeadroom)
		if cfg.WeeklyQuotaThreshold > 0 && drainFloor < fhBase {
			drainFloor = fhBase
		}
		if drainFloor < fiveHourThreshold {
			fiveHourThreshold = drainFloor
		}
	}
	return weeklyThreshold, fiveHourThreshold
}

// EvaluateAutoSwitchTriggerWithContext evaluates automatic switch triggers accounting for both multi-agent concurrency
// and large conversation prompt footprints (preventing single 400k+ token steps from piercing a 10% 5h threshold to 0%
// without ever inflating the 7-day Weekly threshold above the user's configured QuotaThreshold).
func EvaluateAutoSwitchTriggerWithContext(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
	activeAgents int,
	activeSubagents int,
	maxPromptTokens int,
) (effectivePool string, reason string) {
	var activePool string
	if sum != nil {
		activePool = sum.ActiveModelPool
	}
	effectivePool = ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
	if quotaStalled {
		return effectivePool, "hết AI credits / quota trên phiên đang chạy"
	}

	tier := strings.TrimSpace(quota.Tier)
	if sum != nil {
		if liveTier := ClassifyLivePaidTier(sum.UserTierName, sum.UserTierID); liveTier != "" && (tier == "" || !quota.TierVerified) {
			tier = liveTier
		}
	}
	nowUTC := time.Now().UTC()
	wkThr, fhThr := ComputePoolWindowThresholds(tier, quota, hasQuota, effectivePool, cfg, activeAgents, activeSubagents, maxPromptTokens, nowUTC)

	// Ignore stale post-HotSwap RAM summaries whose email does not match the evaluated AccountQuota!
	sumUsable := sum != nil && (strings.TrimSpace(quota.Email) == "" || strings.TrimSpace(sum.Email) == "" ||
		strings.EqualFold(strings.TrimSpace(sum.Email), strings.TrimSpace(quota.Email)))

	hasCloudBuckets := hasQuota && !quota.FromLiveSummaryOnly && (quota.ProjectID != "" || quota.WeeklyReset != "" || quota.FiveHourReset != "" || quota.ClaudeWeeklyReset != "" || quota.ClaudeFiveHourReset != "")

	extractSumGemini := func() (float64, bool) {
		if !sumUsable {
			return 0, false
		}
		var v float64
		has := false
		if strings.EqualFold(sum.ActiveModelPool, PoolModeGemini) && sum.HasActiveModelQuota {
			v = sum.ActiveModelFraction
			has = true
		}
		if sum.HasGeminiQuota {
			if !has || sum.GeminiMinFraction < v {
				v = sum.GeminiMinFraction
				has = true
			}
		} else if !has && sum.HasModelQuota {
			v = sum.MinModelFraction
			has = true
		}
		return v, has
	}

	extractSumClaude := func() (float64, bool) {
		if !sumUsable {
			return 0, false
		}
		var v float64
		has := false
		if strings.EqualFold(sum.ActiveModelPool, PoolModeClaude) && sum.HasActiveModelQuota {
			v = sum.ActiveModelFraction
			has = true
		}
		if sum.HasClaudeQuota {
			if !has || sum.ClaudeMinFraction < v {
				v = sum.ClaudeMinFraction
				has = true
			}
		}
		return v, has
	}

	extractLiveGeminiWindows := func() (wk float64, hasWk bool, fh float64, hasFh bool) {
		if !sumUsable {
			return 0, false, 0, false
		}
		if sum.HasGeminiWeeklyQuota {
			wk, hasWk = sum.GeminiWeeklyMinFraction, true
		}
		if sum.HasGeminiFiveHourQuota {
			fh, hasFh = sum.GeminiFiveHourMinFraction, true
		}
		if strings.EqualFold(sum.ActiveModelPool, PoolModeGemini) && sum.HasActiveModelQuota {
			switch idlegate.ClassifyQuotaResetWindow(sum.ActiveModelResetTime, nowUTC) {
			case "5h":
				if !hasFh || sum.ActiveModelFraction < fh {
					fh, hasFh = sum.ActiveModelFraction, true
				}
			case "weekly":
				if !hasWk || sum.ActiveModelFraction < wk {
					wk, hasWk = sum.ActiveModelFraction, true
				}
			}
		}
		return wk, hasWk, fh, hasFh
	}

	extractLiveClaudeWindows := func() (wk float64, hasWk bool, fh float64, hasFh bool) {
		if !sumUsable {
			return 0, false, 0, false
		}
		if sum.HasClaudeWeeklyQuota {
			wk, hasWk = sum.ClaudeWeeklyMinFraction, true
		}
		if sum.HasClaudeFiveHourQuota {
			fh, hasFh = sum.ClaudeFiveHourMinFraction, true
		}
		if strings.EqualFold(sum.ActiveModelPool, PoolModeClaude) && sum.HasActiveModelQuota {
			switch idlegate.ClassifyQuotaResetWindow(sum.ActiveModelResetTime, nowUTC) {
			case "5h":
				if !hasFh || sum.ActiveModelFraction < fh {
					fh, hasFh = sum.ActiveModelFraction, true
				}
			case "weekly":
				if !hasWk || sum.ActiveModelFraction < wk {
					wk, hasWk = sum.ActiveModelFraction, true
				}
			}
		}
		return wk, hasWk, fh, hasFh
	}

	evalWindowed := func(wkFrac, fhFrac float64, hasBucket bool, weeklyOnly bool, sumFrac float64, hasSum bool, liveWk float64, hasLiveWk bool, liveFh float64, hasLiveFh bool) (bool, string, float64, float64) {
		if hasBucket {
			effWk, effFh := wkFrac, fhFrac
			if weeklyOnly {
				if hasLiveWk && liveWk < effWk {
					effWk = liveWk
				}
				if hasLiveFh && liveFh < effWk {
					effWk = liveFh
				}
				if !hasLiveWk && !hasLiveFh && hasSum && sumFrac < effWk {
					effWk = sumFrac
				}
				if effWk <= wkThr {
					return true, "Tuần", effWk, wkThr
				}
				return false, "", 0, 0
			}
			if hasLiveWk || hasLiveFh {
				if hasLiveWk && liveWk < effWk {
					effWk = liveWk
				}
				if hasLiveFh && liveFh < effFh {
					effFh = liveFh
				}
			} else if hasSum {
				// Fallback heuristic for synthetic summaries without quotaInfo.resetTime:
				overtake5hFloor := effWk - (effFh-effWk)/3.0
				if effFh < effWk || (sumFrac < effWk-0.03 && sumFrac <= overtake5hFloor) {
					if sumFrac < effFh {
						effFh = sumFrac
					}
				} else if sumFrac < effWk {
					effWk = sumFrac
				}
			}
			if effWk <= wkThr {
				return true, "Tuần", effWk, wkThr
			}
			if effFh <= fhThr {
				return true, "5h", effFh, fhThr
			}
			return false, "", 0, 0
		}
		if hasLiveWk || hasLiveFh {
			if weeklyOnly {
				best := 1.0
				if hasLiveWk && liveWk < best {
					best = liveWk
				}
				if hasLiveFh && liveFh < best {
					best = liveFh
				}
				if best <= wkThr {
					return true, "Tuần", best, wkThr
				}
				return false, "", 0, 0
			}
			if hasLiveWk && liveWk <= wkThr {
				return true, "Tuần", liveWk, wkThr
			}
			if hasLiveFh && liveFh <= fhThr {
				return true, "5h", liveFh, fhThr
			}
			return false, "", 0, 0
		}
		if hasSum {
			if weeklyOnly {
				if sumFrac <= wkThr {
					return true, "Tuần", sumFrac, wkThr
				}
				return false, "", 0, 0
			}
			if cfg.WeeklyQuotaThreshold > 0 {
				minThr := math.Min(wkThr, fhThr)
				if sumFrac <= minThr {
					winLabel := "Tuần/5h"
					if wkThr < fhThr {
						winLabel = "Tuần"
					} else if fhThr < wkThr {
						winLabel = "5h"
					}
					return true, winLabel, sumFrac, minThr
				}
				return false, "", 0, 0
			}
			if sumFrac <= fhThr {
				return true, "5h", sumFrac, fhThr
			}
		}
		return false, "", 0, 0
	}

	gemWeeklyOnly := hasQuota && IsFreeWeeklyOnlyGemini(tier, quota.WeeklyFraction, quota.FiveHourFraction, quota.FiveHourReset)

	switch effectivePool {
	case PoolModeClaude:
		sFrac, hasS := extractSumClaude()
		lWk, hasLWk, lFh, hasLFh := extractLiveClaudeWindows()
		hasCldBucket := (hasCloudBuckets && quota.HasClaudeQuota) || (!hasS && hasQuota && !quota.FromLiveSummaryOnly)
		if trig, win, f, thr := evalWindowed(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction, hasCldBucket, false, sFrac, hasS, lWk, hasLWk, lFh, hasLFh); trig {
			return effectivePool, fmt.Sprintf("quota Claude·GPT %s %.1f%% <= %.1f%%", win, f*100, thr*100)
		}
	case PoolModeBoth:
		sGem, hasSGem := falseFraction(0, false)
		if sumUsable && sum.HasGeminiQuota {
			sGem, hasSGem = sum.GeminiMinFraction, true
		}
		gWk, hasGWk, gFh, hasGFh := extractLiveGeminiWindows()
		hasGemBucket := hasCloudBuckets || (!hasSGem && hasQuota && !quota.FromLiveSummaryOnly)
		if trig, win, f, thr := evalWindowed(quota.WeeklyFraction, quota.FiveHourFraction, hasGemBucket, gemWeeklyOnly, sGem, hasSGem, gWk, hasGWk, gFh, hasGFh); trig {
			return effectivePool, fmt.Sprintf("quota Gemini/Claude %s %.1f%% <= %.1f%%", win, f*100, thr*100)
		}
		sCld, hasSCld := falseFraction(0, false)
		if sumUsable && sum.HasClaudeQuota {
			sCld, hasSCld = sum.ClaudeMinFraction, true
		}
		cWk, hasCWk, cFh, hasCFh := extractLiveClaudeWindows()
		hasCldBucket := (hasCloudBuckets && quota.HasClaudeQuota) || (!hasSCld && hasQuota && !quota.FromLiveSummaryOnly && sum == nil)
		if trig, win, f, thr := evalWindowed(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction, hasCldBucket, false, sCld, hasSCld, cWk, hasCWk, cFh, hasCFh); trig {
			return effectivePool, fmt.Sprintf("quota Gemini/Claude %s %.1f%% <= %.1f%%", win, f*100, thr*100)
		}
	default: // PoolModeGemini
		sGem, hasSGem := extractSumGemini()
		gWk, hasGWk, gFh, hasGFh := extractLiveGeminiWindows()
		hasGemBucket := hasCloudBuckets || (!hasSGem && hasQuota && !quota.FromLiveSummaryOnly)
		if trig, win, f, thr := evalWindowed(quota.WeeklyFraction, quota.FiveHourFraction, hasGemBucket, gemWeeklyOnly, sGem, hasSGem, gWk, hasGWk, gFh, hasGFh); trig {
			return effectivePool, fmt.Sprintf("quota Gemini %s %.1f%% <= %.1f%%", win, f*100, thr*100)
		}
	}
	return effectivePool, ""
}

// MaxBusyProactiveDeferral bounds how long non-emergency proactive threshold switches wait without observable
// step/tool/token progress when turn telemetry comes from non-RPC heuristics (sqlite_fallback / transcript_mid_turn).
const MaxBusyProactiveDeferral = 45 * time.Second

// BusyNearZeroEmergencyFloor is the true near-exhaustion hard floor (0.5%) below which an active turn must emergency
// hot-swap before hitting 429; above this floor (!quotaStalled), Antigravity v2.40+ turns always finish naturally
// first so credential changes happen between turns with zero stream cancelation and zero injected continuation prompts.
const BusyNearZeroEmergencyFloor = 0.005

// MaxBusyLiveRPCStallDeferral bounds how long a live language_server_rpc-confirmed RUNNING agent or subagent may stay
// in a single deep LLM thinking/streaming step without child-PID or token updates before releasing proactive deferral.
const MaxBusyLiveRPCStallDeferral = 20 * time.Minute

// MaxBusyActiveTurnHardCap caps total proactive deferral wall-clock time across multi-stage coding/subagent runs
// while remaining quota stays strictly above the context-aware single-turn emergency floor.
const MaxBusyActiveTurnHardCap = 2 * time.Hour

// BusyDeferralState tracks real execution progress of an active turn during proactive auto-switch deferral.
type BusyDeferralState struct {
	Email          string
	StartedAt      time.Time
	LastProgressAt time.Time
	LastSignature  string
}

// ComputeBusyActivitySignature builds a deterministic, PID-order-invariant progress fingerprint from live agent/subagent
// counts, active tool child PIDs, prompt token footprint, and live active-pool quota fraction.
func ComputeBusyActivitySignature(
	activeAgents int,
	activeSubagents int,
	activeRanPIDs []uint32,
	maxPromptTokens int,
	livePoolFraction float64,
) string {
	var b strings.Builder
	b.Grow(64)
	b.WriteString(strconv.Itoa(activeAgents))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(activeSubagents))
	b.WriteByte(':')
	if len(activeRanPIDs) > 0 {
		pids := make([]uint32, len(activeRanPIDs))
		copy(pids, activeRanPIDs)
		sort.Slice(pids, func(i, j int) bool { return pids[i] < pids[j] })
		for i, pid := range pids {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.FormatUint(uint64(pid), 10))
		}
	}
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(maxPromptTokens))
	b.WriteByte(':')
	b.WriteString(strconv.FormatFloat(livePoolFraction, 'f', 4, 64))
	return b.String()
}

// AdvanceBusyDeferralWindow updates st for activeEmail at now and returns the effective stall duration to compare
// against MaxBusyProactiveDeferral: resets to 0 whenever activitySig advances (new tool PID, step/context growth, or
// quota burn) until total wall-clock time reaches MaxBusyActiveTurnHardCap, at which point total elapsed time is returned.
func AdvanceBusyDeferralWindow(now time.Time, activeEmail string, activitySig string, st *BusyDeferralState) time.Duration {
	if st == nil {
		return 0
	}
	norm := strings.ToLower(strings.TrimSpace(activeEmail))
	if st.StartedAt.IsZero() || !strings.EqualFold(st.Email, norm) {
		st.Email = norm
		st.StartedAt = now
		st.LastProgressAt = now
		st.LastSignature = activitySig
		return 0
	}
	totalElapsed := now.Sub(st.StartedAt)
	if totalElapsed >= MaxBusyActiveTurnHardCap {
		return totalElapsed
	}
	if activitySig != st.LastSignature {
		st.LastSignature = activitySig
		if now.After(st.LastProgressAt) {
			st.LastProgressAt = now
		}
		return 0
	}
	stallElapsed := now.Sub(st.LastProgressAt)
	if stallElapsed < 0 {
		return 0
	}
	return stallElapsed
}

// EffectiveBusyStallElapsed normalizes raw no-progress stall duration using authoritative live Language Server RPC
// run status: while language_server_rpc actively reports RUNNING root agents or subagents, single LLM thinking steps
// routinely run for 1–5+ minutes without spawning child tools or flushing SQLite token counts, so stall is clamped to
// 0 up to MaxBusyLiveRPCStallDeferral (emergency floor checks still run every tick with 0s delay).
func EffectiveBusyStallElapsed(stallElapsed time.Duration, turnSource string, activeAgents int, activeSubagents int) time.Duration {
	if stallElapsed <= 0 {
		return 0
	}
	if (turnSource == idlegate.TurnSourceLanguageServerRPC || turnSource == idlegate.TurnSourceTranscriptMidTurn) &&
		(activeAgents > 0 || activeSubagents > 0) && stallElapsed < MaxBusyLiveRPCStallDeferral {
		return 0
	}
	return stallElapsed
}

func activeBusySignatureFraction(sum *idlegate.UserQuotaCreditsSummary, quota AccountQuota, hasQuota bool, cfg Config) float64 {
	best := 1.0
	has := false
	if sum != nil {
		if sum.HasActiveModelQuota {
			best, has = sum.ActiveModelFraction, true
		} else if sum.HasModelQuota {
			best, has = sum.MinModelFraction, true
		}
	}
	if hasQuota {
		var activePool string
		if sum != nil {
			activePool = sum.ActiveModelPool
		}
		effPool := ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
		var qFrac float64
		switch effPool {
		case PoolModeClaude:
			qFrac = math.Min(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction)
		case PoolModeBoth:
			qFrac = math.Min(math.Min(quota.WeeklyFraction, quota.FiveHourFraction), math.Min(quota.ClaudeWeeklyFraction, quota.ClaudeFiveHourFraction))
		default:
			qFrac = math.Min(quota.WeeklyFraction, quota.FiveHourFraction)
		}
		if !has || qFrac < best {
			best = qFrac
		}
	}
	return best
}

// ShouldDeferProactiveAutoSwitchWhileBusy reports true whenever an agent turn or inter-step tool/handoff window is
// actively running (!quotaStalled) and busyDeferElapsed remains within MaxBusyProactiveDeferral. Because Antigravity
// v2.40.1 invokes onAuthSessionReplaced -> CascadeManager.CancelAllActive() on every cross-account credential swap,
// proactive switches must defer at ALL quota percentages until active turns finish naturally (or stall on quota).
func ShouldDeferProactiveAutoSwitchWhileBusy(
	sum *idlegate.UserQuotaCreditsSummary,
	quota AccountQuota,
	hasQuota bool,
	cfg Config,
	quotaStalled bool,
	agentBusy bool,
	activeAgents int,
	activeSubagents int,
	maxPromptTokens int,
	busyDeferElapsed time.Duration,
) bool {
	_, _, _, _, _ = quota, cfg, activeAgents, activeSubagents, maxPromptTokens
	if !agentBusy || quotaStalled || busyDeferElapsed >= MaxBusyProactiveDeferral || (!hasQuota && sum == nil) {
		return false
	}
	return true
}

func falseFraction(v float64, ok bool) (float64, bool) {
	return v, ok
}

// IsLastMileDrainWindowAt reports whether the active account's evaluated pool is inside a safe "Last-Mile Drain"
// window (< 6h until Weekly Reset, or < 45m until 5h Reset while Weekly remains plentiful >= 35%), allowing quota
// to be consumed down to ~6% right before Google resets the bucket back to 100%.
func IsLastMileDrainWindowAt(quota AccountQuota, effectivePool string, cfg Config, now time.Time) bool {
	if !cfg.LastMileDrain {
		return false
	}
	wkBase := cfg.EffectiveWeeklyThreshold()
	checkOne := func(wk float64, wkReset, fhReset string) bool {
		if tWk, ok := ParseResetTimestamp(wkReset); ok {
			rem := tWk.Sub(now)
			if rem > 0 && rem <= 6*time.Hour {
				return true
			}
		}
		if tFh, ok := ParseResetTimestamp(fhReset); ok {
			remFh := tFh.Sub(now)
			if remFh > 0 && remFh <= 45*time.Minute && wk >= math.Max(wkBase+0.15, 0.35) {
				return true
			}
		}
		return false
	}
	switch effectivePool {
	case PoolModeClaude:
		return checkOne(quota.ClaudeWeeklyFraction, quota.ClaudeWeeklyReset, quota.ClaudeFiveHourReset)
	case PoolModeBoth:
		return checkOne(quota.WeeklyFraction, quota.WeeklyReset, quota.FiveHourReset) &&
			checkOne(quota.ClaudeWeeklyFraction, quota.ClaudeWeeklyReset, quota.ClaudeFiveHourReset)
	default:
		return checkOne(quota.WeeklyFraction, quota.WeeklyReset, quota.FiveHourReset)
	}
}

// FindProactiveLastMileRescueCandidate checks whether the active session is sitting on a long-horizon account
// (> 12h until Weekly Reset) while a model-compatible candidate of equal-or-higher tier has entered a < 6h
// Last-Mile Weekly Reset window with substantial deliverable quota (>= 18%, i.e. >= 12% net above the 6% floor).
func (e *Engine) FindProactiveLastMileRescueCandidate(
	activeEmail string,
	activePool string,
	activeQuota AccountQuota,
	now time.Time,
) (Candidate, bool) {
	cfg := e.deps.Config.Get()
	if !cfg.AutoSwitchEnabled || !cfg.SmartBurnRate || !cfg.LastMileDrain {
		return Candidate{}, false
	}
	effPool := ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
	if IsLastMileDrainWindowAt(activeQuota, effPool, cfg, now) {
		return Candidate{}, false
	}
	isShortHorizon := func(rst string) bool {
		if tAct, ok := ParseResetTimestamp(rst); ok && tAct.Sub(now) <= 12*time.Hour {
			return true
		}
		return false
	}
	switch effPool {
	case PoolModeClaude:
		if isShortHorizon(activeQuota.ClaudeWeeklyReset) {
			return Candidate{}, false
		}
	case PoolModeBoth:
		if isShortHorizon(activeQuota.WeeklyReset) || isShortHorizon(activeQuota.ClaudeWeeklyReset) {
			return Candidate{}, false
		}
	default:
		if isShortHorizon(activeQuota.WeeklyReset) {
			return Candidate{}, false
		}
	}

	ranked, err := e.rankCandidates(activeEmail, activePool)
	if err != nil || len(ranked) == 0 {
		return Candidate{}, false
	}
	var reqModels []string
	if e.deps.QueryActiveModels != nil {
		reqModels = e.deps.QueryActiveModels()
	}
	qSnap := e.deps.Quotas.Snapshot()
	activeTier := effectiveTierRank(activeQuota.Tier, cfg.PreferUltra)
	if activeTier <= 1 && strings.TrimSpace(activeQuota.Tier) == "" {
		activeTier = effectiveTierRank("PRO", cfg.PreferUltra)
	}
	wkBase := cfg.EffectiveWeeklyThreshold()
	netWkReq := math.Min(0.12, math.Max(0.06, wkBase*0.6))

	// Only rescue when the top-ranked switch target (#1 in ranked) is itself the expiring <6h rescue candidate,
	// guaranteeing TriggerAutoSwitch lands directly on rescueCand.Email.
	cand := ranked[0]
	if effectiveTierRank(cand.Tier, cfg.PreferUltra) < activeTier {
		return Candidate{}, false
	}
	cq, hasCQ := qSnap[strings.ToLower(strings.TrimSpace(cand.Email))]
	if len(reqModels) > 0 && hasCQ && !cq.SupportsRequiredModels(reqModels) {
		return Candidate{}, false
	}
	if !hasCQ {
		cq = AccountQuota{
			Email:                  cand.Email,
			Tier:                   cand.Tier,
			WeeklyFraction:         cand.WeeklyFraction,
			FiveHourFraction:       cand.FiveHourFraction,
			ClaudeWeeklyFraction:   cand.ClaudeWeeklyFraction,
			ClaudeFiveHourFraction: cand.ClaudeFiveHourFraction,
			HasClaudeQuota:         cand.HasClaudeQuota,
			WeeklyReset:            cand.WeeklyReset,
			FiveHourReset:          cand.FiveHourReset,
			ClaudeWeeklyReset:      cand.ClaudeWeeklyReset,
			ClaudeFiveHourReset:    cand.ClaudeFiveHourReset,
		}
	}
	wkExit, fhExit := ComputePoolWindowThresholds(cand.Tier, cq, true, effPool, cfg, 1, 0, 0, now)
	minRescueWk := wkExit + netWkReq
	minRescueFh := math.Max(0.18, fhExit+0.08)

	isExpiringPool := func(wk, fh float64, wkReset string) bool {
		if wk < minRescueWk || fh < minRescueFh {
			return false
		}
		if tWk, ok := ParseResetTimestamp(wkReset); ok {
			rem := tWk.Sub(now)
			return rem > 0 && rem <= 6*time.Hour
		}
		return false
	}

	switch effPool {
	case PoolModeClaude:
		if isExpiringPool(cand.ClaudeWeeklyFraction, cand.ClaudeFiveHourFraction, cand.ClaudeWeeklyReset) {
			return cand, true
		}
	case PoolModeBoth:
		bothHealthy := cand.WeeklyFraction >= wkExit+0.03 && cand.FiveHourFraction >= minRescueFh &&
			cand.ClaudeWeeklyFraction >= wkExit+0.03 && cand.ClaudeFiveHourFraction >= minRescueFh
		if bothHealthy && (isExpiringPool(cand.WeeklyFraction, cand.FiveHourFraction, cand.WeeklyReset) ||
			isExpiringPool(cand.ClaudeWeeklyFraction, cand.ClaudeFiveHourFraction, cand.ClaudeWeeklyReset)) {
			return cand, true
		}
	default:
		if isExpiringPool(cand.WeeklyFraction, cand.FiveHourFraction, cand.WeeklyReset) {
			return cand, true
		}
	}
	return Candidate{}, false
}

// FindProactiveUltraCandidate checks whether PreferUltra is enabled while the currently running session sits on a
// lower tier (PRO / PRO_TRIAL / FREE) and an eligible, model-compatible ULTRA account is available with comfortable
// hysteresis headroom (+8% above effective threshold, accounting for multi-agent load and large prompt contexts).
func (e *Engine) FindProactiveUltraCandidate(
	activeEmail string,
	activePool string,
	activeQuota AccountQuota,
	activeAgents int,
	activeSubs int,
	maxCtxTokens int,
) (Candidate, bool) {
	cfg := e.deps.Config.Get()
	if !cfg.AutoSwitchEnabled || !cfg.PreferUltra || !cfg.IsTierEnabled(TierGroupUltra) {
		return Candidate{}, false
	}
	actNorm := strings.ToLower(strings.TrimSpace(activeEmail))
	if actNorm == "" {
		return Candidate{}, false
	}
	activeTier := strings.TrimSpace(activeQuota.Tier)
	if activeTier == "" && e.deps.Store != nil {
		if cred, err := e.deps.Store.GetAccountCredential(actNorm); err == nil {
			activeTier = cred.Tier
		}
	}
	if isUltraTier(activeTier) {
		return Candidate{}, false
	}

	wkBase := cfg.EffectiveWeeklyThreshold()
	wkHyst := math.Min(0.08, math.Max(0.04, wkBase*0.8))

	req5hThr := cfg.EffectiveFiveHourThreshold()
	if cfg.WeeklyQuotaThreshold <= 0 {
		plan := ComputeAdaptiveSwitchPlan(cfg, activeAgents, activeSubs, 1.0)
		extraHeadroom, minThr, _ := ComputeContextTokenHeadroom(maxCtxTokens)
		req5hThr = math.Max(plan.EffectiveThreshold+extraHeadroom, minThr)
	}

	effPool := ResolveEffectivePool(cfg.QuotaPoolMode, activePool)
	ranked, err := e.rankCandidates(actNorm, activePool)
	if err != nil || len(ranked) == 0 {
		return Candidate{}, false
	}
	nowUTC := time.Now().UTC()
	var qSnap map[string]AccountQuota
	if e.deps.Quotas != nil {
		qSnap = e.deps.Quotas.Snapshot()
	}

	for _, cand := range ranked {
		if !isUltraTier(cand.Tier) {
			continue
		}
		cq, hasCQ := AccountQuota{}, false
		if qSnap != nil {
			cq, hasCQ = qSnap[strings.ToLower(strings.TrimSpace(cand.Email))]
		}
		if !hasCQ {
			cq = AccountQuota{
				Email:                  cand.Email,
				Tier:                   cand.Tier,
				WeeklyFraction:         cand.WeeklyFraction,
				FiveHourFraction:       cand.FiveHourFraction,
				ClaudeWeeklyFraction:   cand.ClaudeWeeklyFraction,
				ClaudeFiveHourFraction: cand.ClaudeFiveHourFraction,
				HasClaudeQuota:         cand.HasClaudeQuota,
				WeeklyReset:            cand.WeeklyReset,
				FiveHourReset:          cand.FiveHourReset,
				ClaudeWeeklyReset:      cand.ClaudeWeeklyReset,
				ClaudeFiveHourReset:    cand.ClaudeFiveHourReset,
			}
		}
		ultraWkExit, ultraFhExit := ComputePoolWindowThresholds(cand.Tier, cq, true, effPool, cfg, activeAgents, activeSubs, maxCtxTokens, nowUTC)
		minUltraWkRunway := math.Max(ultraWkExit+0.02, math.Min(0.98, ultraWkExit+wkHyst))
		minUltra5hRunway := math.Max(ultraFhExit+0.02, math.Min(0.98, math.Max(ultraFhExit, req5hThr)+0.08))

		var okRunway bool
		switch effPool {
		case PoolModeClaude:
			okRunway = cand.ClaudeWeeklyFraction >= minUltraWkRunway && cand.ClaudeFiveHourFraction >= minUltra5hRunway
		case PoolModeBoth:
			okRunway = cand.WeeklyFraction >= minUltraWkRunway && cand.FiveHourFraction >= minUltra5hRunway &&
				cand.ClaudeWeeklyFraction >= minUltraWkRunway && cand.ClaudeFiveHourFraction >= minUltra5hRunway
		default:
			okRunway = cand.WeeklyFraction >= minUltraWkRunway && cand.FiveHourFraction >= minUltra5hRunway
		}
		if okRunway {
			return cand, true
		}
	}
	return Candidate{}, false
}

// PromoteToUltraIfPreferred proactively upgrades the active Antigravity session onto the #1 eligible ULTRA account
// whenever Config.AutoSwitchEnabled and Config.PreferUltra are enabled and an ULTRA account clears anti-ping-pong headroom.
func (e *Engine) PromoteToUltraIfPreferred(ctx context.Context) (bool, string, error) {
	if e == nil {
		return false, "", nil
	}
	cfg := e.deps.Config.Get()
	if !cfg.AutoSwitchEnabled || !cfg.PreferUltra || !cfg.IsTierEnabled(TierGroupUltra) {
		return false, "", nil
	}
	if !e.autoMu.TryLock() {
		return false, "", nil
	}
	defer e.autoMu.Unlock()

	activeEmail, activePool := e.currentActiveContext()
	if activeEmail == "" {
		return false, "", nil
	}
	activeAgents, activeSubs := 1, 0
	agentBusy := true
	if e.deps.IdleGate != nil {
		gst := e.deps.IdleGate.Status()
		activeAgents = gst.ActiveAgentCount
		activeSubs = gst.ActiveSubagentCount
		agentBusy = gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
	}
	maxCtxTokens := 0
	if (e.deps.IdleGate == nil || agentBusy) && e.deps.QueryMaxContextTokens != nil {
		maxCtxTokens = e.deps.QueryMaxContextTokens()
	}
	actQ, _ := e.deps.Quotas.Get(activeEmail)
	cand, ok := e.FindProactiveUltraCandidate(activeEmail, activePool, actQ, activeAgents, activeSubs, maxCtxTokens)
	if !ok {
		return false, "", nil
	}

	if e.deps.HotSwapLS == nil {
		if err := e.waitAutoIdleIfBusy(ctx, "prefer_ultra_upgrade"); err != nil {
			return false, "", err
		}
	} else if !e.canUsePerStepProxy(ctx) {
		if err := e.waitLiveRPCTurnBoundary(ctx, "prefer_ultra_upgrade", false); err != nil {
			return false, "", err
		}
	}

	e.switchMu.Lock()
	defer e.switchMu.Unlock()

	curActive, curPool := e.currentActiveContext()
	if curActive == "" {
		return false, "", nil
	}
	curQ, _ := e.deps.Quotas.Get(curActive)
	cand2, ok2 := e.FindProactiveUltraCandidate(curActive, curPool, curQ, activeAgents, activeSubs, maxCtxTokens)
	if !ok2 {
		return false, curActive, nil
	}
	_ = cand
	cred, prepErr := e.prepareCredential(ctx, cand2.Email)
	if prepErr != nil {
		return false, "", prepErr
	}
	res, swErr := e.executePreparedSwitchLocked(ctx, curActive, cred, "auto", "prefer_ultra_upgrade")
	if swErr != nil {
		return false, "", swErr
	}
	return true, res.ToEmail, nil
}

// ReconcilePinnedAccount detects when a stale in-memory token refresh callback (AuthClient.onTokenRefreshed)
// inside language_server.exe reverts GetUserStatus back to an earlier account while WinCred still holds pinnedEmail,
// healing the in-memory session back to pinnedEmail via HotSwapLS without triggering a redundant switch.
func (e *Engine) ReconcilePinnedAccount(ctx context.Context, liveRAMEmail string) bool {
	live := strings.ToLower(strings.TrimSpace(liveRAMEmail))
	if live == "" || e.deps.Store == nil || e.deps.HotSwapLS == nil {
		return false
	}
	if e.deps.ReadStoredEmail == nil && e.deps.ReadStoredAccessToken == nil {
		return false
	}
	e.stateMu.RLock()
	pinned := e.pinnedEmail
	pinnedBySw := e.pinnedBySwitcher
	curState := e.state
	deferredWinCred := e.pendingWinCredCommit
	e.stateMu.RUnlock()
	if curState == StateSwitching || deferredWinCred {
		return false
	}
	if pinned == "" {
		initPin := live
		if e.deps.ReadStoredEmail != nil {
			if se := strings.ToLower(strings.TrimSpace(e.deps.ReadStoredEmail())); se != "" {
				initPin = se
			}
		}
		e.stateMu.Lock()
		if e.pinnedEmail == "" {
			e.pinnedEmail = initPin
			pinned = initPin
		} else {
			pinned = e.pinnedEmail
		}
		e.stateMu.Unlock()
		if strings.EqualFold(pinned, live) {
			return false
		}
	}
	if strings.EqualFold(pinned, live) {
		return false
	}

	cred, err := e.deps.Store.GetAccountCredential(pinned)
	pinnedTierDisabled := e.deps.Config != nil && e.deps.Config.Get().AutoSwitchEnabled && !e.deps.Config.Get().IsTierEnabled(e.resolveAccountTier(pinned))
	if err != nil || strings.TrimSpace(cred.AccessToken) == "" || strings.EqualFold(cred.Status, "off") || pinnedTierDisabled {
		if (err == nil && strings.EqualFold(cred.Status, "off")) || pinnedTierDisabled {
			e.stateMu.Lock()
			if strings.EqualFold(e.pinnedEmail, pinned) {
				e.pinnedEmail = ""
				e.pinnedBySwitcher = false
			}
			e.stateMu.Unlock()
		}
		return false
	}

	if e.deps.ReadStoredEmail != nil {
		storedEmail := strings.ToLower(strings.TrimSpace(e.deps.ReadStoredEmail()))
		if storedEmail == "" {
			return false
		}
		if !strings.EqualFold(storedEmail, pinned) {
			writerID := ""
			if e.deps.ReadStoredWriterID != nil {
				writerID = strings.TrimSpace(e.deps.ReadStoredWriterID())
			}
			// If pinnedEmail was explicitly set by AGY Auto Switcher ("agy-purego-*") and WinCred was overwritten by
			// a foreign writer_id (e.g. language_server.exe's stale onTokenRefreshed callback), DO NOT surrender pinnedEmail!
			isForeignHijack := pinnedBySw && writerID != "" && !strings.HasPrefix(writerID, "agy-purego-")
			if !isForeignHijack {
				e.stateMu.Lock()
				e.pinnedEmail = storedEmail
				e.pinnedBySwitcher = false
				e.stateMu.Unlock()
				return false
			}
		}
	} else if e.deps.ReadStoredAccessToken != nil {
		storedTok := strings.TrimSpace(e.deps.ReadStoredAccessToken())
		if storedTok == "" {
			return false
		}
		if storedTok != strings.TrimSpace(cred.AccessToken) {
			e.stateMu.Lock()
			e.pinnedEmail = live
			e.stateMu.Unlock()
			return false
		}
	}

	// Serialize against any concurrent SwitchManual / TriggerAutoSwitch / Evacuate holding switchMu (especially while
	// prepareCredential is refreshing OAuth tokens before e.state enters StateSwitching).
	if !e.switchMu.TryLock() {
		return false
	}
	defer e.switchMu.Unlock()

	e.stateMu.RLock()
	curPinned := e.pinnedEmail
	curStateNow := e.state
	e.stateMu.RUnlock()
	if curStateNow == StateSwitching || curStateNow == StateWaitingIdle || !strings.EqualFold(curPinned, pinned) {
		return false
	}

	// Never heal RAM drift mid-turn while a live agent/subagent turn, SQLite fallback turn, or CCPA SSE stream is active
	// (otherwise HotSwapLS / PreSwapLogoutLS triggers onAuthSessionReplaced -> CancelAllActive() and kills active chats).
	if e.isBusyForWinCredCommit() {
		return false
	}

	// ReconcilePinnedAccount only runs once idle after a rogue stale goroutine hijacked live RAM away from pinnedEmail;
	// invoke PreSwapLogoutLS here to terminate that rogue goroutine before re-pinning WinCred and RAM.
	if e.deps.PreSwapLogoutLS != nil {
		e.deps.PreSwapLogoutLS(ctx)
	}
	e.syncOnboardingState(pinned, false)
	if e.deps.WriteCredentials != nil {
		_ = e.deps.WriteCredentials(cred)
	}
	hCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	em, ok, _ := e.deps.HotSwapLS(hCtx, pinned)
	cancel()
	if ok && strings.EqualFold(strings.TrimSpace(em), pinned) {
		e.syncProxyTargetAndForceRebind(ctx, cred)
		now := time.Now()
		e.logTimeline(now, 0, "RAM_DRIFT_HEAL", fmt.Sprintf("Đã khôi phục phiên RAM bị trôi từ %s về %s", live, pinned))
		e.syncOnboardingState(pinned, true)
		if e.deps.Config.Get().AutoResumeStalled && e.deps.OnHotSwitched != nil {
			e.deps.OnHotSwitched(pinned)
		}
		if e.deps.OnUISync != nil {
			e.deps.OnUISync(pinned)
		}
		return true
	}
	return false
}

// Run starts the Pure-Go background auto-switch monitor and staggered quota poller until ctx is canceled.
func (e *Engine) Run(ctx context.Context) {
	e.deps.Quotas.HydrateFromDisk()
	if e.deps.Store != nil {
		if creds, err := e.deps.Store.ListAccountCredentials(); err == nil {
			if e.deps.Quotas.PruneCredentials(creds) > 0 {
				_ = e.deps.Quotas.SaveToDisk()
			}
			if e.deps.Health != nil {
				e.deps.Health.PruneCredentials(creds)
			}
		}
	}

	// Staggered background quota refresh goroutine
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
		for {
			_, _ = e.RefreshQuotas(ctx, "")
			if e.deps.Config.Get().AutoPrimeTimers {
				_, _ = e.PrimeUntouchedTimers(ctx, false)
			}
			interval := time.Duration(e.deps.Config.Get().PollIntervalSec) * time.Second
			if interval < 30*time.Second {
				interval = 180 * time.Second
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
		}
	}()

	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()

	var lastActiveQuotaPoll time.Time
	var lastActivePollEmail string
	var lastSplitClaudeQuotaPoll time.Time
	var lastSplitClaudePollEmail string
	var lastExpiredBucketCheck time.Time
	var lastLeaseMaintainCheck time.Time
	var lastPreemptCheck time.Time
	var lastUltraCheck time.Time
	var busyDefer BusyDeferralState
	var wasGateBusy bool

	clearDeferredStatusIfIdle := func() {
		e.stateMu.Lock()
		e.deferredWaitMsg = ""
		if e.deferredStatusActive {
			e.deferredStatusActive = false
			if e.state == StateIdle {
				e.statusMsg = "Sẵn sàng tự động luân chuyển"
			}
		}
		e.stateMu.Unlock()
	}

	if initSum := e.effectiveActiveSummary(); initSum != nil && strings.TrimSpace(initSum.Email) != "" {
		e.syncOnboardingState(initSum.Email, true)
		e.stateMu.RLock()
		initDef := e.pendingWinCredCommit
		e.stateMu.RUnlock()
		e.notifyUISync(initSum.Email, initDef)
	}
	_ = e.EnsureCloudCodeProxyBound(ctx)
	if e.deps.DismissOnboarding != nil {
		go RunOnboardingPopupWatcher(ctx)
	}
	if strings.TrimSpace(e.deps.LogDriftPath) != "" {
		go e.runLogEndpointDriftSentinel(ctx, e.deps.LogDriftPath)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-e.quotaNotifyCh:
		case <-ticker.C:
		}
		if true {
			if time.Since(lastExpiredBucketCheck) >= 5*time.Second {
				lastExpiredBucketCheck = time.Now()
				go func() {
					_ = e.RefreshExpiredResetBuckets(ctx)
				}()
			}

			// Never evaluate triggers, evacuations, or RAM drift while an active switch is mid-swap.
			// During WAITING_IDLE, keep active-account onboarding & live Cloud Code 5h/Weekly quota polling fresh
			// while still skipping ReconcilePinnedAccount, evacuations, and auto-switch triggers to avoid double-switches.
			e.stateMu.RLock()
			curEngineState := e.state
			e.stateMu.RUnlock()
			if curEngineState == StateSwitching {
				continue
			}
			_ = e.EnsureCloudCodeProxyBound(ctx)
			e.CommitDeferredWinCredIfSafe(ctx)
			if time.Since(lastLeaseMaintainCheck) >= 12*time.Second {
				lastLeaseMaintainCheck = time.Now()
				e.MaintainWinCredSessionLease(ctx)
			}
			if curEngineState == StateWaitingIdle {
				if wSum := e.effectiveActiveSummary(); wSum != nil && strings.TrimSpace(wSum.Email) != "" {
					e.ensureOnboardingForActiveEmail(wSum.Email)
					e.updateActiveQuotaSummaryIfManaged(wSum)
					agentBusyWait := false
					if e.deps.IdleGate != nil {
						gst := e.deps.IdleGate.Status()
						agentBusyWait = gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
					}
					waitPollInterval := 25 * time.Second
					if agentBusyWait {
						waitPollInterval = 8 * time.Second
					}
					if !strings.EqualFold(lastActivePollEmail, wSum.Email) || time.Since(lastActiveQuotaPoll) >= waitPollInterval {
						lastActivePollEmail = wSum.Email
						lastActiveQuotaPoll = time.Now()
						activeEmailCopy := wSum.Email
						go func() {
							qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
							defer cancelQ()
							_, _ = e.RefreshQuotas(qCtx, activeEmailCopy)
						}()
					}
				}
				continue
			}

			// Always guard against stale onTokenRefreshed RAM/WinCred hijacks and keep onboarding state synced 24/7,
			// even during post-switch cooldowns or when AutoSwitchEnabled is toggled off!
			sum := e.effectiveActiveSummary()
			if sum != nil && strings.TrimSpace(sum.Email) != "" {
				if e.ReconcilePinnedAccount(ctx, sum.Email) {
					continue
				}
				e.ensureOnboardingForActiveEmail(sum.Email)
				e.stateMu.RLock()
				isDefSum := e.pendingWinCredCommit && strings.EqualFold(e.proxyActiveEmail, sum.Email)
				e.stateMu.RUnlock()
				if !isDefSum {
					e.updateActiveQuotaSummaryIfManaged(sum)
				}

				// If the currently running IDE account has been turned OFF ("status": "off"), evacuate immediately!
				if e.deps.Store != nil {
					if actCred, cErr := e.deps.Store.GetAccountCredential(sum.Email); cErr == nil && strings.EqualFold(actCred.Status, "off") {
						offCopy := sum.Email
						go func(em string) {
							evCtx, cancelEv := context.WithTimeout(ctx, 25*time.Minute)
							defer cancelEv()
							_, _, _ = e.EvacuateIfActiveDisabled(evCtx, em)
						}(offCopy)
						continue
					}
				}
				// Active-account tier enforcement while AutoSwitchEnabled is ON:
				// - When FREE tier is ALLOWED (default), active FREE sessions are never forcibly evacuated.
				// - When FREE tier is DISABLED (!curCfg.IsTierEnabled(TierGroupFree)), require 2 consecutive independent Cloud Code
				//   polls confirming FREE (with zero contradiction from live language_server userTier / Claude quota) before evacuating.
				// - When ULTRA / PRO / TRIAL tier is DISABLED while an account of that tier is active, evacuate onto an enabled-tier backup.
				curCfg := e.deps.Config.Get()
				if curCfg.AutoSwitchEnabled {
					emNorm := strings.ToLower(strings.TrimSpace(sum.Email))
					livePaid := ClassifyLivePaidTier(sum.UserTierName, sum.UserTierID)
					actQ, qOK := e.deps.Quotas.Get(emNorm)
					e.stateMu.RLock()
					manualGrace := e.lastSwitchMode == "manual" && !e.lastSwitchedAt.IsZero() && time.Since(e.lastSwitchedAt) < 15*time.Second
					wasPaidInSession := e.observedPaidInSession[emNorm]
					e.stateMu.RUnlock()
					if qOK && !manualGrace && (actQ.TosBlocked || strings.EqualFold(strings.TrimSpace(actQ.Status), "TosRestricted")) {
						tosCopy := sum.Email
						go func(em string) {
							evCtx, cancelEv := context.WithTimeout(ctx, 25*time.Minute)
							defer cancelEv()
							_, _, _ = e.EvacuateIfActiveTosRestricted(evCtx, em)
						}(tosCopy)
						continue
					}
					if livePaid != "" {
						e.stateMu.Lock()
						e.observedPaidInSession[emNorm] = true
						e.stateMu.Unlock()
					}
					activeTier := e.resolveAccountTier(emNorm)
					if livePaid != "" {
						activeTier = livePaid
					}
					shouldGuardFreeActive := !curCfg.IsTierEnabled(TierGroupFree) || wasPaidInSession
					if shouldGuardFreeActive && !manualGrace && qOK && strings.EqualFold(actQ.Tier, "FREE") && livePaid == "" && !sum.HasClaudeQuota && !actQ.HasClaudeQuota {
						e.stateMu.Lock()
						curSeq := e.switchSeq
						confirmed := e.freeConfirmedReady[emNorm]
						inFlight := e.freeConfirmInFlight[emNorm] == curSeq
						if confirmed {
							delete(e.freeConfirmedReady, emNorm)
							delete(e.freeConfirmInFlight, emNorm)
						} else if !inFlight {
							e.freeConfirmInFlight[emNorm] = curSeq
						}
						e.stateMu.Unlock()

						if confirmed {
							freeCopy := sum.Email
							go func(em string) {
								evCtx, cancelEv := context.WithTimeout(ctx, 25*time.Minute)
								defer cancelEv()
								_, _, _ = e.EvacuateIfActiveDowngraded(evCtx, em)
							}(freeCopy)
							continue
						}
						if !inFlight {
							lastActivePollEmail = sum.Email
							lastActiveQuotaPoll = time.Now()
							go func(targetEm string, seqSnap uint64) {
								qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
								n, rErr := e.RefreshQuotas(qCtx, targetEm)
								cancelQ()
								isStillFree := false
								if (rErr == nil && n > 0) || errors.Is(rErr, ErrQuotaForbidden) {
									if qAfter, okAfter := e.deps.Quotas.Get(targetEm); okAfter && strings.EqualFold(qAfter.Tier, "FREE") && !qAfter.HasClaudeQuota {
										isStillFree = true
									}
								}
								e.stateMu.Lock()
								if e.switchSeq == seqSnap {
									if e.freeConfirmInFlight[targetEm] == seqSnap {
										delete(e.freeConfirmInFlight, targetEm)
									}
									if isStillFree {
										e.freeConfirmedReady[targetEm] = true
									} else {
										delete(e.freeConfirmedReady, targetEm)
									}
								}
								e.stateMu.Unlock()
							}(emNorm, curSeq)
						}
					} else {
						if emNorm != "" {
							e.stateMu.Lock()
							delete(e.freeConfirmedReady, emNorm)
							e.stateMu.Unlock()
						}
						if !manualGrace && CanonicalTierGroup(activeTier) != TierGroupFree && !e.isEffectiveTierAllowedForActive(activeTier, sum.ActiveModelPool, curCfg) {
							go func() {
								evCtx, cancelEv := context.WithTimeout(ctx, 25*time.Minute)
								defer cancelEv()
								_, _, _ = e.EvacuateIfActiveTierDisabled(evCtx)
							}()
							continue
						}
					}
				}
			}

			cfg := e.deps.Config.Get()
			if sum == nil || strings.TrimSpace(sum.Email) == "" {
				continue
			}

			quotaStalled := false
			activeAgents := 1
			activeSubs := 0
			activeStepCount := 0
			var activeRanPIDs []uint32
			turnSource := ""
			agentBusy := false
			gateBusy := false
			if e.deps.IdleGate != nil {
				gst := e.deps.IdleGate.Status()
				quotaStalled = e.isEffectiveQuotaStalled(gst)
				if quotaStalled && e.absorbBypassedProxyQuotaStall(ctx, gst) {
					gst = e.deps.IdleGate.Status()
					quotaStalled = e.isEffectiveQuotaStalled(gst)
				}
				activeAgents = gst.ActiveAgentCount
				activeSubs = gst.ActiveSubagentCount
				activeStepCount = gst.ActiveStepCount
				activeRanPIDs = gst.ActiveRanPIDs
				turnSource = gst.TurnSource
				agentBusy = gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
				gateBusy = agentBusy || len(activeRanPIDs) > 0 || (gst.Enabled && (gst.Busy || gst.GateLocked) && !quotaStalled)
			}
			inFlightSteps := e.inFlightProxyStepCount()
			if inFlightSteps > 0 {
				agentBusy = true
				gateBusy = true
			}
			cadence := ComputeConcurrencyRefreshCadence(activeAgents, activeSubs, inFlightSteps)
			justFinishedTurn := wasGateBusy && !gateBusy
			wasGateBusy = gateBusy

			didSyncQuotaRefresh := false
			// Immediately refresh active account's Cloud Code 5h + Weekly buckets on the very first tick after an active
			// turn finishes so <10% post-turn quota triggers an auto-switch in <1.5s instead of waiting 25s.
			if justFinishedTurn && !quotaStalled && time.Since(lastActiveQuotaPoll) >= cadence.DoneStepMinInterval {
				lastActivePollEmail = sum.Email
				lastActiveQuotaPoll = time.Now()
				qCtx, cancelQ := context.WithTimeout(ctx, 4*time.Second)
				_, _ = e.RefreshQuotas(qCtx, sum.Email)
				cancelQ()
				didSyncQuotaRefresh = true
			}

			// Poll Cloud Code Weekly + 5h buckets for the active account at a concurrency-scaled interval when agents/subagents
			// are actively burning tokens (2.4s for 1 agent down to 600ms for >=5 concurrent agents/subagents; 25s when idle).
			activePollInterval := 25 * time.Second
			if agentBusy {
				activePollInterval = cadence.ActivePollInterval
			}
			preQ, hasPreQ := e.deps.Quotas.Get(sum.Email)
			hasHydratedBuckets := hasPreQ && !preQ.FromLiveSummaryOnly && (preQ.ProjectID != "" || preQ.WeeklyReset != "" || preQ.FiveHourReset != "" || preQ.ClaudeWeeklyReset != "" || preQ.ClaudeFiveHourReset != "")
			if !hasHydratedBuckets && activePollInterval > 5*time.Second {
				activePollInterval = 5 * time.Second
			}
			if !strings.EqualFold(lastActivePollEmail, sum.Email) || time.Since(lastActiveQuotaPoll) >= activePollInterval {
				lastActivePollEmail = sum.Email
				lastActiveQuotaPoll = time.Now()
				activeEmailCopy := sum.Email
				if !hasHydratedBuckets && !quotaStalled && cfg.WeeklyQuotaThreshold > 0 {
					qCtx, cancelQ := context.WithTimeout(ctx, 5*time.Second)
					_, _ = e.RefreshQuotas(qCtx, activeEmailCopy)
					cancelQ()
					didSyncQuotaRefresh = true
				} else {
					go func() {
						qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
						defer cancelQ()
						_, _ = e.RefreshQuotas(qCtx, activeEmailCopy)
					}()
				}
			}

			// In split mode, also poll the dedicated parallel Claude·GPT slot account at the same concurrency-scaled
			// cadence whenever Claude traffic is active so ProactiveRotateSplitClaudeSlotIfNeeded observes sub-second burn.
			if cfg.QuotaPoolMode == PoolModeSplit {
				_, clRecentPoll := e.RecentPoolActivity(poolActivityWindow)
				_, pStatsPoll := e.proxyTelemetrySnapshot()
				clSlotEmail := strings.ToLower(strings.TrimSpace(pStatsPoll.ClaudeTargetEmail))
				if clRecentPoll && clSlotEmail != "" && !strings.EqualFold(clSlotEmail, sum.Email) {
					clPollInterval := 25 * time.Second
					if agentBusy {
						clPollInterval = cadence.ActivePollInterval
					}
					if !strings.EqualFold(lastSplitClaudePollEmail, clSlotEmail) || time.Since(lastSplitClaudeQuotaPoll) >= clPollInterval {
						lastSplitClaudePollEmail = clSlotEmail
						lastSplitClaudeQuotaPoll = time.Now()
						clCopy := clSlotEmail
						go func() {
							qCtx, cancelQ := context.WithTimeout(ctx, 10*time.Second)
							defer cancelQ()
							_, _ = e.RefreshQuotas(qCtx, clCopy)
						}()
					}
				}
			}

			// Re-sample IdleGate if a synchronous RefreshQuotas network round-trip ran above so a new turn started
			// during those 1-5s is immediately protected instead of reading a pre-RefreshQuotas gateBusy=false snapshot.
			if didSyncQuotaRefresh && e.deps.IdleGate != nil {
				e.deps.IdleGate.EvaluateOnce()
				gst := e.deps.IdleGate.Status()
				quotaStalled = e.isEffectiveQuotaStalled(gst)
				activeAgents = gst.ActiveAgentCount
				activeSubs = gst.ActiveSubagentCount
				activeStepCount = gst.ActiveStepCount
				activeRanPIDs = gst.ActiveRanPIDs
				turnSource = gst.TurnSource
				agentBusy = gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
				gateBusy = agentBusy || len(activeRanPIDs) > 0 || (gst.Enabled && (gst.Busy || gst.GateLocked) && !quotaStalled)
				wasGateBusy = gateBusy
			}

			if !cfg.AutoSwitchEnabled {
				clearDeferredStatusIfIdle()
				continue
			}

			if cfg.QuotaPoolMode == PoolModeSplit {
				pCtx, cancelP := context.WithTimeout(ctx, 8*time.Second)
				_, _ = e.ProactiveRotateSplitClaudeSlotIfNeeded(pCtx)
				cancelP()
			}

			e.stateMu.RLock()
			lastSw := e.lastSwitchedAt
			e.stateMu.RUnlock()
			switchCooldown := 30 * time.Second
			if gateBusy || quotaStalled {
				if e.canUsePerStepProxy(ctx) {
					switchCooldown = cadence.ProxySwitchCooldown
				} else {
					switchCooldown = 12 * time.Second
				}
			}
			if !lastSw.IsZero() && time.Since(lastSw) < switchCooldown {
				continue
			}

			maxCtxTokens := 0
			if (e.deps.IdleGate == nil || agentBusy) && e.deps.QueryMaxContextTokens != nil {
				maxCtxTokens = e.deps.QueryMaxContextTokens()
			}
			accQuota, hasQuota := e.deps.Quotas.Get(sum.Email)
			_, reason := e.EvaluateAutoSwitchTriggerLive(sum, accQuota, hasQuota, cfg, quotaStalled, activeAgents, activeSubs, maxCtxTokens)
			gemRecent, _ := e.RecentPoolActivity(poolActivityWindow)
			splitGate := SplitPrimaryTriggerAllowed(cfg.QuotaPoolMode, gemRecent, false)
			if reason != "" && !SplitPrimaryTriggerAllowed(cfg.QuotaPoolMode, gemRecent, quotaStalled) {
				hasPosGemBackup := e.hasPositiveQuotaModelCompatibleBackup(sum.Email, cfg, PoolModeGemini, "")
				if !SplitPrimaryZeroLockoutTriggerAllowed(cfg.QuotaPoolMode, gemRecent, quotaStalled, gateBusy, sum.ActiveModelPool, accQuota, hasQuota, hasPosGemBackup) {
					// Split mode with no recent Gemini steps and non-zero (or unrescuable) Gemini quota: keep manual selection intact.
					reason = ""
				}
			}
			if reason == "" && e.deps.Health != nil {
				if th, okH := e.deps.Health.Snapshot()[strings.ToLower(strings.TrimSpace(sum.Email))]; okH && strings.EqualFold(th.Status, "revoked") {
					reason = "token_revoked_auto_rescue"
				}
			}
			if reason != "" {
				if gateBusy && !quotaStalled && !e.canUsePerStepProxy(ctx) && reason != "token_revoked_auto_rescue" {
					liveFrac := activeBusySignatureFraction(sum, accQuota, hasQuota, cfg)
					sig := ComputeBusyActivitySignature(activeAgents, activeSubs, activeRanPIDs, maxCtxTokens, liveFrac)
					if activeStepCount > 0 {
						sig = fmt.Sprintf("%s:%d", sig, activeStepCount)
					}
					rawStall := AdvanceBusyDeferralWindow(time.Now(), sum.Email, sig, &busyDefer)
					stallElapsed := EffectiveBusyStallElapsed(rawStall, turnSource, activeAgents, activeSubs)
					if ShouldDeferProactiveAutoSwitchWhileBusy(sum, accQuota, hasQuota, cfg, quotaStalled, gateBusy, activeAgents, activeSubs, maxCtxTokens, stallElapsed) {
						waitMsg := fmt.Sprintf("⏳ Đã chạm ngưỡng (%s) — đang chờ lượt Agent hoàn tất để chuyển không ngắt chat...", reason)
						e.stateMu.Lock()
						e.deferredWaitMsg = waitMsg
						e.deferredStatusActive = true
						if e.state == StateIdle {
							e.statusMsg = waitMsg
						}
						e.stateMu.Unlock()
						continue
					}
				}
				clearDeferredStatusIfIdle()
				busyDefer = BusyDeferralState{}
				go func(r string) {
					swCtx, cancelSw := context.WithTimeout(ctx, 25*time.Minute)
					defer cancelSw()
					_, _ = e.TriggerAutoSwitch(swCtx, r)
				}(reason)
				continue
			}
			clearDeferredStatusIfIdle()
			busyDefer = BusyDeferralState{}

			if !gateBusy && splitGate && cfg.PreferUltra && time.Since(lastUltraCheck) >= 12*time.Second {
				lastUltraCheck = time.Now()
				if _, okUltra := e.FindProactiveUltraCandidate(sum.Email, sum.ActiveModelPool, accQuota, activeAgents, activeSubs, maxCtxTokens); okUltra {
					go func() {
						uCtx, cancelU := context.WithTimeout(ctx, 25*time.Minute)
						defer cancelU()
						_, _, _ = e.PromoteToUltraIfPreferred(uCtx)
					}()
					continue
				}
			}

			if !gateBusy && splitGate && (lastSw.IsZero() || time.Since(lastSw) >= 5*time.Minute) && time.Since(lastPreemptCheck) >= 3*time.Minute {
				lastPreemptCheck = time.Now()
				if rescueCand, ok := e.FindProactiveLastMileRescueCandidate(sum.Email, sum.ActiveModelPool, accQuota, time.Now().UTC()); ok {
					rescueReason := fmt.Sprintf("cứu hộ quota sắp reset tuần (<6h) trên %s", rescueCand.Email)
					go func(r string) {
						swCtx, cancelSw := context.WithTimeout(ctx, 25*time.Minute)
						defer cancelSw()
						_, _ = e.TriggerAutoSwitch(swCtx, r)
					}(rescueReason)
				}
			}
		}
	}
}

// VerifyAndHydrateImportedAccount checks live subscription tier and quota during batch token import,
// filtering out FREE/403 accounts when proOnly is enabled and hydrating QuotaStore immediately for kept accounts.
func (e *Engine) VerifyAndHydrateImportedAccount(ctx context.Context, acc oauthflow.AuthorizedAccount, proOnly bool) (bool, string, error) {
	if e == nil || e.deps.Quotas == nil {
		return true, acc.Tier, nil
	}
	qCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
	defer cancel()

	q, qErr := e.deps.Quotas.FetchAccountQuotaNoSave(qCtx, vault.StoredCredential{
		Email:        acc.Email,
		AccessToken:  acc.AccessToken,
		RefreshToken: acc.RefreshToken,
		Expiry:       acc.Expiry,
	}, e.deps.Refresher)

	if proOnly {
		if qErr != nil || q.IsForbidden {
			e.deps.Quotas.Delete(acc.Email)
			return false, "403 Không hỗ trợ AI Pro — đã bỏ qua", nil
		}
		if q.Tier != "PRO" && q.Tier != "ULTRA" {
			e.deps.Quotas.Delete(acc.Email)
			return false, "Gói " + q.Tier + " — đã tự động bỏ qua", nil
		}
		if e.deps.Config != nil && !e.deps.Config.Get().IsTierEnabled(q.Tier) {
			e.deps.Quotas.Delete(acc.Email)
			return false, "Gói " + CanonicalTierGroup(q.Tier) + " đang TẮT — đã tự động bỏ qua", nil
		}
	} else {
		hasResolvedTier := (qErr == nil || errors.Is(qErr, ErrQuotaForbidden)) && strings.TrimSpace(q.Tier) != ""
		if hasResolvedTier && e.deps.Config != nil && !e.deps.Config.Get().IsTierEnabled(q.Tier) {
			e.deps.Quotas.Delete(acc.Email)
			return false, "Gói " + CanonicalTierGroup(q.Tier) + " đang TẮT — đã tự động bỏ qua", nil
		}
		if errors.Is(qErr, ErrQuotaForbidden) {
			if q.Status == "VerifyRequired" {
				e.deps.Quotas.Set(q)
				_ = e.deps.Quotas.SaveToDisk()
				return true, q.Tier, nil
			}
			e.deps.Quotas.Delete(acc.Email)
			return false, "403 Không có quyền truy cập Cloud Code — đã tự động bỏ qua", nil
		}
	}

	if qErr == nil {
		e.deps.Quotas.Set(q)
		_ = e.deps.Quotas.SaveToDisk()
		if isEligibleForWeeklyPrime(q) {
			e.TriggerAutoPrimeAsync()
		}
		return true, q.Tier, nil
	}
	return true, acc.Tier, nil
}

func (e *Engine) syncOnboardingState(email string, triggerUIA bool) {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	if strings.TrimSpace(e.deps.AppStoragePath) != "" {
		_, _ = SyncAppStorageOnboardingEmail(e.deps.AppStoragePath, em)
	}
	e.stateMu.Lock()
	e.lastOnboardingEmail = em
	e.stateMu.Unlock()

	if triggerUIA {
		SignalOnboardingBurst()
	}
	if triggerUIA && e.deps.DismissOnboarding != nil {
		dismissFn := e.deps.DismissOnboarding
		go func() {
			dCtx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
			defer cancel()
			_, _ = dismissFn(dCtx)
		}()
	}
}

func (e *Engine) ensureOnboardingForActiveEmail(email string) {
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	e.stateMu.RLock()
	prev := e.lastOnboardingEmail
	e.stateMu.RUnlock()
	if prev == em {
		return
	}
	e.syncOnboardingState(em, true)
	e.stateMu.RLock()
	def := e.pendingWinCredCommit && strings.EqualFold(e.proxyActiveEmail, em)
	e.stateMu.RUnlock()
	e.notifyUISync(em, def)
}

type proxyBreadcrumbJSON struct {
	Email     string    `json:"email"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (e *Engine) saveProxyBreadcrumb(email string) {
	if e == nil || strings.TrimSpace(e.deps.ProxyStatePath) == "" {
		return
	}
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(e.deps.ProxyStatePath), 0o700)
	raw, err := json.Marshal(proxyBreadcrumbJSON{Email: em, UpdatedAt: time.Now().UTC()})
	if err == nil {
		_ = os.WriteFile(e.deps.ProxyStatePath, raw, 0o600)
	}
}

func (e *Engine) clearProxyBreadcrumb() {
	if e == nil || strings.TrimSpace(e.deps.ProxyStatePath) == "" {
		return
	}
	_ = os.Remove(e.deps.ProxyStatePath)
}

func (e *Engine) restoreProxyBreadcrumb() {
	if e == nil || strings.TrimSpace(e.deps.ProxyStatePath) == "" {
		return
	}
	raw, err := os.ReadFile(e.deps.ProxyStatePath)
	if err != nil {
		return
	}
	var parsed proxyBreadcrumbJSON
	if json.Unmarshal(raw, &parsed) != nil {
		return
	}
	em := strings.ToLower(strings.TrimSpace(parsed.Email))
	if em == "" || (!parsed.UpdatedAt.IsZero() && time.Since(parsed.UpdatedAt) > 6*time.Hour) {
		_ = os.Remove(e.deps.ProxyStatePath)
		return
	}
	if e.deps.Store != nil {
		if cred, cErr := e.deps.Store.GetAccountCredential(em); cErr != nil || strings.EqualFold(cred.Status, "off") {
			_ = os.Remove(e.deps.ProxyStatePath)
			return
		}
	}
	e.stateMu.Lock()
	e.proxyActiveEmail = em
	e.pinnedEmail = em
	e.pinnedBySwitcher = true
	e.pendingWinCredCommit = true
	e.stateMu.Unlock()
}

func (e *Engine) notifyUISync(email string, proxyOverride bool) {
	if e == nil {
		return
	}
	if e.deps.OnUISyncWithOverride != nil {
		e.deps.OnUISyncWithOverride(email, proxyOverride)
	} else if e.deps.OnUISync != nil {
		e.deps.OnUISync(email)
	}
	e.SchedulePostUISyncProxyRelock()
}

// SchedulePostUISyncProxyRelock fires two targeted catalog-safe proxy rebinds covering the Electron workbench's
// immediate /api/ui-sync/wait wake refresh (~0-180ms) and its +750ms follow-up status refresh without spamming
// SetCloudCodeURLRPC across steady-state operation or active HotSwapLS commits.
func (e *Engine) SchedulePostUISyncProxyRelock() {
	if e == nil {
		return
	}
	e.proxyMu.Lock()
	hasProxy := e.cloudCodeProxy != nil && e.proxyEndpointURL != ""
	e.proxyMu.Unlock()
	if !hasProxy {
		return
	}
	seq := e.uiSyncRelockSeq.Add(1)
	go func(mySeq uint64) {
		prev := time.Duration(0)
		for _, d := range []time.Duration{
			180 * time.Millisecond,
			860 * time.Millisecond,
		} {
			time.Sleep(d - prev)
			prev = d
			if e.uiSyncRelockSeq.Load() != mySeq {
				return
			}
			if e.hotSwapInFlight.Load() {
				continue
			}
			e.stateMu.RLock()
			switching := e.state == StateSwitching
			e.stateMu.RUnlock()
			if switching {
				continue
			}
			rbCtx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
			e.RebindCloudCodeProxyWhenStepIdle(rbCtx)
			cancel()
		}
	}(seq)
}

// DefaultLanguageServerLogPath returns %APPDATA%\Antigravity\logs\language_server.log.
func DefaultLanguageServerLogPath() string {
	appData := strings.TrimSpace(os.Getenv("APPDATA"))
	if appData == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			appData = filepath.Join(home, "AppData", "Roaming")
		}
	}
	if appData == "" {
		return ""
	}
	return filepath.Join(appData, "Antigravity", "logs", "language_server.log")
}

// RequestUrgentProxyRelock coalesces burst auth-check / drift signals over a 40ms window and executes a catalog-safe
// proxy endpoint re-lock so workbench /GetAuthStatus resets are healed in <50ms without spamming SetCloudCodeURLRPC.
func (e *Engine) RequestUrgentProxyRelock() {
	if e == nil {
		return
	}
	e.proxyMu.Lock()
	hasProxy := e.cloudCodeProxy != nil && e.proxyEndpointURL != ""
	e.proxyMu.Unlock()
	if !hasProxy {
		return
	}
	if !e.urgentRelockPending.CompareAndSwap(false, true) {
		return
	}
	go func() {
		time.Sleep(40 * time.Millisecond)
		e.urgentRelockPending.Store(false)
		if e.hotSwapInFlight.Load() {
			return
		}
		e.stateMu.RLock()
		switching := e.state == StateSwitching
		e.stateMu.RUnlock()
		if switching {
			return
		}
		rbCtx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
		e.RebindCloudCodeProxyWhenStepIdle(rbCtx)
		cancel()
	}()
}

// handleProxyLoadCodeAssistDone defeats silent periodic authStatusCache (~5-6m :16) UpdateEndpointURL() resets in <100ms.
// Inside language_server.exe, ValidateAndOnboardAccount sends /v1internal:loadCodeAssist through ccpaproxy and <2ms after
// the response returns calls AntigravityHubAuthProvider.UpdateEndpointURL() to reset endpointURL back to Google default
// without writing a log line. A 1-token cold-cache rebuild permit (5s TTL) plus a 2.5s anti-oscillation floor guarantees
// SetCloudCodeURL's own cache rebuild never self-cascades into a loop.
func (e *Engine) handleProxyLoadCodeAssistDone(statusCode int) {
	if e == nil || statusCode <= 0 || e.hotSwapInFlight.Load() {
		return
	}
	e.proxyMu.Lock()
	hasProxy := e.cloudCodeProxy != nil && e.proxyEndpointURL != ""
	e.proxyMu.Unlock()
	if !hasProxy {
		return
	}
	e.stateMu.RLock()
	switching := e.state == StateSwitching
	e.stateMu.RUnlock()
	if switching {
		return
	}

	nowNano := time.Now().UnixNano()
	if nowNano <= e.rebindLoadCAPermitUntilNano.Load() {
		if e.rebindLoadCAPermits.Swap(0) > 0 {
			return
		}
	}
	if lastAuto := e.lastPostLoadCARelockNano.Load(); lastAuto > 0 && nowNano-lastAuto < int64(2500*time.Millisecond) {
		return
	}
	if !e.postLoadCARelockPending.CompareAndSwap(false, true) {
		return
	}
	go func(triggerNano int64) {
		time.Sleep(75 * time.Millisecond)
		e.postLoadCARelockPending.Store(false)
		if e.hotSwapInFlight.Load() {
			return
		}
		e.stateMu.RLock()
		isSwitching := e.state == StateSwitching
		e.stateMu.RUnlock()
		if isSwitching {
			return
		}
		// Skip if another explicit or urgent SetCloudCodeURL rebind already executed after this :loadCodeAssist finished.
		if e.lastProxyBindUnixNano.Load() >= triggerNano {
			return
		}
		curNano := time.Now().UnixNano()
		if lastAuto := e.lastPostLoadCARelockNano.Load(); lastAuto > 0 && curNano-lastAuto < int64(2500*time.Millisecond) {
			return
		}
		e.lastPostLoadCARelockNano.Store(curNano)
		rbCtx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
		e.RebindCloudCodeProxyWhenStepIdle(rbCtx)
		cancel()
	}(nowNano)
}

// CheckLogEndpointDriftOnce tails newly appended bytes of logPath (anchoring at current EOF on first call, with 0 RPCs
// when healthy) and triggers RequestUrgentProxyRelock whenever a direct upstream Cloud Code PA URL or empty-scheme
// Post "/v1internal:..." error is logged while the local per-step proxy is active.
func (e *Engine) CheckLogEndpointDriftOnce(logPath string) bool {
	if e == nil {
		return false
	}
	cleanPath := strings.TrimSpace(logPath)
	if cleanPath == "" {
		return false
	}
	e.proxyMu.Lock()
	hasProxy := e.cloudCodeProxy != nil && e.proxyEndpointURL != ""
	e.proxyMu.Unlock()
	if !hasProxy {
		return false
	}
	st, err := os.Stat(cleanPath)
	if err != nil || st.IsDir() {
		return false
	}
	curSize := st.Size()

	e.logDriftMu.Lock()
	if e.logDriftOffsets == nil {
		e.logDriftOffsets = make(map[string]int64)
	}
	prevOff, seen := e.logDriftOffsets[cleanPath]
	if !seen {
		e.logDriftOffsets[cleanPath] = curSize
		e.logDriftMu.Unlock()
		return false
	}
	if curSize < prevOff {
		prevOff = 0
	}
	if curSize == prevOff {
		e.logDriftMu.Unlock()
		return false
	}
	const maxRead = 256 * 1024
	readFrom := prevOff
	if curSize-readFrom > maxRead {
		readFrom = curSize - maxRead
	}
	readLen := curSize - readFrom
	e.logDriftOffsets[cleanPath] = curSize
	e.logDriftMu.Unlock()

	f, err := os.Open(cleanPath)
	if err != nil {
		return false
	}
	buf := make([]byte, readLen)
	n, _ := f.ReadAt(buf, readFrom)
	_ = f.Close()
	if n <= 0 || e.hotSwapInFlight.Load() {
		return false
	}
	chunk := string(buf[:n])
	drifted := strings.Contains(chunk, "URL: https://daily-cloudcode-pa.googleapis.com/") ||
		strings.Contains(chunk, "URL: https://cloudcode-pa.googleapis.com/") ||
		(strings.Contains(chunk, `Post "/v1internal:`) && strings.Contains(chunk, `unsupported protocol scheme ""`)) ||
		strings.Contains(chunk, `Post "/v1internal:loadCodeAssist": unsupported protocol scheme ""`)
	if !drifted {
		return false
	}
	e.RequestUrgentProxyRelock()
	return true
}

func (e *Engine) runLogEndpointDriftSentinel(ctx context.Context, logPath string) {
	_ = e.CheckLogEndpointDriftOnce(logPath)
	tk := time.NewTicker(500 * time.Millisecond)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
			_ = e.CheckLogEndpointDriftOnce(logPath)
		}
	}
}

func (e *Engine) absorbBypassedProxyQuotaStall(ctx context.Context, gst idlegate.GateStatus) bool {
	if e == nil || !gst.QuotaStalled || e.deps.IdleGate == nil || e.deps.Quotas == nil {
		return false
	}
	e.stateMu.RLock()
	pending := e.pendingWinCredCommit
	proxyEm := strings.ToLower(strings.TrimSpace(e.proxyActiveEmail))
	e.stateMu.RUnlock()
	if !pending || proxyEm == "" || !e.canUsePerStepProxy(ctx) {
		return false
	}
	q, ok := e.deps.Quotas.Get(proxyEm)
	if !ok || q.FromLiveSummaryOnly || q.IsForbidden || q.TosBlocked {
		return false
	}
	if q.FiveHourFraction <= 0.30 || q.WeeklyFraction <= 0.15 {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return false
	}
	lastProxyAct := p.LastActivityAt()
	if !gst.QuotaStalledAt.IsZero() && !lastProxyAct.IsZero() && lastProxyAct.After(gst.QuotaStalledAt) {
		return false
	}
	rbCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	_ = e.RebindCloudCodeProxyWhenStepIdle(rbCtx)
	cancel()
	handledAt := gst.QuotaStalledAt
	if handledAt.IsZero() {
		handledAt = time.Now()
	}
	e.deps.IdleGate.MarkQuotaStallHandled(handledAt)
	return true
}

func (e *Engine) resolveAccountProjectID(ctx context.Context, cred vault.StoredCredential) string {
	em := strings.ToLower(strings.TrimSpace(cred.Email))
	if p := strings.TrimSpace(cred.ProjectID); p != "" {
		return p
	}
	if e.deps.Quotas != nil && em != "" {
		if q, ok := e.deps.Quotas.Get(em); ok && strings.TrimSpace(q.ProjectID) != "" {
			return strings.TrimSpace(q.ProjectID)
		}
		// Never block per-step switches on synchronous 5s remote quota fetches inside switchMu; warm asynchronously.
		_ = ctx
		go func(targetEm string) {
			qCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, _ = e.RefreshQuotas(qCtx, targetEm)
		}(em)
	}
	return "aicode-consumers"
}

func (e *Engine) buildProxyTarget(ctx context.Context, cred vault.StoredCredential) ccpaproxy.TargetAccount {
	proj := e.resolveAccountProjectID(ctx, cred)
	em := strings.ToLower(strings.TrimSpace(cred.Email))
	suppressCredits := true
	if e != nil && e.deps.Quotas != nil && em != "" {
		if q, ok := e.deps.Quotas.Get(em); ok {
			minUse := q.AICreditsMinUse
			if minUse <= 0 {
				minUse = 50
			}
			if q.AICreditsAmount >= minUse {
				suppressCredits = false
			}
		}
	}
	return ccpaproxy.TargetAccount{
		Email:             em,
		AccessToken:       strings.TrimSpace(cred.AccessToken),
		RefreshToken:      strings.TrimSpace(cred.RefreshToken),
		ProjectID:         proj,
		Expiry:            cred.Expiry,
		SuppressAICredits: suppressCredits,
	}
}

func (e *Engine) syncProxyTargetForCredential(ctx context.Context, cred vault.StoredCredential) {
	if e == nil {
		return
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p != nil && strings.TrimSpace(cred.Email) != "" {
		p.SetTarget(e.buildProxyTarget(ctx, cred))
	}
}

// CloudCodeProxy returns the attached loopback CCPA proxy instance, if configured.
func (e *Engine) CloudCodeProxy() *ccpaproxy.Proxy {
	if e == nil {
		return nil
	}
	e.proxyMu.Lock()
	defer e.proxyMu.Unlock()
	return e.cloudCodeProxy
}

// IsClaudeRelayActive reports whether the attached CCPA proxy currently chains Anthropic Claude streams
// through a live local BypassQuota Co-op Relay (:18995 / :18991) or the built-in Zero-Quota Engine.
func (e *Engine) IsClaudeRelayActive() bool {
	if e == nil {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	return p != nil && p.IsClaudeRelayActive()
}

// IsGeminiZeroQuotaActive reports whether the built-in Zero-Quota Engine is actively cutting agentic Gemini streams.
func (e *Engine) IsGeminiZeroQuotaActive() bool {
	if e == nil {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	return p != nil && p.IsGeminiZeroQuotaActive()
}

// ActiveClaudeRelayEndpoint returns the active BypassQuota Co-op Relay mount endpoint when live, or "".
func (e *Engine) ActiveClaudeRelayEndpoint() string {
	if e == nil {
		return ""
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return ""
	}
	return p.ActiveClaudeRelayEndpoint()
}

// ProbeActiveClaudeRelayEndpoint performs an immediate uncached loopback /healthz probe and returns
// the live BypassQuota Co-op Relay mount endpoint (e.g. "http://127.0.0.1:18995/cloudcode-pa"), or "" when offline.
func (e *Engine) ProbeActiveClaudeRelayEndpoint() string {
	if e == nil {
		return ""
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return ""
	}
	return p.ProbeActiveClaudeRelayEndpoint()
}

// AttachNewCloudCodeProxy creates and attaches a loopback CCPA reverse proxy wired to Engine's token refresh,
// project resolution, and transparent 401/429 pre-stream failover callbacks.
func (e *Engine) AttachNewCloudCodeProxy(upstreamBaseURL string) *ccpaproxy.Proxy {
	return e.AttachNewCloudCodeProxyWithRelay(upstreamBaseURL, nil)
}

// AttachNewCloudCodeProxyWithRelay creates and attaches a loopback CCPA reverse proxy with optional local
// BypassQuota Co-op Relay candidate URLs (e.g. ["http://127.0.0.1:18995", "http://127.0.0.1:18991"]).
// Passing ["off"] explicitly disables Co-op Relay chaining.
func (e *Engine) AttachNewCloudCodeProxyWithRelay(upstreamBaseURL string, claudeRelayURLs []string) *ccpaproxy.Proxy {
	disableRelay := false
	relayURLs := claudeRelayURLs
	if len(claudeRelayURLs) == 1 && strings.EqualFold(strings.TrimSpace(claudeRelayURLs[0]), "off") {
		disableRelay = true
		relayURLs = nil
	}
	var nativeClaudeEng *ccpaproxy.NativeClaudeEngine
	if e.deps.EnableNativeClaudeCut {
		logsDir := strings.TrimSpace(e.deps.NativeClaudeLogsDir)
		if logsDir == "" && strings.TrimSpace(e.deps.ProxyStatePath) != "" {
			logsDir = filepath.Dir(strings.TrimSpace(e.deps.ProxyStatePath))
		}
		var statePath, logPath, nonCutPath, safetyPath string
		if logsDir != "" {
			statePath = filepath.Join(logsDir, "claude_relay_state.json")
			logPath = filepath.Join(logsDir, "claude_relay.log")
			nonCutPath = filepath.Join(logsDir, "last_noncut_diag.json")
			safetyPath = filepath.Join(logsDir, "last_safety_diag.json")
		}
		upTarget := strings.TrimSpace(upstreamBaseURL)
		if upTarget == "" {
			upTarget = ccpaproxy.DefaultUpstreamBaseURL
		}
		nativeClaudeEng = ccpaproxy.NewNativeClaudeEngine(ccpaproxy.NativeClaudeConfig{
			Enabled:                 true,
			GeminiEnabled:           true,
			GeminiAppendixWords:     ccpaproxy.DefaultGeminiAppendixWords,
			UpstreamURL:             upTarget,
			InsecureSkipVerify:      e.deps.NativeClaudeInsecure,
			ToolMode:                ccpaproxy.DefaultToolMode,
			MinPadChars:             ccpaproxy.DefaultMinPadChars,
			AppendixWords:           ccpaproxy.DefaultAppendixWords,
			WarmPoolSize:            4,
			PrewarmOnStart:          strings.EqualFold(upTarget, ccpaproxy.DefaultUpstreamBaseURL),
			SafetyLoopShieldEnabled: true,
			SanitizeSystemForClaude: true,
			RecencyAnchorEnabled:    true,
			PrefixFreezeEnabled:     true,
			RereadDedupEnabled:      true,
			StateFilePath:           statePath,
			LogFilePath:             logPath,
			NonCutDiagPath:          nonCutPath,
			SafetyDiagPath:          safetyPath,
		})
	}
	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           upstreamBaseURL,
		MountPrefix:               ccpaproxy.DefaultMountPrefix,
		ClaudeRelayURLs:           relayURLs,
		DisableDefaultClaudeRelay: disableRelay,
		NativeClaude:              nativeClaudeEng,
		RefreshAccount: func(ctx context.Context, email string, force bool) (ccpaproxy.TargetAccount, error) {
			em := strings.ToLower(strings.TrimSpace(email))
			if e.deps.Store == nil || em == "" {
				return ccpaproxy.TargetAccount{}, errors.New("missing store or email")
			}
			cred, err := e.deps.Store.GetAccountCredential(em)
			if err != nil {
				return ccpaproxy.TargetAccount{}, err
			}
			if !force && strings.TrimSpace(cred.AccessToken) != "" && (cred.Expiry.IsZero() || time.Until(cred.Expiry) >= 4*time.Minute) {
				return e.buildProxyTarget(ctx, cred), nil
			}
			if e.deps.Refresher == nil || strings.TrimSpace(cred.RefreshToken) == "" {
				return ccpaproxy.TargetAccount{}, errors.New("missing refresher or refresh_token")
			}
			refAcc, refErr := e.deps.Refresher(ctx, cred.RefreshToken)
			if e.deps.Health != nil {
				e.deps.Health.RecordOutcome(em, refAcc.Expiry, true, refErr)
			}
			if refErr != nil {
				return ccpaproxy.TargetAccount{}, refErr
			}
			cred.AccessToken = strings.TrimSpace(refAcc.AccessToken)
			if strings.TrimSpace(refAcc.RefreshToken) != "" {
				cred.RefreshToken = strings.TrimSpace(refAcc.RefreshToken)
			}
			cred.Expiry = refAcc.Expiry
			_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        cred.Email,
				AccessToken:  cred.AccessToken,
				RefreshToken: cred.RefreshToken,
				Expiry:       cred.Expiry,
				Tier:         cred.Tier,
				ProjectID:    cred.ProjectID,
				Status:       cred.Status,
			})
			return e.buildProxyTarget(ctx, cred), nil
		},
		ResolveProjectID: func(ctx context.Context, email string, _ string) (string, error) {
			em := strings.ToLower(strings.TrimSpace(email))
			if e.deps.Store != nil && em != "" {
				if cred, err := e.deps.Store.GetAccountCredential(em); err == nil {
					if p := strings.TrimSpace(cred.ProjectID); p != "" && !strings.EqualFold(p, "aicode-consumers") {
						return p, nil
					}
				}
			}
			if e.deps.Quotas != nil && em != "" {
				if q, ok := e.deps.Quotas.Get(em); ok && strings.TrimSpace(q.ProjectID) != "" && !strings.EqualFold(strings.TrimSpace(q.ProjectID), "aicode-consumers") {
					return strings.TrimSpace(q.ProjectID), nil
				}
				qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
				defer cancel()
				_, _ = e.RefreshQuotas(qCtx, em)
				if q, ok := e.deps.Quotas.Get(em); ok && strings.TrimSpace(q.ProjectID) != "" {
					return strings.TrimSpace(q.ProjectID), nil
				}
			}
			return "aicode-consumers", nil
		},
		FailoverAccount: func(ctx context.Context, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
			return e.handleProxyStepFailover(ctx, failedEmail, statusCode, reason)
		},
		ValidateGenerationTarget: func(_ context.Context, target ccpaproxy.TargetAccount, modelID string) (string, bool) {
			return e.validateProxyTargetBeforeGeneration(target, modelID)
		},
		OnStepIdle:           e.flushPendingStepIdleRebind,
		OnGenerationStep:     e.handleProxyGenerationStep,
		OnLoadCodeAssistDone: e.handleProxyLoadCodeAssistDone,
		SplitPoolRouting: func() bool {
			return e.deps.Config != nil && e.deps.Config.Get().QuotaPoolMode == PoolModeSplit
		},
		ClassifyRequestPool: func(modelID string) string {
			return inferPoolFromRequestModel(modelID, "")
		},
		FailoverPoolAccount: e.handleProxyPoolFailover,
		ValidatePoolTarget:  e.validateProxyPoolTarget,
		OnActivity: func() {
			e.proxyMu.Lock()
			url := e.proxyEndpointURL
			e.proxyMu.Unlock()
			if url != "" {
				TouchBoundCloudCodeURLCache(url)
			}
		},
	})
	e.proxyMu.Lock()
	e.cloudCodeProxy = p
	e.proxyMu.Unlock()
	return p
}

func (e *Engine) validateProxyTargetBeforeGeneration(target ccpaproxy.TargetAccount, modelID string) (string, bool) {
	if e == nil {
		return "", true
	}
	em := strings.ToLower(strings.TrimSpace(target.Email))
	if em == "" {
		return "", true
	}
	withModel := func(base string) string {
		m := strings.TrimSpace(modelID)
		if m != "" {
			return base + ":" + m
		}
		return base
	}
	if e.deps.Store != nil {
		cred, err := e.deps.Store.GetAccountCredential(em)
		if err != nil {
			return withModel("pre_gen_account_deleted"), false
		}
		if strings.EqualFold(strings.TrimSpace(cred.Status), "off") {
			return withModel("pre_gen_account_off"), false
		}
	}
	if e.deps.Quotas == nil {
		return "", true
	}
	q, ok := e.deps.Quotas.Get(em)
	if !ok {
		return "", true
	}
	if q.IsForbidden || strings.EqualFold(strings.TrimSpace(q.Status), "forbidden") {
		return withModel("pre_gen_forbidden"), false
	}
	_, activePool := e.currentActiveContext()
	effectivePool := inferPoolFromRequestModel(modelID, activePool)
	cfg := DefaultConfig()
	if e.deps.Config != nil {
		cfg = e.deps.Config.Get()
	}
	if modelID != "" {
		activeUnsup, _ := PruneStaleOrContradictedUnsupportedModels(q.Tier, q.SupportedModels, q.UnsupportedModels, q.UnsupportedModelAt, time.Now().UTC())
		for _, um := range activeUnsup {
			if ModelsEquivalent(um, modelID) {
				// Only block pre-generation when another enabled, positive-quota, model-compatible backup exists!
				// Otherwise try upstream directly (never loop into a 0%-exhausted account).
				if e.hasPositiveQuotaModelCompatibleBackup(em, cfg, effectivePool, modelID) {
					return withModel("pre_gen_model_404"), false
				}
				break
			}
		}
	}
	_, _, _, totalLoad := e.currentConcurrencyLoad()
	nowUTC := time.Now().UTC()

	if strings.EqualFold(effectivePool, PoolModeClaude) {
		hydrated := !q.FromLiveSummaryOnly && (q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != "" || q.ProjectID != "")
		if hydrated && q.HasClaudeQuota && (q.ClaudeWeeklyFraction <= 0 || q.ClaudeFiveHourFraction <= 0) {
			return withModel("pre_gen_claude_zero"), false
		}
		if hydrated && !q.HasClaudeQuota && e.hasPositiveQuotaModelCompatibleBackup(em, cfg, PoolModeClaude, modelID) {
			return withModel("pre_gen_claude_zero"), false
		}
		relayProtectsClaude := e.IsClaudeRelayActive() && (strings.TrimSpace(modelID) == "" || ccpaproxy.IsAnthropicClaudeModel(modelID))
		if !relayProtectsClaude && hydrated && cfg.AutoSwitchEnabled && totalLoad >= 2 && isPoolAtOrBelowBurstThreshold(q, cfg, PoolModeClaude, nowUTC) &&
			e.hasHealthyBackupAbovePoolThreshold(em, cfg, PoolModeClaude, modelID) {
			return withModel("pre_gen_claude_burst_threshold"), false
		}
		return "", true
	}
	hydrated := !q.FromLiveSummaryOnly && (q.WeeklyReset != "" || q.FiveHourReset != "" || q.ProjectID != "")
	if hydrated && (q.WeeklyFraction <= 0 || q.FiveHourFraction <= 0) {
		return withModel("pre_gen_gemini_zero"), false
	}
	geminiProtects := e.IsGeminiZeroQuotaActive() && (strings.TrimSpace(modelID) == "" || ccpaproxy.IsGeminiZeroQuotaEligibleModel(modelID))
	if !geminiProtects && hydrated && cfg.AutoSwitchEnabled && totalLoad >= 2 && isPoolAtOrBelowBurstThreshold(q, cfg, PoolModeGemini, nowUTC) &&
		e.hasHealthyBackupAbovePoolThreshold(em, cfg, PoolModeGemini, modelID) {
		return withModel("pre_gen_gemini_burst_threshold"), false
	}
	return "", true
}

func splitFailoverReasonAndModel(reason string) (string, string) {
	r := strings.TrimSpace(reason)
	if idx := strings.Index(r, ":"); idx > 0 && idx+1 < len(r) {
		return r[:idx], strings.TrimSpace(r[idx+1:])
	}
	return r, ""
}

func inferPoolFromRequestModel(modelID string, fallbackPool string) string {
	if dyn := LookupDynamicModelPool(modelID); dyn != "" {
		return dyn
	}
	for _, al := range CanonicalModelAliases(modelID) {
		if strings.Contains(al, "claude") ||
			strings.Contains(al, "sonnet") ||
			strings.Contains(al, "opus") ||
			strings.Contains(al, "haiku") ||
			strings.Contains(al, "gpt") ||
			strings.Contains(al, "o1-") ||
			strings.Contains(al, "o3-") ||
			strings.Contains(al, "o4-") ||
			strings.Contains(al, "3p") ||
			strings.Contains(al, "anthropic") ||
			strings.Contains(al, "openai") {
			return PoolModeClaude
		}
		if strings.Contains(al, "gemini") || strings.Contains(al, "orchestrator") {
			return PoolModeGemini
		}
	}
	return fallbackPool
}

// recordProxyStepFailure applies quota / health bookkeeping for a failed proxy step (401 revoked token,
// 429 exhausted pool window, 403 forbidden, 404 unsupported model) on failedNorm for effectivePool.
func (e *Engine) recordProxyStepFailure(failedNorm string, statusCode int, effectivePool string, reqModelID string) {
	e.recordProxyStepFailureWithReason(failedNorm, statusCode, "", effectivePool, reqModelID)
}

func (e *Engine) recordProxyStepFailureWithReason(failedNorm string, statusCode int, baseReason string, effectivePool string, reqModelID string) {
	if statusCode == http.StatusUnauthorized && e.deps.Health != nil && failedNorm != "" {
		e.deps.Health.RecordOutcome(failedNorm, time.Now(), true, &oauthflow.TokenRefreshError{
			Revoked: true,
			Err:     errors.New(`oauth2: "invalid_grant" "Bad Request"`),
		})
	}
	if statusCode == http.StatusTooManyRequests && e.deps.Quotas != nil && failedNorm != "" {
		if prevQ, okQ := e.deps.Quotas.Get(failedNorm); okQ {
			wkZeroCut := 0.05
			if e.deps.Config != nil {
				if thr := e.deps.Config.Get().EffectiveWeeklyThreshold() + 0.03; thr > wkZeroCut {
					wkZeroCut = thr
				}
			}
			if strings.EqualFold(effectivePool, PoolModeClaude) {
				prevQ.ClaudeFiveHourFraction = 0
				if prevQ.ClaudeWeeklyFraction <= wkZeroCut {
					prevQ.ClaudeWeeklyFraction = 0
				}
			} else if IsFreeWeeklyOnlyGemini(prevQ.Tier, prevQ.WeeklyFraction, prevQ.FiveHourFraction, prevQ.FiveHourReset) {
				// Weekly-only FREE / PLUS accounts have no 5h bucket — keep WeeklyFraction and FiveHourFraction locked together!
				prevQ.WeeklyFraction = 0
				prevQ.FiveHourFraction = 0
				prevQ.FiveHourReset = ""
			} else {
				prevQ.FiveHourFraction = 0
				if prevQ.WeeklyFraction <= wkZeroCut {
					prevQ.WeeklyFraction = 0
				}
			}
			prevQ.MinModelFraction = 0
			prevQ.LastUpdated = time.Now().UTC()
			e.deps.Quotas.Set(prevQ)
		}
		go func(em string) {
			qCtx, cancelQ := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelQ()
			_, _ = e.RefreshQuotas(qCtx, em)
		}(failedNorm)
	}
	if statusCode == http.StatusForbidden && e.deps.Quotas != nil && failedNorm != "" {
		isTos := strings.EqualFold(strings.TrimSpace(baseReason), "tos_403")
		stLabel := "forbidden"
		valURL := ""
		errMsg := ""
		if isTos {
			stLabel = "TosRestricted"
			valURL = defaultAntigravityAppealURL
			errMsg = "This service has been disabled in this account for violation of Terms of Service. Please submit an appeal to continue using this product."
		}
		if prevQ, okQ := e.deps.Quotas.Get(failedNorm); okQ {
			prevQ.IsForbidden = true
			if isTos || prevQ.TosBlocked {
				prevQ.TosBlocked = true
				prevQ.Status = "TosRestricted"
				if prevQ.ValidationURL == "" {
					prevQ.ValidationURL = defaultAntigravityAppealURL
				}
				if prevQ.ErrorMessage == "" {
					prevQ.ErrorMessage = errMsg
				}
			} else {
				prevQ.Status = stLabel
			}
			prevQ.LastUpdated = time.Now().UTC()
			e.deps.Quotas.Set(prevQ)
		} else {
			e.deps.Quotas.Set(AccountQuota{
				Email:         failedNorm,
				IsForbidden:   true,
				TosBlocked:    isTos,
				Status:        stLabel,
				ErrorMessage:  errMsg,
				ValidationURL: valURL,
				LastUpdated:   time.Now().UTC(),
			})
		}
		go func(em string) {
			qCtx, cancelQ := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelQ()
			_, _ = e.RefreshQuotas(qCtx, em)
		}(failedNorm)
	}
	if statusCode == http.StatusNotFound && reqModelID != "" && e.deps.Quotas != nil && failedNorm != "" {
		e.deps.Quotas.RecordUnsupportedModel(failedNorm, reqModelID)
	}
}

func (e *Engine) handleProxyStepFailover(ctx context.Context, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
	failedNorm := strings.ToLower(strings.TrimSpace(failedEmail))
	if statusCode == http.StatusTooManyRequests && e.deps.Config != nil && !e.deps.Config.Get().AutoSwitchEnabled {
		return ccpaproxy.TargetAccount{}, false
	}
	baseReason, reqModelID := splitFailoverReasonAndModel(reason)
	_, activePool := e.currentActiveContext()
	effectivePool := inferPoolFromRequestModel(reqModelID, activePool)
	if !strings.HasSuffix(baseReason, "_threshold") && !strings.HasPrefix(baseReason, "pre_gen_") && !strings.HasPrefix(baseReason, "split_") {
		// ONLY real upstream HTTP responses (e.g. quota_429, credits_2008, forbidden_403, tos_403, model_404, auth_unauthorized)
		// update quota/health bookkeeping; local pre-gen / split / burst-threshold rejections MUST NEVER wipe remaining quota to 0%!
		e.recordProxyStepFailureWithReason(failedNorm, statusCode, baseReason, effectivePool, reqModelID)
	}
	selectPool := effectivePool
	if e.deps.Config != nil {
		if cfgNow := e.deps.Config.Get(); normalizePoolMode(cfgNow.QuotaPoolMode) == PoolModeAuto {
			if dualPool := e.ResolveRuntimeEffectivePool(cfgNow, effectivePool); dualPool == PoolModeBoth {
				selectPool = PoolModeBoth
			}
		}
	}
	cred, err := e.selectAndPrepareCandidate(ctx, failedNorm, selectPool, reqModelID)
	if err != nil {
		return ccpaproxy.TargetAccount{}, false
	}
	if baseReason != "" && reqModelID != "" {
		reason = fmt.Sprintf("%s (%s)", baseReason, reqModelID)
	}
	targetEmail := strings.ToLower(strings.TrimSpace(cred.Email))
	target := e.buildProxyTarget(ctx, cred)
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p != nil {
		p.SetTarget(target)
	}
	_ = e.RebindCloudCodeProxyWhenStepIdle(ctx)
	now := time.Now()
	busy := e.isBusyForWinCredCommit()

	e.stateMu.Lock()
	e.switchSeq++
	e.pinnedEmail = targetEmail
	e.pinnedBySwitcher = true
	e.proxyActiveEmail = targetEmail
	e.pendingWinCredCommit = true
	e.lastFailedCommitAt = time.Time{}
	e.stateMu.Unlock()
	e.saveProxyBreadcrumb(targetEmail)
	e.syncOnboardingState(targetEmail, true)
	e.notifyUISync(targetEmail, true)
	e.resolveAccountProfileAsync(targetEmail, target.AccessToken)

	msg := fmt.Sprintf("🛡️ Tự cứu hộ ngầm (%d %s) từ %s sang %s · 0 đứt mạch Agent", statusCode, reason, nonEmptyEmail(failedNorm), targetEmail)
	e.logTimeline(now, 0, "PROXY_FAILOVER", msg)
	e.appendEvent(SwitchEvent{
		Timestamp: now,
		Mode:      "auto",
		FromEmail: failedNorm,
		ToEmail:   targetEmail,
		Success:   true,
		Message:   msg,
	})
	e.setState(StateIdle, msg, "")
	if !busy {
		go e.CommitDeferredWinCredIfSafe(context.Background())
	}
	e.reconcileSplitClaudeSlotAfterAutoPrimarySwitch(ctx, failedNorm, targetEmail)
	return target, true
}

// SetProxyEndpointURL sets the local loopback URL (e.g. "http://127.0.0.1:18990/cloudcode-pa") once the HTTP server is listening,
// seeding the initial active account into the proxy and binding live language_server hubs via SetCloudCodeURLRPC.
func (e *Engine) SetProxyEndpointURL(proxyURL string) {
	if e == nil {
		return
	}
	cleanURL := strings.TrimRight(strings.TrimSpace(proxyURL), "/")
	e.proxyMu.Lock()
	e.proxyEndpointURL = cleanURL
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()

	if p != nil && e.deps.Store != nil {
		seedEmail := e.InitialActiveEmail()
		if seedEmail != "" {
			if cred, err := e.deps.Store.GetAccountCredential(seedEmail); err == nil && strings.TrimSpace(cred.AccessToken) != "" {
				t := e.buildProxyTarget(context.Background(), cred)
				p.SetTarget(t)
				if e.IsDeferredWinCredPending() {
					e.resolveAccountProfileAsync(seedEmail, t.AccessToken)
				}
			}
		}
	}
	if cleanURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		_ = e.EnsureCloudCodeProxyBound(ctx)
		cancel()
	}
}

// EnsureCloudCodeProxyBound binds any newly discovered live language_server hub PIDs to proxyEndpointURL via SetCloudCodeURLRPC.
func (e *Engine) EnsureCloudCodeProxyBound(ctx context.Context) bool {
	return e.bindCloudCodeProxyInternal(ctx, false)
}

// ForceRebindCloudCodeProxy unconditionally re-sends SetCloudCodeURLRPC across all live language_server hubs,
// waiting briefly for any in-flight :loadCodeAssist / :fetchAvailableModels call on ccpaproxy to finish first so
// CodeAssistClient.resetCaches never cancels Singleflight model loading or bumps authEpoch mid-catalog-fetch.
func (e *Engine) ForceRebindCloudCodeProxy(ctx context.Context) bool {
	if e == nil {
		return false
	}
	e.pendingStepIdleRebind.Store(false)
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p != nil && p.InFlightCatalogFetches() > 0 {
		wCtx, cancelW := context.WithTimeout(ctx, 1800*time.Millisecond)
		_ = p.WaitCatalogIdle(wCtx)
		cancelW()
	}
	return e.bindCloudCodeProxyInternal(ctx, true)
}

// RebindCloudCodeProxyWhenStepIdle re-asserts SetCloudCodeURLRPC across all live language_server hubs after waiting
// for any in-flight :loadCodeAssist / :fetchAvailableModels catalog fetch to complete cleanly.
func (e *Engine) RebindCloudCodeProxyWhenStepIdle(ctx context.Context) bool {
	if e == nil {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	url := e.proxyEndpointURL
	e.proxyMu.Unlock()
	if p == nil || url == "" {
		return false
	}
	e.pendingStepIdleRebind.Store(false)
	return e.ForceRebindCloudCodeProxy(ctx)
}

func (e *Engine) flushPendingStepIdleRebind() {
	if e == nil || !e.pendingStepIdleRebind.CompareAndSwap(true, false) {
		return
	}
	rbCtx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	_ = e.ForceRebindCloudCodeProxy(rbCtx)
}

func (e *Engine) bindCloudCodeProxyInternal(ctx context.Context, force bool) bool {
	if e == nil {
		return false
	}
	bindFn := e.deps.BindCloudCodeURL
	if force && e.deps.ForceBindCloudCodeURL != nil {
		bindFn = e.deps.ForceBindCloudCodeURL
	}
	if bindFn == nil {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	url := e.proxyEndpointURL
	e.proxyMu.Unlock()
	if p == nil || url == "" {
		return false
	}

	bCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	pids, _ := bindFn(bCtx, url)
	cancel()
	if len(pids) == 0 {
		return false
	}
	e.proxyMu.Lock()
	prevBound := len(e.boundHubPIDs)
	alive := make(map[uint32]string, len(pids))
	newlyBound := force || prevBound == 0
	for _, pid := range pids {
		if !newlyBound && e.boundHubPIDs[pid] != url {
			newlyBound = true
		}
		alive[pid] = url
	}
	e.boundHubPIDs = alive
	e.proxyMu.Unlock()
	if newlyBound {
		now := time.Now()
		e.lastProxyBindUnixNano.Store(now.UnixNano())
		e.rebindLoadCAPermitUntilNano.Store(now.Add(5 * time.Second).UnixNano())
		e.rebindLoadCAPermits.Store(1)
	}
	return true
}

func (e *Engine) syncProxyTargetAndForceRebind(ctx context.Context, cred vault.StoredCredential) {
	if e == nil {
		return
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p != nil && strings.TrimSpace(cred.Email) != "" && strings.TrimSpace(cred.AccessToken) != "" {
		p.SetTarget(e.buildProxyTarget(ctx, cred))
	}
	_ = e.ForceRebindCloudCodeProxy(ctx)
}

func (e *Engine) canUsePerStepProxy(ctx context.Context) bool {
	if e == nil {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	url := e.proxyEndpointURL
	boundCnt := len(e.boundHubPIDs)
	e.proxyMu.Unlock()
	if p == nil || url == "" {
		return false
	}
	if boundCnt > 0 {
		return true
	}
	return e.EnsureCloudCodeProxyBound(ctx)
}

func (e *Engine) proxyTelemetrySnapshot() (bool, ccpaproxy.Stats) {
	if e == nil {
		return false, ccpaproxy.Stats{}
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	url := e.proxyEndpointURL
	boundCnt := len(e.boundHubPIDs)
	e.proxyMu.Unlock()
	if p == nil {
		return false, ccpaproxy.Stats{}
	}
	return url != "" && boundCnt > 0, p.SnapshotStats()
}

func (e *Engine) hasInFlightProxySteps() bool {
	if e == nil {
		return false
	}
	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	return p != nil && p.InFlightSteps() > 0
}

func (e *Engine) isBusyForWinCredCommit() bool {
	if e == nil {
		return false
	}
	if e.hasInFlightProxySteps() {
		return true
	}
	if e.deps.IdleGate == nil {
		return false
	}
	e.deps.IdleGate.EvaluateOnce()
	gst := e.deps.IdleGate.Status()
	if !gst.Enabled || e.isEffectiveQuotaStalled(gst) {
		return false
	}
	switch gst.TurnSource {
	case idlegate.TurnSourceLanguageServerRPC, idlegate.TurnSourceTranscriptMidTurn, idlegate.TurnSourceSQLiteFallback:
		return gst.ActiveAgentCount > 0 || gst.ActiveSubagentCount > 0 || gst.ActiveTurnCount > 0
	default:
		return false
	}
}

// EffectiveActiveSummary returns the active account's quota & credits summary, attributing live GetUserStatus
// model fractions to the active per-step proxy target during deferred WinCred commits so /api/status and auto-switch
// triggers observe sub-2s % token depletion in real time.
func (e *Engine) EffectiveActiveSummary() *idlegate.UserQuotaCreditsSummary {
	return e.effectiveActiveSummary()
}

func resetTimestampsMatchWithin(a string, b string, tol time.Duration) bool {
	ta, okA := ParseResetTimestamp(a)
	tb, okB := ParseResetTimestamp(b)
	if !okA || !okB {
		return false
	}
	diff := ta.Sub(tb)
	if diff < 0 {
		diff = -diff
	}
	return diff <= tol
}

func (e *Engine) canAttributeLiveSummaryToProxyAccount(proxyEm string, raw *idlegate.UserQuotaCreditsSummary) bool {
	if e == nil || raw == nil || strings.TrimSpace(proxyEm) == "" || e.deps.Quotas == nil {
		return false
	}
	proxyActive, pStats := e.proxyTelemetrySnapshot()
	if !proxyActive || !strings.EqualFold(strings.TrimSpace(pStats.TargetEmail), proxyEm) {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(raw.Email), proxyEm) {
		return true
	}
	rst := strings.TrimSpace(raw.ActiveModelResetTime)
	if rst == "" {
		return false
	}
	const tol = 2 * time.Minute
	if qProxy, okP := e.deps.Quotas.Get(proxyEm); okP {
		if resetTimestampsMatchWithin(rst, qProxy.FiveHourReset, tol) ||
			resetTimestampsMatchWithin(rst, qProxy.WeeklyReset, tol) ||
			resetTimestampsMatchWithin(rst, qProxy.ClaudeFiveHourReset, tol) ||
			resetTimestampsMatchWithin(rst, qProxy.ClaudeWeeklyReset, tol) {
			return true
		}
	}
	rawEm := strings.ToLower(strings.TrimSpace(raw.Email))
	if rawEm != "" && pStats.ForwardedSteps > 0 && !pStats.LastActivityAt.IsZero() && time.Since(pStats.LastActivityAt) < 2*time.Minute {
		if qStale, okS := e.deps.Quotas.Get(rawEm); okS && (qStale.FiveHourReset != "" || qStale.WeeklyReset != "") {
			matchesStale := resetTimestampsMatchWithin(rst, qStale.FiveHourReset, tol) ||
				resetTimestampsMatchWithin(rst, qStale.WeeklyReset, tol) ||
				resetTimestampsMatchWithin(rst, qStale.ClaudeFiveHourReset, tol) ||
				resetTimestampsMatchWithin(rst, qStale.ClaudeWeeklyReset, tol)
			if !matchesStale {
				return true
			}
		}
	}
	return false
}

func (e *Engine) handleProxyGenerationStep(email string, modelID string, phase string) {
	if e == nil {
		return
	}
	if phase == "start" {
		e.recordPoolActivity(modelID)
	}
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	cadence := e.currentRefreshCadence()
	if phase == "done" {
		if modelID != "" && e.deps.Quotas != nil && !e.isCandidateVerifiedPoolZero(em, inferPoolFromRequestModel(modelID, "")) {
			// Note: phase=="done" runs on both 200 and non-200 responses, so do not clear UnsupportedModels blindly here;
			// PruneStaleOrContradictedUnsupportedModels + 6h TTL + fallback upstream trial already guarantee self-healing!
		}
		// Post-step completion carries the real token depletion: scale refresh & settlement delay inversely with active
		// agent/subagent concurrency and enforce a bounded SettlementMaxWait so continuous bursts never starve refreshes.
		e.triggerFastActiveQuotaRefreshWithMode(em, cadence.DoneStepMinInterval, true)
		e.scheduleTrailingPostStepQuotaRefresh(em, cadence.TrailingSettlementDelay, cadence.SettlementMaxWait)
		return
	}
	e.triggerFastActiveQuotaRefreshWithMode(em, cadence.StartStepMinInterval, false)
}

func (e *Engine) scheduleTrailingPostStepQuotaRefresh(email string, delay time.Duration, maxWait time.Duration) {
	if e == nil {
		return
	}
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	now := time.Now()
	forceImmediate := false
	e.settlementMu.Lock()
	if e.settlementSeq == nil {
		e.settlementSeq = make(map[string]uint64)
	}
	if e.settlementFirstPendingAt == nil {
		e.settlementFirstPendingAt = make(map[string]time.Time)
	}
	e.settlementSeq[em]++
	mySeq := e.settlementSeq[em]
	firstAt, hasPending := e.settlementFirstPendingAt[em]
	if !hasPending || firstAt.IsZero() {
		e.settlementFirstPendingAt[em] = now
	} else if maxWait > 0 && now.Sub(firstAt) >= maxWait {
		e.settlementFirstPendingAt[em] = now
		forceImmediate = true
	}
	e.settlementMu.Unlock()

	if forceImmediate {
		e.triggerFastActiveQuotaRefreshWithMode(em, delay/2, true)
	}

	go func(targetEm string, seq uint64, d time.Duration) {
		time.Sleep(d)
		e.settlementMu.Lock()
		cur := e.settlementSeq[targetEm]
		if cur == seq {
			delete(e.settlementFirstPendingAt, targetEm)
		}
		e.settlementMu.Unlock()
		if cur != seq {
			return
		}
		minGap := d / 2
		if minGap < 150*time.Millisecond {
			minGap = 150 * time.Millisecond
		}
		if minGap > 400*time.Millisecond {
			minGap = 400 * time.Millisecond
		}
		e.triggerFastActiveQuotaRefreshWithMode(targetEm, minGap, true)
	}(em, mySeq, delay)
}

func (e *Engine) notifyQuotaUpdated() {
	if e == nil || e.quotaNotifyCh == nil {
		return
	}
	select {
	case e.quotaNotifyCh <- struct{}{}:
	default:
	}
}

func (e *Engine) triggerFastActiveQuotaRefreshAsync(email string, minInterval time.Duration) {
	e.triggerFastActiveQuotaRefreshWithMode(email, minInterval, false)
}

func (e *Engine) triggerFastActiveQuotaRefreshWithMode(email string, minInterval time.Duration, postStepDone bool) {
	if e == nil || e.deps.Store == nil || e.deps.Quotas == nil {
		return
	}
	em := strings.ToLower(strings.TrimSpace(email))
	if em == "" {
		return
	}
	if minInterval <= 0 {
		minInterval = 1500 * time.Millisecond
	}
	now := time.Now()
	e.fastQuotaMu.Lock()
	if postStepDone {
		if lastDone, ok := e.lastFastDoneAt[em]; ok && now.Sub(lastDone) < minInterval {
			e.fastQuotaMu.Unlock()
			return
		}
		if e.fastQuotaInFlight[em] {
			if e.fastQuotaPending == nil {
				e.fastQuotaPending = make(map[string]bool)
			}
			e.fastQuotaPending[em] = true
			e.fastQuotaMu.Unlock()
			return
		}
		e.lastFastDoneAt[em] = now
	} else {
		if e.fastQuotaInFlight[em] {
			e.fastQuotaMu.Unlock()
			return
		}
		if last, ok := e.lastFastQuotaAt[em]; ok && now.Sub(last) < minInterval {
			e.fastQuotaMu.Unlock()
			return
		}
	}
	e.fastQuotaInFlight[em] = true
	e.lastFastQuotaAt[em] = now
	e.fastQuotaMu.Unlock()

	go func(targetEm string) {
		var runPendingAfter bool
		defer func() {
			e.fastQuotaMu.Lock()
			delete(e.fastQuotaInFlight, targetEm)
			if e.fastQuotaPending != nil && e.fastQuotaPending[targetEm] {
				delete(e.fastQuotaPending, targetEm)
				e.lastFastDoneAt[targetEm] = time.Now()
				runPendingAfter = true
			}
			e.fastQuotaMu.Unlock()
			if runPendingAfter {
				e.triggerFastActiveQuotaRefreshWithMode(targetEm, 1*time.Millisecond, false)
			}
		}()
		cred, err := e.deps.Store.GetAccountCredential(targetEm)
		if err != nil {
			return
		}
		qCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var ref TokenRefresher
		if e.deps.Refresher != nil {
			ref = func(rCtx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
				acc, rErr := e.deps.Refresher(rCtx, rt)
				if rErr == nil && strings.TrimSpace(acc.AccessToken) != "" {
					bestTier := cred.Tier
					if qExisting, ok := e.deps.Quotas.Get(cred.Email); ok && strings.TrimSpace(qExisting.Tier) != "" &&
						(qExisting.TierVerified || strings.TrimSpace(cred.Tier) == "") {
						bestTier = qExisting.Tier
					}
					_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
						Email:        cred.Email,
						AccessToken:  acc.AccessToken,
						RefreshToken: firstNonEmpty(acc.RefreshToken, cred.RefreshToken),
						ExpiresIn:    acc.ExpiresIn,
						Expiry:       acc.Expiry,
						Tier:         bestTier,
						ProjectID:    cred.ProjectID,
					})
					if strings.EqualFold(cred.Status, "off") {
						_ = e.deps.Store.SetAccountStatus(cred.Email, "off")
					}
				}
				return acc, rErr
			}
		}
		q, fErr := e.deps.Quotas.FetchAccountQuotaNoSave(qCtx, cred, ref)
		if fErr != nil && !errors.Is(fErr, ErrQuotaForbidden) {
			return
		}
		if fErr == nil {
			e.syncAccountTierToStore(cred, q)
		}
		// Keep active proxy target's SuppressAICredits & ProjectID synchronized immediately when credits burn below minUse!
		e.proxyMu.Lock()
		p := e.cloudCodeProxy
		e.proxyMu.Unlock()
		if p != nil {
			minUse := q.AICreditsMinUse
			if minUse <= 0 {
				minUse = 50
			}
			p.UpdateTargetCreditsPolicyIfEmail(targetEm, q.ProjectID, q.AICreditsAmount < minUse)
		}

		// Flush to disk immediately if Gemini OR Claude·GPT quota crossed threshold/exhausted, otherwise throttle disk writes to >= 10s.
		claudeLow := q.HasClaudeQuota && (q.ClaudeFiveHourFraction <= 0.20 || q.ClaudeWeeklyFraction <= 0.10)
		shouldFlush := q.IsForbidden || q.FiveHourFraction <= 0.20 || q.WeeklyFraction <= 0.10 || claudeLow
		e.fastQuotaMu.Lock()
		if shouldFlush || e.lastFastQuotaSave.IsZero() || time.Since(e.lastFastQuotaSave) >= 10*time.Second {
			e.lastFastQuotaSave = time.Now()
			shouldFlush = true
		}
		e.fastQuotaMu.Unlock()
		if shouldFlush {
			_ = e.deps.Quotas.SaveToDisk()
		}
		idlegate.InvalidateDefaultUserStatusSummaryCache()
		e.notifyQuotaUpdated()
	}(em)
}

func (e *Engine) queryActiveSummaryBounded(maxWait time.Duration) *idlegate.UserQuotaCreditsSummary {
	if e == nil || e.deps.QueryActiveSummary == nil {
		return nil
	}
	if maxWait <= 0 {
		return e.deps.QueryActiveSummary()
	}
	e.summaryQueryMu.Lock()
	ch := e.summaryQueryInFlight
	if ch == nil {
		ch = make(chan *idlegate.UserQuotaCreditsSummary, 1)
		e.summaryQueryInFlight = ch
		go func(doneCh chan *idlegate.UserQuotaCreditsSummary) {
			res := e.deps.QueryActiveSummary()
			if res != nil && strings.TrimSpace(res.Email) != "" {
				cp := *res
				cp.SupportedModels = append([]string(nil), res.SupportedModels...)
				e.stateMu.Lock()
				e.lastKnownSummary = &cp
				e.stateMu.Unlock()
			}
			e.summaryQueryMu.Lock()
			if e.summaryQueryInFlight == doneCh {
				e.summaryQueryInFlight = nil
			}
			e.summaryQueryMu.Unlock()
			doneCh <- res
			close(doneCh)
		}(ch)
	}
	e.summaryQueryMu.Unlock()

	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case res, ok := <-ch:
		if ok && res != nil {
			cp := *res
			cp.SupportedModels = append([]string(nil), res.SupportedModels...)
			return &cp
		}
		e.stateMu.RLock()
		var lk *idlegate.UserQuotaCreditsSummary
		if e.lastKnownSummary != nil {
			tmp := *e.lastKnownSummary
			tmp.SupportedModels = append([]string(nil), e.lastKnownSummary.SupportedModels...)
			lk = &tmp
		}
		e.stateMu.RUnlock()
		return lk
	case <-timer.C:
		return nil
	}
}

func (e *Engine) effectiveActiveSummary() *idlegate.UserQuotaCreditsSummary {
	return e.effectiveActiveSummaryBounded(0)
}

func (e *Engine) effectiveActiveSummaryBounded(maxWait time.Duration) *idlegate.UserQuotaCreditsSummary {
	if e == nil {
		return nil
	}
	var raw *idlegate.UserQuotaCreditsSummary
	if e.deps.QueryActiveSummary != nil {
		raw = e.queryActiveSummaryBounded(maxWait)
	}
	if raw != nil && strings.TrimSpace(raw.Email) != "" {
		cp := *raw
		cp.SupportedModels = append([]string(nil), raw.SupportedModels...)
		e.stateMu.Lock()
		e.lastKnownSummary = &cp
		e.stateMu.Unlock()
	}
	e.stateMu.RLock()
	deferred := e.pendingWinCredCommit
	proxyEm := e.proxyActiveEmail
	pinnedEm := e.pinnedEmail
	var lastKnown *idlegate.UserQuotaCreditsSummary
	if e.lastKnownSummary != nil {
		lk := *e.lastKnownSummary
		lk.SupportedModels = append([]string(nil), e.lastKnownSummary.SupportedModels...)
		lastKnown = &lk
	}
	e.stateMu.RUnlock()
	if !deferred || proxyEm == "" {
		if raw != nil && strings.TrimSpace(raw.Email) != "" {
			return e.overlayAuthoritativeQuotaOnSummary(raw)
		}
		if lastKnown != nil && strings.TrimSpace(lastKnown.Email) != "" {
			return e.overlayAuthoritativeQuotaOnSummary(lastKnown)
		}
		fallbackEm := strings.ToLower(strings.TrimSpace(proxyEm))
		if fallbackEm == "" {
			fallbackEm = strings.ToLower(strings.TrimSpace(pinnedEm))
		}
		if fallbackEm == "" && e.deps.ReadStoredEmail != nil {
			fallbackEm = strings.ToLower(strings.TrimSpace(e.deps.ReadStoredEmail()))
		}
		if fallbackEm == "" {
			fallbackEm = strings.ToLower(strings.TrimSpace(ReadAppStorageOnboardingEmail(e.deps.AppStoragePath)))
		}
		if fallbackEm != "" {
			return e.synthesizeSummaryFromQuota(fallbackEm, nil)
		}
		return raw
	}
	base := raw
	if base == nil {
		base = lastKnown
	}
	if base != nil && strings.EqualFold(strings.TrimSpace(base.Email), proxyEm) {
		return e.overlayAuthoritativeQuotaOnSummary(base)
	}
	if base != nil && e.canAttributeLiveSummaryToProxyAccount(proxyEm, base) {
		attributed := *base
		attributed.Email = proxyEm
		attributed.SupportedModels = append([]string(nil), base.SupportedModels...)
		if e.deps.Quotas != nil {
			if qPrev, okQ := e.deps.Quotas.Get(proxyEm); okQ {
				if qPrev.Tier != "" {
					attributed.UserTierName = qPrev.Tier
					attributed.UserTierID = ""
				}
				attributed.AICreditsAmount = qPrev.AICreditsAmount
				attributed.AICreditsMinUse = qPrev.AICreditsMinUse
				attributed.HasAICreditsInfo = true
			}
		}
		e.updateActiveQuotaSummaryIfManaged(&attributed)
	}
	return e.synthesizeSummaryFromQuota(proxyEm, base)
}

func (e *Engine) synthesizeSummaryFromQuota(email string, modelHint *idlegate.UserQuotaCreditsSummary) *idlegate.UserQuotaCreditsSummary {
	// Construct a clean summary for email without leaking the old language_server RAM account's
	// ActiveModelResetTime ("5h" vs "weekly"), UserTierID, or exhausted quota fractions!
	clean := idlegate.UserQuotaCreditsSummary{
		Email: email,
	}
	if modelHint != nil {
		clean.ActiveModelID = modelHint.ActiveModelID
		clean.ActiveModelLabel = modelHint.ActiveModelLabel
		clean.ActiveModelPool = modelHint.ActiveModelPool
		clean.SupportedModels = append([]string(nil), modelHint.SupportedModels...)
	}
	if e.deps.Quotas != nil {
		if q, ok := e.deps.Quotas.Get(email); ok {
			clean.UserTierName = q.Tier
			clean.AICreditsAmount = q.AICreditsAmount
			clean.AICreditsMinUse = q.AICreditsMinUse
			clean.HasAICreditsInfo = true
			clean.HasGeminiQuota = true
			clean.HasGeminiWeeklyQuota = true
			clean.HasGeminiFiveHourQuota = true
			clean.GeminiWeeklyMinFraction = q.WeeklyFraction
			clean.GeminiFiveHourMinFraction = q.FiveHourFraction
			clean.GeminiMinFraction = math.Min(q.WeeklyFraction, q.FiveHourFraction)
			clean.HasClaudeQuota = q.HasClaudeQuota
			clean.HasClaudeWeeklyQuota = q.HasClaudeQuota
			clean.HasClaudeFiveHourQuota = q.HasClaudeQuota
			clean.ClaudeWeeklyMinFraction = q.ClaudeWeeklyFraction
			clean.ClaudeFiveHourMinFraction = q.ClaudeFiveHourFraction
			clean.ClaudeMinFraction = math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction)
			clean.HasModelQuota = true
			clean.HasActiveModelQuota = true
			if strings.EqualFold(clean.ActiveModelPool, PoolModeClaude) && q.HasClaudeQuota {
				clean.ActiveModelFraction = clean.ClaudeMinFraction
				if q.ClaudeFiveHourFraction <= q.ClaudeWeeklyFraction && strings.TrimSpace(q.ClaudeFiveHourReset) != "" {
					clean.ActiveModelResetTime = q.ClaudeFiveHourReset
				} else {
					clean.ActiveModelResetTime = q.ClaudeWeeklyReset
				}
			} else {
				clean.ActiveModelFraction = clean.GeminiMinFraction
				if q.FiveHourFraction <= q.WeeklyFraction && strings.TrimSpace(q.FiveHourReset) != "" {
					clean.ActiveModelResetTime = q.FiveHourReset
				} else {
					clean.ActiveModelResetTime = q.WeeklyReset
				}
			}
			clean.MinModelFraction = clean.ActiveModelFraction
		}
	}
	return &clean
}

// overlayAuthoritativeQuotaOnSummary prevents language_server.exe's 5-minute cached GetUserStatus summary from
// reporting inflated fractions above hydrated QuotaStore buckets while preserving any faster real-time downward drop.
func (e *Engine) overlayAuthoritativeQuotaOnSummary(raw *idlegate.UserQuotaCreditsSummary) *idlegate.UserQuotaCreditsSummary {
	if raw == nil {
		return nil
	}
	cp := *raw
	cp.SupportedModels = append([]string(nil), raw.SupportedModels...)
	if e == nil || e.deps.Quotas == nil || strings.TrimSpace(cp.Email) == "" {
		return &cp
	}
	q, ok := e.deps.Quotas.Get(cp.Email)
	if !ok || q.FromLiveSummaryOnly || q.IsForbidden || q.TosBlocked {
		return &cp
	}
	hydrated := q.ProjectID != "" || q.WeeklyReset != "" || q.FiveHourReset != "" || q.ClaudeWeeklyReset != "" || q.ClaudeFiveHourReset != ""
	if !hydrated {
		return &cp
	}
	gemMin := math.Min(q.WeeklyFraction, q.FiveHourFraction)
	if IsFreeWeeklyOnlyGemini(q.Tier, q.WeeklyFraction, q.FiveHourFraction, q.FiveHourReset) {
		gemMin = q.WeeklyFraction
	}
	if !cp.HasGeminiFiveHourQuota || q.FiveHourFraction < cp.GeminiFiveHourMinFraction {
		cp.GeminiFiveHourMinFraction = q.FiveHourFraction
		cp.HasGeminiFiveHourQuota = true
	}
	if !cp.HasGeminiWeeklyQuota || q.WeeklyFraction < cp.GeminiWeeklyMinFraction {
		cp.GeminiWeeklyMinFraction = q.WeeklyFraction
		cp.HasGeminiWeeklyQuota = true
	}
	if !cp.HasGeminiQuota || gemMin < cp.GeminiMinFraction {
		cp.GeminiMinFraction = gemMin
		cp.HasGeminiQuota = true
	}
	claudeMin := 1.0
	if q.HasClaudeQuota {
		claudeMin = math.Min(q.ClaudeWeeklyFraction, q.ClaudeFiveHourFraction)
		cp.HasClaudeQuota = true
		if !cp.HasClaudeFiveHourQuota || q.ClaudeFiveHourFraction < cp.ClaudeFiveHourMinFraction {
			cp.ClaudeFiveHourMinFraction = q.ClaudeFiveHourFraction
			cp.HasClaudeFiveHourQuota = true
		}
		if !cp.HasClaudeWeeklyQuota || q.ClaudeWeeklyFraction < cp.ClaudeWeeklyMinFraction {
			cp.ClaudeWeeklyMinFraction = q.ClaudeWeeklyFraction
			cp.HasClaudeWeeklyQuota = true
		}
		if claudeMin < cp.ClaudeMinFraction || cp.ClaudeMinFraction == 0 {
			cp.ClaudeMinFraction = claudeMin
		}
	}
	poolAuthMin := gemMin
	authReset := q.FiveHourReset
	if q.WeeklyFraction < q.FiveHourFraction && strings.TrimSpace(q.WeeklyReset) != "" {
		authReset = q.WeeklyReset
	}
	if strings.EqualFold(cp.ActiveModelPool, PoolModeClaude) && q.HasClaudeQuota {
		poolAuthMin = claudeMin
		authReset = q.ClaudeFiveHourReset
		if q.ClaudeWeeklyFraction < q.ClaudeFiveHourFraction && strings.TrimSpace(q.ClaudeWeeklyReset) != "" {
			authReset = q.ClaudeWeeklyReset
		}
	}
	if !cp.HasActiveModelQuota || poolAuthMin < cp.ActiveModelFraction {
		cp.ActiveModelFraction = poolAuthMin
		cp.HasActiveModelQuota = true
		if strings.TrimSpace(authReset) != "" {
			cp.ActiveModelResetTime = authReset
		}
	}
	overallAuthMin := math.Min(gemMin, claudeMin)
	if !cp.HasModelQuota || overallAuthMin < cp.MinModelFraction {
		cp.MinModelFraction = overallAuthMin
		cp.HasModelQuota = true
	}
	return &cp
}

func (e *Engine) executePerStepProxySwitchLocked(ctx context.Context, fromEmail string, cred vault.StoredCredential, mode string, reason string) (SwitchResult, error) {
	start := time.Now()
	targetEmail := strings.ToLower(strings.TrimSpace(cred.Email))
	fromNorm := strings.ToLower(strings.TrimSpace(fromEmail))

	e.proxyMu.Lock()
	p := e.cloudCodeProxy
	e.proxyMu.Unlock()
	if p == nil {
		return SwitchResult{}, errors.New("per-step proxy chưa khởi tạo")
	}

	target := e.buildProxyTarget(ctx, cred)
	p.SetTarget(target)
	_ = e.RebindCloudCodeProxyWhenStepIdle(ctx)

	e.stateMu.Lock()
	e.switchSeq++
	e.pinnedEmail = targetEmail
	e.pinnedBySwitcher = true
	e.proxyActiveEmail = targetEmail
	e.pendingWinCredCommit = true
	e.lastFailedCommitAt = time.Time{}
	if CanonicalTierGroup(e.resolveAccountTier(targetEmail)) == TierGroupFree {
		delete(e.observedPaidInSession, targetEmail)
	}
	delete(e.freeConfirmInFlight, targetEmail)
	delete(e.freeConfirmedReady, targetEmail)
	if fromNorm != "" {
		delete(e.freeConfirmInFlight, fromNorm)
		delete(e.freeConfirmedReady, fromNorm)
	}
	e.stateMu.Unlock()

	e.saveProxyBreadcrumb(targetEmail)
	e.syncOnboardingState(targetEmail, true)
	e.notifyUISync(targetEmail, true)
	e.resolveAccountProfileAsync(targetEmail, target.AccessToken)
	if e.deps.RefreshHubModels != nil {
		go func() {
			mCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			e.deps.RefreshHubModels(mCtx)
			rbCtx, cancelRB := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancelRB()
			_ = e.EnsureCloudCodeProxyBound(rbCtx)
		}()
	}

	dur := time.Since(start)
	e.logTimeline(start, dur, "PROXY_STEP_SWITCH", fmt.Sprintf("Tiếp nối từng bước sang %s (project=%s) · giữ sống 100%% Agent/Subagent, hoãn ghi WinCred tới khi rảnh", targetEmail, target.ProjectID))
	msg := fmt.Sprintf("⚡ Đã nối tiếp từng bước sang %s (%dms) · 0 ngắt Agent (đồng bộ nền WinCred khi rảnh)", targetEmail, dur.Milliseconds())
	switchedNow := time.Now()
	e.appendEvent(SwitchEvent{
		Timestamp:  switchedNow,
		Mode:       mode,
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Success:    true,
		Message:    msg,
		DurationMs: dur.Milliseconds(),
	})
	if e.deps.IdleGate != nil {
		e.deps.IdleGate.MarkQuotaStallHandled(switchedNow)
	}
	e.setState(StateIdle, msg, "")
	e.TriggerAutoPrimeAsync()
	if mode == "auto" {
		e.reconcileSplitClaudeSlotAfterAutoPrimarySwitch(ctx, fromEmail, targetEmail)
	}

	return SwitchResult{
		FromEmail:  fromEmail,
		ToEmail:    targetEmail,
		Mode:       mode,
		Reason:     "per_step_proxy_handoff",
		DurationMs: dur.Milliseconds(),
		HotSwapped: true,
		SwitchedAt: switchedNow,
		Duration:   dur,
	}, nil
}

// BackdateLastAuthValidCheckForTest adjusts lastAuthValidCheck for deterministic self-probe suppression tests.
func (e *Engine) BackdateLastAuthValidCheckForTest(ts time.Time) {
	if e == nil {
		return
	}
	e.stateMu.Lock()
	e.lastAuthValidCheck = ts
	e.stateMu.Unlock()
}

// CommitDeferredWinCredIfSafe writes any deferred per-step proxy target account to WinCred + HotSwapLS
// once all active Agent/Subagent turns finish naturally (or immediately if the underlying AuthClient session lost valid auth).
func (e *Engine) CommitDeferredWinCredIfSafe(ctx context.Context) bool {
	if e == nil || e.deps.Store == nil || e.deps.WriteCredentials == nil {
		return false
	}
	e.stateMu.RLock()
	pending := e.pendingWinCredCommit
	targetEmail := e.proxyActiveEmail
	curState := e.state
	lastAuthChk := e.lastAuthValidCheck
	lastFailedCommit := e.lastFailedCommitAt
	e.stateMu.RUnlock()
	if !pending || targetEmail == "" || curState == StateSwitching {
		return false
	}

	busy := e.isBusyForWinCredCommit()
	if !busy && e.deps.IdleGate != nil {
		if gst := e.deps.IdleGate.Status(); e.isEffectiveQuotaStalled(gst) && e.absorbBypassedProxyQuotaStall(ctx, gst) {
			return false
		}
	}
	authBroken := false
	if busy && !e.hasInFlightProxySteps() && e.deps.CheckHubsAuthValid != nil {
		recentProxyTraffic := false
		e.proxyMu.Lock()
		p := e.cloudCodeProxy
		e.proxyMu.Unlock()
		if p != nil {
			if lastAct := p.LastActivityAt(); !lastAct.IsZero() && time.Since(lastAct) < 15*time.Second {
				recentProxyTraffic = true
			}
		}
		winCredLeaseHealthy := false
		if e.canUsePerStepProxy(ctx) {
			if e.deps.ReadWinCredState != nil {
				if wc, ok := e.deps.ReadWinCredState(); ok && strings.TrimSpace(wc.Email) != "" && (wc.Expiry.IsZero() || time.Until(wc.Expiry) > 5*time.Minute) {
					winCredLeaseHealthy = true
				}
			} else {
				winCredLeaseHealthy = true
			}
		}
		shouldCheckAuth := lastAuthChk.IsZero() || (!winCredLeaseHealthy && !recentProxyTraffic && time.Since(lastAuthChk) >= 45*time.Second)
		if shouldCheckAuth {
			e.stateMu.Lock()
			e.lastAuthValidCheck = time.Now()
			e.stateMu.Unlock()
			allValid, checked := e.deps.CheckHubsAuthValid(ctx)
			// QueryAuthValidStatusRPC calls GetAuthStatus inside language_server.exe, which runs
			// AuthClient.evaluateCurrentAuthWithCause -> UpdateEndpointURL() and resets endpointURL to Google default!
			e.RebindCloudCodeProxyWhenStepIdle(ctx)
			if checked > 0 && !allValid {
				if e.canUsePerStepProxy(ctx) {
					// Never set authBroken=true when per-step proxy is active! Cross-account WinCred + HotSwapLS while busy
					// triggers onAuthSessionReplacedWithScope -> cancelAuthSessionWork -> CancelAllActive() (USER_CANCELED).
					_ = e.healBusyWinCredPlaceholderLease(ctx)
					e.RebindCloudCodeProxyWhenStepIdle(ctx)
				} else {
					authBroken = true
				}
			}
		}
	}
	if busy && !authBroken {
		return false
	}
	if !authBroken && !lastFailedCommit.IsZero() && time.Since(lastFailedCommit) < 15*time.Second {
		return false
	}

	if !e.switchMu.TryLock() {
		return false
	}
	defer e.switchMu.Unlock()

	e.stateMu.RLock()
	pending = e.pendingWinCredCommit
	targetEmail = e.proxyActiveEmail
	lastFailedCommit = e.lastFailedCommitAt
	e.stateMu.RUnlock()
	if !pending || targetEmail == "" {
		return false
	}
	if !authBroken && !lastFailedCommit.IsZero() && time.Since(lastFailedCommit) < 15*time.Second {
		return false
	}
	if !authBroken && e.isBusyForWinCredCommit() {
		return false
	}

	cred, err := e.prepareCredential(ctx, targetEmail)
	if err != nil {
		return false
	}
	if !authBroken && e.isBusyForWinCredCommit() {
		return false
	}

	start := time.Now()
	e.hotSwapInFlight.Store(true)
	defer e.hotSwapInFlight.Store(false)

	e.syncOnboardingState(targetEmail, false)
	if err := e.deps.WriteCredentials(cred); err != nil {
		e.stateMu.Lock()
		e.lastFailedCommitAt = time.Now()
		e.stateMu.Unlock()
		return false
	}
	e.noteFullWinCredWrite(targetEmail, cred.Expiry)
	swapped := true
	if e.deps.HotSwapLS != nil {
		hsCtx, cancelHS := context.WithTimeout(ctx, 8*time.Second)
		em, ok, _ := e.deps.HotSwapLS(hsCtx, targetEmail)
		cancelHS()
		swapped = ok && strings.EqualFold(strings.TrimSpace(em), targetEmail)
	}
	if !swapped {
		e.stateMu.Lock()
		e.lastFailedCommitAt = time.Now()
		e.stateMu.Unlock()
		e.syncProxyTargetAndForceRebind(ctx, cred)
		return false
	}

	e.stateMu.Lock()
	e.lastFailedCommitAt = time.Time{}
	if strings.EqualFold(e.proxyActiveEmail, targetEmail) {
		e.pendingWinCredCommit = false
		if e.state == StateIdle {
			e.statusMsg = fmt.Sprintf("✅ Đã đồng bộ hoàn tất %s xuống WinCred & RAM (0 ngắt quãng)", targetEmail)
		}
	}
	e.stateMu.Unlock()
	e.clearProxyBreadcrumb()
	e.syncProxyTargetAndForceRebind(ctx, cred)
	e.syncOnboardingState(targetEmail, true)
	e.notifyUISync(targetEmail, false)
	e.logTimeline(start, time.Since(start), "DEFERRED_WINCRED_COMMIT", fmt.Sprintf("Hoàn tất đồng bộ nền WinCred & HotSwapLS cho %s lúc phiên rảnh (%dms)", targetEmail, time.Since(start).Milliseconds()))
	return true
}

func (e *Engine) noteFullWinCredWrite(email string, exp time.Time) {
	if e == nil {
		return
	}
	em := strings.ToLower(strings.TrimSpace(email))
	if exp.IsZero() {
		exp = time.Now().Add(55 * time.Minute)
	}
	e.leaseMu.Lock()
	e.lastLeaseEmail = em
	e.lastLeaseRefreshAt = time.Now()
	e.lastLeaseCommittedExp = exp
	e.leaseMu.Unlock()
}

func stripWinCredLeaseSuffix(tok string) string {
	t := strings.TrimSpace(tok)
	if idx := strings.Index(t, ".agy-lease-"); idx > 0 {
		return t[:idx]
	}
	return t
}

func isOAuthRevokedError(err error) bool {
	if err == nil {
		return false
	}
	var tre *oauthflow.TokenRefreshError
	if errors.As(err, &tre) && tre.Revoked {
		return true
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "invalid_grant") || strings.Contains(low, "token has been expired or revoked")
}

func (e *Engine) healBusyWinCredPlaceholderLease(ctx context.Context) bool {
	if e == nil || e.deps.ReadWinCredState == nil || e.deps.ExtendWinCredLease == nil {
		return false
	}
	wc, ok := e.deps.ReadWinCredState()
	if !ok || strings.TrimSpace(wc.Email) == "" {
		return false
	}
	wcEmail := strings.ToLower(strings.TrimSpace(wc.Email))
	baseTok := stripWinCredLeaseSuffix(wc.AccessToken)
	if baseTok == "" {
		baseTok = "ya29.agy-placeholder"
	}

	e.leaseMu.Lock()
	e.leaseNonceSeq++
	seq := e.leaseNonceSeq
	leaseExp := time.Now().Add(90 * time.Minute)
	if !wc.Expiry.IsZero() && wc.Expiry.Add(30*time.Minute).After(leaseExp) {
		leaseExp = wc.Expiry.Add(30 * time.Minute)
	}
	if strings.EqualFold(e.lastLeaseEmail, wcEmail) && !e.lastLeaseCommittedExp.IsZero() && e.lastLeaseCommittedExp.Add(30*time.Minute).After(leaseExp) {
		leaseExp = e.lastLeaseCommittedExp.Add(30 * time.Minute)
	}
	e.leaseMu.Unlock()

	leaseTok := fmt.Sprintf("%s.agy-lease-%d", baseTok, seq)
	if err := e.deps.ExtendWinCredLease(wcEmail, leaseTok, leaseExp); err != nil {
		return false
	}
	if e.deps.SyncSameAccountSessionLS != nil {
		e.deps.SyncSameAccountSessionLS(ctx)
	}
	_ = e.RebindCloudCodeProxyWhenStepIdle(ctx)
	e.leaseMu.Lock()
	e.lastLeaseEmail = wcEmail
	e.lastLeaseRefreshAt = time.Now()
	e.lastLeaseCommittedExp = leaseExp
	e.leaseMu.Unlock()

	e.logTimeline(time.Now(), 0, "WINCRED_LEASE_KEEPALIVE", fmt.Sprintf("Gia hạn giữ chỗ UpdateSession cho %s tới %s (0 CancelAllActive khi Agent đang bận)", wcEmail, leaseExp.Format("15:04:05")))
	return true
}

// MaintainWinCredSessionLease proactively refreshes or extends the currently WinCred-resident account's OAuth lease
// 10+ minutes BEFORE language_server.exe's 5-minute expiryDelta triggers an in-memory doRefresh().
// - If the WinCred account's refresh_token is healthy: refreshes via Google OAuth and updates language_server.exe in-place
//   via UpdateSession (0 CancelAllActive) so language_server.exe never hits expiryDelta.
// - If the WinCred account's refresh_token is revoked (invalid_grant): immediately switches Per-Step Proxy to a healthy
//   backup account in 0ms and extends the placeholder WinCred lease via UpdateSession while Agents/Subagents are busy.
func (e *Engine) MaintainWinCredSessionLease(ctx context.Context) bool {
	if e == nil || e.deps.ReadWinCredState == nil || e.deps.ExtendWinCredLease == nil || e.deps.Store == nil {
		return false
	}
	if !e.leaseRunMu.TryLock() {
		return false
	}
	defer e.leaseRunMu.Unlock()

	wc, ok := e.deps.ReadWinCredState()
	if !ok || strings.TrimSpace(wc.Email) == "" {
		return false
	}
	wcEmail := strings.ToLower(strings.TrimSpace(wc.Email))

	e.leaseMu.Lock()
	sameEmail := strings.EqualFold(e.lastLeaseEmail, wcEmail)
	lastRefAt := e.lastLeaseRefreshAt
	lastExp := e.lastLeaseCommittedExp
	e.leaseMu.Unlock()

	cred, credErr := e.deps.Store.GetAccountCredential(wcEmail)
	isKnownRevoked := false
	if e.deps.Health != nil {
		if th, okH := e.deps.Health.Snapshot()[wcEmail]; okH && strings.EqualFold(th.Status, "revoked") {
			isKnownRevoked = true
		}
	}

	effectiveExp := wc.Expiry
	if sameEmail && !lastExp.IsZero() && (effectiveExp.IsZero() || lastExp.After(effectiveExp)) {
		effectiveExp = lastExp
	}
	if credErr == nil && !cred.Expiry.IsZero() && !sameEmail && (effectiveExp.IsZero() || cred.Expiry.After(effectiveExp)) {
		effectiveExp = cred.Expiry
	}

	needsLease := false
	if isKnownRevoked {
		needsLease = effectiveExp.IsZero() || time.Until(effectiveExp) < 25*time.Minute
	} else if effectiveExp.IsZero() || time.Until(effectiveExp) < 16*time.Minute {
		needsLease = true
	} else if !sameEmail || lastRefAt.IsZero() || time.Since(lastRefAt) >= 38*time.Minute {
		needsLease = true
	}
	if !needsLease {
		return false
	}

	refreshTok := strings.TrimSpace(wc.RefreshToken)
	if credErr == nil && strings.TrimSpace(cred.RefreshToken) != "" {
		refreshTok = strings.TrimSpace(cred.RefreshToken)
	}

	var refAcc oauthflow.AuthorizedAccount
	var refErr error
	if isKnownRevoked {
		refErr = &oauthflow.TokenRefreshError{
			Revoked: true,
			Err:     errors.New(`oauth2: "invalid_grant" "Bad Request"`),
		}
	} else if e.deps.Refresher != nil && refreshTok != "" {
		rCtx, cancelR := context.WithTimeout(ctx, 10*time.Second)
		refAcc, refErr = e.deps.Refresher(rCtx, refreshTok)
		cancelR()
		if e.deps.Health != nil {
			e.deps.Health.RecordOutcome(wcEmail, refAcc.Expiry, true, refErr)
		}
	} else {
		return false
	}

	if refErr == nil && strings.TrimSpace(refAcc.AccessToken) != "" {
		newTok := strings.TrimSpace(refAcc.AccessToken)
		newExp := refAcc.Expiry
		if newExp.IsZero() {
			newExp = time.Now().Add(58 * time.Minute)
		}
		if credErr == nil {
			rtSave := cred.RefreshToken
			if strings.TrimSpace(refAcc.RefreshToken) != "" {
				rtSave = strings.TrimSpace(refAcc.RefreshToken)
			}
			_ = e.deps.Store.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        cred.Email,
				AccessToken:  newTok,
				RefreshToken: rtSave,
				Expiry:       newExp,
				Tier:         cred.Tier,
				ProjectID:    cred.ProjectID,
				Status:       cred.Status,
			})
		}
		e.proxyMu.Lock()
		p := e.cloudCodeProxy
		e.proxyMu.Unlock()
		if p != nil {
			if curT, hasT := p.CurrentTarget(); hasT && strings.EqualFold(curT.Email, wcEmail) {
				curT.AccessToken = newTok
				curT.Expiry = newExp
				p.SetTarget(curT)
			}
		}

		winCredExp := newExp
		if !wc.Expiry.IsZero() && !winCredExp.After(wc.Expiry) {
			winCredExp = wc.Expiry.Add(time.Minute)
		}
		if sameEmail && !lastExp.IsZero() && !winCredExp.After(lastExp) {
			winCredExp = lastExp.Add(time.Minute)
		}
		if err := e.deps.ExtendWinCredLease(wcEmail, newTok, winCredExp); err != nil {
			return false
		}
		if e.deps.SyncSameAccountSessionLS != nil {
			e.deps.SyncSameAccountSessionLS(ctx)
		}
		_ = e.RebindCloudCodeProxyWhenStepIdle(ctx)
		e.leaseMu.Lock()
		e.lastLeaseEmail = wcEmail
		e.lastLeaseRefreshAt = time.Now()
		e.lastLeaseCommittedExp = winCredExp
		e.leaseMu.Unlock()
		return true
	}

	if isOAuthRevokedError(refErr) && e.canUsePerStepProxy(ctx) {
		activeEm, _ := e.currentActiveContext()
		e.stateMu.RLock()
		proxyEm := e.proxyActiveEmail
		deferred := e.pendingWinCredCommit
		e.stateMu.RUnlock()
		currentServed := activeEm
		if deferred && proxyEm != "" {
			currentServed = proxyEm
		}
		if currentServed == "" || strings.EqualFold(currentServed, wcEmail) {
			_, _ = e.handleProxyStepFailover(ctx, wcEmail, http.StatusUnauthorized, "pre_expiry_invalid_grant")
		}
		if e.isBusyForWinCredCommit() {
			return e.healBusyWinCredPlaceholderLease(ctx)
		}
		return e.CommitDeferredWinCredIfSafe(ctx)
	}
	return false
}

// DetachCloudCodeProxy commits any safe idle WinCred state and hands off all live language_server hubs
// in 0ms directly to a live BypassQuota Co-op Relay mount endpoint (if running), or restores Google's
// direct upstream CloudCode URL cleanly before the daemon exits on intentional user quit.
func (e *Engine) DetachCloudCodeProxy(ctx context.Context) {
	if e == nil {
		return
	}
	cCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	e.CommitDeferredWinCredIfSafe(cCtx)
	targetCloudCodeURL := ccpaproxy.DefaultUpstreamBaseURL
	if relayEndpoint := strings.TrimSpace(e.ProbeActiveClaudeRelayEndpoint()); relayEndpoint != "" {
		targetCloudCodeURL = relayEndpoint
	}
	bindFn := e.deps.ForceBindCloudCodeURL
	if bindFn == nil {
		bindFn = e.deps.BindCloudCodeURL
	}
	if bindFn != nil {
		_, _ = bindFn(cCtx, targetCloudCodeURL)
	}
	e.proxyMu.Lock()
	if e.cloudCodeProxy != nil {
		if nc := e.cloudCodeProxy.NativeClaudeEngine(); nc != nil {
			nc.PersistState()
		}
	}
	e.proxyEndpointURL = ""
	e.boundHubPIDs = make(map[uint32]string)
	e.proxyMu.Unlock()
}
