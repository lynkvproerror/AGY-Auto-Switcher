package ccpaproxy_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
)

func gzipBytes(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func gunzipIfNeeded(t *testing.T, hdr http.Header, raw []byte) []byte {
	t.Helper()
	if !strings.Contains(strings.ToLower(hdr.Get("Content-Encoding")), "gzip") {
		return raw
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gunzip read: %v", err)
	}
	return out
}

// The language server received a JSON error under an event-stream content type.
// A single missing entity does not establish that the model is unsupported.
const geminiEntity404 = `{
  "error": {
    "code": 404,
    "message": "Requested entity was not found.",
    "status": "NOT_FOUND"
  }
}`

func TestProxy_GeminiEntity404(t *testing.T) {
	const success = "data: {\"result\":\"ok\"}\n\n"
	const payload = `{"model":"gemini-4-carbon-high","requestId":"test-step","project":"original","request":{"contents":[{"parts":[{"text":"hello"}]}]}}`
	for _, tc := range []struct {
		name   string
		path   string
		gzip   bool
		repeat bool
	}{
		{"stream", ":streamGenerateContent?alt=sse", true, false},
		{"nonstream", ":generateContent", false, false},
		{"persistent", ":streamGenerateContent?alt=sse", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls, failovers, validations atomic.Int32
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read request: %v", err)
				}
				if r.Method != http.MethodPost || r.URL.RequestURI() != "/v1internal"+tc.path ||
					r.Header.Get("Authorization") != "Bearer test-token" || (r.Header.Get("Content-Encoding") == "gzip") != tc.gzip {
					t.Error("request method, URI, credentials or encoding changed")
				}
				got := gunzipIfNeeded(t, r.Header, raw)
				var env struct {
					Model     string
					Project   string
					RequestID string
					Request   json.RawMessage
				}
				if err := json.Unmarshal(got, &env); err != nil || env.Project != "current" || env.Model != "gemini-4-carbon-high" ||
					env.RequestID != "test-step" || string(env.Request) != `{"contents":[{"parts":[{"text":"hello"}]}]}` {
					t.Error("unexpected generation envelope")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				if calls.Add(1) == 1 || tc.repeat {
					w.Header().Set("X-Test-Error", "missing")
					w.WriteHeader(http.StatusNotFound)
					_, _ = io.WriteString(w, geminiEntity404)
					return
				}
				_, _ = io.WriteString(w, success)
			}))
			defer up.Close()
			p := ccpaproxy.New(ccpaproxy.Config{
				UpstreamBaseURL:           up.URL,
				DisableDefaultClaudeRelay: true,
				ValidateGenerationTarget: func(context.Context, ccpaproxy.TargetAccount, string) (string, bool) {
					validations.Add(1)
					return "", true
				},
				FailoverAccount: func(context.Context, string, int, string) (ccpaproxy.TargetAccount, bool) {
					failovers.Add(1)
					return ccpaproxy.TargetAccount{}, false
				},
			})
			p.SetTarget(ccpaproxy.TargetAccount{Email: "current@example.com", AccessToken: "test-token", ProjectID: "current"})
			body := []byte(payload)
			if tc.gzip {
				body = gzipBytes(t, body)
			}
			r := httptest.NewRequest(http.MethodPost, "/cloudcode-pa/v1internal"+tc.path, bytes.NewReader(body))
			r.RemoteAddr = "127.0.0.1:12345"
			if tc.gzip {
				r.Header.Set("Content-Encoding", "gzip")
			}
			w := httptest.NewRecorder()
			p.ServeHTTP(w, r)
			if calls.Load() != 2 || failovers.Load() != 0 || validations.Load() != 1 {
				t.Fatalf("upstream calls=%d, model failovers=%d, validations=%d, want 2, 0, 1", calls.Load(), failovers.Load(), validations.Load())
			}
			wantStatus, wantBody, wantHeader := http.StatusOK, success, ""
			if tc.repeat {
				wantStatus, wantBody, wantHeader = http.StatusNotFound, geminiEntity404, "missing"
			}
			if w.Code != wantStatus || w.Body.String() != wantBody || w.Header().Get("X-Test-Error") != wantHeader {
				t.Fatalf("response = %d %q, error header=%q", w.Code, w.Body.String(), w.Header().Get("X-Test-Error"))
			}
			if st := p.SnapshotStats(); st.ForwardedSteps != 1 || st.TargetEmail != "current@example.com" || p.InFlightSteps() != 0 {
				t.Fatalf("expected one finished step on original target, got %+v", st)
			}
		})
	}
}

