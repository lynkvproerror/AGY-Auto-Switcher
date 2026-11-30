package guiwatch_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/guiwatch"
)

func TestContinuityCoordinator_SkipsAlreadyRunningAndResumesStalledQuotaThread(t *testing.T) {
	var mu sync.Mutex
	var loaded []string
	var sent []string

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{"email": "target.acc@example.com"},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"thread-running": map[string]any{
					"status":           "CASCADE_RUN_STATUS_RUNNING",
					"lastModifiedTime": time.Now().UTC().Format(time.RFC3339Nano),
				},
				"thread-stalled": map[string]any{
					"status":           "CASCADE_RUN_STATUS_IDLE",
					"lastModifiedTime": time.Now().UTC().Format(time.RFC3339Nano),
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID string `json:"cascadeId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		loaded = append(loaded, body.CascadeID)
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID string `json:"cascadeId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		sent = append(sent, body.CascadeID)
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, portStr, _ := net.SplitHostPort(u.Host)

	daemonDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), []byte(fmt.Sprintf(`{"pid":777,"httpPort":%s,"csrfToken":"csrf-777"}`, portStr)), 0o600); err != nil {
		t.Fatal(err)
	}

	historyDir := filepath.Join(t.TempDir(), "active_threads_history")
	_ = os.MkdirAll(historyDir, 0o755)
	snapshotJSON := `{
  "timestamp": "` + time.Now().Format("2006-01-02 15:04:05") + `",
  "active_threads": [
    {"thread_id": "thread-running", "model": "MODEL_PLACEHOLDER_M427", "reason": "running"},
    {"thread_id": "thread-stalled", "model": "MODEL_PLACEHOLDER_M427", "reason": "quota_error"}
  ]
}`
	snapPath := filepath.Join(historyDir, time.Now().Format("2006-01-02-15-04-05")+"_active_threads.json")
	if err := os.WriteFile(snapPath, []byte(snapshotJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:      daemonDir,
		IsProcessAlive: func(pid uint32) bool { return pid == 777 },
		HistoryDirs:    []string{historyDir},
		VerifyTimeout:  2 * time.Second,
		PollInterval:   15 * time.Millisecond,
		SettleDelay:    15 * time.Millisecond,
	})

	coord.HandleSwitchTransition(context.Background(), "target.acc@example.com")

	mu.Lock()
	defer mu.Unlock()
	if len(loaded) != 1 || loaded[0] != "thread-stalled" {
		t.Fatalf("expected LoadTrajectory only for thread-stalled, got %v", loaded)
	}
	if len(sent) != 1 || sent[0] != "thread-stalled" {
		t.Fatalf("expected SendUserCascadeMessage only for thread-stalled, got %v", sent)
	}

	st := coord.Status()
	if st.LastVerifiedEmail != "target.acc@example.com" || len(st.Events) == 0 {
		t.Fatalf("unexpected continuity status: %+v", st)
	}
}

