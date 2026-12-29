package ccpaproxy_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
)

func TestCoopRelay_UnifiedAutoAndSplitChaining_HeadersAndStats(t *testing.T) {
	var googleHits atomic.Int64
	googleSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		googleHits.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"source\":\"google_direct\"}\n\n"))
	}))
	defer googleSrv.Close()

	// Decoy non-relay server returning plain 200 HTML on /healthz must be ignored by health discovery.
	decoySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not bypassquota</html>"))
	}))
	defer decoySrv.Close()

	type capturedRelayReq struct {
		Path         string
		RawQuery     string
		Auth         string
		TargetEmail  string
		PrimaryEmail string
		Offloaded    string
		CoopSource   string
		Project      string
		Model        string
	}
	var mu sync.Mutex
	var relayReqs []capturedRelayReq

	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"port":18995,"mountPrefix":"/cloudcode-pa","toolMode":"native_tool_pad"}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		var env struct {
			Project string `json:"project"`
			Model   string `json:"model"`
		}
		_ = json.Unmarshal(raw, &env)
		mu.Lock()
		relayReqs = append(relayReqs, capturedRelayReq{
			Path:         r.URL.Path,
			RawQuery:     r.URL.RawQuery,
			Auth:         r.Header.Get("Authorization"),
			TargetEmail:  r.Header.Get("X-Agy-Target-Email"),
			PrimaryEmail: r.Header.Get("X-Agy-Primary-Email"),
			Offloaded:    r.Header.Get("X-Agy-Offloaded"),
			CoopSource:   r.Header.Get("X-Agy-Coop-Source"),
			Project:      env.Project,
			Model:        env.Model,
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"source\":\"bypassquota_relay\"}\n\n"))
	}))
	defer relaySrv.Close()

	var splitOn atomic.Bool
	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:  googleSrv.URL,
		MountPrefix:      ccpaproxy.DefaultMountPrefix,
		ClaudeRelayURLs:  []string{decoySrv.URL, relaySrv.URL},
		SplitPoolRouting: splitOn.Load,
		ClassifyRequestPool: func(modelID string) string {
			low := strings.ToLower(modelID)
			if strings.Contains(low, "claude") || strings.Contains(low, "sonnet") || strings.Contains(low, "opus") || strings.Contains(low, "gpt") {
				return ccpaproxy.PoolClaude
			}
			return "gemini"
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "primary@example.com",
		AccessToken: "tok-primary",
		ProjectID:   "proj-primary",
		Expiry:      time.Now().Add(time.Hour),
	})

	boosterSrv := httptest.NewServer(p)
	defer boosterSrv.Close()

	if !p.IsClaudeRelayActive() {
		t.Fatalf("expected IsClaudeRelayActive() == true when valid BypassQuota /healthz is live")
	}
	wantEndpoint := relaySrv.URL + "/cloudcode-pa"
	if got := p.ActiveClaudeRelayEndpoint(); got != wantEndpoint {
		t.Fatalf("expected ActiveClaudeRelayEndpoint()=%q, got %q", wantEndpoint, got)
	}

	// 1. Gemini stream -> Google Direct (never Relay)
	respGem, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"gemini-3.1-pro-high","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("gemini stream failed: %v", err)
	}
	bodyGem, _ := io.ReadAll(respGem.Body)
	_ = respGem.Body.Close()
	if !strings.Contains(string(bodyGem), "google_direct") || googleHits.Load() != 1 {
		t.Fatalf("expected Gemini stream routed to Google Direct, got body=%s hits=%d", string(bodyGem), googleHits.Load())
	}

	// 2. OpenAI GPT stream -> Google Direct (BypassQuota only cuts Anthropic Claude SSE!)
	respGPT, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"gpt-4o","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("gpt stream failed: %v", err)
	}
	_, _ = io.ReadAll(respGPT.Body)
	_ = respGPT.Body.Close()
	if googleHits.Load() != 2 {
		t.Fatalf("expected non-Anthropic GPT stream routed to Google Direct, got hits=%d", googleHits.Load())
	}

	// 3. Mode 1 (Unified Auto: splitOn=false) -> Claude stream chains through Relay with primary credentials & X-Agy-Offloaded=0
	respClAuto, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"claude-sonnet-4-6-thinking","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("claude unified stream failed: %v", err)
	}
	bodyClAuto, _ := io.ReadAll(respClAuto.Body)
	_ = respClAuto.Body.Close()
	if !strings.Contains(string(bodyClAuto), "bypassquota_relay") {
		t.Fatalf("expected Claude unified stream routed through BypassQuota Relay, got %s", string(bodyClAuto))
	}

	stAuto := p.SnapshotStats()
	if !stAuto.ClaudeRelayChainActive || stAuto.ClaudeRelayChainedSteps != 1 || stAuto.Claude3POffloadedSteps != 0 || stAuto.Claude3PTargetEmail != "primary@example.com" {
		t.Fatalf("unexpected Stats after unified auto Claude step: %+v", stAuto)
	}

	// 4. Mode 2 (Split 2 streams: splitOn=true) -> Claude stream chains through Relay with dedicated Claude slot & X-Agy-Offloaded=1
	splitOn.Store(true)
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{
		Email:       "claude-slot@example.com",
		AccessToken: "tok-claude-slot",
		ProjectID:   "proj-claude-slot",
		Expiry:      time.Now().Add(time.Hour),
	})
	respClSplit, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"MODEL_CLAUDE_4_6_OPUS_THINKING","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("claude split stream failed: %v", err)
	}
	bodyClSplit, _ := io.ReadAll(respClSplit.Body)
	_ = respClSplit.Body.Close()
	if !strings.Contains(string(bodyClSplit), "bypassquota_relay") {
		t.Fatalf("expected Claude split stream routed through BypassQuota Relay, got %s", string(bodyClSplit))
	}

	// 4b. Synchronous :generateContent for Anthropic Claude subagents (/teamwork, /boost, /swarm) MUST also chain through Relay!
	respClSync, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:generateContent",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"claude-sonnet-5-5-low","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("claude sync generateContent failed: %v", err)
	}
	bodyClSync, _ := io.ReadAll(respClSync.Body)
	_ = respClSync.Body.Close()
	if !strings.Contains(string(bodyClSync), "bypassquota_relay") {
		t.Fatalf("expected Claude synchronous :generateContent routed through BypassQuota Relay, got %s", string(bodyClSync))
	}

	mu.Lock()
	gotReqs := append([]capturedRelayReq(nil), relayReqs...)
	mu.Unlock()
	if len(gotReqs) != 3 {
		t.Fatalf("expected exactly 3 Relay requests (auto stream + split stream + sync generateContent), got %d: %+v", len(gotReqs), gotReqs)
	}
	if gotReqs[0].Auth != "Bearer tok-primary" || gotReqs[0].Project != "proj-primary" ||
		gotReqs[0].TargetEmail != "primary@example.com" || gotReqs[0].PrimaryEmail != "primary@example.com" || gotReqs[0].Offloaded != "0" {
		t.Fatalf("unexpected headers/body on Unified Auto Relay request: %+v", gotReqs[0])
	}
	if gotReqs[1].Auth != "Bearer tok-claude-slot" || gotReqs[1].Project != "proj-claude-slot" ||
		gotReqs[1].TargetEmail != "claude-slot@example.com" || gotReqs[1].PrimaryEmail != "primary@example.com" || gotReqs[1].Offloaded != "1" {
		t.Fatalf("unexpected headers/body on Split Pool Relay request: %+v", gotReqs[1])
	}
	if gotReqs[2].Path != "/cloudcode-pa/v1internal:generateContent" || gotReqs[2].TargetEmail != "claude-slot@example.com" {
		t.Fatalf("unexpected headers/path on Sync GenerateContent Relay request: %+v", gotReqs[2])
	}

	stSplit := p.SnapshotStats()
	if !stSplit.ClaudeRelayChainActive || stSplit.ClaudeRelayChainedSteps != 3 || stSplit.Claude3POffloadedSteps != 2 || stSplit.Claude3PTargetEmail != "claude-slot@example.com" {
		t.Fatalf("unexpected Stats after split + sync Claude steps: %+v", stSplit)
	}

	// Verify JSON serialization carries required BypassQuota probeBoosterCoopCapability keys even before/after steps
	rawJSON, err := json.Marshal(stSplit)
	if err != nil {
		t.Fatal(err)
	}
	var jsonMap map[string]any
	if err := json.Unmarshal(rawJSON, &jsonMap); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"claude_relay_chain_active", "claude_relay_chained_steps", "claude_3p_offloaded_steps", "claude_3p_target_email"} {
		if _, ok := jsonMap[key]; !ok {
			t.Fatalf("missing required BypassQuota Co-op v4.2 JSON key %q in Stats: %s", key, string(rawJSON))
		}
	}
}