func TestProxy_GeminiEntity404Boundaries(t *testing.T) {
	const stream = "/cloudcode-pa/v1internal:streamGenerateContent"
	const model = "gemini-4-carbon-high"
	for _, tc := range []struct {
		name, path, reply string
		code              int
		wantReason        string
	}{
		{"safety", stream, `data: {"promptFeedback":{"blockReason":"SAFETY"}}`, 200, ""},
		{"catalog", "/cloudcode-pa/v1internal:loadCodeAssist", geminiEntity404, 404, ""},
		{"different_method_name", stream + "Batch", geminiEntity404, 404, "model_404:" + model},
		{"oversized", stream, geminiEntity404 + strings.Repeat(" ", 4096), 404, "model_404:" + model},
		{"model", stream, `{"error":{"code":404,"status":"NOT_FOUND","message":"Model not found."}}`, 404, "model_404:" + model},
		{"details", stream, strings.Replace(geminiEntity404, `"code":`, `"details":[{"reason":"MODEL_NOT_FOUND"}],"code":`, 1), 404, "model_404:" + model},
		{"malformed", stream, geminiEntity404 + "not-json", 404, "model_404:" + model},
		{"other_status", stream, geminiEntity404, 400, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.code)
				_, _ = io.WriteString(w, tc.reply)
			}))
			defer up.Close()
			var reason string
			p := ccpaproxy.New(ccpaproxy.Config{
				UpstreamBaseURL: up.URL, DisableDefaultClaudeRelay: true,
				FailoverAccount: func(_ context.Context, _ string, _ int, why string) (ccpaproxy.TargetAccount, bool) {
					reason = why
					return ccpaproxy.TargetAccount{}, false
				},
			})
			p.SetTarget(ccpaproxy.TargetAccount{Email: "current@example.com", AccessToken: "test-token"})
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{"model":"`+model+`","request":{}}`))
			req.RemoteAddr = "127.0.0.1:12345"
			rec := httptest.NewRecorder()
			p.ServeHTTP(rec, req)
			if calls.Load() != 1 || rec.Code != tc.code || rec.Body.String() != tc.reply || reason != tc.wantReason {
				t.Fatalf("calls=%d, status=%d, reason=%q, output=%q", calls.Load(), rec.Code, reason, rec.Body.String())
			}
		})
	}
}

type entity404Transport func(*http.Request) (*http.Response, error)

func (f entity404Transport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	return f(r)
}

func TestProxy_GeminiEntity404Interrupted(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		wantCalls, wantFailovers int
	}{
		{"cancel", 1, 0},
		{"retry_transport_failure", 2, 0},
		{"incomplete_body", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls, failovers := 0, 0
			transport := entity404Transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > 1 {
					return nil, errors.New("connection lost")
				}
				var body io.Reader = strings.NewReader(geminiEntity404)
				if tc.name == "cancel" {
					cancel()
				}
				if tc.name == "incomplete_body" {
					body = io.MultiReader(body, iotest.ErrReader(io.ErrUnexpectedEOF))
				}
				return &http.Response{
					StatusCode: http.StatusNotFound, Header: http.Header{"X-Test-Error": {"original"}},
					Body: io.NopCloser(body), ContentLength: -1, Request: r,
				}, nil
			})
			p := ccpaproxy.New(ccpaproxy.Config{
				HTTPClient: &http.Client{Transport: transport}, DisableDefaultClaudeRelay: true,
				FailoverAccount: func(context.Context, string, int, string) (ccpaproxy.TargetAccount, bool) {
					failovers++
					return ccpaproxy.TargetAccount{}, false
				},
			})
			p.SetTarget(ccpaproxy.TargetAccount{Email: "current@example.com", AccessToken: "test-token"})
			req := httptest.NewRequest(http.MethodPost, "/cloudcode-pa/v1internal:streamGenerateContent",
				strings.NewReader(`{"model":"gemini-4-carbon-high","request":{}}`)).WithContext(ctx)
			req.RemoteAddr = "127.0.0.1:12345"
			rec := httptest.NewRecorder()
			// A broken upstream stream must still abort the downstream connection.
			var aborted any
			func() {
				defer func() { aborted = recover() }()
				p.ServeHTTP(rec, req)
			}()
			if tc.name == "incomplete_body" {
				if aborted != http.ErrAbortHandler {
					t.Fatalf("incomplete body: got %v, want http.ErrAbortHandler", aborted)
				}
			} else if aborted != nil {
				t.Fatalf("unexpected panic: %v", aborted)
			}
			if calls != tc.wantCalls || failovers != tc.wantFailovers || p.InFlightSteps() != 0 {
				t.Fatalf("calls=%d, failovers=%d, in-flight=%d", calls, failovers, p.InFlightSteps())
			}
			if rec.Code != http.StatusNotFound || rec.Header().Get("X-Test-Error") != "original" || rec.Body.String() != geminiEntity404 {
				t.Fatalf("original response lost: status=%d, body=%q", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProxy_RejectsNonLoopbackRemoteAddr(t *testing.T) {
	upstreamCalled := false
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalled = true
		w.WriteHeader(http.StatusOK)
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
	})

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18990/cloudcode-pa/v1internal:loadCodeAssist", strings.NewReader(`{}`))
	req.RemoteAddr = "192.168.1.77:51234"
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for non-loopback caller, got %d", rec.Code)
	}
	if upstreamCalled {
		t.Fatal("upstream must NOT be contacted for non-loopback caller")
	}
}

func TestProxy_InFlightSSEStepContinuesWhileNextGzippedStepSwitchesAccountPreservingRawRequest(t *testing.T) {
	step1Chunk1Ready := make(chan struct{})
	allowStep1Finish := make(chan struct{})

	var mu sync.Mutex
	type seenReq struct {
		Path       string
		Query      string
		Auth       string
		RawBody    string
		RawRequest string
	}
	var seen []seenReq

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		plain := gunzipIfNeeded(t, r.Header, raw)
		var top map[string]json.RawMessage
		_ = json.Unmarshal(plain, &top)

		mu.Lock()
		callIdx := len(seen)
		seen = append(seen, seenReq{
			Path:       r.URL.Path,
			Query:      r.URL.RawQuery,
			Auth:       r.Header.Get("Authorization"),
			RawBody:    string(plain),
			RawRequest: string(top["request"]),
		})
		mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		if callIdx == 0 {
			_, _ = w.Write([]byte("data: {\"chunk\":1,\"acc\":\"A\"}\n\n"))
			if fl != nil {
				fl.Flush()
			}
			close(step1Chunk1Ready)
			<-allowStep1Finish
			_, _ = w.Write([]byte("data: {\"chunk\":2,\"acc\":\"A\"}\n\n"))
			if fl != nil {
				fl.Flush()
			}
			return
		}
		_, _ = w.Write([]byte("data: {\"chunk\":1,\"acc\":\"B\"}\n\n"))
		if fl != nil {
			fl.Flush()
		}
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "acc-a@example.com",
		AccessToken: "tok-acc-a",
		ProjectID:   "proj-acc-a",
		Expiry:      time.Now().Add(30 * time.Minute),
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	// 1. Start in-flight SSE Step k on Account A
	step1ResCh := make(chan string, 1)
	step1ErrCh := make(chan error, 1)
	go func() {
		resp, err := http.Post(
			proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
			"application/json",
			strings.NewReader(`{"project":"orig-ls-proj","model":"gemini-4-neon-high","request":{"sessionId":"12345","contents":[{"role":"user","parts":[{"text":"step k"}]}]}}`),
		)
		if err != nil {
			step1ErrCh <- err
			return
		}
		defer resp.Body.Close()
		b, rErr := io.ReadAll(resp.Body)
		if rErr != nil {
			step1ErrCh <- rErr
			return
		}
		step1ResCh <- string(b)
	}()

	<-step1Chunk1Ready

	// 2. Swap proxy target atomically to Account B WHILE Step k is still streaming mid-flight!
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "acc-b@example.com",
		AccessToken: "tok-acc-b",
		ProjectID:   "proj-acc-b",
		Expiry:      time.Now().Add(45 * time.Minute),
	})

	// 3. Send Step k+1 as a >1KB gzipped CCPA request containing exact thoughtSignature & integer fields
	exactInnerRequest := `{"sessionId":"-882716253","contents":[{"role":"model","parts":[{"thought":true,"text":"suy nghĩ tiếng Việt","thoughtSignature":"SIG_EXACT_RAW_BYTES_998877===="}]},{"role":"user","parts":[{"text":"` + strings.Repeat("x", 1100) + `"}]}],"generationConfig":{"maxOutputTokens":16384,"temperature":1.0}}`
	step2Plain := `{"project":"orig-ls-proj","model":"claude-sonnet-5-5-high","request":` + exactInnerRequest + `}`
	step2Gz := gzipBytes(t, []byte(step2Plain))

	req2, err := http.NewRequest(http.MethodPost, proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", bytes.NewReader(step2Gz))
	if err != nil {
		t.Fatal(err)
	}
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Content-Encoding", "gzip")
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("Step k+1 failed: %v", err)
	}
	body2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || !strings.Contains(string(body2), `"acc":"B"`) {
		t.Fatalf("expected Step k+1 200 OK from Account B, got status=%d body=%q", resp2.StatusCode, string(body2))
	}

	// 4. Let Step k finish streaming -> MUST receive both chunks uninterrupted!
	close(allowStep1Finish)
	select {
	case err := <-step1ErrCh:
		t.Fatalf("in-flight Step k errored during mid-stream account switch: %v", err)
	case fullStep1 := <-step1ResCh:
		if !strings.Contains(fullStep1, `"chunk":1`) || !strings.Contains(fullStep1, `"chunk":2`) {
			t.Fatalf("expected in-flight Step k to receive both SSE chunks intact, got %q", fullStep1)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for in-flight Step k SSE completion")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 {
		t.Fatalf("expected 2 upstream requests, got %d", len(seen))
	}
	if seen[0].Auth != "Bearer tok-acc-a" || !strings.Contains(seen[0].RawBody, `"project":"proj-acc-a"`) {
		t.Fatalf("expected Step k stamped with Account A token & project, got auth=%q body=%s", seen[0].Auth, seen[0].RawBody)
	}
	if seen[1].Path != "/v1internal:streamGenerateContent" || seen[1].Query != "alt=sse" {
		t.Fatalf("expected stripped /v1internal:streamGenerateContent?alt=sse, got %s?%s", seen[1].Path, seen[1].Query)
	}
	if seen[1].Auth != "Bearer tok-acc-b" || !strings.Contains(seen[1].RawBody, `"project":"proj-acc-b"`) {
		t.Fatalf("expected Step k+1 stamped with Account B token & project, got auth=%q body=%s", seen[1].Auth, seen[1].RawBody)
	}
	if seen[1].RawRequest != exactInnerRequest {
		t.Fatalf("expected inner 'request' JSON preserved 100%% byte-for-byte!\nwant: %s\ngot:  %s", exactInnerRequest, seen[1].RawRequest)
	}
}

func TestProxy_TransparentPreStreamRetryOn401RevokedAnd429Exhausted(t *testing.T) {
	var mu sync.Mutex
	var authOrder []string

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		plain := gunzipIfNeeded(t, r.Header, raw)
		mu.Lock()
		authOrder = append(authOrder, auth+"|"+string(plain))
		mu.Unlock()

		switch auth {
		case "Bearer tok-revoked":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":401,"status":"UNAUTHENTICATED"}}`))
		case "Bearer tok-exhausted":
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`))
		case "Bearer tok-healthy":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"rescued\":true}\n\n"))
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
		RefreshAccount: func(_ context.Context, email string, _ bool) (ccpaproxy.TargetAccount, error) {
			return ccpaproxy.TargetAccount{}, errors.New(`oauth2: "invalid_grant" "Bad Request"`)
		},
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, _ string) (ccpaproxy.TargetAccount, bool) {
			if failedEmail == "revoked@example.com" && statusCode == http.StatusUnauthorized {
				return ccpaproxy.TargetAccount{
					Email:       "exhausted@example.com",
					AccessToken: "tok-exhausted",
					ProjectID:   "proj-exhausted",
					Expiry:      time.Now().Add(time.Hour),
				}, true
			}
			if failedEmail == "exhausted@example.com" && statusCode == http.StatusTooManyRequests {
				return ccpaproxy.TargetAccount{
					Email:       "healthy@example.com",
					AccessToken: "tok-healthy",
					ProjectID:   "proj-healthy",
					Expiry:      time.Now().Add(time.Hour),
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "revoked@example.com",
		AccessToken: "tok-revoked",
		ProjectID:   "proj-revoked",
		Expiry:      time.Now().Add(time.Hour),
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	resp, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"proj-old","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("proxy POST failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"rescued":true`) {
		t.Fatalf("expected transparent 401->429->200 rescue without exposing auth/quota error to caller, got status=%d body=%q", resp.StatusCode, string(body))
	}
	if cur, ok := p.CurrentTarget(); !ok || cur.Email != "healthy@example.com" {
		t.Fatalf("expected proxy target promoted to healthy@example.com, got %+v ok=%v", cur, ok)
	}
	mu.Lock()
	gotCalls := len(authOrder)
	lastCall := ""
	if gotCalls > 0 {
		lastCall = authOrder[gotCalls-1]
	}
	mu.Unlock()
	if gotCalls != 3 || !strings.Contains(lastCall, `"project":"proj-healthy"`) {
		t.Fatalf("expected 3 chained attempts ending on proj-healthy, got count=%d last=%s", gotCalls, lastCall)
	}
}

