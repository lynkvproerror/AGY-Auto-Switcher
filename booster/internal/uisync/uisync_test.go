package uisync_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/uisync"
)

func buildMockAsar(t *testing.T, files map[string]string) []byte {
	t.Helper()
	root := map[string]any{"files": map[string]any{}}
	var payload bytes.Buffer

	for relPath, content := range files {
		data := []byte(content)
		off := payload.Len()
		payload.Write(data)
		sum := sha256.Sum256(data)
		hashHex := hex.EncodeToString(sum[:])

		parts := strings.Split(relPath, "/")
		cur := root["files"].(map[string]any)
		for i := 0; i < len(parts)-1; i++ {
			next, ok := cur[parts[i]].(map[string]any)
			if !ok {
				next = map[string]any{"files": map[string]any{}}
				cur[parts[i]] = next
			}
			cur = next["files"].(map[string]any)
		}
		cur[parts[len(parts)-1]] = map[string]any{
			"size":   len(data),
			"offset": jsonNumberString(off),
			"integrity": map[string]any{
				"algorithm": "SHA256",
				"hash":      hashHex,
				"blockSize": 4194304,
				"blocks":    []string{hashHex},
			},
		}
	}

	metaJSON, err := json.Marshal(root)
	if err != nil {
		t.Fatalf("marshal asar header: %v", err)
	}
	jsonLen := uint32(len(metaJSON))
	alignedLen := (jsonLen + 3) & ^uint32(3)
	u2 := alignedLen + 4
	u1 := u2 + 4

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint32(4))
	_ = binary.Write(&out, binary.LittleEndian, u1)
	_ = binary.Write(&out, binary.LittleEndian, u2)
	_ = binary.Write(&out, binary.LittleEndian, jsonLen)
	out.Write(metaJSON)
	for out.Len() < int(16+alignedLen) {
		out.WriteByte(0)
	}
	out.Write(payload.Bytes())
	return out.Bytes()
}

func jsonNumberString(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestBridgeManager_SafeStagingWhenRunningAndAtomicApplyAndRestore(t *testing.T) {
	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "resources", "app.asar")
	if err := os.MkdirAll(filepath.Dir(asarPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	origV1 := buildMockAsar(t, map[string]string{
		"dist/other.js":          "console.log('other v1');\n",
		"dist/preload.js":        "const electron_1 = require('electron');\nif (!isRemoteWindow) {\n  installCustomFlagOverridesSync();\n}\n",
		"node_modules/a/main.js": "module.exports = 42;\n",
	})
	if err := os.WriteFile(asarPath, origV1, 0o644); err != nil {
		t.Fatalf("write asar: %v", err)
	}

	var appRunning atomic.Bool
	appRunning.Store(true)

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:   asarPath,
		BoosterURL: "http://127.0.0.1:18990",
		IsAppRunning: func() bool {
			return appRunning.Load()
		},
	})

	// 1. While Antigravity.exe is running, EnsureBridge MUST NOT modify app.asar; it creates .bak and .agy-staged!
	st1, err := mgr.EnsureBridge()
	if err != nil {
		t.Fatalf("EnsureBridge while running failed: %v", err)
	}
	if st1.AsarPatched || !st1.StagedReady {
		t.Fatalf("expected AsarPatched=false, StagedReady=true while running, got %+v", st1)
	}
	diskWhileRunning, _ := os.ReadFile(asarPath)
	if !bytes.Equal(diskWhileRunning, origV1) {
		t.Fatalf("CRITICAL: app.asar was modified while Antigravity.exe was running!")
	}

	// 2. Once Antigravity.exe exits, EnsureBridge atomically swaps .agy-staged -> app.asar!
	appRunning.Store(false)
	st2, err := mgr.EnsureBridge()
	if err != nil {
		t.Fatalf("EnsureBridge when stopped failed: %v", err)
	}
	if !st2.AsarPatched || st2.StagedReady {
		t.Fatalf("expected AsarPatched=true, StagedReady=false after swap, got %+v", st2)
	}

	// Verify other files in app.asar remain 100% intact and preload.js has valid SHA-256 + marker
	otherBytes, err := uisync.ReadAsarFile(asarPath, "dist/other.js")
	if err != nil || string(otherBytes) != "console.log('other v1');\n" {
		t.Fatalf("dist/other.js corrupted after patch: err=%v got=%q", err, string(otherBytes))
	}
	preloadBytes, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil || !strings.Contains(string(preloadBytes), uisync.BridgeMarker) {
		t.Fatalf("dist/preload.js missing BridgeMarker: err=%v", err)
	}

	// 3. Idempotency: calling EnsureBridge again does not grow app.asar
	sizePatched1, _ := os.Stat(asarPath)
	if _, err := mgr.EnsureBridge(); err != nil {
		t.Fatalf("idempotent EnsureBridge failed: %v", err)
	}
	sizePatched2, _ := os.Stat(asarPath)
	if sizePatched1.Size() != sizePatched2.Size() {
		t.Fatalf("expected idempotent EnsureBridge not to grow file (%d vs %d)", sizePatched1.Size(), sizePatched2.Size())
	}

	// 4. Simulate Antigravity self-update replacing app.asar with v2 -> updates .bak to v2 and patches v2!
	origV2 := buildMockAsar(t, map[string]string{
		"dist/other.js":   "console.log('other v2 updated');\n",
		"dist/preload.js": "const electron_1 = require('electron');\n// v2 preload\n",
	})
	if err := os.WriteFile(asarPath, origV2, 0o644); err != nil {
		t.Fatalf("write v2 asar: %v", err)
	}
	st3, err := mgr.EnsureBridge()
	if err != nil || !st3.AsarPatched {
		t.Fatalf("EnsureBridge after app update failed: %+v err=%v", st3, err)
	}
	otherV2, _ := uisync.ReadAsarFile(asarPath, "dist/other.js")
	if string(otherV2) != "console.log('other v2 updated');\n" {
		t.Fatalf("expected v2 other.js preserved, got %q", string(otherV2))
	}

	// 5. RestoreOriginal restores exact byte-for-byte v2 original!
	if err := mgr.RestoreOriginal(); err != nil {
		t.Fatalf("RestoreOriginal failed: %v", err)
	}
	restoredBytes, _ := os.ReadFile(asarPath)
	if !bytes.Equal(restoredBytes, origV2) {
		t.Fatalf("RestoreOriginal mismatch with origV2")
	}
}

func TestHub_LongPollWakesImmediatelyOnSwitch(t *testing.T) {
	hub := uisync.NewHub()

	type res struct {
		ev uisync.SyncEvent
	}
	ch := make(chan res, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ev := hub.Wait(ctx, 0, 4*time.Second)
		ch <- res{ev: ev}
	}()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && hub.ConnectedClients() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if !hub.IsClientConnected() {
		t.Fatal("expected Hub.IsClientConnected()=true while renderer long-poll is active")
	}

	start := time.Now()
	hub.Notify("ultra@example.com")

	select {
	case out := <-ch:
		if out.ev.Seq != 1 || out.ev.Email != "ultra@example.com" {
			t.Fatalf("unexpected SyncEvent: %+v", out.ev)
		}
		if time.Since(start) > 300*time.Millisecond {
			t.Fatalf("expected instant wakeup (<300ms), took %v", time.Since(start))
		}
	case <-time.After(time.Second):
		t.Fatal("Hub.Wait did not wake up on Notify")
	}
}
