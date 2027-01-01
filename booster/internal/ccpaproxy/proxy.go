package ccpaproxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultUpstreamBaseURL is Google's production Antigravity Cloud Code PA endpoint.
const DefaultUpstreamBaseURL = "https://daily-cloudcode-pa.googleapis.com"

// DefaultMountPrefix is the loopback HTTP path prefix whose substring "cloudcode-pa" satisfies
// language_server.exe's isCloudCodePAHost check while falling back AICode calls to the proxy.
const DefaultMountPrefix = "/cloudcode-pa"

// DefaultResponseHeaderTimeout allows up to 5 minutes for deep-thinking / non-streaming Cloud Code responses
// before upstream sends the first HTTP response header.
const DefaultResponseHeaderTimeout = 5 * time.Minute

// MaxFailoverAttempts bounds consecutive per-step account failovers across large multi-tier pools.
const MaxFailoverAttempts = 24

const maxBufferedRequestBytes = 64 * 1024 * 1024 // 64 MiB cap for multi-file LLM context envelopes

// PoolClaude identifies the dedicated Claude·GPT generation slot used when split-pool routing is enabled.
const PoolClaude = "claude"

// TargetAccount represents the active OAuth identity and Cloud Code project stamped onto new LLM steps.
type TargetAccount struct {
	Email             string
	AccessToken       string
	RefreshToken      string
	ProjectID         string
	Expiry            time.Time
	SuppressAICredits bool
}

// Config configures the local loopback CCPA reverse proxy.
type Config struct {
	UpstreamBaseURL          string
	MountPrefix              string
	HTTPClient               *http.Client
	RefreshAccount           func(ctx context.Context, email string, force bool) (TargetAccount, error)
	ResolveProjectID         func(ctx context.Context, email string, accessToken string) (string, error)
	FailoverAccount          func(ctx context.Context, failedEmail string, statusCode int, reason string) (TargetAccount, bool)
	ValidateGenerationTarget func(ctx context.Context, target TargetAccount, modelID string) (reason string, ok bool)
	OnStepIdle               func()
	OnGenerationStep         func(email string, modelID string, phase string)
	OnLoadCodeAssistDone     func(statusCode int)
	OnActivity               func()
	// SplitPoolRouting reports (per request) whether Claude·GPT generation steps use a dedicated parallel slot.
	SplitPoolRouting func() bool
	// ClassifyRequestPool maps a request model ID to "claude" or "gemini".
	ClassifyRequestPool func(modelID string) string
	// FailoverPoolAccount rotates ONLY the given pool slot (never the primary IDE identity).
	FailoverPoolAccount func(ctx context.Context, pool string, failedEmail string, statusCode int, reason string) (TargetAccount, bool)
	// ValidatePoolTarget validates a target for a pool slot right before a generation step.
	ValidatePoolTarget func(ctx context.Context, pool string, target TargetAccount, modelID string) (reason string, ok bool)
}

// Stats exposes live per-step proxy telemetry for /api/status observability.
type Stats struct {
	TargetEmail       string    `json:"target_email,omitempty"`
	TargetProjectID   string    `json:"target_project_id,omitempty"`
	ClaudeTargetEmail string    `json:"claude_target_email,omitempty"`
	ForwardedSteps    uint64    `json:"forwarded_steps"`
	FailoverRescues   uint64    `json:"failover_rescues"`
	LastActivityAt    time.Time `json:"last_activity_at,omitempty"`
}

// Proxy intercepts loopback Cloud Code PA requests at per-step HTTP boundaries and stamps the active TargetAccount.
type Proxy struct {
	upstreamBase             string
	mountPrefix              string
	client                   *http.Client
	refreshAccount           func(ctx context.Context, email string, force bool) (TargetAccount, error)
	resolveProject           func(ctx context.Context, email string, accessToken string) (string, error)
	failoverAccount          func(ctx context.Context, failedEmail string, statusCode int, reason string) (TargetAccount, bool)
	validateGenerationTarget func(ctx context.Context, target TargetAccount, modelID string) (string, bool)
	onStepIdle               atomic.Pointer[func()]
	onGenerationStep         atomic.Pointer[func(email string, modelID string, phase string)]
	onLoadCodeAssistDone     atomic.Pointer[func(statusCode int)]
	onActivity               atomic.Pointer[func()]

	splitPoolRouting    func() bool
	classifyRequestPool func(modelID string) string
	failoverPoolAccount func(ctx context.Context, pool string, failedEmail string, statusCode int, reason string) (TargetAccount, bool)
	validatePoolTarget  func(ctx context.Context, pool string, target TargetAccount, modelID string) (string, bool)
	claudeTarget        atomic.Pointer[TargetAccount]

	target               atomic.Pointer[TargetAccount]
	forwardedSteps       atomic.Uint64
	failoverRescues      atomic.Uint64
	lastActivityUnixNano atomic.Int64
	inFlightMu           sync.Mutex
	inFlightCount        int64
	inFlightZeroCh       chan struct{}
	catalogMu            sync.Mutex
	catalogInFlight      int64
	catalogZeroCh        chan struct{}
}