func TestProxy_Rescues403ForbiddenAndPreRequestExpiredRefreshFailure(t *testing.T) {
	var mu sync.Mutex
	var seenAuths []string

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		mu.Lock()
		seenAuths = append(seenAuths, auth)
		mu.Unlock()

		switch auth {
		case "Bearer tok-forbidden":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":403,"status":"PERMISSION_DENIED","message":"Verify your account to continue"}}`))
		case "Bearer tok-healthy-403":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"rescued_from_403\":true}\n\n"))
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
		RefreshAccount: func(_ context.Context, email string, _ bool) (ccpaproxy.TargetAccount, error) {
			if email == "expired-revoked@example.com" {
				return ccpaproxy.TargetAccount{}, errors.New(`oauth2: "invalid_grant" "Bad Request"`)
			}
			return ccpaproxy.TargetAccount{
				Email:       email,
				AccessToken: "tok-" + strings.Split(email, "@")[0],
				ProjectID:   "proj-" + strings.Split(email, "@")[0],
				Expiry:      time.Now().Add(time.Hour),
			}, nil
		},
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, _ string) (ccpaproxy.TargetAccount, bool) {
			if failedEmail == "expired-revoked@example.com" && statusCode == http.StatusUnauthorized {
				return ccpaproxy.TargetAccount{
					Email:       "forbidden@example.com",
					AccessToken: "tok-forbidden",
					ProjectID:   "proj-forbidden",
					Expiry:      time.Now().Add(time.Hour),
				}, true
			}
			if failedEmail == "forbidden@example.com" && statusCode == http.StatusForbidden {
				return ccpaproxy.TargetAccount{
					Email:       "healthy-403@example.com",
					AccessToken: "tok-healthy-403",
					ProjectID:   "proj-healthy-403",
					Expiry:      time.Now().Add(time.Hour),
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
	})

	// Target is already expired AND its refresh_token is revoked: prepareFreshTarget must proactively failover
	// before sending tok-dead upstream, and ServeHTTP must then rescue HTTP 403 onto healthy-403@example.com!
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "expired-revoked@example.com",
		AccessToken: "tok-dead",
		ProjectID:   "proj-dead",
		Expiry:      time.Now().Add(-2 * time.Minute),
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	resp, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"proj-old","request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatalf("proxy POST failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"rescued_from_403":true`) {
		t.Fatalf("expected transparent pre-request + 403 failover to 200 OK, got status=%d body=%q", resp.StatusCode, string(body))
	}
	mu.Lock()
	gotAuths := append([]string(nil), seenAuths...)
	mu.Unlock()
	if len(gotAuths) != 2 || gotAuths[0] != "Bearer tok-forbidden" || gotAuths[1] != "Bearer tok-healthy-403" {
		t.Fatalf("expected pre-request failover skipping tok-dead then rescuing 403 ([Bearer tok-forbidden, Bearer tok-healthy-403]), got %v", gotAuths)
	}
}

func TestProxy_8HopFailoverAcross404ModelCohortStaleSocketRetry5MinTimeoutAndWaitInFlight(t *testing.T) {
	if ccpaproxy.DefaultResponseHeaderTimeout < 5*time.Minute {
		t.Fatalf("expected DefaultResponseHeaderTimeout >= 5m, got %v", ccpaproxy.DefaultResponseHeaderTimeout)
	}
	if ccpaproxy.MaxFailoverAttempts < 8 {
		t.Fatalf("expected MaxFailoverAttempts >= 8, got %d", ccpaproxy.MaxFailoverAttempts)
	}

	gzBody := gzipBytes(t, []byte(`{"project":"p0","model":"claude-sonnet-5-5-high","request":{"contents":[]}}`))
	if gotModel := ccpaproxy.ExtractEnvelopeModelID(gzBody, true); gotModel != "claude-sonnet-5-5-high" {
		t.Fatalf("expected ExtractEnvelopeModelID=claude-sonnet-5-5-high, got %q", gotModel)
	}

	var mu sync.Mutex
	droppedFirstConn := false
	var reasons []string
	sseHolding := make(chan struct{})
	releaseSSE := make(chan struct{})

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		shouldDrop := !droppedFirstConn
		if shouldDrop {
			droppedFirstConn = true
		}
		mu.Unlock()
		if shouldDrop {
			if hj, ok := w.(http.Hijacker); ok {
				conn, _, err := hj.Hijack()
				if err == nil {
					_ = conn.Close()
					return
				}
			}
		}

		auth := r.Header.Get("Authorization")
		switch auth {
		case "Bearer tok-1":
			w.WriteHeader(http.StatusUnauthorized)
		case "Bearer tok-2", "Bearer tok-5":
			w.WriteHeader(http.StatusForbidden)
		case "Bearer tok-3", "Bearer tok-6":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":404,"status":"NOT_FOUND","message":"Requested entity was not found."}}`))
		case "Bearer tok-4", "Bearer tok-7":
			w.WriteHeader(http.StatusTooManyRequests)
		case "Bearer tok-8":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			if fl, ok := w.(http.Flusher); ok {
				_, _ = w.Write([]byte("data: {\"hop\":8}\n\n"))
				fl.Flush()
			}
			close(sseHolding)
			<-releaseSSE
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer up.Close()

	hopMap := map[string]string{
		"acc1@example.com": "acc2@example.com",
		"acc2@example.com": "acc3@example.com",
		"acc3@example.com": "acc4@example.com",
		"acc4@example.com": "acc5@example.com",
		"acc5@example.com": "acc6@example.com",
		"acc6@example.com": "acc7@example.com",
		"acc7@example.com": "acc8@example.com",
	}

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
		FailoverAccount: func(_ context.Context, failedEmail string, _ int, reason string) (ccpaproxy.TargetAccount, bool) {
			mu.Lock()
			reasons = append(reasons, failedEmail+"=>"+reason)
			mu.Unlock()
			nxt, ok := hopMap[failedEmail]
			if !ok {
				return ccpaproxy.TargetAccount{}, false
			}
			idx := strings.TrimPrefix(strings.Split(nxt, "@")[0], "acc")
			return ccpaproxy.TargetAccount{
				Email:       nxt,
				AccessToken: "tok-" + idx,
				ProjectID:   "proj-" + idx,
				Expiry:      time.Now().Add(time.Hour),
			}, true
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email: "acc1@example.com", AccessToken: "tok-1", ProjectID: "proj-1", Expiry: time.Now().Add(time.Hour),
	})

	// Idle WaitInFlight must return true immediately
	idleCtx, cancelIdle := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelIdle()
	if !p.WaitInFlight(idleCtx) || p.InFlightSteps() != 0 {
		t.Fatalf("expected idle proxy WaitInFlight=true InFlightSteps=0, got steps=%d", p.InFlightSteps())
	}

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	doneResp := make(chan string, 1)
	go func() {
		req, _ := http.NewRequest(http.MethodPost, proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", bytes.NewReader(gzBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Content-Encoding", "gzip")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			doneResp <- "ERR:" + err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		doneResp <- string(b)
	}()

	<-sseHolding
	if p.InFlightSteps() != 1 {
		t.Fatalf("expected InFlightSteps()=1 while SSE is streaming, got %d", p.InFlightSteps())
	}
	shortCtx, cancelShort := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancelShort()
	if p.WaitInFlight(shortCtx) {
		t.Fatal("expected WaitInFlight to return false on short timeout while SSE is still streaming")
	}

	waitDone := make(chan bool, 1)
	go func() {
		dCtx, cancelD := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelD()
		waitDone <- p.WaitInFlight(dCtx)
	}()
	close(releaseSSE)

	if ok := <-waitDone; !ok {
		t.Fatal("expected WaitInFlight to return true immediately once SSE stream finishes")
	}
	gotBody := <-doneResp
	if !strings.Contains(gotBody, `"hop":8`) {
		t.Fatalf("expected 8th-hop 200 OK SSE body after stale socket retry + 7 failovers, got %q", gotBody)
	}
	mu.Lock()
	gotReasons := strings.Join(reasons, " | ")
	mu.Unlock()
	if !strings.Contains(gotReasons, "acc3@example.com=>model_404:claude-sonnet-5-5-high") {
		t.Fatalf("expected 404 failover reason carrying model ID, got %s", gotReasons)
	}
}

