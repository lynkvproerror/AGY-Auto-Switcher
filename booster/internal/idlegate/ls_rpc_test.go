package idlegate

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestParseLiveDaemonHubs_FiltersDeadPIDsAndOrdersNewestFirst(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()

	writeHub := func(name string, content string, mtime time.Time) {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(p, mtime, mtime)
	}

	writeHub("hub_dead.json", `{"pid":99991,"httpPort":51001,"csrfToken":"dead_tok"}`, now)
	writeHub("hub_bad.json", `{broken-json`, now)
	writeHub("hub_older.json", `{"pid":2001,"httpPort":51002,"csrfToken":"tok_old"}`, now.Add(-10*time.Second))
	writeHub("hub_newer.json", `{"pid":2002,"httpPort":51003,"csrfToken":"tok_new"}`, now.Add(-2*time.Second))

	hubs := ParseLiveDaemonHubs(dir, func(pid uint32) bool {
		return pid == 2001 || pid == 2002
	})
	if len(hubs) != 2 {
		t.Fatalf("expected 2 live hubs, got %d (%+v)", len(hubs), hubs)
	}
	if hubs[0].PID != 2002 || hubs[0].HTTPPort != 51003 || hubs[1].PID != 2001 {
		t.Fatalf("unexpected ordering/hubs: %+v", hubs)
	}
}

func TestParseLiveDaemonHubs_HTTPSOnlySelfSignedLoopbackFallback(t *testing.T) {
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-codeium-csrf-token") != "tls-csrf-777" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{"email": "tls.future@example.com"},
		})
	}))
	defer tlsSrv.Close()

	u, _ := url.Parse(tlsSrv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	dir := t.TempDir()
	// Future Antigravity hub_*.json with httpPort=0 and only httpsPort populated!
	if err := os.WriteFile(filepath.Join(dir, "hub_tls.json"), []byte(fmt.Sprintf(`{"pid":7777,"httpPort":0,"httpsPort":%s,"csrfToken":"tls-csrf-777"}`, portStr)), 0o600); err != nil {
		t.Fatal(err)
	}
	hubs := ParseLiveDaemonHubs(dir, func(pid uint32) bool { return pid == 7777 })
	if len(hubs) != 1 || hubs[0].BaseURL() == "" {
		t.Fatalf("expected httpsPort-only hub discovered with non-empty BaseURL, got %+v", hubs)
	}
	em, err := QueryUserStatusRPC(context.Background(), hubs[0].BaseURL(), hubs[0].CSRFToken)
	if err != nil || em != "tls.future@example.com" {
		t.Fatalf("expected self-signed loopback HTTPS Connect-RPC to succeed, got email=%q err=%v", em, err)
	}
}

func TestQueryCascadeTrajectoriesRPC_CountsOnlyFreshRunningAndIgnoresWaitingIdle(t *testing.T) {
	now := time.Now().UTC()
	tsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("x-codeium-csrf-token") != "secret-csrf" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"t-idle": map[string]any{
					"status":           "CASCADE_RUN_STATUS_IDLE",
					"lastModifiedTime": now.Add(-5 * time.Second).Format(time.RFC3339Nano),
				},
				"t-waiting": map[string]any{
					"status":           "CASCADE_RUN_STATUS_WAITING_FOR_USER",
					"lastModifiedTime": now.Add(-5 * time.Second).Format(time.RFC3339Nano),
				},
				"t-stale": map[string]any{
					"status":           "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime": now.Add(-10 * time.Minute).Format(time.RFC3339Nano),
				},
				"t-active": map[string]any{
					"status":           "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime": now.Add(-8 * time.Second).Format(time.RFC3339Nano),
				},
			},
		})
	}))
	defer tsSrv.Close()

	ids, err := QueryCascadeTrajectoriesRPC(context.Background(), tsSrv.URL, "secret-csrf", now.Add(-90*time.Second))
	if err != nil {
		t.Fatalf("QueryCascadeTrajectoriesRPC failed: %v", err)
	}
	if len(ids) != 1 || ids[0] != "t-active" {
		t.Fatalf("expected [t-active], got %v", ids)
	}

	if _, authErr := QueryCascadeTrajectoriesRPC(context.Background(), tsSrv.URL, "wrong-csrf", now.Add(-90*time.Second)); authErr == nil {
		t.Fatal("expected error when csrf token mismatches")
	}
}

