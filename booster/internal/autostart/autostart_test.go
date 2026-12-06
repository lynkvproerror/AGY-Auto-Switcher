package autostart_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"as-oauth-booster/internal/autostart"
)

func TestManager_EnableDisableUnicodeAndRepair(t *testing.T) {
	tmp := t.TempDir()
	startupDir := filepath.Join(tmp, "Startup")
	appDir := filepath.Join(tmp, "Thư mục Công cụ 免费")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(appDir, "AGY-OAuth-Booster.exe")
	if err := os.WriteFile(exePath, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr := autostart.NewManager(autostart.Config{
		StartupDir: startupDir,
		ExePath:    exePath,
		WorkDir:    appDir,
		Args:       []string{"--production", "--no-browser"},
	})

	// 1. Initially disabled
	st0 := mgr.Status()
	if st0.Enabled || st0.Exists {
		t.Fatalf("expected initially disabled, got %+v", st0)
	}

	// 2. Enable writes UTF-16LE BOM VBS launcher with SW_HIDE (0, False)
	st1, err := mgr.SetEnabled(true)
	if err != nil {
		t.Fatalf("SetEnabled(true) failed: %v", err)
	}
	if !st1.Enabled || !st1.Exists || !st1.TargetMatches {
		t.Fatalf("expected Enabled && Exists && TargetMatches, got %+v", st1)
	}

	vbsPath := filepath.Join(startupDir, autostart.DefaultLauncherName)
	raw, err := os.ReadFile(vbsPath)
	if err != nil {
		t.Fatalf("expected launcher file at %s: %v", vbsPath, err)
	}
	if len(raw) < 4 || raw[0] != 0xFF || raw[1] != 0xFE {
		t.Fatalf("expected UTF-16LE BOM (0xFF 0xFE) for native wscript Unicode support")
	}

	decoded := autostart.DecodeVBSContent(raw)
	if !strings.Contains(decoded, exePath) || !strings.Contains(decoded, "--production --no-browser") || !strings.Contains(decoded, ", 0, False") {
		t.Fatalf("unexpected VBS launcher content:\n%s", decoded)
	}

	// 3. Simulate stale path -> RepairIfOutdated updates it automatically
	oldExe := filepath.Join(tmp, "OldDir", "AGY-OAuth-Booster.exe")
	oldMgr := autostart.NewManager(autostart.Config{
		StartupDir: startupDir,
		ExePath:    oldExe,
		WorkDir:    filepath.Dir(oldExe),
	})
	if _, err := oldMgr.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	staleSt := mgr.Status()
	if !staleSt.Exists || staleSt.TargetMatches || staleSt.Enabled {
		t.Fatalf("expected stale launcher Exists=true TargetMatches=false Enabled=false, got %+v", staleSt)
	}
	repaired, err := mgr.RepairIfOutdated()
	if err != nil || !repaired {
		t.Fatalf("expected RepairIfOutdated to repair stale path, got repaired=%v err=%v", repaired, err)
	}
	if stAfter := mgr.Status(); !stAfter.Enabled || !stAfter.TargetMatches {
		t.Fatalf("expected Enabled && TargetMatches after repair, got %+v", stAfter)
	}

	// 4. Disable removes launcher cleanly (idempotent)
	stOff, err := mgr.SetEnabled(false)
	if err != nil {
		t.Fatalf("SetEnabled(false) failed: %v", err)
	}
	if stOff.Enabled || stOff.Exists {
		t.Fatalf("expected disabled after SetEnabled(false), got %+v", stOff)
	}
	if _, statErr := os.Stat(vbsPath); !os.IsNotExist(statErr) {
		t.Fatalf("expected VBS file to be deleted, statErr=%v", statErr)
	}
}
