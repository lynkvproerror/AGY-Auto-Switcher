package ccpaproxy_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"as-oauth-booster/internal/ccpaproxy"
)

func TestEntity404_AllModelVariantsArrayAndSseFramesPlusStaleProjectRescue(t *testing.T) {
	const okSse = "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"OK\"}]}}]}}\n\n"

	t.Run("placeholder_model_and_array_wrapped_404", func(t *testing.T) {
		var calls atomic.Int32
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `[{"error":{"code":404,"message":"Requested entity was not found.","status":"NOT_FOUND"}}]`)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, okSse)
		}))
		defer up.Close()

		p := ccpaproxy.New(ccpaproxy.Config{
			UpstreamBaseURL:           up.URL,
			DisableDefaultClaudeRelay: true,
		})
		p.SetTarget(ccpaproxy.TargetAccount{Email: "acc@example.com", AccessToken: "tok-1", ProjectID: "proj-1"})

		req := httptest.NewRequest(
			http.MethodPost,
			"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
			bytes.NewBufferString(`{"model":"MODEL_PLACEHOLDER_M37","project":"proj-1","request":{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}}`),
		)
		req.RemoteAddr = "127.0.0.1:54321"
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK || rec.Body.String() != okSse || calls.Load() != 2 {
			t.Fatalf("expected array-wrapped 404 on MODEL_PLACEHOLDER_M37 to replay and succeed: code=%d calls=%d body=%q", rec.Code, calls.Load(), rec.Body.String())
		}
	})

	t.Run("sse_data_framed_404_and_stale_project_reresolve", func(t *testing.T) {
		var calls atomic.Int32
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			calls.Add(1)
			if bytes.Contains(raw, []byte(`"stale-bad-proj"`)) {
				w.Header().Set("Content-Type", "text/event-stream")
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, "data: {\"error\":{\"code\":404,\"message\":\"Requested entity was not found.\",\"status\":\"NOT_FOUND\"}}\n\n")
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, okSse)
		}))
		defer up.Close()

		var resolvedCalls atomic.Int32
		p := ccpaproxy.New(ccpaproxy.Config{
			UpstreamBaseURL:           up.URL,
			DisableDefaultClaudeRelay: true,
			ResolveProjectID: func(_ context.Context, _ string, _ string) (string, error) {
				resolvedCalls.Add(1)
				return "fresh-good-proj", nil
			},
		})
		p.SetTarget(ccpaproxy.TargetAccount{Email: "acc@example.com", AccessToken: "tok-1", ProjectID: "stale-bad-proj"})

		req := httptest.NewRequest(
			http.MethodPost,
			"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
			bytes.NewBufferString(`{"model":"gemini-4-carbon-high","project":"stale-bad-proj","request":{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}}`),
		)
		req.RemoteAddr = "127.0.0.1:54321"
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK || resolvedCalls.Load() != 1 || calls.Load() != 3 {
			t.Fatalf("expected stale project 404 to re-resolve ProjectID and succeed on 3rd call: code=%d resolved=%d calls=%d body=%q",
				rec.Code, resolvedCalls.Load(), calls.Load(), rec.Body.String())
		}
		if cur, ok := p.CurrentTarget(); !ok || cur.ProjectID != "fresh-good-proj" {
			t.Fatalf("expected target ProjectID updated to fresh-good-proj, got %+v", cur)
		}
	})
}

