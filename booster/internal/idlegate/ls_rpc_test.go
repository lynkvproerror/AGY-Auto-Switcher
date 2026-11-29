package idlegate

import (
	"context"
	"encoding/json"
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