func TestProxy_StripsEnabledCreditTypesForZeroCreditTargets_AndPreservesWhenCreditsAvailable(t *testing.T) {
	rawEnvelope := `{"project":"old-proj","model":"gemini-4-neon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{"contents":[{"role":"user","parts":[{"text":"keep exact signature","thoughtSignature":"sig_998877"}]}]}}`
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	_, _ = zw.Write([]byte(rawEnvelope))
	_ = zw.Close()

	// 1. SuppressAICredits=true strips top-level enabledCreditTypes while preserving exact nested request bytes
	outStripped, outIsGz := ccpaproxy.RewriteEnvelopeForTarget(gzBuf.Bytes(), true, "aicode-consumers", false, true)
	if !outIsGz {
		t.Fatal("expected gzip output when input is gzip")
	}
	zr1, err := gzip.NewReader(bytes.NewReader(outStripped))
	if err != nil {
		t.Fatalf("ungzip failed: %v", err)
	}
	plain1, _ := io.ReadAll(zr1)
	_ = zr1.Close()
	s1 := string(plain1)
	if strings.Contains(s1, "enabledCreditTypes") || strings.Contains(s1, "GOOGLE_ONE_AI") {
		t.Fatalf("expected enabledCreditTypes stripped when SuppressAICredits=true, got %s", s1)
	}
	if !strings.Contains(s1, `"project":"aicode-consumers"`) || !strings.Contains(s1, `"thoughtSignature":"sig_998877"`) {
		t.Fatalf("expected project rewritten and nested thoughtSignature preserved untouched, got %s", s1)
	}

	// 2. SuppressAICredits=false preserves enabledCreditTypes when account actually owns >= 50 AI credits
	outKept, _ := ccpaproxy.RewriteEnvelopeForTarget([]byte(rawEnvelope), false, "aicode-consumers", false, false)
	if !strings.Contains(string(outKept), `"enabledCreditTypes":["GOOGLE_ONE_AI"]`) {
		t.Fatalf("expected enabledCreditTypes preserved when SuppressAICredits=false, got %s", string(outKept))
	}

	// 3. End-to-end Proxy.ServeHTTP: zero-credit target strips enabledCreditTypes; if upstream still returns 429 INSUFFICIENT_G1_CREDITS_BALANCE, fails over cleanly!
	var seenBodies []string
	var mu sync.Mutex
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var bodyBytes []byte
		if strings.Contains(r.Header.Get("Content-Encoding"), "gzip") {
			zr, _ := gzip.NewReader(r.Body)
			bodyBytes, _ = io.ReadAll(zr)
			_ = zr.Close()
		} else {
			bodyBytes, _ = io.ReadAll(r.Body)
		}
		mu.Lock()
		seenBodies = append(seenBodies, string(bodyBytes))
		mu.Unlock()
		if r.Header.Get("Authorization") == "Bearer tok-exhausted" {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"INSUFFICIENT_G1_CREDITS_BALANCE","metadata":{"error_number":"2008"}}]}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {\"ok\":true}\n\n"))
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, _ string) (ccpaproxy.TargetAccount, bool) {
			if failedEmail == "exhausted@example.com" && statusCode == http.StatusTooManyRequests {
				return ccpaproxy.TargetAccount{
					Email:             "pro-healthy@example.com",
					AccessToken:       "tok-healthy",
					ProjectID:         "aicode-consumers",
					Expiry:            time.Now().Add(time.Hour),
					SuppressAICredits: true,
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:             "exhausted@example.com",
		AccessToken:       "tok-exhausted",
		ProjectID:         "aicode-consumers",
		Expiry:            time.Now().Add(time.Hour),
		SuppressAICredits: true,
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	req, _ := http.NewRequest(http.MethodPost, proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", bytes.NewReader(gzBuf.Bytes()))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("proxy request failed: %v", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(respBody), `"ok":true`) {
		t.Fatalf("expected 200 OK transparent rescue over 429 INSUFFICIENT_G1_CREDITS_BALANCE, got status=%d body=%q", resp.StatusCode, string(respBody))
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seenBodies) != 2 {
		t.Fatalf("expected 2 upstream hops, got %d", len(seenBodies))
	}
	for idx, b := range seenBodies {
		if strings.Contains(b, "enabledCreditTypes") {
			t.Fatalf("hop %d leaked enabledCreditTypes on SuppressAICredits=true target: %s", idx, b)
		}
	}
}

func TestProxy_PreGenerationTargetValidationAndOnStepIdleBoundary(t *testing.T) {
	if ccpaproxy.MaxFailoverAttempts < 12 {
		t.Fatalf("expected MaxFailoverAttempts >= 12, got %d", ccpaproxy.MaxFailoverAttempts)
	}

	var mu sync.Mutex
	var upstreamHits []string
	streamStarted := make(chan struct{})
	releaseStream := make(chan struct{})
	stepIdleCh := make(chan struct{}, 2)

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		mu.Lock()
		upstreamHits = append(upstreamHits, auth)
		mu.Unlock()
		if auth != "Bearer tok-healthy-pro" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		if fl, ok := w.(http.Flusher); ok {
			_, _ = w.Write([]byte("data: {\"step\":538,\"ok\":true}\n\n"))
			fl.Flush()
		}
		close(streamStarted)
		<-releaseStream
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		MountPrefix:     "/cloudcode-pa",
		ValidateGenerationTarget: func(_ context.Context, target ccpaproxy.TargetAccount, modelID string) (string, bool) {
			if target.Email == "exhausted-zero@example.com" {
				return "pre_gen_exhausted:" + modelID, false
			}
			return "", true
		},
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
			if failedEmail == "exhausted-zero@example.com" && statusCode == http.StatusTooManyRequests && strings.Contains(reason, "pre_gen_exhausted:gemini-3-pro") {
				return ccpaproxy.TargetAccount{
					Email:             "healthy-pro@example.com",
					AccessToken:       "tok-healthy-pro",
					ProjectID:         "aicode-consumers",
					Expiry:            time.Now().Add(time.Hour),
					SuppressAICredits: true,
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
		OnStepIdle: func() {
			select {
			case stepIdleCh <- struct{}{}:
			default:
			}
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:             "exhausted-zero@example.com",
		AccessToken:       "tok-exhausted-zero",
		ProjectID:         "aicode-consumers",
		Expiry:            time.Now().Add(time.Hour),
		SuppressAICredits: true,
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	errCh := make(chan error, 1)
	go func() {
		resp, err := http.Post(
			proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
			"application/json",
			strings.NewReader(`{"project":"aicode-consumers","model":"gemini-3-pro","request":{"contents":[]}}`),
		)
		if err != nil {
			errCh <- err
			return
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"step":538`) {
			errCh <- errors.New("unexpected response: " + string(body))
			return
		}
		errCh <- nil
	}()

	select {
	case <-streamStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for SSE stream to start")
	}

	if p.InFlightSteps() != 1 {
		t.Fatalf("expected InFlightSteps() == 1 while SSE stream active, got %d", p.InFlightSteps())
	}
	select {
	case <-stepIdleCh:
		t.Fatal("OnStepIdle MUST NOT fire while SSE stream is still in flight!")
	default:
	}

	close(releaseStream)
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	select {
	case <-stepIdleCh:
	case <-time.After(time.Second):
		t.Fatal("expected OnStepIdle callback to fire immediately when InFlightSteps transitions 1 -> 0")
	}

	mu.Lock()
	gotHits := append([]string(nil), upstreamHits...)
	mu.Unlock()
	if len(gotHits) != 1 || gotHits[0] != "Bearer tok-healthy-pro" {
		t.Fatalf("expected ValidateGenerationTarget to pre-rotate BEFORE hitting upstream (1 hit with healthy-pro), got %v", gotHits)
	}
	if p.SnapshotStats().FailoverRescues != 1 {
		t.Fatalf("expected FailoverRescues == 1 after pre-generation rescue, got %d", p.SnapshotStats().FailoverRescues)
	}
}

func TestProxy_InsufficientAICredits2008_StripRetryAnd400FailoverRescue(t *testing.T) {
	var mu sync.Mutex
	var calls []string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()
		auth := r.Header.Get("Authorization")
		bodyStr := string(raw)
		hasCreditsField := strings.Contains(bodyStr, "enabledCreditTypes") || strings.Contains(bodyStr, "enabled_credit_types")

		mu.Lock()
		calls = append(calls, auth+"|credits="+strings.ToUpper(map[bool]string{true: "yes", false: "no"}[hasCreditsField]))
		callIdx := len(calls)
		mu.Unlock()

		switch {
		case auth == "Bearer tok-midburn" && hasCreditsField:
			// Account burned its AI credits below 50 mid-session before RefreshQuotas polled -> Google returns Error 2008 (even on HTTP 400 or 429)
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":400,"status":"FAILED_PRECONDITION","message":"Your AI credits balance is too low to continue.","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"INSUFFICIENT_G1_CREDITS_BALANCE","metadata":{"error_number":"2008"}}]}}`))
		case auth == "Bearer tok-midburn" && !hasCreditsField && callIdx == 2:
			// First request succeeds on same account once enabledCreditTypes is stripped!
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"rescued\":\"same_account_strip\"}\n\n"))
		case auth == "Bearer tok-exhausted-2008":
			// Even with credits stripped (or HTTP 402/400 Error 2008), account has zero subscription quota left -> must failover!
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte(`{"error":{"code":402,"reason":"INSUFFICIENT_G1_CREDITS_BALANCE","metadata":{"error_number":"2008"}}}`))
		case auth == "Bearer tok-backup-pro" && !hasCreditsField:
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {\"rescued\":\"backup_account_failover\"}\n\n"))
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("unexpected call: " + auth + " body=" + bodyStr))
		}
	}))
	defer upstream.Close()

	var stepEvents []string
	var evMu sync.Mutex
	var failoverReasons []string

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: upstream.URL,
		OnGenerationStep: func(email string, modelID string, phase string) {
			evMu.Lock()
			stepEvents = append(stepEvents, email+":"+modelID+":"+phase)
			evMu.Unlock()
		},
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
			mu.Lock()
			failoverReasons = append(failoverReasons, failedEmail+"|"+reason)
			mu.Unlock()
			if failedEmail == "exhausted-2008@example.com" && statusCode == http.StatusTooManyRequests {
				return ccpaproxy.TargetAccount{
					Email:             "backup-pro@example.com",
					AccessToken:       "tok-backup-pro",
					ProjectID:         "aicode-consumers",
					Expiry:            time.Now().Add(time.Hour),
					SuppressAICredits: true,
				}, true
			}
			return ccpaproxy.TargetAccount{}, false
		},
	})

	proxySrv := httptest.NewServer(p)
	defer proxySrv.Close()

	// Case 1: Target starts with SuppressAICredits=false (had >=50 credits earlier), hits Error 2008 mid-session -> strips & retries on SAME account!
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:             "midburn@example.com",
		AccessToken:       "tok-midburn",
		ProjectID:         "aicode-consumers",
		Expiry:            time.Now().Add(time.Hour),
		SuppressAICredits: false,
	})
	resp1, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"gemini-4-carbon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{"enabled_credit_types":["GOOGLE_ONE_AI"],"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := io.ReadAll(resp1.Body)
	_ = resp1.Body.Close()
	if resp1.StatusCode != http.StatusOK || !strings.Contains(string(b1), "same_account_strip") {
		t.Fatalf("expected same-account strip retry to rescue Error 2008 with 200 OK, got status=%d body=%s", resp1.StatusCode, string(b1))
	}
	curAfter1, _ := p.CurrentTarget()
	if !curAfter1.SuppressAICredits {
		t.Fatalf("expected SuppressAICredits to flip to true after Error 2008, got %+v", curAfter1)
	}

	// Case 2: Target already has SuppressAICredits=true and still receives HTTP 402 INSUFFICIENT_G1_CREDITS_BALANCE -> fails over to backup-pro!
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:             "exhausted-2008@example.com",
		AccessToken:       "tok-exhausted-2008",
		ProjectID:         "aicode-consumers",
		Expiry:            time.Now().Add(time.Hour),
		SuppressAICredits: true,
	})
	resp2, err := http.Post(
		proxySrv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old-proj","model":"gemini-4-carbon-high","enabledCreditTypes":["GOOGLE_ONE_AI"],"request":{"contents":[]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || !strings.Contains(string(b2), "backup_account_failover") {
		t.Fatalf("expected Error 2008 failover rescue to return 200 OK from backup account, got status=%d body=%s", resp2.StatusCode, string(b2))
	}

	evMu.Lock()
	gotEvents := append([]string(nil), stepEvents...)
	evMu.Unlock()
	if len(gotEvents) < 4 {
		t.Fatalf("expected OnGenerationStep start+done events for both generation steps, got %v", gotEvents)
	}
	hasDone := false
	for _, ev := range gotEvents {
		if strings.HasSuffix(ev, ":gemini-4-carbon-high:done") {
			hasDone = true
		}
	}
	if !hasDone {
		t.Fatalf("expected OnGenerationStep done event with modelID, got %v", gotEvents)
	}
}