// New constructs a loopback CCPA reverse proxy ready to mount on the daemon HTTP mux.
func New(cfg Config) *Proxy {
	up := strings.TrimRight(strings.TrimSpace(cfg.UpstreamBaseURL), "/")
	if up == "" {
		up = DefaultUpstreamBaseURL
	}
	prefix := strings.TrimRight(strings.TrimSpace(cfg.MountPrefix), "/")
	if prefix == "" {
		prefix = DefaultMountPrefix
	}
	client := cfg.HTTPClient
	if client == nil {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.ForceAttemptHTTP2 = true
		tr.MaxIdleConns = 64
		tr.MaxIdleConnsPerHost = 32
		tr.IdleConnTimeout = 90 * time.Second
		tr.ResponseHeaderTimeout = DefaultResponseHeaderTimeout
		// Disable automatic transport decompression so non-SSE responses keep exact upstream semantics unless requested.
		client = &http.Client{
			Transport: tr,
			Timeout:   0, // Never kill multi-minute deep-thinking SSE streams mid-turn
		}
	}
	p := &Proxy{
		upstreamBase:             up,
		mountPrefix:              prefix,
		client:                   client,
		refreshAccount:           cfg.RefreshAccount,
		resolveProject:           cfg.ResolveProjectID,
		failoverAccount:          cfg.FailoverAccount,
		validateGenerationTarget: cfg.ValidateGenerationTarget,
		splitPoolRouting:         cfg.SplitPoolRouting,
		classifyRequestPool:      cfg.ClassifyRequestPool,
		failoverPoolAccount:      cfg.FailoverPoolAccount,
		validatePoolTarget:       cfg.ValidatePoolTarget,
	}
	if cfg.OnStepIdle != nil {
		p.SetOnStepIdle(cfg.OnStepIdle)
	}
	if cfg.OnGenerationStep != nil {
		p.SetOnGenerationStep(cfg.OnGenerationStep)
	}
	if cfg.OnLoadCodeAssistDone != nil {
		p.SetOnLoadCodeAssistDone(cfg.OnLoadCodeAssistDone)
	}
	if cfg.OnActivity != nil {
		p.SetOnActivity(cfg.OnActivity)
	}
	return p
}

// SetOnActivity registers a lightweight callback invoked whenever loopback traffic arrives on /cloudcode-pa.
func (p *Proxy) SetOnActivity(fn func()) {
	if p == nil {
		return
	}
	if fn == nil {
		p.onActivity.Store(nil)
		return
	}
	cb := fn
	p.onActivity.Store(&cb)
}

// SetOnStepIdle registers a non-blocking callback invoked whenever InFlightSteps transitions from >0 down to 0.
func (p *Proxy) SetOnStepIdle(fn func()) {
	if p == nil {
		return
	}
	if fn == nil {
		p.onStepIdle.Store(nil)
		return
	}
	cb := fn
	p.onStepIdle.Store(&cb)
}

// SetOnGenerationStep registers a callback invoked on generation step lifecycle ("start" and "done") for real-time quota sync.
func (p *Proxy) SetOnGenerationStep(fn func(email string, modelID string, phase string)) {
	if p == nil {
		return
	}
	if fn == nil {
		p.onGenerationStep.Store(nil)
		return
	}
	cb := fn
	p.onGenerationStep.Store(&cb)
}

func (p *Proxy) emitGenerationStep(email string, modelID string, phase string) {
	if p == nil {
		return
	}
	cbPtr := p.onGenerationStep.Load()
	if cbPtr == nil || *cbPtr == nil {
		return
	}
	(*cbPtr)(strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(modelID), phase)
}

// SetOnLoadCodeAssistDone registers a callback invoked once a :loadCodeAssist response has finished streaming
// and InFlightCatalogFetches has decremented so callers can defeat silent post-validation UpdateEndpointURL resets.
func (p *Proxy) SetOnLoadCodeAssistDone(fn func(statusCode int)) {
	if p == nil {
		return
	}
	if fn == nil {
		p.onLoadCodeAssistDone.Store(nil)
		return
	}
	cb := fn
	p.onLoadCodeAssistDone.Store(&cb)
}

func (p *Proxy) emitLoadCodeAssistDone(statusCode int) {
	if p == nil || statusCode <= 0 {
		return
	}
	cbPtr := p.onLoadCodeAssistDone.Load()
	if cbPtr == nil || *cbPtr == nil {
		return
	}
	(*cbPtr)(statusCode)
}

// UpdateTargetCreditsPolicyIfEmail atomically updates SuppressAICredits (and ProjectID if non-empty) on every slot
// (primary and Claude·GPT split slot) whose active target is still email.
func (p *Proxy) UpdateTargetCreditsPolicyIfEmail(email string, projectID string, suppressAICredits bool) bool {
	if p == nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(email))
	if want == "" {
		return false
	}
	primary := updateSlotCreditsPolicy(&p.target, want, projectID, suppressAICredits)
	claude := updateSlotCreditsPolicy(&p.claudeTarget, want, projectID, suppressAICredits)
	return primary || claude
}

