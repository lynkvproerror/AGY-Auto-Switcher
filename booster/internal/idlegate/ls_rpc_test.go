package idlegate

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestQueryCascadeTrajectoriesRPC_FiltersByStreamExecutorLoopStatusAndTimeout(t *testing.T) {
	now := time.Now().UTC()
	tsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/exa.language_server_pb.LanguageServerService/GetAllCascadeTrajectories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trajectorySummaries": map[string]any{
					"c-real-running": map[string]any{
						"status":           "CASCADE_RUN_STATUS_RUNNING",
						"lastModifiedTime": now.Add(-5 * time.Second).Format(time.RFC3339Nano),
					},
					"c-loop-idle": map[string]any{
						"status":           "CASCADE_RUN_STATUS_RUNNING",
						"lastModifiedTime": now.Add(-5 * time.Second).Format(time.RFC3339Nano),
					},
					"c-dormant-timeout": map[string]any{
						"status":           "CASCADE_RUN_STATUS_RUNNING",
						"lastModifiedTime": now.Add(-5 * time.Second).Format(time.RFC3339Nano),
					},
				},
			})
		case "/exa.language_server_pb.LanguageServerService/StreamAgentStateUpdates":
			hdr := make([]byte, 5)
			if _, err := io.ReadFull(r.Body, hdr); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ln := binary.BigEndian.Uint32(hdr[1:5])
			reqPayload := make([]byte, ln)
			if _, err := io.ReadFull(r.Body, reqPayload); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			var req struct {
				ConversationID string `json:"conversationId"`
			}
			_ = json.Unmarshal(reqPayload, &req)

			var loopStatus string
			switch req.ConversationID {
			case "c-real-running":
				loopStatus = "CASCADE_RUN_STATUS_RUNNING"
			case "c-loop-idle":
				loopStatus = "CASCADE_RUN_STATUS_IDLE"
			case "c-dormant-timeout":
				// Sleep past checkAgentLoopActiveRPC 350ms deadline (like dormant ae4cdd0f)
				select {
				case <-r.Context().Done():
				case <-time.After(600 * time.Millisecond):
				}
				return
			}

			respRaw, _ := json.Marshal(map[string]any{
				"update": map[string]any{
					"conversationId":     req.ConversationID,
					"status":             "CASCADE_RUN_STATUS_RUNNING",
					"executorLoopStatus": loopStatus,
				},
			})
			var frame [5]byte
			frame[0] = 0
			binary.BigEndian.PutUint32(frame[1:5], uint32(len(respRaw)))
			w.Header().Set("Content-Type", "application/connect+json")
			_, _ = w.Write(frame[:])
			_, _ = w.Write(respRaw)
		default:
			http.NotFound(w, r)
		}
	}))
	defer tsSrv.Close()

	ids, err := QueryCascadeTrajectoriesRPC(context.Background(), tsSrv.URL, "secret-csrf", now.Add(-90*time.Second))
	if err != nil {
		t.Fatalf("QueryCascadeTrajectoriesRPC failed: %v", err)
	}
	if len(ids) != 1 || ids[0] != "c-real-running" {
		t.Fatalf("expected only [c-real-running] after StreamAgentStateUpdates filtering, got %v", ids)
	}
}