func TestConnectRPC_UserStatusLoadAndSendResumeMessage(t *testing.T) {
	var loadCalledWith string
	var sendPayload map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Csrf-Token") != "tok-123" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "next.user@example.com",
				"name":  "Next User",
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID string `json:"cascadeId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		loadCalledWith = body.CascadeID
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sendPayload)
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	email, err := QueryUserStatusRPC(context.Background(), srv.URL, "tok-123")
	if err != nil || email != "next.user@example.com" {
		t.Fatalf("QueryUserStatusRPC failed: email=%q err=%v", email, err)
	}

	if err := LoadTrajectoryRPC(context.Background(), srv.URL, "tok-123", "conv-abc"); err != nil {
		t.Fatalf("LoadTrajectoryRPC failed: %v", err)
	}
	if loadCalledWith != "conv-abc" {
		t.Fatalf("expected LoadTrajectory cascadeId=conv-abc, got %q", loadCalledWith)
	}

	if err := SendUserCascadeMessageRPC(context.Background(), srv.URL, "tok-123", "conv-abc", "Continue task", "MODEL_PLACEHOLDER_M427"); err != nil {
		t.Fatalf("SendUserCascadeMessageRPC failed: %v", err)
	}
	if sendPayload["cascadeId"] != "conv-abc" {
		t.Fatalf("unexpected cascadeId in SendUserCascadeMessage: %+v", sendPayload)
	}
	items, _ := sendPayload["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["text"] != "Continue task" {
		t.Fatalf("unexpected items payload: %+v", sendPayload["items"])
	}
	cc, _ := sendPayload["cascadeConfig"].(map[string]any)
	pc, _ := cc["plannerConfig"].(map[string]any)
	rm, _ := pc["requestedModel"].(map[string]any)
	if pc["planModel"] != "MODEL_PLACEHOLDER_M427" || rm["model"] != "MODEL_PLACEHOLDER_M427" {
		t.Fatalf("unexpected cascadeConfig.plannerConfig: %+v", cc)
	}
}

func TestWaitForAccountEmailAcrossHubs_PollsUntilTargetEmailHydrated(t *testing.T) {
	polls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetUserStatus":
			polls++
			if polls < 3 {
				_ = json.NewEncoder(w).Encode(map[string]any{"userStatus": map[string]any{"email": "old@example.com"}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"userStatus": map[string]any{"email": "target@example.com"}})
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"conv-1": map[string]any{
						"status":           "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime": time.Now().UTC().Format(time.RFC3339Nano),
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	daemonDir := t.TempDir()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, portStr, err := net.SplitHostPort(u.Host)
	if err != nil {
		t.Fatal(err)
	}
	hubFile := filepath.Join(daemonDir, "hub_test.json")
	if err := os.WriteFile(hubFile, []byte(fmt.Sprintf(`{"pid":555,"httpPort":%s,"csrfToken":"csrf-xyz"}`, portStr)), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	hub, email, err := WaitForAccountEmailAcrossHubs(ctx, daemonDir, func(pid uint32) bool { return pid == 555 }, "target@example.com", 15*time.Millisecond)
	if err != nil {
		t.Fatalf("WaitForAccountEmailAcrossHubs failed: %v", err)
	}
	if email != "target@example.com" || hub.PID != 555 || polls < 3 {
		t.Fatalf("unexpected hub verification result: hub=%+v email=%q polls=%d", hub, email, polls)
	}
	trajs, err := QueryCascadeTrajectoriesDetailedRPC(ctx, srv.URL, "csrf-xyz")
	if err != nil || trajs["conv-1"].Status != "CASCADE_RUN_STATUS_IDLE" {
		t.Fatalf("QueryCascadeTrajectoriesDetailedRPC failed: trajs=%+v err=%v", trajs, err)
	}
}

func TestSendUserCascadeMessageRPC_ToleratesSlowHydrationBeyond1500ms(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1650 * time.Millisecond)
		_ = json.NewEncoder(w).Encode(map[string]any{})
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if err := SendUserCascadeMessageRPC(ctx, srv.URL, "tok", "conv-slow", "Resume", ""); err != nil {
		t.Fatalf("expected SendUserCascadeMessageRPC to succeed across >1500ms hydration delay, got %v", err)
	}
}

func TestQueryUserStatusSummaryRPC_ExtractsCreditsAndMinFraction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "credits.check@example.com",
				"planStatus": map[string]any{
					"availablePromptCredits": 35,
					"availableFlowCredits":   12,
				},
				"cascadeModelConfigData": map[string]any{
					"clientModelConfigs": []any{
						map[string]any{"label": "Gemini 4 Carbon", "quotaInfo": map[string]any{"remainingFraction": 0.42}},
						map[string]any{"label": "Gemini 4 Neon", "quotaInfo": map[string]any{"remainingFraction": 0.18}},
					},
				},
			},
		})
	}))
	defer srv.Close()

	sum, err := QueryUserStatusSummaryRPC(context.Background(), srv.URL, "csrf")
	if err != nil {
		t.Fatalf("QueryUserStatusSummaryRPC failed: %v", err)
	}
	if sum.Email != "credits.check@example.com" || sum.AvailablePromptCredits != 35 || sum.AvailableFlowCredits != 12 {
		t.Fatalf("unexpected credits summary: %+v", sum)
	}
	if sum.MinModelFraction < 0.179 || sum.MinModelFraction > 0.181 || !sum.LowCreditsWarning {
		t.Fatalf("expected min_model_fraction=0.18 and low_credits_warning=true, got %+v", sum)
	}
}

func TestQueryUserStatusSummaryRPC_ExtractsGoogleAICreditsAndActiveClaudeVsGeminiPools(t *testing.T) {
	mode := "claude_exhausted"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode == "claude_exhausted" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"userStatus": map[string]any{
					"email": "pool.check@example.com",
					"planStatus": map[string]any{
						"availablePromptCredits": 500,
						"availableFlowCredits":   100,
					},
					"userTier": map[string]any{
						"id":   "g1-pro-tier",
						"name": "Google AI Pro",
						"availableCredits": []any{
							map[string]any{
								"creditType":                  "GOOGLE_ONE_AI",
								"minimumCreditAmountForUsage": "50",
								// creditAmount omitted by Proto3 when 0!
							},
						},
					},
					"cascadeModelConfigData": map[string]any{
						"defaultOverrideModelConfig": map[string]any{
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_CLAUDE_OPUS"},
						},
						"clientModelConfigs": []any{
							map[string]any{
								"label":        "Gemini 4 Carbon (High)",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_GEMINI"},
								"quotaInfo":    map[string]any{"remainingFraction": 0.85},
							},
							map[string]any{
								"label":        "Claude Opus 5.5 (High)",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_CLAUDE_OPUS"},
								"quotaInfo":    map[string]any{"resetTime": "2026-11-30T14:00:00Z"}, // Proto3 omitted remainingFraction == 0.0
							},
						},
					},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "pool.check@example.com",
				"userTier": map[string]any{
					"id": "g1-pro-tier",
					"availableCredits": []any{
						map[string]any{
							"creditType":                  "GOOGLE_ONE_AI",
							"creditAmount":                "1450",
							"minimumCreditAmountForUsage": "50",
						},
					},
				},
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{
						"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_GEMINI"},
					},
					"clientModelConfigs": []any{
						map[string]any{
							"label":        "Gemini 4 Carbon (High)",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_GEMINI"},
							"quotaInfo":    map[string]any{"remainingFraction": 0.62},
						},
						map[string]any{
							"label":        "Claude Sonnet 5.5 (High)",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_CLAUDE_SONNET"},
							"quotaInfo":    map[string]any{"remainingFraction": 1.0},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	sumClaude, err := QueryUserStatusSummaryRPC(context.Background(), srv.URL, "csrf")
	if err != nil {
		t.Fatalf("QueryUserStatusSummaryRPC(claude_exhausted) failed: %v", err)
	}
	if !sumClaude.HasAICreditsInfo || sumClaude.AICreditsAmount != 0 || sumClaude.AICreditsMinUse != 50 {
		t.Fatalf("expected GOOGLE_ONE_AI credits=0 (proto3 omitted) minUse=50, got %+v", sumClaude)
	}
	if sumClaude.ActiveModelPool != "claude" || sumClaude.ActiveModelLabel != "Claude Opus 5.5 (High)" || !sumClaude.HasActiveModelQuota || sumClaude.ActiveModelFraction != 0.0 {
		t.Fatalf("expected active model Claude Opus at 0.0, got %+v", sumClaude)
	}
	if !sumClaude.HasGeminiQuota || sumClaude.GeminiMinFraction != 0.85 || !sumClaude.HasClaudeQuota || sumClaude.ClaudeMinFraction != 0.0 {
		t.Fatalf("expected GeminiMin=0.85 and ClaudeMin=0.0, got %+v", sumClaude)
	}
	if !sumClaude.LowCreditsWarning {
		t.Fatalf("expected LowCreditsWarning=true when active Claude model is exhausted, got %+v", sumClaude)
	}

	mode = "gemini_with_credits"
	sumGem, err := QueryUserStatusSummaryRPC(context.Background(), srv.URL, "csrf")
	if err != nil {
		t.Fatalf("QueryUserStatusSummaryRPC(gemini_with_credits) failed: %v", err)
	}
	if !sumGem.HasAICreditsInfo || sumGem.AICreditsAmount != 1450 || sumGem.AICreditsMinUse != 50 {
		t.Fatalf("expected GOOGLE_ONE_AI credits=1450 minUse=50, got %+v", sumGem)
	}
	if sumGem.ActiveModelPool != "gemini" || sumGem.ActiveModelFraction != 0.62 || sumGem.LowCreditsWarning {
		t.Fatalf("expected active Gemini pool at 0.62 with LowCreditsWarning=false, got %+v", sumGem)
	}
}

func TestWaitForAccountEmailAcrossHubsExcluding_IgnoresExcludedPIDAndSelfHealsStaleHub(t *testing.T) {
	daemonDir := t.TempDir()
	phase := 1

	srvOld := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Even if excluded PID 111 responds with target@example.com, it MUST be ignored!
		_ = json.NewEncoder(w).Encode(map[string]any{"userStatus": map[string]any{"email": "target@example.com"}})
	}))
	defer srvOld.Close()

	srvNew := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if phase == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{"userStatus": map[string]any{"email": "stale@example.com"}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"userStatus": map[string]any{"email": "target@example.com"}})
	}))
	defer srvNew.Close()

	_, portOld, _ := net.SplitHostPort(mustParseURL(t, srvOld.URL).Host)
	_, portNew, _ := net.SplitHostPort(mustParseURL(t, srvNew.URL).Host)

	_ = os.WriteFile(filepath.Join(daemonDir, "hub_old.json"), []byte(fmt.Sprintf(`{"pid":111,"httpPort":%s,"csrfToken":"c1"}`, portOld)), 0o600)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_new.json"), []byte(fmt.Sprintf(`{"pid":222,"httpPort":%s,"csrfToken":"c2"}`, portNew)), 0o600)

	healed := 0
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	hub, email, err := WaitForAccountEmailAcrossHubsExcluding(
		ctx,
		daemonDir,
		func(pid uint32) bool { return pid == 111 || pid == 222 || pid == 333 },
		map[uint32]bool{111: true},
		"target@example.com",
		15*time.Millisecond,
		func(staleHub LanguageServerHub, gotEmail string) {
			healed++
			phase = 2
			_ = os.Remove(filepath.Join(daemonDir, "hub_new.json"))
			_ = os.WriteFile(filepath.Join(daemonDir, "hub_healed.json"), []byte(fmt.Sprintf(`{"pid":333,"httpPort":%s,"csrfToken":"c3"}`, portNew)), 0o600)
		},
	)
	if err != nil {
		t.Fatalf("WaitForAccountEmailAcrossHubsExcluding failed: %v", err)
	}
	if healed != 1 || hub.PID != 333 || email != "target@example.com" {
		t.Fatalf("expected healed=1 PID=333 target@example.com, got healed=%d hub=%+v email=%s", healed, hub, email)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestHybridTurnDetector_UsesRPCFirstAndFallsBackToSQLite(t *testing.T) {
	now := time.Date(2026, 11, 29, 20, 40, 0, 0, time.UTC)

	detRPC := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithHybridTurnQuerier(
			func(time.Time) (int, string, error) { return 2, TurnSourceLanguageServerRPC, nil },
		),
		WithClock(func() time.Time { return now }),
	)
	stRPC := detRPC.Probe()
	if !stRPC.Busy || stRPC.ActiveTurnCount != 2 || stRPC.TurnSource != TurnSourceLanguageServerRPC {
		t.Fatalf("expected RPC BUSY state with source=%s, got %+v", TurnSourceLanguageServerRPC, stRPC)
	}

	detFallback := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithHybridTurnQuerier(
			func(time.Time) (int, string, error) { return 1, TurnSourceSQLiteFallback, nil },
		),
		WithClock(func() time.Time { return now }),
	)
	stFB := detFallback.Probe()
	if !stFB.Busy || stFB.ActiveTurnCount != 1 || stFB.TurnSource != TurnSourceSQLiteFallback {
		t.Fatalf("expected SQLite fallback state, got %+v", stFB)
	}
}

func TestQueryActiveAgentCountsRPC_ProtectsRunningSubagentsWhenParentIdle(t *testing.T) {
	nowStr := time.Now().UTC().Format(time.RFC3339Nano)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"parent-idle": map[string]any{
					"status":             "CASCADE_RUN_STATUS_IDLE",
					"lastModifiedTime":   nowStr,
					"trajectoryMetadata": map[string]any{"rootConversationId": "parent-idle"},
				},
				"parent-running": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime":   nowStr,
					"trajectoryMetadata": map[string]any{"rootConversationId": "parent-running"},
				},
				"subagent-1": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime":   nowStr,
					"trajectoryMetadata": map[string]any{"rootConversationId": "parent-idle"},
				},
				"subagent-2": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime":   nowStr,
					"trajectoryMetadata": map[string]any{"rootConversationId": "parent-idle"},
				},
			},
		})
	}))
	defer srv.Close()

	roots, subs, err := QueryActiveAgentCountsRPC(context.Background(), srv.URL, "csrf", time.Now().Add(-5*time.Minute))
	if err != nil {
		t.Fatalf("QueryActiveAgentCountsRPC failed: %v", err)
	}
	if len(roots) != 1 || roots[0] != "parent-running" {
		t.Fatalf("expected 1 running root agent [parent-running], got %v", roots)
	}
	if len(subs) != 2 {
		t.Fatalf("expected 2 running subagents, got %v", subs)
	}

	// Verify Detector keeps Busy=true even when 0 root agents are running if 2 subagents are running!
	det := NewDetector(
		WithProcessScanner(func() ([]ProcessInfo, error) { return nil, nil }),
		WithDetailedTurnQuerier(func(time.Time) (int, int, string, error) {
			return 0, 2, TurnSourceLanguageServerRPC, nil
		}),
	)
	st := det.Probe()
	if !st.Busy || st.ActiveAgentCount != 0 || st.ActiveSubagentCount != 2 || st.ActiveTurnCount != 2 {
		t.Fatalf("expected Detector Busy=true with 0 root + 2 subagents, got %+v", st)
	}
}

func TestQueryModelCatalog_AliasesAndSkipsDisabled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetUserStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"userStatus": map[string]any{
					"cascadeModelConfigData": map[string]any{
						"defaultOverrideModelConfig": map[string]any{
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M525"},
						},
						"clientModelConfigs": []any{
							map[string]any{
								"label":        "Gemini 4 Hydrogen (High)",
								"modelId":      "gemini-4-hydrogen-high",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M525"},
							},
							map[string]any{
								"label":        "Gemini 4 Hydrogen (Medium)",
								"modelId":      "gemini-4-hydrogen-medium",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M526"},
							},
							map[string]any{
								"label":        "Gemini 4 Carbon",
								"modelId":      "gemini-4-carbon-disabled",
								"disabled":     true,
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M670"},
							},
						},
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/HasAuthToken":
			_ = json.NewEncoder(w).Encode(map[string]any{"hasToken": true})
		case "/exa.language_server_pb.LanguageServerService/GetAuthStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{"authResult": map[string]any{"hasValidAuth": true}})
		}
	}))
	defer srv.Close()

	okTok, err := HasAuthTokenRPC(context.Background(), srv.URL, "csrf")
	if err != nil || !okTok {
		t.Fatalf("HasAuthTokenRPC failed: ok=%v err=%v", okTok, err)
	}
	if err := GetAuthStatusRPC(context.Background(), srv.URL, "csrf"); err != nil {
		t.Fatalf("GetAuthStatusRPC failed: %v", err)
	}

	cat, err := QueryModelCatalogRPC(context.Background(), srv.URL, "csrf")
	if err != nil {
		t.Fatalf("QueryModelCatalogRPC failed: %v", err)
	}
	if cat.SupportedModels["MODEL_PLACEHOLDER_M670"] {
		t.Fatalf("disabled model M670 must NOT be in SupportedModels")
	}
	if got := cat.SlugToModel["gemini-4-carbon-high"]; got != "MODEL_PLACEHOLDER_M525" {
		t.Fatalf("expected gemini-4-carbon-high aliased to MODEL_PLACEHOLDER_M525, got %q", got)
	}
	if got := cat.SlugToModel["gemini-4-carbon-medium"]; got != "MODEL_PLACEHOLDER_M526" {
		t.Fatalf("expected gemini-4-carbon-medium aliased to MODEL_PLACEHOLDER_M526 (preserve effort tier), got %q", got)
	}
}

func TestDetectRecentTrajectoryErrorDetail_UsesStepOffsetAndClassifies404Entity(t *testing.T) {
	var gotOffset int
	refreshCalled := false
	errAt := time.Now().UTC().Format(time.RFC3339Nano)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetCascadeModelConfigData":
			refreshCalled = true
			_ = json.NewEncoder(w).Encode(map[string]any{"clientModelConfigs": []any{}})
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"ae4cdd0f-root": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":          186353,
						"lastModifiedTime":   errAt,
						"trajectoryMetadata": map[string]any{"rootConversationId": "ae4cdd0f-root"},
					},
					"sub-child": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":          12,
						"lastModifiedTime":   errAt,
						"trajectoryMetadata": map[string]any{"rootConversationId": "ae4cdd0f-root"},
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/GetCascadeTrajectorySteps":
			var req struct {
				CascadeID  string `json:"cascadeId"`
				StepOffset int    `json:"stepOffset"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			gotOffset = req.StepOffset
			if req.StepOffset != 186347 {
				http.Error(w, "missing bounded stepOffset on 186k trajectory", http.StatusGatewayTimeout)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"steps": []any{
					map[string]any{
						"type":     "CORTEX_STEP_TYPE_RUN_COMMAND",
						"metadata": map[string]any{"generatorModel": "MODEL_PLACEHOLDER_M427"},
					},
					map[string]any{
						"type":     "CORTEX_STEP_TYPE_SYSTEM_MESSAGE",
						"metadata": map[string]any{"createdAt": errAt},
					},
					map[string]any{
						"type":     "CORTEX_STEP_TYPE_ERROR_MESSAGE",
						"status":   "CORTEX_STEP_STATUS_DONE",
						"metadata": map[string]any{"createdAt": errAt},
						"errorMessage": map[string]any{
							"error": map[string]any{
								"userErrorMessage":  "Agent execution terminated due to error.",
								"modelErrorMessage": "NOT_FOUND (code 404): Requested entity was not found.",
								"shortError":        "NOT_FOUND (code 404): Requested entity was not found.",
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	if err := RefreshModelConfigDataRPC(context.Background(), srv.URL, "csrf"); err != nil || !refreshCalled {
		t.Fatalf("RefreshModelConfigDataRPC failed: called=%v err=%v", refreshCalled, err)
	}

	activeModels, err := QueryActiveConversationModelsRPC(context.Background(), srv.URL, "csrf", time.Now().Add(-5*time.Minute))
	if err != nil || len(activeModels) != 1 || activeModels[0] != "MODEL_PLACEHOLDER_M427" {
		t.Fatalf("expected active model [MODEL_PLACEHOLDER_M427], got %v (err=%v)", activeModels, err)
	}

	detail, err := DetectRecentTrajectoryErrorDetailRPC(context.Background(), srv.URL, "csrf", "ae4cdd0f-root", 186353)
	if err != nil {
		t.Fatalf("DetectRecentTrajectoryErrorDetailRPC failed: %v", err)
	}
	if gotOffset != 186347 {
		t.Fatalf("expected stepOffset=186347, got %d", gotOffset)
	}
	if !detail.IsError || detail.Reason != "model_mismatch" || detail.FailedModel != "MODEL_PLACEHOLDER_M427" {
		t.Fatalf("expected model_mismatch with FailedModel=MODEL_PLACEHOLDER_M427, got %+v", detail)
	}

	// Even if GetUserStatus still claimed M427 was supported alongside M525, ResolveAlternateModelExcluding MUST exclude M427!
	cat := ModelCatalog{
		DefaultModel: "MODEL_PLACEHOLDER_M427",
		SupportedModels: map[string]bool{
			"MODEL_PLACEHOLDER_M427": true,
			"MODEL_PLACEHOLDER_M525": true,
			"MODEL_PLACEHOLDER_M526": true,
		},
		SlugToModel: map[string]string{
			"gemini-4-carbon-high":     "MODEL_PLACEHOLDER_M427",
			"gemini-4-hydrogen-high":   "MODEL_PLACEHOLDER_M525",
			"gemini-4-hydrogen-medium": "MODEL_PLACEHOLDER_M526",
		},
		ModelToLabel: map[string]string{
			"MODEL_PLACEHOLDER_M427": "Gemini 4 Carbon (High)",
			"MODEL_PLACEHOLDER_M525": "Gemini 4 Hydrogen (High)",
			"MODEL_PLACEHOLDER_M526": "Gemini 4 Hydrogen (Medium)",
		},
	}
	alt := ResolveAlternateModelExcluding("MODEL_PLACEHOLDER_M427", "gemini-4-carbon-high", cat)
	if alt != "MODEL_PLACEHOLDER_M525" {
		t.Fatalf("expected tier-matched alternate MODEL_PLACEHOLDER_M525 excluding failing M427, got %q", alt)
	}
}

func TestQueryUserStatusSummaryRPC_ExtractsUserTierIgnoresDisabledModelsAndHonorsCallerDeadlineAbove1500ms(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetAuthStatus":
			time.Sleep(1650 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{})
		case "/exa.language_server_pb.LanguageServerService/GetUserStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"userStatus": map[string]any{
					"email":       "ultra.live@example.com",
					"paidTier":    nil,
					"currentTier": map[string]any{"id": "free-tier", "name": "Antigravity"},
					"userTier": map[string]any{
						"id":   "g1-ultra-tier",
						"name": "Google AI Ultra",
					},
					"cascadeModelConfigData": map[string]any{
						"defaultOverrideModelConfig": map[string]any{
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M427"},
						},
						"clientModelConfigs": []any{
							map[string]any{
								"label":        "Gemini 4 Carbon (High)",
								"modelId":      "gemini-4-carbon-high",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M427"},
								"quotaInfo":    map[string]any{"remainingFraction": 0.78},
							},
							map[string]any{
								"label":        "Gemini 4 Neon Disabled",
								"modelId":      "gemini-4-neon-disabled",
								"disabled":     true,
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M532"},
								"quotaInfo":    map[string]any{"isExhausted": true, "resetTime": "2026-12-10T00:00:00Z"},
							},
							map[string]any{
								"label":        "Claude Opus Disabled",
								"modelId":      "claude-opus-5-5-disabled",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M400"},
								"quotaInfo":    map[string]any{"isExhausted": true},
							},
							map[string]any{
								"label":        "Claude Sonnet 5.5",
								"modelId":      "claude-sonnet-5-5-high",
								"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M403"},
								"quotaInfo":    map[string]any{"remainingFraction": 0.92},
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// 1. Hot-swap auth RPCs with a 3.5s caller context MUST NOT be truncated at 1.5s by sharedRPCHTTPClient
	hotCtx, cancelHot := context.WithTimeout(context.Background(), 3500*time.Millisecond)
	defer cancelHot()
	if err := GetAuthStatusRPC(hotCtx, srv.URL, "csrf"); err != nil {
		t.Fatalf("expected GetAuthStatusRPC with 3.5s context to succeed past 1.5s, got %v", err)
	}

	// Short caller context (200ms) MUST still abort promptly
	shortCtx, cancelShort := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancelShort()
	if err := GetAuthStatusRPC(shortCtx, srv.URL, "csrf"); err == nil {
		t.Fatal("expected GetAuthStatusRPC with 200ms context to time out")
	}

	// 2. GetUserStatus extracts userStatus.userTier ("g1-ultra-tier") and ignores *-disabled models (0% exhausted)
	sum, err := QueryUserStatusSummaryRPC(context.Background(), srv.URL, "csrf")
	if err != nil {
		t.Fatalf("QueryUserStatusSummaryRPC failed: %v", err)
	}
	if sum.UserTierID != "g1-ultra-tier" || sum.UserTierName != "Google AI Ultra" {
		t.Fatalf("expected UserTierID=g1-ultra-tier UserTierName='Google AI Ultra', got id=%q name=%q", sum.UserTierID, sum.UserTierName)
	}
	if sum.GeminiMinFraction < 0.779 || sum.GeminiMinFraction > 0.781 {
		t.Fatalf("expected disabled Gemini model ignored (GeminiMinFraction=0.78), got %v", sum.GeminiMinFraction)
	}
	if sum.ClaudeMinFraction < 0.919 || sum.ClaudeMinFraction > 0.921 {
		t.Fatalf("expected disabled Claude model ignored (ClaudeMinFraction=0.92), got %v", sum.ClaudeMinFraction)
	}
	if sum.MinModelFraction < 0.779 || sum.MinModelFraction > 0.781 || sum.LowCreditsWarning {
		t.Fatalf("expected MinModelFraction=0.78 without LowCreditsWarning, got %+v", sum)
	}
}

func TestClassifyQuotaResetWindow_AndQueryUserStatusSummaryRPC_Separates5hWeeklyAndExpired(t *testing.T) {
	now := time.Now().UTC()
	if got := ClassifyQuotaResetWindow("", now); got != "" {
		t.Fatalf("expected empty resetTime -> \"\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow("not-a-timestamp", now); got != "" {
		t.Fatalf("expected malformed resetTime -> \"\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow(now.Add(-5*time.Second).Format(time.RFC3339), now); got != "expired" {
		t.Fatalf("expected past resetTime -> \"expired\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow(now.Format(time.RFC3339), now); got != "expired" {
		t.Fatalf("expected exact-now resetTime -> \"expired\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow(now.Add(4*time.Hour+50*time.Minute).Format(time.RFC3339), now); got != "5h" {
		t.Fatalf("expected +4h50m resetTime -> \"5h\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow(now.Add(5*time.Hour+15*time.Minute).Format(time.RFC3339), now); got != "5h" {
		t.Fatalf("expected +5h15m boundary resetTime -> \"5h\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow(now.Add(5*time.Hour+16*time.Minute).Format(time.RFC3339), now); got != "weekly" {
		t.Fatalf("expected +5h16m resetTime -> \"weekly\", got %q", got)
	}
	if got := ClassifyQuotaResetWindow(now.Add(6*24*time.Hour).Format(time.RFC3339), now); got != "weekly" {
		t.Fatalf("expected +6d resetTime -> \"weekly\", got %q", got)
	}

	gem5hReset := now.Add(4*time.Hour + 20*time.Minute).Format(time.RFC3339)
	gemExpiredReset := now.Add(-30 * time.Second).Format(time.RFC3339)
	claudeWkReset := now.Add(120 * time.Hour).Format(time.RFC3339)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "windowed.test@example.com",
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{
						"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M427"},
					},
					"clientModelConfigs": []any{
						map[string]any{
							"label":        "Gemini 4 Carbon (High)",
							"modelId":      "gemini-4-carbon-high",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M427"},
							"quotaInfo": map[string]any{
								"remainingFraction": 0.084,
								"resetTime":         gem5hReset,
							},
						},
						map[string]any{
							"label":        "Gemini 4 Neon (Low)",
							"modelId":      "gemini-4-neon-low",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M534"},
							"quotaInfo": map[string]any{
								"isExhausted": true,
								"resetTime":   gemExpiredReset,
							},
						},
						map[string]any{
							"label":        "Claude Sonnet 5.5 (High)",
							"modelId":      "claude-sonnet-5-5-high",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M405"},
							"quotaInfo": map[string]any{
								"remainingFraction": 0.065,
								"resetTime":         claudeWkReset,
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	sum, err := QueryUserStatusSummaryRPC(context.Background(), srv.URL, "csrf")
	if err != nil {
		t.Fatalf("QueryUserStatusSummaryRPC failed: %v", err)
	}
	if !sum.HasGeminiFiveHourQuota || sum.GeminiFiveHourMinFraction < 0.0839 || sum.GeminiFiveHourMinFraction > 0.0841 {
		t.Fatalf("expected Gemini 5h fraction=0.084 (ignoring expired 0%% model), got has=%v val=%v", sum.HasGeminiFiveHourQuota, sum.GeminiFiveHourMinFraction)
	}
	if sum.HasGeminiWeeklyQuota {
		t.Fatalf("expected HasGeminiWeeklyQuota=false when no future weekly reset model exists, got val=%v", sum.GeminiWeeklyMinFraction)
	}
	if !sum.HasClaudeWeeklyQuota || sum.ClaudeWeeklyMinFraction < 0.0649 || sum.ClaudeWeeklyMinFraction > 0.0651 {
		t.Fatalf("expected Claude weekly fraction=0.065, got has=%v val=%v", sum.HasClaudeWeeklyQuota, sum.ClaudeWeeklyMinFraction)
	}
	if sum.HasClaudeFiveHourQuota {
		t.Fatalf("expected HasClaudeFiveHourQuota=false when Claude resetTime is +120h, got val=%v", sum.ClaudeFiveHourMinFraction)
	}
	if sum.ActiveModelResetTime != gem5hReset {
		t.Fatalf("expected ActiveModelResetTime=%q, got %q", gem5hReset, sum.ActiveModelResetTime)
	}
}

func TestQueryActiveAgentCountsRPC_CoversBusyCancelingBackgroundTasksAndZeroTimestamps(t *testing.T) {
	nowUTC := time.Now().UTC()
	nowStr := nowUTC.Format(time.RFC3339Nano)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"root-busy": map[string]any{
						"status":             "CASCADE_RUN_STATUS_BUSY",
						"lastModifiedTime":   nowStr,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-busy"},
					},
					"root-bg-task-idle": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime":   nowStr,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-bg-task-idle"},
					},
					"sub-canceling": map[string]any{
						"status":             "CASCADE_RUN_STATUS_CANCELING",
						"lastModifiedTime":   nowStr,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-busy"},
					},
					"sub-zero-ts": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"lastModifiedTime":   "0001-01-01T00:00:00Z",
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-busy"},
					},
					"sub-bg-task-idle": map[string]any{
						"status":             "CASCADE_RUN_STATUS_IDLE",
						"lastModifiedTime":   nowStr,
						"trajectoryMetadata": map[string]any{"rootConversationId": "root-bg-task-idle"},
					},
					"killed-running": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"killed":             true,
						"lastModifiedTime":   nowStr,
						"trajectoryMetadata": map[string]any{"rootConversationId": "killed-running"},
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/ListBackgroundTasks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tasks": []any{
					map[string]any{"conversationId": "root-bg-task-idle"},
					map[string]any{"conversationId": "sub-bg-task-idle"},
					map[string]any{"conversationId": "killed-running"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	roots, subs, err := QueryActiveAgentCountsRPC(context.Background(), srv.URL, "csrf", nowUTC.Add(-5*time.Minute))
	if err != nil {
		t.Fatalf("QueryActiveAgentCountsRPC failed: %v", err)
	}
	if len(roots) != 2 || roots[0] != "root-bg-task-idle" || roots[1] != "root-busy" {
		t.Fatalf("expected roots [root-bg-task-idle root-busy], got %v", roots)
	}
	if len(subs) != 3 || subs[0] != "sub-bg-task-idle" || subs[1] != "sub-canceling" || subs[2] != "sub-zero-ts" {
		t.Fatalf("expected subs [sub-bg-task-idle sub-canceling sub-zero-ts], got %v", subs)
	}
}

func TestSetCloudCodeURLRPC_PostsExactProtoJSONContractAndCheckAuthValid(t *testing.T) {
	var gotURL string
	var gotCSRF string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCSRF = r.Header.Get("x-codeium-csrf-token")
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/SetCloudCodeURL":
			var body struct {
				URL string `json:"url"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotURL = body.URL
			_ = json.NewEncoder(w).Encode(map[string]any{})
		case "/exa.language_server_pb.LanguageServerService/GetAuthStatus":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"authResult": map[string]any{"hasValidAuth": true},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := SetCloudCodeURLRPC(ctx, srv.URL, "csrf-ccpa", "http://127.0.0.1:18990/cloudcode-pa"); err != nil {
		t.Fatalf("SetCloudCodeURLRPC failed: %v", err)
	}
	if gotURL != "http://127.0.0.1:18990/cloudcode-pa" || gotCSRF != "csrf-ccpa" {
		t.Fatalf("unexpected SetCloudCodeURL payload url=%q csrf=%q", gotURL, gotCSRF)
	}
	valid, err := QueryAuthValidStatusRPC(ctx, srv.URL, "csrf-ccpa")
	if err != nil || !valid {
		t.Fatalf("expected QueryAuthValidStatusRPC=(true,nil), got (%v,%v)", valid, err)
	}
}

func TestSetCloudCodeURLRPC_RealIsolatedLanguageServerRoutesV1InternalThroughLoopbackProxy(t *testing.T) {
	lsBin := `C:\Users\Linh\AppData\Local\Programs\Antigravity\resources\bin\language_server.exe`
	if _, err := os.Stat(lsBin); err != nil {
		t.Skipf("real language_server.exe not installed at %s: %v", lsBin, err)
	}

	hitCh := make(chan string, 16)
	mockProxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case hitCh <- r.URL.Path:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, ":loadCodeAssist"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"cloudaicompanionProject": "proj-isolated-proxy",
				"currentTier":             map[string]any{"id": "g1-ultra-tier", "name": "Google AI Ultra"},
			})
		case strings.Contains(r.URL.Path, ":fetchAvailableModels"):
			_ = json.NewEncoder(w).Encode(map[string]any{"models": map[string]any{}})
		case strings.Contains(r.URL.Path, ":retrieveUserQuotaSummary"):
			_ = json.NewEncoder(w).Encode(map[string]any{"buckets": []any{}})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer mockProxy.Close()

	isoDir := t.TempDir()
	daemonDir := filepath.Join(isoDir, "daemon")
	_ = os.MkdirAll(daemonDir, 0o700)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Launch completely isolated standalone language_server with its own HOME/USERPROFILE so it NEVER touches
	// the user's real ~/.gemini/antigravity/daemon or conversation_summaries.db (and NEVER calls AuthLogout!).
	cmd := exec.CommandContext(
		ctx,
		lsBin,
		"--standalone",
		"--csrf_token", "iso-csrf-057",
		"--override_ide_name", "antigravity",
		"--subclient_type", "hub",
		"--override_ide_version", "2.40.1",
		"--override_user_agent_name", "antigravity",
		"--https_server_port", "0",
		"--http_server_port", "0",
		"--app_data_dir", "antigravity",
		"--cloud_code_endpoint", mockProxy.URL+"/boot-ccpa",
	)
	var stderrMu sync.Mutex
	var stderrBuf strings.Builder
	var cleanEnv []string
	for _, kv := range os.Environ() {
		up := strings.ToUpper(kv)
		if strings.HasPrefix(up, "USERPROFILE=") || strings.HasPrefix(up, "HOME=") ||
			strings.HasPrefix(up, "APPDATA=") || strings.HasPrefix(up, "LOCALAPPDATA=") {
			continue
		}
		cleanEnv = append(cleanEnv, kv)
	}
	cmd.Env = append(cleanEnv,
		"USERPROFILE="+isoDir,
		"HOME="+isoDir,
		"APPDATA="+filepath.Join(isoDir, "AppData", "Roaming"),
		"LOCALAPPDATA="+filepath.Join(isoDir, "AppData", "Local"),
	)
	cmd.Stderr = writerFunc(func(p []byte) (int, error) {
		stderrMu.Lock()
		stderrBuf.Write(p)
		stderrMu.Unlock()
		return len(p), nil
	})
	if err := cmd.Start(); err != nil {
		t.Fatalf("start isolated language_server.exe: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	}()

	reHTTPPort := regexp.MustCompile(`listening on random port at (\d+) for HTTP\b`)
	var baseURL string
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		stderrMu.Lock()
		logs := stderrBuf.String()
		stderrMu.Unlock()
		if m := reHTTPPort.FindStringSubmatch(logs); len(m) == 2 {
			baseURL = "http://127.0.0.1:" + m[1]
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if baseURL == "" {
		stderrMu.Lock()
		logs := stderrBuf.String()
		stderrMu.Unlock()
		t.Fatalf("isolated language_server.exe did not log HTTP port; stderr:\n%s", logs)
	}

	// Switch CloudCode URL dynamically via SetCloudCodeURLRPC to /cloudcode-pa!
	if err := SetCloudCodeURLRPC(ctx, baseURL, "iso-csrf-057", mockProxy.URL+"/cloudcode-pa"); err != nil {
		t.Fatalf("SetCloudCodeURLRPC on real isolated language_server.exe failed: %v", err)
	}

	// Trigger model config refresh -> must hit /cloudcode-pa/v1internal:* on our loopback proxy!
	_ = RefreshModelConfigDataRPC(ctx, baseURL, "iso-csrf-057")

	sawSwitchedPrefix := false
	waitHits := time.Now().Add(5 * time.Second)
	for time.Now().Before(waitHits) {
		select {
		case p := <-hitCh:
			if strings.HasPrefix(p, "/cloudcode-pa/v1internal:") {
				sawSwitchedPrefix = true
			}
		case <-time.After(100 * time.Millisecond):
		}
		if sawSwitchedPrefix {
			break
		}
	}
	if !sawSwitchedPrefix {
		hasTok, _ := HasAuthTokenRPC(ctx, baseURL, "iso-csrf-057")
		if hasTok {
			stderrMu.Lock()
			logs := stderrBuf.String()
			stderrMu.Unlock()
			t.Fatalf("expected authenticated isolated language_server.exe to route /cloudcode-pa/v1internal:* after SetCloudCodeURLRPC; stderr:\n%s", logs)
		}
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