func updateSlotCreditsPolicy(slot *atomic.Pointer[TargetAccount], want string, projectID string, suppressAICredits bool) bool {
	for {
		cur := slot.Load()
		if cur == nil || !strings.EqualFold(strings.TrimSpace(cur.Email), want) {
			return false
		}
		next := *cur
		proj := strings.TrimSpace(projectID)
		if proj != "" {
			next.ProjectID = proj
		}
		next.SuppressAICredits = suppressAICredits
		if next.ProjectID == cur.ProjectID && next.SuppressAICredits == cur.SuppressAICredits {
			return true
		}
		if slot.CompareAndSwap(cur, &next) {
			return true
		}
	}
}

// SetPoolTarget sets the dedicated split-pool slot target (currently only PoolClaude); other pools set the primary target.
func (p *Proxy) SetPoolTarget(pool string, acc TargetAccount) {
	if p == nil {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(pool), PoolClaude) {
		p.SetTarget(acc)
		return
	}
	acc.Email = strings.ToLower(strings.TrimSpace(acc.Email))
	acc.AccessToken = strings.TrimSpace(acc.AccessToken)
	acc.ProjectID = strings.TrimSpace(acc.ProjectID)
	if acc.Email == "" && acc.AccessToken == "" {
		p.claudeTarget.Store(nil)
		return
	}
	cp := acc
	p.claudeTarget.Store(&cp)
}

// CurrentPoolTarget returns the dedicated split-pool slot target if one has been assigned.
func (p *Proxy) CurrentPoolTarget(pool string) (TargetAccount, bool) {
	if p == nil {
		return TargetAccount{}, false
	}
	if !strings.EqualFold(strings.TrimSpace(pool), PoolClaude) {
		return p.CurrentTarget()
	}
	ptr := p.claudeTarget.Load()
	if ptr == nil || (ptr.Email == "" && ptr.AccessToken == "") {
		return TargetAccount{}, false
	}
	return *ptr, true
}

// splitActive reports whether split-pool routing is currently enabled, clearing any stale Claude slot when it is not.
func (p *Proxy) splitActive() bool {
	if p == nil || p.splitPoolRouting == nil || p.classifyRequestPool == nil {
		return false
	}
	if !p.splitPoolRouting() {
		if p.claudeTarget.Load() != nil {
			p.claudeTarget.Store(nil)
		}
		return false
	}
	return true
}

// SetTarget atomically swaps the account stamped onto all subsequent CCPA HTTP steps (0ms, zero effect on in-flight SSE streams).
func (p *Proxy) SetTarget(acc TargetAccount) {
	if p == nil {
		return
	}
	acc.Email = strings.ToLower(strings.TrimSpace(acc.Email))
	acc.AccessToken = strings.TrimSpace(acc.AccessToken)
	acc.ProjectID = strings.TrimSpace(acc.ProjectID)
	if acc.Email == "" && acc.AccessToken == "" {
		p.target.Store(nil)
		return
	}
	cp := acc
	p.target.Store(&cp)
}

// ClearTarget removes any active proxy account override (falling back to passthrough Authorization).
func (p *Proxy) ClearTarget() {
	if p != nil {
		p.target.Store(nil)
	}
}

// CurrentTarget returns a copy of the currently active proxy target account, if set.
func (p *Proxy) CurrentTarget() (TargetAccount, bool) {
	if p == nil {
		return TargetAccount{}, false
	}
	ptr := p.target.Load()
	if ptr == nil || (ptr.Email == "" && ptr.AccessToken == "") {
		return TargetAccount{}, false
	}
	return *ptr, true
}

// SnapshotStats returns live proxy telemetry counters and target metadata.
func (p *Proxy) SnapshotStats() Stats {
	if p == nil {
		return Stats{}
	}
	var st Stats
	if cur, ok := p.CurrentTarget(); ok {
		st.TargetEmail = cur.Email
		st.TargetProjectID = cur.ProjectID
	}
	if ct, ok := p.CurrentPoolTarget(PoolClaude); ok {
		st.ClaudeTargetEmail = ct.Email
	}
	st.ForwardedSteps = p.forwardedSteps.Load()
	st.FailoverRescues = p.failoverRescues.Load()
	st.LastActivityAt = p.LastActivityAt()
	return st
}

// LastActivityAt returns the timestamp of the most recent loopback request received on /cloudcode-pa.
func (p *Proxy) LastActivityAt() time.Time {
	if p == nil {
		return time.Time{}
	}
	ns := p.lastActivityUnixNano.Load()
	if ns <= 0 {
		return time.Time{}
	}
	return time.Unix(0, ns)
}

// InFlightSteps returns the number of active loopback CCPA HTTP/SSE requests currently streaming or awaiting upstream.
func (p *Proxy) InFlightSteps() int64 {
	if p == nil {
		return 0
	}
	p.inFlightMu.Lock()
	n := p.inFlightCount
	p.inFlightMu.Unlock()
	return n
}

func (p *Proxy) beginInFlight() {
	p.inFlightMu.Lock()
	if p.inFlightCount == 0 {
		p.inFlightZeroCh = make(chan struct{})
	}
	p.inFlightCount++
	p.inFlightMu.Unlock()
}

