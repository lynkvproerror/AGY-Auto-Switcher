package autostart_test

import (
	"os"
	"path/filepath"
	"testing"

	"as-oauth-booster/internal/autostart"
)

func newOptOutMgr(t *testing.T) (*autostart.Manager, string) {
	t.Helper()
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "AGY-OAuth-Booster.exe")
	if err := os.WriteFile(exe, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	optOut := filepath.Join(tmp, "logs", "autostart_optout.flag")
	return autostart.NewManager(autostart.Config{
		StartupDir: filepath.Join(tmp, "Startup"),
		ExePath:    exe,
		WorkDir:    tmp,
		OptOutPath: optOut,
	}), optOut
}

func TestEnsureEnabled_RegistersWhenMissing(t *testing.T) {
	mgr, _ := newOptOutMgr(t)
	changed, err := mgr.EnsureEnabled()
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if !mgr.Status().Enabled {
		t.Fatal("expected enabled")
	}
	changed, err = mgr.EnsureEnabled()
	if err != nil || changed {
		t.Fatalf("second ensure should be no-op: changed=%v err=%v", changed, err)
	}
}

func TestEnsureEnabled_RespectsExplicitDisable(t *testing.T) {
	mgr, optOut := newOptOutMgr(t)
	if _, err := mgr.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(optOut); err != nil {
		t.Fatalf("opt-out marker not written: %v", err)
	}
	changed, err := mgr.EnsureEnabled()
	if err != nil || changed || mgr.Status().Enabled {
		t.Fatalf("must respect opt-out: changed=%v err=%v", changed, err)
	}
	if _, err := mgr.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(optOut); !os.IsNotExist(err) {
		t.Fatalf("opt-out marker should be removed on enable: %v", err)
	}
}

func TestEnsureEnabled_RepairsOutdatedTarget(t *testing.T) {
	mgr, _ := newOptOutMgr(t)
	st := mgr.Status()
	if err := os.MkdirAll(filepath.Dir(st.LauncherPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(st.LauncherPath, autostart.EncodeUTF16LEWithBOM("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := mgr.EnsureEnabled()
	if err != nil || !changed || !mgr.Status().Enabled {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
}

func TestBuildScheduledTaskXML_BatterySafeAndUnlimitedUptime(t *testing.T) {
	logonXML := autostart.BuildLogonTaskXML(`D:\Tools\AGY\AGY-OAuth-Booster.exe`, `D:\Tools\AGY`, []string{"--production", "--no-browser"}, true)
	for _, needle := range []string{
		`encoding="UTF-16"`,
		`<RunLevel>HighestAvailable</RunLevel>`,
		`<LogonType>InteractiveToken</LogonType>`,
		`<DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>`,
		`<StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>`,
		`<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>`,
		`--production --no-browser`,
	} {
		if !containsStr(logonXML, needle) {
			t.Fatalf("logonXML missing %q:\n%s", needle, logonXML)
		}
	}

	wdXML := autostart.BuildWatchdogTaskXML(`D:\Tools\AGY\AGY-OAuth-Booster.exe`, `D:\Tools\AGY`, 18990, false)
	for _, needle := range []string{
		`<RunLevel>LeastPrivilege</RunLevel>`,
		`<Interval>PT1M</Interval>`,
		`--watchdog-ensure`,
		`--port 18990`,
	} {
		if !containsStr(wdXML, needle) {
			t.Fatalf("wdXML missing %q:\n%s", needle, wdXML)
		}
	}
}

func TestEnsureEnabled_UpgradesScheduledTasksEvenWhenVBSAlreadyExists(t *testing.T) {
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "AGY-OAuth-Booster.exe")
	if err := os.WriteFile(exe, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	runner := func(args []string) error {
		cp := append([]string(nil), args...)
		calls = append(calls, cp)
		return nil
	}
	// Pre-create valid VBS before enabling scheduled task sync
	preMgr := autostart.NewManager(autostart.Config{
		StartupDir: filepath.Join(tmp, "Startup"),
		ExePath:    exe,
		WorkDir:    tmp,
	})
	if _, err := preMgr.SetEnabled(true); err != nil {
		t.Fatal(err)
	}

	mgr := autostart.NewManager(autostart.Config{
		StartupDir:         filepath.Join(tmp, "Startup"),
		ExePath:            exe,
		WorkDir:            tmp,
		OptOutPath:         filepath.Join(tmp, "logs", "autostart_optout.flag"),
		SyncScheduledTasks: true,
		TaskStampPath:      filepath.Join(tmp, "logs", "autostart_tasks.sha256"),
		Port:               18990,
		TaskRunner:         runner,
	})
	changed, err := mgr.EnsureEnabled()
	if err != nil || !changed {
		t.Fatalf("expected scheduled task registration when stamp missing: changed=%v err=%v", changed, err)
	}
	if len(calls) < 2 {
		t.Fatalf("expected >=2 schtasks /Create calls, got %d: %v", len(calls), calls)
	}

	// Second EnsureEnabled with stamp + simulated /Query OK must be a fast no-op
	calls = nil
	changed, err = mgr.EnsureEnabled()
	if err != nil || changed {
		t.Fatalf("expected idempotent EnsureEnabled no-op, got changed=%v err=%v calls=%v", changed, err, calls)
	}

	// Disabling autostart deletes scheduled tasks and removes stamp
	calls = nil
	if _, err := mgr.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if len(calls) < 2 {
		t.Fatalf("expected >=2 schtasks /Delete calls on disable, got %d: %v", len(calls), calls)
	}
}

func containsStr(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexStr(haystack, needle) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
