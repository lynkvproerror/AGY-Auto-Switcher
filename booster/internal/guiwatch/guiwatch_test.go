package guiwatch_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/guiwatch"
	"as-oauth-booster/internal/vault"
)

func TestPatchClickableOAuthBinary_RealExe(t *testing.T) {
	realSrc := filepath.Clean(`..\..\..\release_pkg\bin\AS_Auto_Switcher.exe`)
	if _, err := os.Stat(realSrc); err != nil {
		t.Skipf("real binary not present at %s", realSrc)
	}

	outExe := filepath.Join(t.TempDir(), "AS_Auto_Switcher_Pro.exe")
	res, err := guiwatch.BuildProBinary(realSrc, outExe)
	if err != nil {
		t.Fatalf("BuildProBinary failed: %v", err)
	}
	if !res.AlreadyPatched && res.PatchedSites != 18 {
		t.Fatalf("expected 18 patched sites (11 code unlock/safe-switch/delete/quit/retry + 5 UX/branding + 2 icon packs), got %+v", res)
	}

	// Verify patched binary is a valid executable that runs --version cleanly (exit 0)
	out, err := exec.Command(outExe, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("patched binary --version failed: %v (%s)", err, string(out))
	}
	if !strings.Contains(string(out), "Version 1.5.10") {
		t.Fatalf("unexpected --version output: %s", string(out))
	}

	// Verify idempotency: running BuildProBinary on an already patched binary succeeds cleanly
	outExe2 := filepath.Join(t.TempDir(), "AS_Auto_Switcher_Pro_Idempotent.exe")
	res2, err := guiwatch.BuildProBinary(outExe, outExe2)
	if err != nil || !res2.AlreadyPatched {
		t.Fatalf("expected idempotent AlreadyPatched=true, got res=%+v err=%v", res2, err)
	}
}

func TestTimelineWatcherTriggersOAuthOnlyForUnauthenticatedAccount(t *testing.T) {
	tmp := t.TempDir()
	storeDir := filepath.Join(tmp, "antigravity_store")
	timelineDir := filepath.Join(tmp, "logs", "switch_timeline")
	if err := os.MkdirAll(timelineDir, 0o700); err != nil {
		t.Fatal(err)
	}

	// Seed 1 authenticated account (already has token -> clicking Switch must NOT trigger OAuth browser!)
	vStore := vault.NewMultiStore([]string{storeDir})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "ready.account@gmail.com",
		AccessToken:  "ya29.ready",
		RefreshToken: "1//0g_ready_token",
		ExpiresIn:    3600,
	}); err != nil {
		t.Fatal(err)
	}

	// Pre-existing historical log line BEFORE watcher starts (must NOT replay old clicks!)
	logFile := filepath.Join(timelineDir, time.Now().Format("2006-01-02")+"_switch_timeline.log")
	initialLine := "[15:00:00.000] [+      0ms] [SWITCH_START    ] Bắt đầu chuyển tài khoản từ a@gmail.com sang historical.old@gmail.com\n"
	if err := os.WriteFile(logFile, []byte(initialLine), 0o600); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var triggeredEmails []string
	triggerCh := make(chan string, 4)

	watcher := guiwatch.NewTimelineWatcher([]string{timelineDir}, vStore, func(email string) {
		mu.Lock()
		triggeredEmails = append(triggeredEmails, email)
		mu.Unlock()
		triggerCh <- email
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go watcher.Run(ctx, 40*time.Millisecond)

	// Give watcher 100ms to seek to EOF of existing log
	time.Sleep(100 * time.Millisecond)

	// 1. Append SWITCH_START for an ALREADY AUTHENTICATED account -> must NOT trigger OAuth!
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("[16:20:01.000] [+      0ms] [SWITCH_START    ] Bắt đầu chuyển tài khoản từ cur@gmail.com sang ready.account@gmail.com\n")
	// 2. Append SWITCH_START for an UNAUTHENTICATED [Cần OAuth] account -> MUST trigger OAuth with exact email!
	_, _ = f.WriteString("[16:20:02.000] [+      0ms] [SWITCH_START    ] Bắt đầu chuyển tài khoản từ cur@gmail.com sang need.oauth@gmail.com\n")
	_ = f.Close()

	select {
	case got := <-triggerCh:
		if got != "need.oauth@gmail.com" {
			t.Fatalf("expected trigger for need.oauth@gmail.com, got %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for [Cần OAuth] click trigger")
	}

	mu.Lock()
	if len(triggeredEmails) != 1 || triggeredEmails[0] != "need.oauth@gmail.com" {
		mu.Unlock()
		t.Fatalf("unexpected triggeredEmails list: %+v", triggeredEmails)
	}
	mu.Unlock()

	// 3. Simulate clicking [Cần OAuth] on an account whose stored refresh_token was revoked (SWITCH_FAILED with invalid_grant / Đang mở lại OAuth)
	f2, err := os.OpenFile(logFile, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f2.WriteString("[16:20:05.000] [+      0ms] [SWITCH_START    ] Bắt đầu chuyển tài khoản từ cur@gmail.com sang ready.account@gmail.com\n")
	_, _ = f2.WriteString("[16:20:05.450] [+    450ms] [SWITCH_FAILED   ] Thất bại: refresh failed: invalid_grant\n")
	_ = f2.Close()

	select {
	case gotRevoked := <-triggerCh:
		if gotRevoked != "ready.account@gmail.com" {
			t.Fatalf("expected revoked re-auth trigger for ready.account@gmail.com, got %q", gotRevoked)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for revoked-token [Cần OAuth] re-auth trigger")
	}
}

func TestRepoRootStoreAndTimelineDiscovery(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module as-auto-switcher\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rootStore := filepath.Join(tmp, "accounts_store", "antigravity")
	pkgStore := filepath.Join(tmp, "release_pkg", "accounts_store", "antigravity")
	if err := os.MkdirAll(rootStore, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pkgStore, 0o700); err != nil {
		t.Fatal(err)
	}

	stores := vault.DiscoverProductionStores(tmp)
	hasPath := func(list []string, target string) bool {
		want, _ := filepath.Abs(target)
		for _, item := range list {
			got, _ := filepath.Abs(item)
			if strings.EqualFold(got, want) {
				return true
			}
		}
		return false
	}
	if !hasPath(stores, rootStore) {
		t.Fatalf("expected DiscoverProductionStores to include repo-root store %s, got %v", rootStore, stores)
	}
	if !hasPath(stores, pkgStore) {
		t.Fatalf("expected DiscoverProductionStores to include release_pkg store %s, got %v", pkgStore, stores)
	}

	tDirs := guiwatch.DiscoverTimelineDirs(tmp, stores...)
	wantRootTimeline := filepath.Join(tmp, "logs", "switch_timeline")
	wantPkgTimeline := filepath.Join(tmp, "release_pkg", "logs", "switch_timeline")
	if !hasPath(tDirs, wantRootTimeline) {
		t.Fatalf("expected DiscoverTimelineDirs to include %s, got %v", wantRootTimeline, tDirs)
	}
	if !hasPath(tDirs, wantPkgTimeline) {
		t.Fatalf("expected DiscoverTimelineDirs to include %s, got %v", wantPkgTimeline, tDirs)
	}
}