func (p *Proxy) endInFlight() {
	becameIdle := false
	p.inFlightMu.Lock()
	if p.inFlightCount > 0 {
		p.inFlightCount--
		if p.inFlightCount == 0 {
			becameIdle = true
			if p.inFlightZeroCh != nil {
				close(p.inFlightZeroCh)
				p.inFlightZeroCh = nil
			}
		}
	}
	p.inFlightMu.Unlock()
	if becameIdle {
		if cb := p.onStepIdle.Load(); cb != nil && *cb != nil {
			go (*cb)()
		}
	}
}

// WaitInFlight blocks until all active CCPA HTTP/SSE streams finish or ctx expires (returning immediately if idle).
func (p *Proxy) WaitInFlight(ctx context.Context) bool {
	if p == nil {
		return true
	}
	p.inFlightMu.Lock()
	if p.inFlightCount <= 0 || p.inFlightZeroCh == nil {
		p.inFlightMu.Unlock()
		return true
	}
	ch := p.inFlightZeroCh
	p.inFlightMu.Unlock()

	select {
	case <-ch:
		return true
	case <-ctx.Done():
		return p.InFlightSteps() <= 0
	}
}

// InFlightCatalogFetches returns the number of active :loadCodeAssist or :fetchAvailableModels requests in flight.
func (p *Proxy) InFlightCatalogFetches() int64 {
	if p == nil {
		return 0
	}
	p.catalogMu.Lock()
	n := p.catalogInFlight
	p.catalogMu.Unlock()
	return n
}

func (p *Proxy) beginCatalogFetch() {
	p.catalogMu.Lock()
	if p.catalogInFlight == 0 {
		p.catalogZeroCh = make(chan struct{})
	}
	p.catalogInFlight++
	p.catalogMu.Unlock()
}

func (p *Proxy) endCatalogFetch() {
	p.catalogMu.Lock()
	if p.catalogInFlight > 0 {
		p.catalogInFlight--
		if p.catalogInFlight == 0 && p.catalogZeroCh != nil {
			close(p.catalogZeroCh)
			p.catalogZeroCh = nil
		}
	}
	p.catalogMu.Unlock()
}

// WaitCatalogIdle blocks until all active :loadCodeAssist and :fetchAvailableModels requests finish or ctx expires.
func (p *Proxy) WaitCatalogIdle(ctx context.Context) bool {
	if p == nil {
		return true
	}
	p.catalogMu.Lock()
	if p.catalogInFlight <= 0 || p.catalogZeroCh == nil {
		p.catalogMu.Unlock()
		return true
	}
	ch := p.catalogZeroCh
	p.catalogMu.Unlock()

	select {
	case <-ch:
		return true
	case <-ctx.Done():
		return p.InFlightCatalogFetches() <= 0
	}
}