func TestCoopRelay_SeamlessDirectFallbackWhenRelayStops_AndFailover429ThroughRelay(t *testing.T) {
	var googleHits atomic.Int64
	googleSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		googleHits.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"source\":\"google_fallback_ok\",\"auth\":\"" + r.Header.Get("Authorization") + "\"}\n\n"))
	}))
	defer googleSrv.Close()

	var relayHits atomic.Int64
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"port":18995,"mountPrefix":"/cloudcode-pa"}`))
			return
		}
		relayHits.Add(1)
		if r.Header.Get("Authorization") == "Bearer tok-exhausted" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"source\":\"relay_rescued_ok\",\"target\":\"" + r.Header.Get("X-Agy-Target-Email") + "\"}\n\n"))
	}))

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:  googleSrv.URL,
		MountPrefix:      ccpaproxy.DefaultMountPrefix,
		ClaudeRelayURLs:  []string{relaySrv.URL},
		SplitPoolRouting: func() bool { return true },
		ClassifyRequestPool: func(modelID string) string {
			return ccpaproxy.PoolClaude
		},
		FailoverPoolAccount: func(_ context.Context, pool string, failedEmail string, statusCode int, _ string) (ccpaproxy.TargetAccount, bool) {
			if pool == ccpaproxy.PoolClaude && failedEmail == "exhausted@example.com" && statusCode == http.StatusTooManyRequests {
				return ccpaproxy.TargetAccount{
					Email:       "backup@example.com",
					AccessToken: "tok-backup",
					ProjectID:   "proj-backup",
					Expiry:      time.Now().Add(time.Hour),
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "primary@example.com",
		AccessToken: "tok-primary",
		ProjectID:   "proj-primary",
		Expiry:      time.Now().Add(time.Hour),
	})
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{
		Email:       "exhausted@example.com",
		AccessToken: "tok-exhausted",
		ProjectID:   "proj-exhausted",
		Expiry:      time.Now().Add(time.Hour),
	})

	boosterSrv := httptest.NewServer(p)
	defer boosterSrv.Close()

	// 1. 429 from Relay triggers Booster per-step FailoverPoolAccount and retries backup@example.com THROUGH Relay
	resp1, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"p","model":"claude-sonnet-4-6","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("429 rescue through relay failed: %v", err)
	}
	b1, _ := io.ReadAll(resp1.Body)
	_ = resp1.Body.Close()
	if resp1.StatusCode != http.StatusOK || !strings.Contains(string(b1), "backup@example.com") || relayHits.Load() != 2 {
		t.Fatalf("expected 429 rescue retried through Relay onto backup@example.com, status=%d body=%s relayHits=%d", resp1.StatusCode, string(b1), relayHits.Load())
	}

	// 2. Kill Relay suddenly while health cache is still warm -> immediate in-flight fallback to Google Direct!
	relaySrv.Close()
	resp2, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"p","model":"claude-sonnet-4-6","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("direct fallback after relay stop failed: %v", err)
	}
	b2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || !strings.Contains(string(b2), "google_fallback_ok") || !strings.Contains(string(b2), "Bearer tok-backup") {
		t.Fatalf("expected seamless fallback to Google Direct with tok-backup, status=%d body=%s", resp2.StatusCode, string(b2))
	}
	if p.IsClaudeRelayActive() || p.ActiveClaudeRelayEndpoint() != "" {
		t.Fatalf("expected Relay cache invalidated immediately after dial drop")
	}
}

func TestCoopRelay_MidStreamUnexpectedEOF_AbortsDownstreamChunkedFraming(t *testing.T) {
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"port":18995,"mountPrefix":"/cloudcode-pa"}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if fl, ok := w.(http.Flusher); ok {
			_, _ = w.Write([]byte("data: {\"partial\":true}\n\n"))
			fl.Flush()
		}
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, hErr := hj.Hijack()
			if hErr == nil {
				_ = conn.Close()
			}
		}
	}))
	defer relaySrv.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: relaySrv.URL,
		MountPrefix:     ccpaproxy.DefaultMountPrefix,
		ClaudeRelayURLs: []string{relaySrv.URL},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "primary@example.com",
		AccessToken: "tok-primary",
		ProjectID:   "proj-primary",
		Expiry:      time.Now().Add(time.Hour),
	})

	boosterSrv := httptest.NewServer(p)
	defer boosterSrv.Close()

	resp, err := http.Post(
		boosterSrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"p","model":"claude-sonnet-4-6","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("initial stream headers failed: %v", err)
	}
	defer resp.Body.Close()
	_, readErr := io.ReadAll(resp.Body)
	if readErr == nil {
		t.Fatalf("expected unexpected EOF / chunked framing error propagated when upstream aborts mid-SSE, got nil clean EOF")
	}
}