func TestLoadCodeAssistDoneCallback_FiresOnlyOnLoadCodeAssistAfterCatalogInFlightZero(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cloudaicompanionProject":"aicode-consumers"}`))
	}))
	defer up.Close()

	var doneCount atomic.Int32
	var lastStatus atomic.Int32
	var inFlightDuringCb atomic.Int64

	var p *ccpaproxy.Proxy
	p = ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL: up.URL,
		OnLoadCodeAssistDone: func(statusCode int) {
			inFlightDuringCb.Store(p.InFlightCatalogFetches())
			lastStatus.Store(int32(statusCode))
			doneCount.Add(1)
		},
	})
	srv := httptest.NewServer(p)
	defer srv.Close()

	// 1. :fetchAvailableModels and :streamGenerateContent MUST NOT trigger OnLoadCodeAssistDone
	for _, path := range []string{
		"/cloudcode-pa/v1internal:fetchAvailableModels",
		"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
	} {
		resp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
	}
	if got := doneCount.Load(); got != 0 {
		t.Fatalf("expected 0 OnLoadCodeAssistDone calls for non-loadCodeAssist endpoints, got %d", got)
	}

	// 2. :loadCodeAssist MUST trigger OnLoadCodeAssistDone once response completes and InFlightCatalogFetches == 0
	resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:loadCodeAssist", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if got := doneCount.Load(); got != 1 {
		t.Fatalf("expected 1 OnLoadCodeAssistDone call after :loadCodeAssist, got %d", got)
	}
	if st := lastStatus.Load(); st != http.StatusOK {
		t.Fatalf("expected status 200 in OnLoadCodeAssistDone, got %d", st)
	}
	if catInFlight := inFlightDuringCb.Load(); catInFlight != 0 {
		t.Fatalf("expected InFlightCatalogFetches()==0 when OnLoadCodeAssistDone fires, got %d", catInFlight)
	}
}