// ExtractEnvelopeModelID extracts the top-level "model" string from a plain or gzip-compressed CCPA JSON envelope.
func ExtractEnvelopeModelID(rawBody []byte, isGzip bool) string {
	if len(rawBody) == 0 {
		return ""
	}
	plain := rawBody
	if isGzip {
		zr, err := gzip.NewReader(bytes.NewReader(rawBody))
		if err != nil {
			return ""
		}
		dec, rErr := io.ReadAll(io.LimitReader(zr, maxBufferedRequestBytes))
		_ = zr.Close()
		if rErr != nil {
			return ""
		}
		plain = dec
	}
	trimmed := bytes.TrimSpace(plain)
	if len(trimmed) < 2 || trimmed[0] != '{' {
		return ""
	}
	var env struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(plain, &env) != nil {
		return ""
	}
	return strings.TrimSpace(env.Model)
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	ra := strings.TrimSpace(remoteAddr)
	if ra == "" {
		return false
	}
	host, _, err := net.SplitHostPort(ra)
	if err != nil {
		host = ra
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

var hopByHopHeaders = map[string]bool{
	"Connection":          true,
	"Keep-Alive":          true,
	"Proxy-Authenticate":  true,
	"Proxy-Authorization": true,
	"Te":                  true,
	"Trailer":             true,
	"Transfer-Encoding":   true,
	"Upgrade":             true,
	"Host":                true,
	"Content-Length":      true,
}

// RewriteProjectEnvelope rewrites ONLY the top-level "project" (or "cloudaicompanionProject") JSON field while
// keeping nested "request" bytes (contents, thoughtSignature, signature, tools, numeric formatting) 100% untouched.
// Transparently handles gzip-compressed request payloads (GzipRequestMinBytes = 1024 in language_server.exe).
func RewriteProjectEnvelope(rawBody []byte, isGzip bool, targetProject string, isLoadCodeAssist bool) ([]byte, bool) {
	return RewriteEnvelopeForTarget(rawBody, isGzip, targetProject, isLoadCodeAssist, false)
}

// RewriteEnvelopeForTarget rewrites top-level project fields and optionally strips top-level "enabledCreditTypes"
// for targets with insufficient overage AI credits (< minimumCreditAmountForUsage) so Cloud Code evaluates standard
// subscription quota cleanly instead of aborting with HTTP 429 INSUFFICIENT_G1_CREDITS_BALANCE (Error 2008).
func RewriteEnvelopeForTarget(rawBody []byte, isGzip bool, targetProject string, isLoadCodeAssist bool, suppressAICredits bool) ([]byte, bool) {
	if len(rawBody) == 0 {
		return rawBody, isGzip
	}
	proj := strings.TrimSpace(targetProject)
	plain := rawBody
	if isGzip {
		zr, err := gzip.NewReader(bytes.NewReader(rawBody))
		if err != nil {
			return rawBody, isGzip
		}
		dec, rErr := io.ReadAll(io.LimitReader(zr, maxBufferedRequestBytes))
		_ = zr.Close()
		if rErr != nil {
			return rawBody, isGzip
		}
		plain = dec
	}

	trimmed := bytes.TrimSpace(plain)
	if len(trimmed) < 2 || trimmed[0] != '{' {
		return rawBody, isGzip
	}

	var top map[string]json.RawMessage
	if err := json.Unmarshal(plain, &top); err != nil || top == nil {
		return rawBody, isGzip
	}

	changed := false
	if _, hasProj := top["project"]; hasProj && proj != "" {
		if encProj, err := json.Marshal(proj); err == nil && !bytes.Equal(bytes.TrimSpace(top["project"]), encProj) {
			top["project"] = encProj
			changed = true
		}
	}
	if _, hasCAProj := top["cloudaicompanionProject"]; hasCAProj {
		if proj != "" {
			if encProj, err := json.Marshal(proj); err == nil && !bytes.Equal(bytes.TrimSpace(top["cloudaicompanionProject"]), encProj) {
				top["cloudaicompanionProject"] = encProj
				changed = true
			}
		} else if isLoadCodeAssist {
			delete(top, "cloudaicompanionProject")
			changed = true
		}
	}
	if suppressAICredits {
		for _, k := range []string{"enabledCreditTypes", "enabled_credit_types"} {
			if _, hasCT := top[k]; hasCT {
				delete(top, k)
				changed = true
			}
		}
		if reqRaw, hasReq := top["request"]; hasReq && (bytes.Contains(reqRaw, []byte("enabledCreditTypes")) || bytes.Contains(reqRaw, []byte("enabled_credit_types"))) {
			var reqMap map[string]json.RawMessage
			if json.Unmarshal(reqRaw, &reqMap) == nil && reqMap != nil {
				reqChanged := false
				for _, k := range []string{"enabledCreditTypes", "enabled_credit_types"} {
					if _, hasCT := reqMap[k]; hasCT {
						delete(reqMap, k)
						reqChanged = true
					}
				}
				if reqChanged {
					if encReq, mErr := json.Marshal(reqMap); mErr == nil {
						top["request"] = encReq
						changed = true
					}
				}
			}
		}
	}
	if !changed {
		return rawBody, isGzip
	}

	rewritten, err := json.Marshal(top)
	if err != nil {
		return rawBody, isGzip
	}
	if !isGzip {
		return rewritten, false
	}
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, wErr := zw.Write(rewritten); wErr != nil {
		_ = zw.Close()
		return rewritten, false
	}
	if cErr := zw.Close(); cErr != nil {
		return rewritten, false
	}
	return gzBuf.Bytes(), true
}

func (p *Proxy) prepareFreshTarget(ctx context.Context, cur TargetAccount, triedFailover map[string]bool) TargetAccount {
	return p.prepareFreshTargetWith(ctx, cur, triedFailover, p.SetTarget, p.failoverAccount)
}

func (p *Proxy) prepareFreshTargetWith(
	ctx context.Context,
	cur TargetAccount,
	triedFailover map[string]bool,
	setTarget func(TargetAccount),
	failoverFn func(ctx context.Context, failedEmail string, statusCode int, reason string) (TargetAccount, bool),
) TargetAccount {
	if cur.Email == "" {
		return cur
	}
	needsRefresh := cur.AccessToken == "" || (!cur.Expiry.IsZero() && time.Until(cur.Expiry) < 12*time.Minute)
	if needsRefresh && p.refreshAccount != nil {
		if refreshed, err := p.refreshAccount(ctx, cur.Email, false); err == nil && strings.TrimSpace(refreshed.AccessToken) != "" {
			if strings.TrimSpace(refreshed.ProjectID) == "" {
				refreshed.ProjectID = cur.ProjectID
			}
			cur = refreshed
			setTarget(cur)
		} else if err != nil && (strings.TrimSpace(cur.AccessToken) == "" || (!cur.Expiry.IsZero() && time.Until(cur.Expiry) <= 30*time.Second)) && failoverFn != nil {
			if triedFailover != nil {
				triedFailover[strings.ToLower(cur.Email)] = true
			}
			if nextAcc, ok := failoverFn(ctx, cur.Email, http.StatusUnauthorized, "pre_request_refresh_failed"); ok && strings.TrimSpace(nextAcc.Email) != "" {
				if triedFailover == nil || !triedFailover[strings.ToLower(nextAcc.Email)] {
					if triedFailover != nil {
						triedFailover[strings.ToLower(nextAcc.Email)] = true
					}
					cur = nextAcc
					if (cur.AccessToken == "" || (!cur.Expiry.IsZero() && time.Until(cur.Expiry) < 12*time.Minute)) && p.refreshAccount != nil {
						if ref2, err2 := p.refreshAccount(ctx, cur.Email, false); err2 == nil && strings.TrimSpace(ref2.AccessToken) != "" {
							if strings.TrimSpace(ref2.ProjectID) == "" {
								ref2.ProjectID = cur.ProjectID
							}
							cur = ref2
						}
					}
					setTarget(cur)
					p.failoverRescues.Add(1)
				}
			}
		}
	}
	if strings.TrimSpace(cur.ProjectID) == "" && cur.AccessToken != "" && p.resolveProject != nil {
		if resolved, err := p.resolveProject(ctx, cur.Email, cur.AccessToken); err == nil && strings.TrimSpace(resolved) != "" {
			cur.ProjectID = strings.TrimSpace(resolved)
			setTarget(cur)
		}
	}
	return cur
}

func isInsufficientAICreditsErrorPayload(statusCode int, body []byte) bool {
	switch statusCode {
	case http.StatusBadRequest, http.StatusPaymentRequired, http.StatusForbidden, http.StatusTooManyRequests:
	default:
		return false
	}
	if len(body) == 0 {
		return false
	}
	up := strings.ToUpper(string(body))
	if strings.Contains(up, "INSUFFICIENT_G1_CREDITS_BALANCE") ||
		strings.Contains(up, "AI CREDITS BALANCE IS TOO LOW") {
		return true
	}
	return strings.Contains(up, `"ERROR_NUMBER"`) && strings.Contains(up, `"2008"`) && strings.Contains(up, "CREDITS")
}

func isTosViolationErrorPayload(statusCode int, body []byte) bool {
	if statusCode != http.StatusForbidden || len(body) == 0 {
		return false
	}
	up := strings.ToUpper(string(body))
	return strings.Contains(up, "TOS_VIOLATION") ||
		strings.Contains(up, "VIOLATION OF TERMS OF SERVICE") ||
		strings.Contains(up, "ACCESS TO GOOGLE ANTIGRAVITY HAS BEEN RESTRICTED") ||
		strings.Contains(up, "ANTIGRAVITY.GOOGLE.COM/APPEAL")
}

func peekResponseBody(resp *http.Response, maxBytes int64) []byte {
	if resp == nil || resp.Body == nil || maxBytes <= 0 {
		return nil
	}
	orig := resp.Body
	chunk, _ := io.ReadAll(io.LimitReader(orig, maxBytes))
	if len(chunk) == 0 {
		return nil
	}
	resp.Body = struct {
		io.Reader
		io.Closer
	}{
		Reader: io.MultiReader(bytes.NewReader(chunk), orig),
		Closer: orig,
	}
	return chunk
}

// ServeHTTP forwards loopback Cloud Code PA requests to upstream with per-step credential stamping and 401/429/2008 auto-rescue.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		http.Error(w, "forbidden: loopback only", http.StatusForbidden)
		return
	}
	p.lastActivityUnixNano.Store(time.Now().UnixNano())
	if cb := p.onActivity.Load(); cb != nil && *cb != nil {
		(*cb)()
	}
	p.beginInFlight()
	defer p.endInFlight()

	subPath := r.URL.Path
	if strings.HasPrefix(subPath, p.mountPrefix) {
		subPath = strings.TrimPrefix(subPath, p.mountPrefix)
	}
	if !strings.HasPrefix(subPath, "/") {
		subPath = "/" + subPath
	}
	upstreamURL := p.upstreamBase + subPath
	if r.URL.RawQuery != "" {
		upstreamURL += "?" + r.URL.RawQuery
	}

	var origBody []byte
	if r.Body != nil {
		var err error
		origBody, err = io.ReadAll(io.LimitReader(r.Body, maxBufferedRequestBytes))
		_ = r.Body.Close()
		if err != nil {
			http.Error(w, "bad gateway: failed reading request body", http.StatusBadGateway)
			return
		}
	}
	origIsGzip := strings.Contains(strings.ToLower(r.Header.Get("Content-Encoding")), "gzip")
	isLoadCA := strings.Contains(subPath, ":loadCodeAssist")
	isCatalogFetch := isLoadCA || strings.Contains(subPath, ":fetchAvailableModels")
	finalStatusCode := 0
	if isLoadCA {
		// Registered BEFORE defer p.endCatalogFetch() so LIFO execution decrements catalogInFlight to 0 first!
		defer func() {
			p.emitLoadCodeAssistDone(finalStatusCode)
		}()
	}
	if isCatalogFetch {
		p.beginCatalogFetch()
		defer p.endCatalogFetch()
	}
	isGeneration := strings.Contains(subPath, ":streamGenerateContent") || strings.Contains(subPath, ":generateContent")
	reqModelID := ""
	if isGeneration {
		reqModelID = ExtractEnvelopeModelID(origBody, origIsGzip)
	}
	withModelReason := func(base string) string {
		if reqModelID != "" {
			return base + ":" + reqModelID
		}
		return base
	}

	refreshedCurrentOnce := false
	retriedSuppressCreditsSameAcc := false
	triedFailoverEmails := map[string]bool{}

	// Split-pool routing: Claude·GPT generation steps use a dedicated parallel slot that rotates independently
	// from the primary (IDE-bound) slot. All other traffic, and every request when split is off, uses the primary slot.
	slot := ""
	if p.splitActive() && isGeneration && strings.EqualFold(p.classifyRequestPool(reqModelID), PoolClaude) {
		slot = PoolClaude
	}
	getTarget := p.CurrentTarget
	setTarget := p.SetTarget
	failoverFn := p.failoverAccount
	validateFn := p.validateGenerationTarget
	if slot == PoolClaude {
		getTarget = func() (TargetAccount, bool) {
			if t, ok := p.CurrentPoolTarget(PoolClaude); ok {
				return t, true
			}
			// Lazy seeding: fall back to the primary slot until the Claude slot is first assigned
			return p.CurrentTarget()
		}
		setTarget = func(acc TargetAccount) { p.SetPoolTarget(PoolClaude, acc) }
		if p.failoverPoolAccount != nil {
			failoverFn = func(ctx context.Context, failedEmail string, statusCode int, reason string) (TargetAccount, bool) {
				return p.failoverPoolAccount(ctx, PoolClaude, failedEmail, statusCode, reason)
			}
		}
		if p.validatePoolTarget != nil {
			validateFn = func(ctx context.Context, target TargetAccount, modelID string) (string, bool) {
				return p.validatePoolTarget(ctx, PoolClaude, target, modelID)
			}
		}
	}
	prepare := func(ctx context.Context, cur TargetAccount) TargetAccount {
		return p.prepareFreshTargetWith(ctx, cur, triedFailoverEmails, setTarget, failoverFn)
	}

	curTarget, hasTarget := getTarget()
	if hasTarget {
		if curTarget.Email != "" {
			triedFailoverEmails[strings.ToLower(curTarget.Email)] = true
		}
		curTarget = prepare(r.Context(), curTarget)
		if curTarget.Email != "" {
			triedFailoverEmails[strings.ToLower(curTarget.Email)] = true
		}
	}
	if isGeneration {
		startEmail := ""
		if hasTarget {
			startEmail = curTarget.Email
		}
		p.emitGenerationStep(startEmail, reqModelID, "start")
		defer func() {
			doneEmail := ""
			if latest, ok := getTarget(); ok && latest.Email != "" {
				doneEmail = latest.Email
			} else if hasTarget {
				doneEmail = curTarget.Email
			}
			p.emitGenerationStep(doneEmail, reqModelID, "done")
		}()
	}

	var resp *http.Response
	for attempt := 0; attempt < MaxFailoverAttempts; attempt++ {
		if isGeneration && hasTarget && curTarget.Email != "" && attempt+1 < MaxFailoverAttempts && validateFn != nil && failoverFn != nil {
			if invalidReason, okValid := validateFn(r.Context(), curTarget, reqModelID); !okValid {
				if strings.TrimSpace(invalidReason) == "" {
					invalidReason = withModelReason("pre_gen_exhausted")
				}
				if nextAcc, okNext := failoverFn(r.Context(), curTarget.Email, http.StatusTooManyRequests, invalidReason); okNext && !triedFailoverEmails[strings.ToLower(nextAcc.Email)] {
					triedFailoverEmails[strings.ToLower(nextAcc.Email)] = true
					curTarget = prepare(r.Context(), nextAcc)
					setTarget(curTarget)
					refreshedCurrentOnce = false
					retriedSuppressCreditsSameAcc = false
					p.failoverRescues.Add(1)
					continue
				}
			}
		}

		bodyToSend := origBody
		sendGzip := origIsGzip
		authHeader := r.Header.Get("Authorization")

		if hasTarget && strings.TrimSpace(curTarget.AccessToken) != "" {
			authHeader = "Bearer " + strings.TrimSpace(curTarget.AccessToken)
			proj := strings.TrimSpace(curTarget.ProjectID)
			if proj == "" && !isLoadCA {
				proj = "aicode-consumers"
			}
			bodyToSend, sendGzip = RewriteEnvelopeForTarget(origBody, origIsGzip, proj, isLoadCA, curTarget.SuppressAICredits)
		}

		buildUpReq := func() (*http.Request, error) {
			uReq, bErr := http.NewRequestWithContext(r.Context(), r.Method, upstreamURL, bytes.NewReader(bodyToSend))
			if bErr != nil {
				return nil, bErr
			}
			for k, vals := range r.Header {
				if hopByHopHeaders[http.CanonicalHeaderKey(k)] {
					continue
				}
				for _, v := range vals {
					uReq.Header.Add(k, v)
				}
			}
			if authHeader != "" {
				uReq.Header.Set("Authorization", authHeader)
			}
			if sendGzip {
				uReq.Header.Set("Content-Encoding", "gzip")
			} else {
				uReq.Header.Del("Content-Encoding")
			}
			uReq.ContentLength = int64(len(bodyToSend))
			return uReq, nil
		}

		upReq, err := buildUpReq()
		if err != nil {
			http.Error(w, "bad gateway: request build failed", http.StatusBadGateway)
			return
		}

		upResp, doErr := p.client.Do(upReq)
		if doErr != nil && r.Context().Err() == nil {
			// Stale pooled HTTP/2 or TCP idle socket closed by upstream right before headers: flush idle pool and retry once!
			p.client.CloseIdleConnections()
			if retryReq, rErr := buildUpReq(); rErr == nil {
				upResp, doErr = p.client.Do(retryReq)
			}
		}
		if doErr != nil {
			http.Error(w, "bad gateway: "+doErr.Error(), http.StatusBadGateway)
			return
		}

		// Check transparent pre-stream rescue BEFORE committing response headers to language_server.exe!
		if hasTarget && attempt+1 < MaxFailoverAttempts {
			if upResp.StatusCode == http.StatusUnauthorized {
				if !refreshedCurrentOnce && p.refreshAccount != nil && curTarget.Email != "" {
					refreshedCurrentOnce = true
					if refreshed, rErr := p.refreshAccount(r.Context(), curTarget.Email, true); rErr == nil && strings.TrimSpace(refreshed.AccessToken) != "" {
						_, _ = io.Copy(io.Discard, io.LimitReader(upResp.Body, 64*1024))
						_ = upResp.Body.Close()
						if strings.TrimSpace(refreshed.ProjectID) == "" {
							refreshed.ProjectID = curTarget.ProjectID
						}
						curTarget = refreshed
						setTarget(curTarget)
						continue
					}
				}
				if failoverFn != nil && curTarget.Email != "" {
					if nextAcc, ok := failoverFn(r.Context(), curTarget.Email, http.StatusUnauthorized, withModelReason("auth_unauthorized")); ok && !triedFailoverEmails[strings.ToLower(nextAcc.Email)] {
						_, _ = io.Copy(io.Discard, io.LimitReader(upResp.Body, 64*1024))
						_ = upResp.Body.Close()
						triedFailoverEmails[strings.ToLower(nextAcc.Email)] = true
						curTarget = prepare(r.Context(), nextAcc)
						setTarget(curTarget)
						refreshedCurrentOnce = false
						retriedSuppressCreditsSameAcc = false
						p.failoverRescues.Add(1)
						continue
					}
				}
			} else {
				var errSample []byte
				isCredits2008 := false
				if upResp.StatusCode == http.StatusBadRequest || upResp.StatusCode == http.StatusPaymentRequired || upResp.StatusCode == http.StatusForbidden || upResp.StatusCode == http.StatusTooManyRequests {
					errSample = peekResponseBody(upResp, 16*1024)
					isCredits2008 = isInsufficientAICreditsErrorPayload(upResp.StatusCode, errSample)
				}
				if isCredits2008 && !curTarget.SuppressAICredits && !retriedSuppressCreditsSameAcc {
					// Account burned overage AI credits below minimumCreditAmountForUsage mid-session before RefreshQuotas ran:
					// flip SuppressAICredits=true on this account and retry once immediately using remaining subscription quota!
					retriedSuppressCreditsSameAcc = true
					_, _ = io.Copy(io.Discard, io.LimitReader(upResp.Body, 64*1024))
					_ = upResp.Body.Close()
					curTarget.SuppressAICredits = true
					setTarget(curTarget)
					p.failoverRescues.Add(1)
					continue
				}
				shouldFailover := upResp.StatusCode == http.StatusTooManyRequests ||
					upResp.StatusCode == http.StatusForbidden ||
					(upResp.StatusCode == http.StatusNotFound && isGeneration && reqModelID != "") ||
					isCredits2008
				if shouldFailover && failoverFn != nil && curTarget.Email != "" {
					failStatus := upResp.StatusCode
					failReason := withModelReason("quota_429")
					if isCredits2008 {
						failStatus = http.StatusTooManyRequests
						failReason = withModelReason("credits_2008")
					} else if upResp.StatusCode == http.StatusForbidden {
						if isTosViolationErrorPayload(upResp.StatusCode, errSample) {
							failReason = withModelReason("tos_403")
						} else {
							failReason = withModelReason("forbidden_403")
						}
					} else if upResp.StatusCode == http.StatusNotFound {
						failReason = withModelReason("model_404")
					}
					if nextAcc, ok := failoverFn(r.Context(), curTarget.Email, failStatus, failReason); ok && !triedFailoverEmails[strings.ToLower(nextAcc.Email)] {
						_, _ = io.Copy(io.Discard, io.LimitReader(upResp.Body, 64*1024))
						_ = upResp.Body.Close()
						triedFailoverEmails[strings.ToLower(nextAcc.Email)] = true
						curTarget = prepare(r.Context(), nextAcc)
						setTarget(curTarget)
						refreshedCurrentOnce = false
						retriedSuppressCreditsSameAcc = false
						p.failoverRescues.Add(1)
						continue
					}
				}
			}
		}

		resp = upResp
		break
	}

	if resp == nil {
		http.Error(w, "bad gateway: no upstream response", http.StatusBadGateway)
		return
	}
	finalStatusCode = resp.StatusCode
	defer resp.Body.Close()
	p.forwardedSteps.Add(1)

	for k, vals := range resp.Header {
		if hopByHopHeaders[http.CanonicalHeaderKey(k)] {
			continue
		}
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)

	flusher, canFlush := w.(http.Flusher)
	if canFlush {
		flusher.Flush()
	}

	buf := make([]byte, 4096)
	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := w.Write(buf[:n]); wErr != nil {
				return
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if rErr != nil {
			return
		}
	}
}