func TestTimelineWatcher_FiresSwitchTransitionOnKillLS(t *testing.T) {
	tDir := t.TempDir()
	watcher := guiwatch.NewTimelineWatcher([]string{tDir}, nil, nil)
	gotCh := make(chan string, 1)
	watcher.SetOnSwitchTransition(func(email string) {
		gotCh <- email
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watcher.Run(ctx, 15*time.Millisecond)
	time.Sleep(30 * time.Millisecond)

	logPath := filepath.Join(tDir, "2026-11-30_switch_timeline.log")
	lines := "[07:00:01.000] [SWITCH_START    ] Bắt đầu chuyển tài khoản từ old@example.com sang next@example.com\n" +
		"[07:00:01.050] [+     50ms] [WINCRED_WRITE   ] Đã ghi token mới của next@example.com vào WinCred\n" +
		"[07:00:03.000] [+   2000ms] [KILL_LS         ] Language Server đã được yêu cầu khởi động lại\n"
	if err := os.WriteFile(logPath, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-gotCh:
		if got != "next@example.com" {
			t.Fatalf("expected target email next@example.com, got %q", got)
		}
	case <-time.After(1500 * time.Millisecond):
		t.Fatal("timed out waiting for SetOnSwitchTransition on [KILL_LS]")
	}
}

func TestCapturePreSwitchSnapshot_AndResumeWithModelValidationAndRetry(t *testing.T) {
	tmp := t.TempDir()
	daemonDir := filepath.Join(tmp, "daemon")
	brainDir := filepath.Join(tmp, "brain")
	historyDir := filepath.Join(tmp, "active_threads_history")
	_ = os.MkdirAll(daemonDir, 0o700)
	_ = os.MkdirAll(historyDir, 0o700)

	// Seed 3 brain transcripts: 1 error-stalled, 1 mid-turn tool pause, 1 completed idle chat
	writeTranscript := func(id string, line string) {
		p := filepath.Join(brainDir, id, ".system_generated", "logs")
		_ = os.MkdirAll(p, 0o700)
		_ = os.WriteFile(filepath.Join(p, "transcript.jsonl"), []byte(line+"\n"), 0o600)
	}
	writeTranscript("conv-err", `{"type":"ERROR_MESSAGE","error":"Connection closed while streaming"}`)
	writeTranscript("conv-mid", `{"type":"PLANNER_RESPONSE","tool_calls":[{"name":"run_command"}]}`)
	writeTranscript("conv-done", `{"type":"PLANNER_RESPONSE","tool_calls":[]}`)

	var mu sync.Mutex
	serverPhase := "pre_switch"
	sendAttempts := map[string]int{}
	sentModels := map[string]string{}

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ph := serverPhase
		mu.Unlock()
		if ph == "pre_switch" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"userStatus": map[string]any{
					"email": "old@example.com",
					"cascadeModelConfigData": map[string]any{
						"defaultOverrideModelConfig": map[string]any{"modelOrAlias": map[string]any{"model": "MODEL_OLD_ONLY"}},
						"clientModelConfigs": []any{
							map[string]any{"label": "Old Model", "modelOrAlias": map[string]any{"model": "MODEL_OLD_ONLY"}},
						},
					},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "fresh@example.com",
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{"modelOrAlias": map[string]any{"model": "MODEL_NEW_ACTIVE"}},
					"clientModelConfigs": []any{
						map[string]any{"label": "New Active Model", "modelOrAlias": map[string]any{"model": "MODEL_NEW_ACTIVE"}},
					},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ph := serverPhase
		mu.Unlock()
		nowStr := time.Now().UTC().Format(time.RFC3339Nano)
		if ph == "pre_switch" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"conv-run":  map[string]any{"status": "CASCADE_RUN_STATUS_RUNNING", "lastModifiedTime": nowStr},
					"conv-done": map[string]any{"status": "CASCADE_RUN_STATUS_IDLE", "lastModifiedTime": nowStr},
				},
			})
			return
		}
		// Post-switch: conv-run became IDLE because LS restarted -> MUST be resumed!
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"conv-run": map[string]any{"status": "CASCADE_RUN_STATUS_IDLE", "lastModifiedTime": nowStr},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SmartFocusConversation", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID     string `json:"cascadeId"`
			CascadeConfig *struct {
				PlannerConfig struct {
					PlanModel string `json:"planModel"`
				} `json:"plannerConfig"`
			} `json:"cascadeConfig"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		sendAttempts[body.CascadeID]++
		attempt := sendAttempts[body.CascadeID]
		if body.CascadeConfig != nil {
			sentModels[body.CascadeID] = body.CascadeConfig.PlannerConfig.PlanModel
		}
		mu.Unlock()
		if body.CascadeID == "conv-run" && attempt == 1 {
			http.Error(w, "hydrating", http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_1.json"), []byte(fmt.Sprintf(`{"pid":888,"httpPort":%s,"csrfToken":"csrf-888"}`, portStr)), 0o600)

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:      daemonDir,
		BrainDir:       brainDir,
		IsProcessAlive: func(pid uint32) bool { return pid == 888 },
		HistoryDirs:    []string{historyDir},
		VerifyTimeout:  2 * time.Second,
		PollInterval:   15 * time.Millisecond,
		SettleDelay:    15 * time.Millisecond,
	})

	captured := coord.CapturePreSwitchSnapshot(context.Background())
	if len(captured) != 3 {
		t.Fatalf("expected 3 captured threads (conv-run, conv-err, conv-mid; excluding conv-done), got %+v", captured)
	}

	mu.Lock()
	serverPhase = "post_switch"
	mu.Unlock()

	coord.HandleSwitchTransitionWithThreads(context.Background(), "fresh@example.com", captured)

	mu.Lock()
	defer mu.Unlock()
	for _, wantID := range []string{"conv-run", "conv-err", "conv-mid"} {
		if sendAttempts[wantID] == 0 {
			t.Fatalf("expected %s resumed, got attempts=%+v", wantID, sendAttempts)
		}
		if sentModels[wantID] != "MODEL_NEW_ACTIVE" {
			t.Fatalf("expected unsupported MODEL_OLD_ONLY replaced with MODEL_NEW_ACTIVE for %s, got %q", wantID, sentModels[wantID])
		}
	}
	if sendAttempts["conv-done"] != 0 {
		t.Fatalf("completed idle conversation conv-done must NEVER be resumed, got %d", sendAttempts["conv-done"])
	}
	if sendAttempts["conv-run"] != 2 {
		t.Fatalf("expected conv-run retried once after transient 500, got %d attempts", sendAttempts["conv-run"])
	}
}

func TestSmartSwitchContinuity_ZombieRunningSubagentPerThreadModelAndWakeupRetry(t *testing.T) {
	tmp := t.TempDir()
	daemonDir := filepath.Join(tmp, "daemon")
	brainDir := filepath.Join(tmp, "brain")
	historyDir := filepath.Join(tmp, "active_threads_history")
	_ = os.MkdirAll(daemonDir, 0o700)
	_ = os.MkdirAll(historyDir, 0o700)

	writeTranscript := func(id string, line string) {
		p := filepath.Join(brainDir, id, ".system_generated", "logs")
		_ = os.MkdirAll(p, 0o700)
		_ = os.WriteFile(filepath.Join(p, "transcript.jsonl"), []byte(line+"\n"), 0o600)
	}
	// Two root conversations running DIFFERENT models than defaultOverride (MODEL_NEON)
	writeTranscript("conv-main", `{"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","model":"gemini-4-carbon-high","tool_calls":[{"name":"run_command"}]}`)
	writeTranscript("conv-bg", `{"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","model":"claude-opus-4-6","tool_calls":[{"name":"read_file"}]}`)
	writeTranscript("subagent-child", `{"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","model":"gemini-4-flash","tool_calls":[{"name":"search_web"}]}`)

	var mu sync.Mutex
	phase := "pre_switch"
	preKillTime := time.Now().Add(-4 * time.Second).UTC().Format(time.RFC3339Nano)
	mainStepCount := 42
	bgStepCount := 15
	sendCounts := map[string]int{}
	sentModels := map[string]string{}
	focusedIDs := []string{}

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ph := phase
		mu.Unlock()
		email := "old@example.com"
		if ph == "post_switch" {
			email = "next@example.com"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": email,
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{"modelOrAlias": map[string]any{"model": "MODEL_NEON"}},
					"clientModelConfigs": []any{
						map[string]any{"label": "Gemini 4 Neon", "modelId": "gemini-4-neon-high", "modelOrAlias": map[string]any{"model": "MODEL_NEON"}},
						map[string]any{"label": "Gemini 4 Carbon", "modelId": "gemini-4-carbon-high", "modelOrAlias": map[string]any{"model": "MODEL_CARBON"}},
						map[string]any{"label": "Claude Opus 4.6", "modelId": "claude-opus-4-6", "modelOrAlias": map[string]any{"model": "MODEL_OPUS"}},
					},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ph := phase
		mSteps := mainStepCount
		bSteps := bgStepCount
		mu.Unlock()

		if ph == "pre_switch" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"conv-main": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":          mSteps,
						"lastModifiedTime":   preKillTime,
						"annotations":        map[string]any{"lastUserViewTime": "2026-11-30T04:10:00Z"},
						"trajectoryMetadata": map[string]any{"rootConversationId": "conv-main"},
					},
					"conv-bg": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":          bSteps,
						"lastModifiedTime":   preKillTime,
						"annotations":        map[string]any{"lastUserViewTime": "2026-11-30T03:00:00Z"},
						"trajectoryMetadata": map[string]any{"rootConversationId": "conv-bg"},
					},
					"subagent-child": map[string]any{
						"status":             "CASCADE_RUN_STATUS_RUNNING",
						"stepCount":          7,
						"lastModifiedTime":   preKillTime,
						"trajectoryMetadata": map[string]any{"rootConversationId": "conv-main"},
					},
				},
			})
			return
		}

		// Post-switch: SQLite left a ZOMBIE "CASCADE_RUN_STATUS_RUNNING" with stale preKillTime & unchanged stepCount!
		mainLastMod := preKillTime
		if mSteps > 42 {
			mainLastMod = time.Now().UTC().Format(time.RFC3339Nano)
		}
		bgLastMod := preKillTime
		if bSteps > 15 {
			bgLastMod = time.Now().UTC().Format(time.RFC3339Nano)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"conv-main": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"stepCount":          mSteps,
					"lastModifiedTime":   mainLastMod,
					"annotations":        map[string]any{"lastUserViewTime": "2026-11-30T04:10:00Z"},
					"trajectoryMetadata": map[string]any{"rootConversationId": "conv-main"},
				},
				"conv-bg": map[string]any{
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"stepCount":          bSteps,
					"lastModifiedTime":   bgLastMod,
					"annotations":        map[string]any{"lastUserViewTime": "2026-11-30T03:00:00Z"},
					"trajectoryMetadata": map[string]any{"rootConversationId": "conv-bg"},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SmartFocusConversation", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID string `json:"cascadeId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		focusedIDs = append(focusedIDs, body.CascadeID)
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID     string `json:"cascadeId"`
			CascadeConfig *struct {
				PlannerConfig struct {
					PlanModel string `json:"planModel"`
				} `json:"plannerConfig"`
			} `json:"cascadeConfig"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		sendCounts[body.CascadeID]++
		cnt := sendCounts[body.CascadeID]
		if body.CascadeConfig != nil {
			sentModels[body.CascadeID] = body.CascadeConfig.PlannerConfig.PlanModel
		}
		// Simulate first SendUserCascadeMessage returning transient 503 while LS executor hydrates;
		// only the 2nd send succeeds and advances stepCount!
		if body.CascadeID == "conv-main" && cnt == 1 {
			mu.Unlock()
			http.Error(w, `{"code":"unavailable","message":"executor initializing"}`, http.StatusServiceUnavailable)
			return
		}
		if body.CascadeID == "conv-main" && cnt >= 2 {
			mainStepCount = 43
		}
		if body.CascadeID == "conv-bg" {
			bgStepCount = 16
		}
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), []byte(fmt.Sprintf(`{"pid":999,"httpPort":%s,"csrfToken":"csrf-999"}`, portStr)), 0o600)

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:          daemonDir,
		BrainDir:           brainDir,
		IsProcessAlive:     func(pid uint32) bool { return pid == 999 },
		HistoryDirs:        []string{historyDir},
		VerifyTimeout:      2 * time.Second,
		PollInterval:       15 * time.Millisecond,
		SettleDelay:        15 * time.Millisecond,
		WakeupVerifyWindow: 120 * time.Millisecond,
	})

	captured := coord.CapturePreSwitchSnapshot(context.Background())
	// Subagent child MUST be excluded; only conv-main and conv-bg captured!
	if len(captured) != 2 {
		t.Fatalf("expected 2 root threads (excluding subagent-child), got %+v", captured)
	}

	mu.Lock()
	phase = "post_switch"
	mu.Unlock()

	coord.HandleSwitchTransitionWithThreads(context.Background(), "next@example.com", captured)

	mu.Lock()
	defer mu.Unlock()
	if sendCounts["subagent-child"] != 0 {
		t.Fatalf("subagent-child must NEVER receive user continuation prompt, got %d", sendCounts["subagent-child"])
	}
	if sendCounts["conv-main"] != 2 {
		t.Fatalf("expected conv-main woken despite zombie RUNNING and retried once when stepCount stalled, got %d sends", sendCounts["conv-main"])
	}
	if sendCounts["conv-bg"] != 1 {
		t.Fatalf("expected conv-bg woken despite zombie RUNNING, got %d sends", sendCounts["conv-bg"])
	}
	if sentModels["conv-main"] != "MODEL_CARBON" || sentModels["conv-bg"] != "MODEL_OPUS" {
		t.Fatalf("expected per-conversation models preserved (MODEL_CARBON & MODEL_OPUS), got %+v", sentModels)
	}
	for _, fID := range focusedIDs {
		if fID != "conv-main" {
			t.Fatalf("SmartFocusConversation must ONLY focus main pane conv-main, never background pane %q", fID)
		}
	}
}

func TestVerifyAndResumePostSwitch_NoDuplicateWhenFirstSendErrorsAfterAdvancingStep(t *testing.T) {
	daemonDir := t.TempDir()
	brainDir := t.TempDir()
	historyDir := t.TempDir()

	var mu sync.Mutex
	stepCount := 40
	sendAttempts := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "next@example.com",
				"cascadeModelConfigData": map[string]any{
					"clientModelSorts": []map[string]any{},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sc := stepCount
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"conv-race": map[string]any{
					"status":           "CASCADE_RUN_STATUS_RUNNING",
					"stepCount":        sc,
					"lastModifiedTime": "2026-11-30T05:50:00Z",
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sendAttempts++
		attempt := sendAttempts
		// Simulate race with native [Notice] background-task wakeup: step advances on LS,
		// while the first HTTP RPC returns a transient 500 lock conflict.
		stepCount = 42
		mu.Unlock()
		if attempt == 1 {
			http.Error(w, `{"code":"internal","message":"trajectory lock race"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), []byte(fmt.Sprintf(`{"pid":999,"httpPort":%s,"csrfToken":"csrf-999"}`, portStr)), 0o600)

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:          daemonDir,
		BrainDir:           brainDir,
		IsProcessAlive:     func(pid uint32) bool { return pid == 999 },
		HistoryDirs:        []string{historyDir},
		VerifyTimeout:      2 * time.Second,
		PollInterval:       15 * time.Millisecond,
		SettleDelay:        15 * time.Millisecond,
		WakeupVerifyWindow: 100 * time.Millisecond,
	})

	captured := []guiwatch.ActiveThreadRecord{{
		ThreadID:     "conv-race",
		Reason:       "running",
		PreStepCount: 40,
		CapturedAt:   time.Now().Add(-3 * time.Second),
	}}
	coord.HandleSwitchTransitionWithThreads(context.Background(), "next@example.com", captured)

	mu.Lock()
	defer mu.Unlock()
	if sendAttempts != 1 {
		t.Fatalf("expected exactly 1 SendUserCascadeMessage when stepCount already advanced despite transient 500, got %d", sendAttempts)
	}
}