func TestSplitPoolRouting_ClaudeAndGeminiUseIndependentSlotsAndFailover(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		model := ""
		var env map[string]any
		if json.Unmarshal(raw, &env) == nil {
			model, _ = env["model"].(string)
		}
		mu.Lock()
		calls = append(calls, strings.TrimPrefix(auth, "Bearer ")+"|"+model+"|"+r.URL.Path)
		mu.Unlock()
		if auth == "Bearer tok-claude-dead" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"message":"quota"}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {\"ok\":true}\n\n"))
	}))
	defer upstream.Close()

	var split atomic.Bool
	split.Store(true)
	var primaryFailovers, poolFailovers atomic.Int32
	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:  upstream.URL,
		SplitPoolRouting: func() bool { return split.Load() },
		ClassifyRequestPool: func(modelID string) string {
			if strings.Contains(strings.ToLower(modelID), "claude") {
				return ccpaproxy.PoolClaude
			}
			return "gemini"
		},
		FailoverAccount: func(_ context.Context, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
			primaryFailovers.Add(1)
			return ccpaproxy.TargetAccount{}, false
		},
		FailoverPoolAccount: func(_ context.Context, pool string, failedEmail string, statusCode int, reason string) (ccpaproxy.TargetAccount, bool) {
			poolFailovers.Add(1)
			if pool != ccpaproxy.PoolClaude {
				t.Errorf("expected pool failover for claude slot, got %q", pool)
			}
			return ccpaproxy.TargetAccount{Email: "claude-backup@example.com", AccessToken: "tok-claude-backup", ProjectID: "aicode-consumers", Expiry: time.Now().Add(time.Hour)}, true
		},
		ValidatePoolTarget: func(_ context.Context, pool string, target ccpaproxy.TargetAccount, modelID string) (string, bool) {
			// Primary (gemini-only) account must NOT be used for Claude in split mode
			if target.Email == "gemini-main@example.com" {
				return "split_no_claude:" + modelID, false
			}
			return "", true
		},
	})
	srv := httptest.NewServer(p)
	defer srv.Close()

	p.SetTarget(ccpaproxy.TargetAccount{Email: "gemini-main@example.com", AccessToken: "tok-gemini-main", ProjectID: "aicode-consumers", Expiry: time.Now().Add(time.Hour)})

	post := func(model string) (int, string) {
		resp, err := http.Post(srv.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse", "application/json",
			strings.NewReader(`{"project":"x","model":"`+model+`","request":{"contents":[]}}`))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode, string(b)
	}

	// 1. Lazy seeding: first Claude request falls back to primary, validation rejects -> pool failover fills Claude slot only
	if code, _ := post("claude-opus-5-5-high"); code != http.StatusOK {
		t.Fatalf("expected Claude request 200 via claude slot, got %d", code)
	}
	if cur, _ := p.CurrentTarget(); cur.Email != "gemini-main@example.com" {
		t.Fatalf("expected primary slot untouched by Claude failover, got %+v", cur)
	}
	if ct, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); !ok || ct.Email != "claude-backup@example.com" {
		t.Fatalf("expected claude slot = claude-backup@example.com, got %+v ok=%v", ct, ok)
	}

	// 2. Gemini request keeps using primary slot; Claude request uses claude slot (parallel independent)
	_, _ = post("gemini-4-neon-high")
	_, _ = post("claude-sonnet-5-5-high")
	mu.Lock()
	got := append([]string(nil), calls...)
	mu.Unlock()
	want := []string{
		"tok-claude-backup|claude-opus-5-5-high|/v1internal:streamGenerateContent",
		"tok-gemini-main|gemini-4-neon-high|/v1internal:streamGenerateContent",
		"tok-claude-backup|claude-sonnet-5-5-high|/v1internal:streamGenerateContent",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("unexpected routing:\n got=%v\nwant=%v", got, want)
	}
	if primaryFailovers.Load() != 0 {
		t.Fatalf("expected 0 primary failovers, got %d", primaryFailovers.Load())
	}
	st := p.SnapshotStats()
	if st.TargetEmail != "gemini-main@example.com" || st.ClaudeTargetEmail != "claude-backup@example.com" {
		t.Fatalf("expected stats to expose both slots, got %+v", st)
	}

	// 3. Upstream 429 on Claude slot rotates ONLY the Claude slot
	p.SetPoolTarget(ccpaproxy.PoolClaude, ccpaproxy.TargetAccount{Email: "claude-dead@example.com", AccessToken: "tok-claude-dead", ProjectID: "aicode-consumers", Expiry: time.Now().Add(time.Hour)})
	if code, _ := post("claude-opus-5-5-high"); code != http.StatusOK {
		t.Fatalf("expected 429 on claude slot to be rescued via pool failover, got %d", code)
	}
	if ct, _ := p.CurrentPoolTarget(ccpaproxy.PoolClaude); ct.Email != "claude-backup@example.com" {
		t.Fatalf("expected claude slot rotated to backup after 429, got %+v", ct)
	}
	if cur, _ := p.CurrentTarget(); cur.Email != "gemini-main@example.com" {
		t.Fatalf("expected primary slot still untouched after claude 429, got %+v", cur)
	}

	// 4. Disabling split clears the Claude slot and routes Claude through primary again (legacy single-slot behaviour)
	split.Store(false)
	mu.Lock()
	calls = nil
	mu.Unlock()
	_, _ = post("claude-opus-5-5-high")
	if _, ok := p.CurrentPoolTarget(ccpaproxy.PoolClaude); ok {
		t.Fatal("expected claude slot cleared when split routing disabled")
	}
	mu.Lock()
	gotLegacy := append([]string(nil), calls...)
	mu.Unlock()
	if len(gotLegacy) != 1 || !strings.HasPrefix(gotLegacy[0], "tok-gemini-main|claude-opus-5-5-high") {
		t.Fatalf("expected Claude request on primary when split disabled, got %v", gotLegacy)
	}
}
