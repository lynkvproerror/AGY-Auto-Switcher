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