func TestVerifyAndResumePostSwitch_SingleSendAfterHTTP200EvenWhenHydrationLags(t *testing.T) {
	daemonDir := t.TempDir()
	brainDir := t.TempDir()
	historyDir := t.TempDir()

	var mu sync.Mutex
	sendCount := 0

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "next@example.com",
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M525"}},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		// Simulate >186k-step large trajectory whose stepCount stays at 186207 past WakeupVerifyWindow!
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"conv-huge": map[string]any{
					"status":           "CASCADE_RUN_STATUS_IDLE",
					"stepCount":        186207,
					"lastModifiedTime": "2026-11-30T07:33:00Z",
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sendCount++
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), []byte(fmt.Sprintf(`{"pid":999,"httpPort":%s,"csrfToken":"csrf-999"}`, portStr)), 0o600)

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:          daemonDir,
		BrainDir:           brainDir,
		IsProcessAlive:     func(pid uint32) bool { return pid == 999 },
		HistoryDirs:        []string{historyDir},
		VerifyTimeout:      2 * time.Second,
		PollInterval:       15 * time.Millisecond,
		SettleDelay:        15 * time.Millisecond,
		WakeupVerifyWindow: 60 * time.Millisecond,
	})

	coord.HandleSwitchTransitionWithThreads(context.Background(), "next@example.com", []guiwatch.ActiveThreadRecord{{
		ThreadID:     "conv-huge",
		Reason:       "running",
		PreStepCount: 186207,
		CapturedAt:   time.Now().Add(-2 * time.Second),
	}})

	mu.Lock()
	defer mu.Unlock()
	if sendCount != 1 {
		t.Fatalf("expected at most 1 SendUserCascadeMessage after HTTP 200 even if 186k-step hydration lags, got %d", sendCount)
	}
}