func TestContextOverflow_GzipGeminiCompactAndToolPairSignaturePreservation(t *testing.T) {
	const okCompactSse = "data: {\"response\":{\"candidates\":[{\"finishReason\":\"STOP\",\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"COMPACTED_SUMMARY_OK\"}]}}]}}\n\n"

	var upstreamCalls atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		plain := gunzipIfNeeded(t, r.Header, raw)
		callNum := upstreamCalls.Add(1)

		if len(plain) > 40_000 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":{"code":400,"message":"The input token count exceeds the maximum number of tokens allowed (1048576).","status":"INVALID_ARGUMENT"}}`)
			return
		}

		// Verify structural integrity of compacted envelope!
		plainStr := string(plain)
		if !strings.Contains(plainStr, "INITIAL_USER_ANCHOR_TURN_0") {
			t.Errorf("call %d missing turn 0 anchor", callNum)
		}
		if !strings.Contains(plainStr, "EXACT_RAW_SIG_20_==+") {
			t.Errorf("call %d corrupted or dropped tail thoughtSignature", callNum)
		}
		if !strings.Contains(plainStr, "<USER_REQUEST>/compact</USER_REQUEST>") {
			t.Errorf("call %d missing latest /compact user request", callNum)
		}

		var env struct {
			Project string `json:"project"`
			Model   string `json:"model"`
			Request struct {
				Contents []struct {
					Role  string `json:"role"`
					Parts []struct {
						FunctionCall *struct {
							ID   string `json:"id"`
							Name string `json:"name"`
						} `json:"functionCall"`
						FunctionResponse *struct {
							ID   string `json:"id"`
							Name string `json:"name"`
						} `json:"functionResponse"`
					} `json:"parts"`
				} `json:"contents"`
			} `json:"request"`
		}
		if err := json.Unmarshal(plain, &env); err != nil {
			t.Fatalf("invalid compacted JSON: %v", err)
		}
		if env.Project != "active-proj" || env.Model != "gemini-4-carbon-high" {
			t.Errorf("unexpected top-level envelope fields: project=%q model=%q", env.Project, env.Model)
		}
		for idx, msg := range env.Request.Contents {
			var callIDs []string
			for _, pt := range msg.Parts {
				if pt.FunctionCall != nil {
					callIDs = append(callIDs, pt.FunctionCall.ID)
				}
			}
			if len(callIDs) > 0 {
				if idx+1 >= len(env.Request.Contents) {
					t.Fatalf("dangling functionCall at end of contents idx=%d", idx)
				}
				respSet := map[string]bool{}
				for _, pt := range env.Request.Contents[idx+1].Parts {
					if pt.FunctionResponse != nil {
						respSet[pt.FunctionResponse.ID] = true
					}
				}
				for _, cid := range callIDs {
					if !respSet[cid] {
						t.Fatalf("orphaned functionCall id=%q without paired functionResponse in next turn", cid)
					}
				}
			}
		}

		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, okCompactSse)
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           up.URL,
		DisableDefaultClaudeRelay: true,
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "acc@example.com",
		AccessToken: "tok-live",
		ProjectID:   "active-proj",
	})

	hugeBlob := strings.Repeat("HISTORICAL_TOOL_OUTPUT_LINE_0123456789_ABCDEF\n", 180)
	var contentsBuf bytes.Buffer
	contentsBuf.WriteString(`[{"role":"user","parts":[{"text":"INITIAL_USER_ANCHOR_TURN_0"}]}`)
	for i := 1; i <= 20; i++ {
		sig := fmt.Sprintf("SIG_%d", i)
		if i == 20 {
			sig = "EXACT_RAW_SIG_20_==+"
		}
		contentsBuf.WriteString(fmt.Sprintf(
			`,{"role":"model","parts":[{"thought":true,"text":"think %d","thoughtSignature":%q},{"functionCall":{"id":"fc_%d","name":"read_file","args":{"Path":"f%d.txt"}},"thoughtSignature":%q}]}`,
			i, sig, i, i, sig,
		))
		outJSON, _ := json.Marshal(hugeBlob)
		contentsBuf.WriteString(fmt.Sprintf(
			`,{"role":"user","parts":[{"functionResponse":{"id":"fc_%d","name":"read_file","response":{"output":%s}}}]}`,
			i, string(outJSON),
		))
	}
	contentsBuf.WriteString(`,{"role":"model","parts":[{"text":"Ready."}]}`)
	contentsBuf.WriteString(`,{"role":"user","parts":[{"text":"<USER_REQUEST>/compact</USER_REQUEST>"}]}]`)

	rawEnv := []byte(fmt.Sprintf(
		`{"project":"orig-proj","model":"gemini-4-carbon-high","request":{"systemInstruction":{"parts":[{"text":"sys"}]},"contents":%s}}`,
		contentsBuf.String(),
	))
	gzBody := gzipBytes(t, rawEnv)

	req := httptest.NewRequest(
		http.MethodPost,
		"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		bytes.NewReader(gzBody),
	)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set("Content-Encoding", "gzip")

	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != okCompactSse {
		t.Fatalf("expected HTTP 400 token overflow to auto-compact and succeed with 200: got code=%d calls=%d body=%q",
			rec.Code, upstreamCalls.Load(), rec.Body.String())
	}
	if upstreamCalls.Load() < 2 {
		t.Fatalf("expected initial 400 + compacted retry (>=2 calls), got %d", upstreamCalls.Load())
	}
}

func TestLicense403_FallbackProjectIDReResolvesRealProjectBeforeFailover(t *testing.T) {
	const okSse = "data: {\"response\":{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"LICENSE_OK\"}]}}]}}\n\n"
	var upstreamCalls, failovers, resolves atomic.Int32

	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		upstreamCalls.Add(1)
		if bytes.Contains(raw, []byte(`"aicode-consumers"`)) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":{"code":403,"message":"You do not have a valid license of this product. Please contact your administrator to request a license.","status":"PERMISSION_DENIED"}}`)
			return
		}
		if !bytes.Contains(raw, []byte(`"hardy-marking-dfg2z"`)) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, okSse)
	}))
	defer up.Close()

	p := ccpaproxy.New(ccpaproxy.Config{
		UpstreamBaseURL:           up.URL,
		DisableDefaultClaudeRelay: true,
		ResolveProjectID: func(_ context.Context, _ string, _ string) (string, error) {
			resolves.Add(1)
			return "hardy-marking-dfg2z", nil
		},
		FailoverAccount: func(_ context.Context, _ string, _ int, _ string) (ccpaproxy.TargetAccount, bool) {
			failovers.Add(1)
			return ccpaproxy.TargetAccount{}, false
		},
	})
	p.SetTarget(ccpaproxy.TargetAccount{
		Email:       "acc@example.com",
		AccessToken: "tok-pro-1",
		ProjectID:   "aicode-consumers",
	})

	req := httptest.NewRequest(
		http.MethodPost,
		"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		bytes.NewBufferString(`{"model":"claude-sonnet-5-5-low","project":"aicode-consumers","request":{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}}`),
	)
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != okSse {
		t.Fatalf("expected 403 invalid-license on aicode-consumers to resolve real project and succeed: code=%d body=%q", rec.Code, rec.Body.String())
	}
	if failovers.Load() != 0 || resolves.Load() != 1 || upstreamCalls.Load() != 2 {
		t.Fatalf("expected 0 failovers, 1 project resolve, 2 upstream calls; got failovers=%d resolves=%d calls=%d",
			failovers.Load(), resolves.Load(), upstreamCalls.Load())
	}
	if cur, ok := p.CurrentTarget(); !ok || cur.ProjectID != "hardy-marking-dfg2z" {
		t.Fatalf("expected target ProjectID updated to hardy-marking-dfg2z, got %+v", cur)
	}
}