func TestVerifyAndResumePostSwitch_RescuesPostSwitchUnknownModelError(t *testing.T) {
	daemonDir := t.TempDir()
	brainDir := t.TempDir()
	historyDir := t.TempDir()

	// Pre-populate transcript slug from old account cohort (gemini-4-carbon-high -> M427)
	logDir := filepath.Join(brainDir, "conv-cron-crashed", ".system_generated", "logs")
	_ = os.MkdirAll(logDir, 0o755)
	_ = os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(`{"step_index":4083,"type":"PLANNER_RESPONSE","model":"gemini-4-carbon-high"}`+"\n"), 0o644)

	var mu sync.Mutex
	sentModels := map[string]string{}

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "bef2@example.com",
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M525"}},
					"clientModelConfigs": []any{
						map[string]any{
							"label":        "Gemini 4 Hydrogen (High)",
							"modelId":      "gemini-4-hydrogen-high",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M525"},
						},
					},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		nowStr := time.Now().UTC().Format(time.RFC3339Nano)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"conv-cron-crashed": map[string]any{
					"status":           "CASCADE_RUN_STATUS_IDLE",
					"stepCount":        4085,
					"lastModifiedTime": nowStr,
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetCascadeTrajectorySteps", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"steps": []any{
				map[string]any{
					"type":   "CORTEX_STEP_TYPE_ERROR_MESSAGE",
					"status": "CORTEX_STEP_STATUS_DONE",
					"metadata": map[string]any{
						"createdAt": time.Now().UTC().Format(time.RFC3339Nano),
					},
					"errorMessage": map[string]any{
						"error": map[string]any{
							"userErrorMessage":  "Agent execution terminated due to error.",
							"modelErrorMessage": "failed to construct executor: unknown model key MODEL_PLACEHOLDER_M427: model not found",
						},
					},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID     string `json:"cascadeId"`
			CascadeConfig struct {
				PlannerConfig struct {
					PlanModel string `json:"planModel"`
				} `json:"plannerConfig"`
			} `json:"cascadeConfig"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		sentModels[body.CascadeID] = body.CascadeConfig.PlannerConfig.PlanModel
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), []byte(fmt.Sprintf(`{"pid":999,"httpPort":%s,"csrfToken":"csrf-999"}`, portStr)), 0o600)

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:          daemonDir,
		BrainDir:           brainDir,
		IsProcessAlive:     func(pid uint32) bool { return pid == 999 },
		HistoryDirs:        []string{historyDir},
		VerifyTimeout:      2 * time.Second,
		PollInterval:       15 * time.Millisecond,
		SettleDelay:        15 * time.Millisecond,
		WakeupVerifyWindow: 60 * time.Millisecond,
	})

	// Pre-switch snapshot had 0 threads (conv-cron-crashed was sleeping on a cron when switch ran!)
	coord.HandleSwitchTransitionWithThreads(context.Background(), "bef2@example.com", nil)

	mu.Lock()
	defer mu.Unlock()
	if got := sentModels["conv-cron-crashed"]; got != "MODEL_PLACEHOLDER_M525" {
		t.Fatalf("expected post-switch unknown model error to auto-recover with MODEL_PLACEHOLDER_M525, got %q (%+v)", got, sentModels)
	}
}

func TestHandleHotSwapTransition_WatchdogCatchesDelayed404OnceAndRecordsIncompatibleModel(t *testing.T) {
	daemonDir := t.TempDir()
	brainDir := t.TempDir()
	historyDir := t.TempDir()

	var mu sync.Mutex
	meditationCrashed := false
	meditationRecovered := false
	sendCounts := map[string]int{}
	sentModels := map[string]string{}
	incompatibleRecorded := ""

	mux := http.NewServeMux()
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetUserStatus", func(w http.ResponseWriter, r *http.Request) {
		// Simulate account acc9727 where GetUserStatus still lists M427 & M525, yet M427 throws backend 404!
		_ = json.NewEncoder(w).Encode(map[string]any{
			"userStatus": map[string]any{
				"email": "acc9727@example.com",
				"cascadeModelConfigData": map[string]any{
					"defaultOverrideModelConfig": map[string]any{"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M427"}},
					"clientModelConfigs": []any{
						map[string]any{
							"label":        "Gemini 4 Carbon (High)",
							"modelId":      "gemini-4-carbon-high",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M427"},
						},
						map[string]any{
							"label":        "Gemini 4 Hydrogen (High)",
							"modelId":      "gemini-4-hydrogen-high",
							"modelOrAlias": map[string]any{"model": "MODEL_PLACEHOLDER_M525"},
						},
					},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		crashed := meditationCrashed
		recovered := meditationRecovered
		mu.Unlock()

		medStatus := "CASCADE_RUN_STATUS_RUNNING"
		medSteps := 1075
		if crashed && !recovered {
			medStatus = "CASCADE_RUN_STATUS_IDLE"
			medSteps = 1077
		} else if recovered {
			medStatus = "CASCADE_RUN_STATUS_IDLE"
			medSteps = 1077 // Even if stepCount lags in SQLite across subsequent watchdog ticks, must NOT re-send!
		}
		nowStr := time.Now().UTC().Format(time.RFC3339Nano)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"trajectorySummaries": map[string]any{
				"conv-meditation": map[string]any{
					"status":           medStatus,
					"stepCount":        medSteps,
					"lastModifiedTime": nowStr,
				},
				"conv-healthy": map[string]any{
					"status":           "CASCADE_RUN_STATUS_RUNNING",
					"stepCount":        500,
					"lastModifiedTime": nowStr,
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/GetCascadeTrajectorySteps", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CascadeID  string `json:"cascadeId"`
			StepOffset int    `json:"stepOffset"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.StepOffset <= 0 {
			http.Error(w, "stepOffset required", http.StatusBadRequest)
			return
		}
		nowStr := time.Now().UTC().Format(time.RFC3339Nano)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"steps": []any{
				map[string]any{
					"type":     "CORTEX_STEP_TYPE_CODE_ACTION",
					"metadata": map[string]any{"generatorModel": "MODEL_PLACEHOLDER_M427"},
				},
				map[string]any{
					"type":     "CORTEX_STEP_TYPE_ERROR_MESSAGE",
					"status":   "CORTEX_STEP_STATUS_DONE",
					"metadata": map[string]any{"createdAt": nowStr},
					"errorMessage": map[string]any{
						"error": map[string]any{
							"userErrorMessage":  "Agent execution terminated due to error.",
							"modelErrorMessage": "NOT_FOUND (code 404): Requested entity was not found.",
						},
					},
				},
			},
		})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/LoadTrajectory", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})
	mux.HandleFunc("/exa.language_server_pb.LanguageServerService/SendUserCascadeMessage", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			CascadeID     string `json:"cascadeId"`
			CascadeConfig struct {
				PlannerConfig struct {
					PlanModel string `json:"planModel"`
				} `json:"plannerConfig"`
			} `json:"cascadeConfig"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		sendCounts[body.CascadeID]++
		sentModels[body.CascadeID] = body.CascadeConfig.PlannerConfig.PlanModel
		meditationRecovered = true
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	_, portStr, _ := net.SplitHostPort(u.Host)
	_ = os.WriteFile(filepath.Join(daemonDir, "hub_live.json"), []byte(fmt.Sprintf(`{"pid":999,"httpPort":%s,"csrfToken":"csrf-999"}`, portStr)), 0o600)

	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		DaemonDir:            daemonDir,
		BrainDir:             brainDir,
		IsProcessAlive:       func(pid uint32) bool { return pid == 999 },
		HistoryDirs:          []string{historyDir},
		VerifyTimeout:        2 * time.Second,
		PollInterval:         15 * time.Millisecond,
		SettleDelay:          15 * time.Millisecond,
		WakeupVerifyWindow:   40 * time.Millisecond,
		HotSwapWatchWindow:   240 * time.Millisecond,
		HotSwapWatchInterval: 25 * time.Millisecond,
		OnModelIncompatible: func(email string, modelID string) {
			mu.Lock()
			incompatibleRecorded = email + ":" + modelID
			mu.Unlock()
		},
	})

	// Trigger delayed 404 AFTER initial SettleDelay (15ms) has already passed!
	go func() {
		time.Sleep(75 * time.Millisecond)
		mu.Lock()
		meditationCrashed = true
		mu.Unlock()
	}()

	coord.HandleHotSwapTransition(context.Background(), "acc9727@example.com")

	mu.Lock()
	defer mu.Unlock()
	if sendCounts["conv-healthy"] != 0 {
		t.Fatalf("healthy conversation must receive 0 prompts, got %d", sendCounts["conv-healthy"])
	}
	if sendCounts["conv-meditation"] != 1 {
		t.Fatalf("expected delayed 404 conversation rescued exactly 1 time across watchdog window, got %d", sendCounts["conv-meditation"])
	}
	if sentModels["conv-meditation"] != "MODEL_PLACEHOLDER_M525" {
		t.Fatalf("expected delayed 404 on M427 remapped to MODEL_PLACEHOLDER_M525, got %q", sentModels["conv-meditation"])
	}
	if incompatibleRecorded != "acc9727@example.com:MODEL_PLACEHOLDER_M427" {
		t.Fatalf("expected OnModelIncompatible recorded acc9727@example.com:MODEL_PLACEHOLDER_M427, got %q", incompatibleRecorded)
	}
}

func TestLiveHostCompatibility_CapturePreSwitchSnapshotReadOnly(t *testing.T) {
	coord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		HistoryDirs: []string{t.TempDir()},
	})
	recs := coord.CapturePreSwitchSnapshot(context.Background())
	for _, r := range recs {
		t.Logf("live thread=%s mainPane=%v model=%s slug=%s label=%q reason=%s preStep=%d",
			r.ThreadID, r.IsMainPane, r.Model, r.ModelSlug, r.ModelLabel, r.Reason, r.PreStepCount)
		if r.ThreadID == "" {
			t.Fatal("captured empty ThreadID from live host")
		}
	}
}
