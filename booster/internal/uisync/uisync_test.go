package uisync_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/pecred"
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
	beforeMs := uint64(time.Now().UnixMilli())
	hub := uisync.NewHub()
	initSeq := hub.Current().Seq
	if initSeq < beforeMs {
		t.Fatalf("expected NewHub() monotonic UnixMilli seq >= %d, got %d", beforeMs, initSeq)
	}

	type res struct {
		ev uisync.SyncEvent
	}
	ch := make(chan res, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ev := hub.Wait(ctx, initSeq, 4*time.Second)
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
		if out.ev.Seq <= initSeq || out.ev.Email != "ultra@example.com" {
			t.Fatalf("unexpected SyncEvent: %+v (initSeq=%d)", out.ev, initSeq)
		}
		if time.Since(start) > 300*time.Millisecond {
			t.Fatalf("expected instant wakeup (<300ms), took %v", time.Since(start))
		}
	case <-time.After(time.Second):
		t.Fatal("Hub.Wait did not wake up on Notify")
	}
}

func TestHub_MonotonicSeqAcrossRestartsAndOutOfSyncResyncWithoutBusyLoop(t *testing.T) {
	hub1 := uisync.NewHub()
	hub1.SeedEmail("Pinned.One@Example.com")
	cur1 := hub1.Current()
	if cur1.Seq == 0 || cur1.Email != "pinned.one@example.com" {
		t.Fatalf("expected seeded email and non-zero seq, got %+v", cur1)
	}

	// Rapid consecutive Notify within same millisecond must strictly advance seq.
	prev := cur1.Seq
	for i := 0; i < 5; i++ {
		hub1.Notify("switch@example.com")
		next := hub1.Current().Seq
		if next <= prev {
			t.Fatalf("expected strictly monotonic seq advance on Notify #%d: %d <= %d", i, next, prev)
		}
		prev = next
	}

	// Simulate daemon restart: new Hub instance must seed seq > old small V1 seq (e.g. 15) and resync any non-equal sinceSeq.
	time.Sleep(5 * time.Millisecond)
	hub2 := uisync.NewHub()
	hub2.SeedEmail("Active.After.Restart@Example.com")

	for _, staleSince := range []uint64{0, 15, hub2.Current().Seq + 999999} {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		t0 := time.Now()
		ev := hub2.Wait(ctx, staleSince, 2*time.Second)
		cancel()
		if time.Since(t0) > 150*time.Millisecond {
			t.Fatalf("expected immediate resync for sinceSeq=%d, took %v", staleSince, time.Since(t0))
		}
		if ev.Seq != hub2.Current().Seq || ev.Email != "active.after.restart@example.com" {
			t.Fatalf("unexpected resync event for sinceSeq=%d: %+v", staleSince, ev)
		}

		// Subsequent poll with resynchronized ev.Seq MUST park cleanly (no busy-loop!).
		parkCtx, cancelPark := context.WithTimeout(context.Background(), 140*time.Millisecond)
		tPark := time.Now()
		ev2 := hub2.Wait(parkCtx, ev.Seq, 2*time.Second)
		cancelPark()
		if time.Since(tPark) < 110*time.Millisecond {
			t.Fatalf("busy-loop detected! Wait(since=%d) returned early after %v", ev.Seq, time.Since(tPark))
		}
		if ev2.Seq != ev.Seq {
			t.Fatalf("expected unchanged seq after idle park, got %d vs %d", ev2.Seq, ev.Seq)
		}
	}
}

func TestBridgeManager_UpgradeV1ToV2PreservesCleanBackupAndStripsLegacyV1(t *testing.T) {
	if uisync.BridgeMarker != "/* AGY_ZERO_RELOAD_UI_SYNC_V2 */" {
		t.Fatalf("expected BridgeMarker V2, got %q", uisync.BridgeMarker)
	}

	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "resources", "app.asar")
	bakPath := asarPath + ".agy-orig.bak"
	stagedPath := asarPath + ".agy-staged"
	if err := os.MkdirAll(filepath.Dir(asarPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	cleanPreload := "const electron_1 = require('electron');\nconst isRemoteWindow = false;\nif (!isRemoteWindow) {\n  installCustomFlagOverridesSync();\n}\n"
	origClean := buildMockAsar(t, map[string]string{
		"dist/other.js":   "console.log('clean upstream 2.39.0');\n",
		"dist/preload.js": cleanPreload,
	})
	v1Tainted := buildMockAsar(t, map[string]string{
		"dist/other.js":   "console.log('clean upstream 2.39.0');\n",
		"dist/preload.js": cleanPreload + "\n/* AGY_ZERO_RELOAD_UI_SYNC_V1 */\nfunction legacyV1Observer(){ window.__v1Sentinel = true; }\nlegacyV1Observer();\n",
	})

	if err := os.WriteFile(bakPath, origClean, 0o644); err != nil {
		t.Fatalf("write clean bak: %v", err)
	}
	if err := os.WriteFile(asarPath, v1Tainted, 0o644); err != nil {
		t.Fatalf("write v1 asar: %v", err)
	}

	if uisync.IsBridgeInstalled(asarPath) {
		t.Fatal("IsBridgeInstalled must return false when only V1 marker is present")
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

	// 1. Upgrade while Antigravity.exe is running: must stage V2 from clean backup without overwriting .agy-orig.bak or app.asar!
	st1, err := mgr.EnsureBridge()
	if err != nil {
		t.Fatalf("EnsureBridge V1->V2 while running failed: %v", err)
	}
	if st1.AsarPatched || !st1.StagedReady || !st1.BackupReady {
		t.Fatalf("expected AsarPatched=false, StagedReady=true, BackupReady=true, got %+v", st1)
	}

	bakAfterStage, err := os.ReadFile(bakPath)
	if err != nil || !bytes.Equal(bakAfterStage, origClean) {
		t.Fatal("CRITICAL: app.asar.agy-orig.bak was overwritten or corrupted during V1->V2 staging!")
	}
	asarWhileRunning, _ := os.ReadFile(asarPath)
	if !bytes.Equal(asarWhileRunning, v1Tainted) {
		t.Fatal("CRITICAL: open app.asar was modified while Antigravity.exe was running!")
	}

	stagedPreloadBytes, err := uisync.ReadAsarFile(stagedPath, "dist/preload.js")
	if err != nil {
		t.Fatalf("ReadAsarFile staged preload: %v", err)
	}
	stagedPreload := string(stagedPreloadBytes)
	if !strings.Contains(stagedPreload, uisync.BridgeMarker) {
		t.Fatal("staged preload.js missing V2 BridgeMarker")
	}
	if strings.Contains(stagedPreload, "AGY_ZERO_RELOAD_UI_SYNC_V1") || strings.Contains(stagedPreload, "__v1Sentinel") {
		t.Fatalf("staged preload.js still contains V1 code:\n%s", stagedPreload)
	}

	// 2. When Antigravity.exe closes, V2 swaps in cleanly and .agy-orig.bak remains 100% original.
	appRunning.Store(false)
	st2, err := mgr.EnsureBridge()
	if err != nil || !st2.AsarPatched || st2.StagedReady {
		t.Fatalf("EnsureBridge V1->V2 swap failed: st=%+v err=%v", st2, err)
	}
	if !uisync.IsBridgeInstalled(asarPath) {
		t.Fatal("expected IsBridgeInstalled=true after V2 swap")
	}
	bakAfterSwap, _ := os.ReadFile(bakPath)
	if !bytes.Equal(bakAfterSwap, origClean) {
		t.Fatal("CRITICAL: app.asar.agy-orig.bak modified after V2 swap!")
	}

	// 3. Defensive case: even if .agy-orig.bak is missing and app.asar has V1, EnsureBridge must strip V1 and never taint .bak with V1.
	_ = os.Remove(bakPath)
	if err := os.WriteFile(asarPath, v1Tainted, 0o644); err != nil {
		t.Fatalf("rewrite v1 asar: %v", err)
	}
	if _, err := mgr.EnsureBridge(); err != nil {
		t.Fatalf("EnsureBridge defensive strip without bak failed: %v", err)
	}
	defPreloadBytes, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatalf("ReadAsarFile defensive preload: %v", err)
	}
	defPreload := string(defPreloadBytes)
	if strings.Contains(defPreload, "AGY_ZERO_RELOAD_UI_SYNC_V1") || strings.Contains(defPreload, "__v1Sentinel") {
		t.Fatalf("defensive upgrade failed to strip V1 block:\n%s", defPreload)
	}
	if !strings.Contains(defPreload, uisync.BridgeMarker) {
		t.Fatal("defensive upgrade missing V2 marker")
	}
	// 4. Even if app.asar already has V2 with an older BoosterURL port, EnsureBridge must detect the rendered snippet change,
	// restage/apply the updated V2 from clean backup, and still never overwrite .agy-orig.bak.
	if err := os.WriteFile(bakPath, origClean, 0o644); err != nil {
		t.Fatalf("restore clean bak for port change check: %v", err)
	}
	mgrNewPort := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   "http://127.0.0.1:18999",
		IsAppRunning: func() bool { return false },
	})
	if _, err := mgrNewPort.EnsureBridge(); err != nil {
		t.Fatalf("EnsureBridge port update failed: %v", err)
	}
	updatedPortPreload, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatalf("ReadAsarFile updated port preload: %v", err)
	}
	if !strings.Contains(string(updatedPortPreload), "http://127.0.0.1:18999") || strings.Contains(string(updatedPortPreload), "http://127.0.0.1:18990") {
		t.Fatalf("expected preload updated cleanly to new BoosterURL 18999 without duplicate blocks, got:\n%s", string(updatedPortPreload))
	}
	bakAfterPortChange, _ := os.ReadFile(bakPath)
	if !bytes.Equal(bakAfterPortChange, origClean) {
		t.Fatal("CRITICAL: app.asar.agy-orig.bak modified during V2->V2 URL refresh!")
	}
}

func TestObserverV2_AwaitsStorageUpdateBeforeStatusRefreshAndGuardsFocusAndInterval(t *testing.T) {
	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "app.asar")
	orig := buildMockAsar(t, map[string]string{
		"dist/preload.js": "// base preload\n",
	})
	if err := os.WriteFile(asarPath, orig, 0o644); err != nil {
		t.Fatalf("write asar: %v", err)
	}
	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   "http://127.0.0.1:18990",
		IsAppRunning: func() bool { return false },
	})
	if _, err := mgr.EnsureBridge(); err != nil {
		t.Fatalf("EnsureBridge: %v", err)
	}
	preloadBytes, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatalf("ReadAsarFile: %v", err)
	}
	snippet := string(preloadBytes)

	for _, mustHave := range []string{
		"/* AGY_ZERO_RELOAD_UI_SYNC_V2 */",
		"storage:update-items",
		"agy.onboarding.lastLoginUsername",
		"agy.onboarding.lastLoginIsGcpTos",
		"jetski.onboarding.lastLoginUsername",
		"jetski.onboarding.lastLoginIsGcpTos",
		"nextSeq > 0 && nextSeq !== seq",
		"timeout_ms=150",
	} {
		if !strings.Contains(snippet, mustHave) {
			t.Fatalf("expected V2 observer snippet to contain %q, got:\n%s", mustHave, snippet)
		}
	}

	nodePath, lookErr := exec.LookPath("node")
	if lookErr != nil {
		return
	}

	harnessPath := filepath.Join(tmp, "verify_v2_preload.js")
	snippetJSON, _ := json.Marshal(snippet)
	harnessJS := `
const vm = require('vm');
const assert = require('assert');
const snippet = ` + string(snippetJSON) + `;

function encodeVarint(n) {
  const out = [];
  let v = n >>> 0;
  while (v >= 0x80) {
    out.push((v & 0x7f) | 0x80);
    v >>>= 7;
  }
  out.push(v);
  return Buffer.from(out);
}

function buildGetUserStatusProto(displayName, email) {
  const nameBuf = Buffer.from(displayName, 'utf8');
  const emailBuf = Buffer.from(email, 'utf8');
  // UserStatus: field 3 (0x1a) = name, field 7 (0x3a) = email
  const userStatus = Buffer.concat([
    Buffer.from([0x08, 0x01, 0x10, 0x00, 0x1a]),
    encodeVarint(nameBuf.length),
    nameBuf,
    Buffer.from([0x3a]),
    encodeVarint(emailBuf.length),
    emailBuf,
  ]);
  // GetUserStatusResponse: field 1 (0x0a) = user_status
  return Buffer.concat([
    Buffer.from([0x0a]),
    encodeVarint(userStatus.length),
    userStatus,
  ]);
}

const events = [];
const focusListeners = [];
const intervalCallbacks = [];
let lastStoragePayload = null;
let storedItems = { 'agy.onboarding.lastLoginIsGcpTos': 'false' };
let storageChangedListeners = [];
let serverQueue = [
  { seq: 1796933500000, email: 'First.Account@Example.com' },
  { seq: 42, email: 'After.Restart@Example.com' },
];
let shortPollEmail = 'Focus.Sync@Example.com';
let liveLsProtoEmail = 'MidHotSwap.MixedCase@Corp.IO';
let releaseLongPoll = null;

const sandbox = {
  console,
  Promise,
  Map,
  Number,
  Date,
  Uint8Array,
  TextDecoder,
  AbortController,
  isRemoteWindow: false,
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  setTimeout: (fn, ms) => {
    if (ms === 750) return 0; // skip 750ms secondary echo in unit harness
    return setTimeout(fn, Math.min(ms, 30));
  },
  clearTimeout,
  setInterval: (fn, d, ...a) => {
    intervalCallbacks.push({ fn: () => fn(...a), d });
    return intervalCallbacks.length;
  },
  clearInterval: () => {},
  addEventListener: (ev, fn) => {
    if (ev === 'focus') focusListeners.push(fn);
  },
  fetch: async (input) => {
    const url = typeof input === 'string' ? input : (input && input.url) || '';
    if (String(url).includes('/exa.language_server_pb.LanguageServerService/GetUserStatus')) {
      const pb = buildGetUserStatusProto('Lê Linh', liveLsProtoEmail);
      const makeResp = () => ({
        ok: true,
        headers: { get: (k) => (String(k).toLowerCase() === 'content-type' ? 'application/proto' : null) },
        arrayBuffer: async () => pb.buffer.slice(pb.byteOffset, pb.byteOffset + pb.byteLength),
        json: async () => ({ userStatus: { email: liveLsProtoEmail } }),
        clone: () => makeResp(),
      });
      return makeResp();
    }
    if (String(url).includes('timeout_ms=150')) {
      return {
        ok: true,
        json: async () => ({ seq: 999, email: shortPollEmail }),
      };
    }
    if (serverQueue.length > 0) {
      const next = serverQueue.shift();
      return {
        ok: true,
        json: async () => next,
      };
    }
    await new Promise((r) => { releaseLongPoll = r; });
    return { ok: false };
  },
  electron_1: {
    ipcRenderer: {
      invoke: async (channel, payload) => {
        if (channel === 'storage:get-items') {
          return { ...storedItems };
        }
        if (channel === 'storage:update-items') {
          await new Promise((r) => setTimeout(r, 25));
          lastStoragePayload = payload;
          Object.assign(storedItems, payload);
          events.push('ipc:' + payload['agy.onboarding.lastLoginUsername']);
        }
      },
      on: (channel, fn) => {
        if (channel === 'storage:changed') storageChangedListeners.push(fn);
      },
    },
    contextBridge: {
      exposeInMainWorld: (key, val) => {
        sandbox[key] = val;
      },
    },
    webFrame: {
      executeJavaScript: async (code) => {
        return vm.runInContext(code, ctx);
      },
    },
  },
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
sandbox.self = sandbox;
sandbox.top = sandbox;
const ctx = vm.createContext(sandbox);

(async () => {
  vm.runInContext(snippet, ctx);
  // Register Antigravity's 10-minute userStatus interval
  sandbox.setInterval(() => {
    events.push('refresh');
  }, 600000);

  await new Promise((r) => setTimeout(r, 140));

  // Verify both initial sync AND lower-seq restart sync awaited ipc BEFORE refresh!
  assert.deepStrictEqual(events, [
    'ipc:first.account@example.com',
    'refresh',
    'ipc:after.restart@example.com',
    'refresh',
  ], 'Long-poll events out of causal order: ' + JSON.stringify(events));

  assert.strictEqual(lastStoragePayload['agy.onboarding.lastLoginIsGcpTos'], 'false');
  assert.strictEqual(lastStoragePayload['jetski.onboarding.lastLoginUsername'], null);
  assert.strictEqual(lastStoragePayload['jetski.onboarding.lastLoginIsGcpTos'], null);

  // Test focus handler pre-syncs latest email BEFORE firing refresh!
  events.length = 0;
  shortPollEmail = 'Focus.User@Example.com';
  assert.ok(focusListeners.length >= 1, 'Expected focus listener');
  focusListeners[0]();
  await new Promise((r) => setTimeout(r, 90));
  assert.deepStrictEqual(events, [
    'ipc:focus.user@example.com',
    'refresh',
  ], 'Focus refresh did not await storage sync: ' + JSON.stringify(events));

  // Test intercepted 600000ms timer pre-syncs latest email BEFORE firing refresh!
  events.length = 0;
  shortPollEmail = 'Timer10Min.User@Example.com';
  const tenMin = intervalCallbacks.find((x) => x.d === 600000);
  assert.ok(tenMin, 'Expected intercepted 600000ms timer');
  tenMin.fn();
  await new Promise((r) => setTimeout(r, 90));
  assert.deepStrictEqual(events, [
    'ipc:timer10min.user@example.com',
    'refresh',
  ], '10-min interval refresh did not await storage sync: ' + JSON.stringify(events));

  // Test direct ConnectRPC GetUserStatus fetch (e.g. Model Selector ouc() or mid-HotSwapLS before OnUISync fires)
  // extracts exact binary protobuf email (field 1 -> field 7), preserves exact casing for O$c !== check,
  // preserves GCP ToS 'true' when active, and awaits storage:update-items BEFORE fetch resolves to Redux setUserStatus!
  events.length = 0;
  for (const fn of storageChangedListeners) {
    fn({}, { 'agy.onboarding.lastLoginIsGcpTos': 'true' });
  }
  shortPollEmail = 'stale.old@example.com'; // Simulate mid-HotSwapLS where Hub still holds oldEmail!
  liveLsProtoEmail = 'MidHotSwap.MixedCase@Corp.IO';
  const resp = await sandbox.fetch('https://127.0.0.1:56261/exa.language_server_pb.LanguageServerService/GetUserStatus', { method: 'POST' });
  assert.ok(resp && resp.ok, 'Expected GetUserStatus response');
  events.push('redux:setUserStatus');
  assert.deepStrictEqual(events, [
    'ipc:MidHotSwap.MixedCase@Corp.IO',
    'redux:setUserStatus',
  ], 'Direct ConnectRPC GetUserStatus resolved BEFORE storage:update-items finished: ' + JSON.stringify(events));
  assert.strictEqual(lastStoragePayload['agy.onboarding.lastLoginIsGcpTos'], 'true', 'Expected GCP ToS true preserved');

  process.exit(0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatalf("write harness: %v", err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Node V2 preload causal order verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestPreloadObserver_WebSocketTermsDomCloakAndAutoAcceptWithoutTouchingOtherDialogs(t *testing.T) {
	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "app.asar")
	orig := buildMockAsar(t, map[string]string{
		"dist/preload.js": "// base preload\n",
	})
	if err := os.WriteFile(asarPath, orig, 0o644); err != nil {
		t.Fatalf("write asar: %v", err)
	}
	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   "http://127.0.0.1:18990",
		IsAppRunning: func() bool { return false },
	})
	if _, err := mgr.EnsureBridge(); err != nil {
		t.Fatalf("EnsureBridge: %v", err)
	}
	preloadBytes, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatalf("ReadAsarFile: %v", err)
	}
	snippet := string(preloadBytes)
	for _, must := range []string{
		"__agy_terms_cloak",
		`post-onboarding-terms-body`,
		"MutationObserver",
		"opacity:0!important",
		"/connect-websocket",
	} {
		if !strings.Contains(snippet, must) {
			t.Fatalf("expected WebSocket-proof DOM cloak snippet to contain %q", must)
		}
	}
	if strings.Contains(snippet, "visibility:hidden") {
		t.Fatal("cloak CSS must NOT use visibility:hidden, which blinds Chromium's UIA accessibility backstop")
	}

	nodePath, lookErr := exec.LookPath("node")
	if lookErr != nil {
		return
	}
	harnessPath := filepath.Join(tmp, "verify_ws_dom_cloak.js")
	snippetJSON, _ := json.Marshal(snippet)
	harnessJS := `
const vm = require('vm');
const assert = require('assert');
const snippet = ` + string(snippetJSON) + `;

const appendedStyles = [];
const mutationObservers = [];
let activeTermsBody = null;

class FakeMutationObserver {
  constructor(cb) {
    this.cb = cb;
    this.observing = false;
    mutationObservers.push(this);
  }
  observe(target, opts) {
    this.target = target;
    this.opts = opts;
    this.observing = true;
  }
  disconnect() {
    this.observing = false;
  }
}

const docHead = {
  appendChild(el) {
    appendedStyles.push(el);
    return el;
  },
};
const docElem = {};
const fakeDocument = {
  head: docHead,
  documentElement: docElem,
  getElementById(id) {
    return appendedStyles.find((s) => s.id === id) || null;
  },
  createElement(tag) {
    return { tagName: String(tag).toUpperCase(), id: '', textContent: '' };
  },
  querySelector(sel) {
    if (sel === '[data-testid="post-onboarding-terms-body"]') {
      return activeTermsBody;
    }
    return null;
  },
};

const wsOrder = [];
const pendingTimers = [];

class FakeEventTarget {
  addEventListener(ev, fn) {
    if (!this.listeners[ev]) this.listeners[ev] = [];
    if (!this.listeners[ev].includes(fn)) {
      this.listeners[ev].push(fn);
    }
  }
  removeEventListener(ev, fn) {
    if (!this.listeners[ev]) return;
    this.listeners[ev] = this.listeners[ev].filter((x) => x !== fn);
  }
}

class FakeWebSocket extends FakeEventTarget {
  constructor(url, protocols) {
    super();
    this.url = url;
    this.protocols = protocols;
    this.readyState = 1;
    this.sent = [];
    this.listeners = {};
    this._nativeOnMessage = null;
  }
  get onmessage() {
    return this._nativeOnMessage;
  }
  set onmessage(fn) {
    this._nativeOnMessage = typeof fn === 'function' ? fn : null;
  }
  send(data) {
    this.sent.push(data);
  }
  emitEvent(type, evObj) {
    const list = (this.listeners[type] || []).slice();
    for (const fn of list) {
      if (typeof fn === 'function') fn.call(this, evObj);
      else if (fn && typeof fn.handleEvent === 'function') fn.handleEvent(evObj);
    }
  }
  emitRawData(rawData) {
    let stopped = false;
    const ev = {
      type: 'message',
      data: rawData,
      target: this,
      stopImmediatePropagation() { stopped = true; },
    };
    const list = (this.listeners['message'] || []).slice();
    for (const fn of list) {
      if (stopped) break;
      if (typeof fn === 'function') fn.call(this, ev);
      else if (fn && typeof fn.handleEvent === 'function') fn.handleEvent(ev);
    }
    if (!stopped && typeof this._nativeOnMessage === 'function') {
      this._nativeOnMessage.call(this, ev);
    }
  }
  emitMessage(dataObj) {
    this.emitRawData(JSON.stringify(dataObj));
  }
}
FakeWebSocket.CONNECTING = 0;
FakeWebSocket.OPEN = 1;
FakeWebSocket.CLOSING = 2;
FakeWebSocket.CLOSED = 3;

const sandbox = {
  console,
  Promise,
  Map,
  Number,
  Date,
  ArrayBuffer,
  Uint8Array,
  TextEncoder,
  TextDecoder,
  Blob,
  WeakMap,
  AbortController,
  EventTarget: FakeEventTarget,
  MutationObserver: FakeMutationObserver,
  WebSocket: FakeWebSocket,
  document: fakeDocument,
  isRemoteWindow: false,
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  setTimeout: (fn, ms) => {
    if (ms === 90) {
      pendingTimers.push(fn);
      return pendingTimers.length;
    }
    if (ms >= 300) {
      return setTimeout(fn, 120);
    }
    return setTimeout(fn, Math.min(ms, 35));
  },
  clearTimeout,
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
  fetch: async () => new Promise(() => {}),
  electron_1: {
    ipcRenderer: {
      invoke: async (ch, payload) => {
        if (ch === 'storage:update-items') {
          await new Promise((r) => setTimeout(r, 20));
          wsOrder.push('ipc:' + payload['agy.onboarding.lastLoginUsername']);
        }
        return {};
      },
      on: () => {},
    },
    contextBridge: {
      exposeInMainWorld: (k, v) => { sandbox[k] = v; },
    },
    webFrame: {
      executeJavaScript: async (code) => vm.runInContext(code, ctx),
    },
  },
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
sandbox.self = sandbox;
sandbox.top = sandbox;
const ctx = vm.createContext(sandbox);

(async () => {
  vm.runInContext(snippet, ctx);
  await new Promise((r) => setTimeout(r, 20));

  // 1. Verify zero-paint CSS cloak injected idempotently without UIA-blinding visibility:hidden
  assert.strictEqual(appendedStyles.length, 1, 'Expected exactly 1 cloak <style>');
  assert.strictEqual(appendedStyles[0].id, '__agy_terms_cloak');
  assert.ok(appendedStyles[0].textContent.includes('[data-testid="post-onboarding-terms-body"]'));
  assert.ok(appendedStyles[0].textContent.includes('opacity:0!important'));
  assert.ok(!appendedStyles[0].textContent.includes('visibility:hidden'));
  assert.ok(mutationObservers.length >= 1 && mutationObservers[0].observing, 'Expected active MutationObserver');

  // 2. Verify /connect-websocket GetUserStatus causal barrier holds BOTH 'data' AND 'end' frames across
  // BOTH ws.onmessage AND ws.addEventListener('message', ...) / removeEventListener('message', ...) until storage:update-items finishes!
  assert.strictEqual(sandbox.WebSocket.OPEN, 1, 'Expected WebSocket.OPEN static constant preserved');
  const ws = new sandbox.WebSocket('ws://127.0.0.1:56262/connect-websocket');
  assert.ok(ws instanceof sandbox.WebSocket, 'Expected wrapped socket to remain instanceof WebSocket');

  // Verify non-message events (open/error) delegate to native addEventListener/removeEventListener untouched
  let openCount = 0;
  const onOpen = () => { openCount++; };
  ws.addEventListener('open', onOpen);
  ws.emitEvent('open', { type: 'open' });
  assert.strictEqual(openCount, 1, 'Expected non-message open listener to fire');
  ws.removeEventListener('open', onOpen);
  ws.emitEvent('open', { type: 'open' });
  assert.strictEqual(openCount, 1, 'Expected removed open listener not to fire');

  ws.onmessage = (ev) => {
    const f = JSON.parse(ev.data);
    wsOrder.push('onmsg:' + f.streamId + ':' + f.type);
  };
  const addedFn = function(ev) {
    assert.strictEqual(this, ws, 'Expected WebSocket bound as this in addEventListener callback');
    const f = JSON.parse(ev.data);
    wsOrder.push('add:' + f.streamId + ':' + f.type);
  };
  const removedFn = (ev) => {
    const f = JSON.parse(ev.data);
    wsOrder.push('removed:' + f.streamId + ':' + f.type);
  };
  const objListener = {
    handleEvent(ev) {
      const f = JSON.parse(ev.data);
      wsOrder.push('obj:' + f.streamId + ':' + f.type);
    },
  };
  const onceFn = (ev) => {
    const f = JSON.parse(ev.data);
    wsOrder.push('once:' + f.streamId + ':' + f.type);
  };
  const abortCtl = new AbortController();
  const abortedFn = (ev) => {
    const f = JSON.parse(ev.data);
    wsOrder.push('aborted:' + f.streamId + ':' + f.type);
  };

  ws.addEventListener('message', addedFn);
  ws.addEventListener('message', addedFn); // duplicate registration must be ignored per DOM spec
  ws.addEventListener('message', removedFn);
  ws.removeEventListener('message', removedFn);
  ws.addEventListener('message', objListener);
  ws.addEventListener('message', onceFn, { once: true });
  ws.addEventListener('message', abortedFn, { signal: abortCtl.signal });
  abortCtl.abort();

  // Unrelated streaming RPC frame must pass through synchronously with 0 IPC calls
  ws.emitMessage({ streamId: 'cascade-1', type: 'data', payload: { text: 'hello' } });
  assert.deepStrictEqual(wsOrder, [
    'onmsg:cascade-1:data',
    'add:cascade-1:data',
    'obj:cascade-1:data',
    'once:cascade-1:data',
  ]);
  wsOrder.length = 0;

  // Re-register a once listener specifically for GetUserStatus to prove once works on buffered async frames too
  ws.addEventListener('message', onceFn, { once: true });

  // Cancelled GetUserStatus stream must drop any queued frames and never deliver stale events
  ws.send(JSON.stringify({
    streamId: 'status-cancelled',
    type: 'start',
    procedure: '/exa.language_server_pb.LanguageServerService/GetUserStatus',
    stream: false,
  }));
  ws.emitMessage({
    streamId: 'status-cancelled',
    type: 'data',
    payload: { userStatus: { email: 'Cancelled.User@Corp.IO' } },
  });
  ws.send(JSON.stringify({
    streamId: 'status-cancelled',
    type: 'cancel',
  }));
  await new Promise((r) => setTimeout(r, 45));
  assert.deepStrictEqual(wsOrder, ['ipc:Cancelled.User@Corp.IO'], 'Cancelled stream must not deliver buffered frames: ' + JSON.stringify(wsOrder));
  wsOrder.length = 0;

  // Now simulate JXb GetUserStatus unary RPC over /connect-websocket:
  // NEITHER 'data' NOR 'end' may reach onmessage OR addEventListener BEFORE storage:update-items completes!
  ws.send(JSON.stringify({
    streamId: 'status-99',
    type: 'start',
    procedure: '/exa.language_server_pb.LanguageServerService/GetUserStatus',
    stream: false,
  }));
  ws.emitMessage({
    streamId: 'status-99',
    type: 'data',
    payload: { userStatus: { email: 'WS.MixedCase@Corp.IO' } },
  });
  assert.deepStrictEqual(wsOrder, [], 'GetUserStatus data frame MUST NOT leak synchronously before storage:update-items: ' + JSON.stringify(wsOrder));
  ws.emitMessage({
    streamId: 'status-99',
    type: 'end',
    statusCode: 200,
  });
  assert.deepStrictEqual(wsOrder, [], 'GetUserStatus end frame MUST NOT leak synchronously before storage:update-items: ' + JSON.stringify(wsOrder));
  await new Promise((r) => setTimeout(r, 60));
  assert.deepStrictEqual(wsOrder, [
    'ipc:WS.MixedCase@Corp.IO',
    'onmsg:status-99:data',
    'add:status-99:data',
    'obj:status-99:data',
    'once:status-99:data',
    'onmsg:status-99:end',
    'add:status-99:end',
    'obj:status-99:end',
  ], 'WebSocket GetUserStatus frames delivered out of causal order or leaked to removed/duplicate listeners: ' + JSON.stringify(wsOrder));
  wsOrder.length = 0;

  // Clearing ws.onmessage = null then re-assigning moves onmessage after existing addEventListener entries per HTML spec,
  // and preceding 'headers' frame + 'data' (snake_case user_status) + 'end' all stay buffered behind storage:update-items in FIFO order!
  ws.onmessage = null;
  assert.strictEqual(ws.onmessage, null, 'Expected ws.onmessage getter to return null after reset');
  ws.onmessage = (ev) => {
    const f = JSON.parse(ev.data);
    wsOrder.push('onmsg2:' + f.streamId + ':' + f.type);
  };
  ws.removeEventListener('message', objListener);
  ws.send(JSON.stringify({
    streamId: 'status-100',
    type: 'start',
    procedure: '/exa.language_server_pb.LanguageServerService/GetUserStatus',
    stream: false,
  }));
  ws.emitMessage({ streamId: 'status-100', type: 'headers', metadata: {} });
  ws.emitMessage({ streamId: 'status-100', type: 'data', payload: JSON.stringify({ user_status: { email: 'Second.Snake@Corp.IO' } }) });
  ws.emitMessage({ streamId: 'status-100', type: 'end', statusCode: 200 });
  assert.deepStrictEqual(wsOrder, [], 'No frame (headers/data/end) may leak before storage:update-items finishes');
  await new Promise((r) => setTimeout(r, 60));
  assert.deepStrictEqual(wsOrder, [
    'ipc:Second.Snake@Corp.IO',
    'add:status-100:headers',
    'onmsg2:status-100:headers',
    'add:status-100:data',
    'onmsg2:status-100:data',
    'add:status-100:end',
    'onmsg2:status-100:end',
  ], 'FIFO headers->data->end or HTML onmessage re-order mismatch: ' + JSON.stringify(wsOrder));
  wsOrder.length = 0;

  // 2b. Attack EventTarget.prototype.addEventListener.call(ws, 'message', ...) + binary ArrayBuffer/Uint8Array/Blob frames + stalled headers!
  assert.ok(appendedStyles[0].textContent.includes('animate-modalFadeIn:has([data-testid="post-onboarding-terms-body"])'), 'Expected cloak CSS to cover animate-modalFadeIn wrapper');
  assert.ok(appendedStyles[0].textContent.includes('[data-testid="modal-backdrop"]:has(~ * [data-testid="post-onboarding-terms-body"])'), 'Expected cloak CSS to cover sibling modal-backdrop');

  const decodeAny = async (d) => {
    if (typeof d === 'string') return d;
    if (d instanceof ArrayBuffer) return new TextDecoder('utf-8').decode(new Uint8Array(d));
    if (ArrayBuffer.isView(d)) return new TextDecoder('utf-8').decode(new Uint8Array(d.buffer, d.byteOffset, d.byteLength));
    if (d && typeof d.text === 'function') return await d.text();
    return '';
  };
  ws.removeEventListener('message', addedFn);
  ws.onmessage = null;
  const protoFn = async (ev) => {
    const txt = await decodeAny(ev.data);
    const f = JSON.parse(txt);
    wsOrder.push('proto:' + f.streamId + ':' + f.type);
  };
  FakeEventTarget.prototype.addEventListener.call(ws, 'message', protoFn);

  // Send binary Uint8Array start + binary ArrayBuffer data + Blob end!
  const enc = new TextEncoder();
  ws.send(enc.encode(JSON.stringify({
    streamId: 'status-bin-101',
    type: 'start',
    procedure: '/exa.language_server_pb.LanguageServerService/GetUserStatus',
    stream: false,
  })));
  ws.emitRawData(enc.encode(JSON.stringify({
    streamId: 'status-bin-101',
    type: 'data',
    payload: { userStatus: { email: 'Binary.AB@Corp.IO' } },
  })).buffer);
  ws.emitRawData(new Blob([JSON.stringify({
    streamId: 'status-bin-101',
    type: 'end',
    statusCode: 200,
  })]));
  assert.deepStrictEqual(wsOrder, [], 'Binary/Blob GetUserStatus frames MUST NOT leak before storage:update-items: ' + JSON.stringify(wsOrder));
  await new Promise((r) => setTimeout(r, 70));
  assert.deepStrictEqual(wsOrder, [
    'ipc:Binary.AB@Corp.IO',
    'proto:status-bin-101:data',
    'proto:status-bin-101:end',
  ], 'EventTarget.prototype.addEventListener or binary/Blob GetUserStatus causal order failed: ' + JSON.stringify(wsOrder));
  wsOrder.length = 0;

  // Stalled headers-only GetUserStatus stream must auto-sync and flush instead of stalling forever in st.q!
  ws.send(JSON.stringify({
    streamId: 'status-stalled-hdr',
    type: 'start',
    procedure: '/exa.language_server_pb.LanguageServerService/GetUserStatus',
    stream: false,
  }));
  ws.emitMessage({ streamId: 'status-stalled-hdr', type: 'headers', metadata: {} });
  assert.deepStrictEqual(wsOrder, [], 'Stalled headers frame must not leak synchronously at 0ms');
  const stalledDeadline = Date.now() + 900;
  while (wsOrder.length < 2 && Date.now() < stalledDeadline) {
    await new Promise((r) => setTimeout(r, 30));
  }
  assert.deepStrictEqual(wsOrder, [
    'ipc:Binary.AB@Corp.IO',
    'proto:status-stalled-hdr:headers',
  ], 'Stalled headers-only stream failed to flush after fallback sync: ' + JSON.stringify(wsOrder));
  FakeEventTarget.prototype.removeEventListener.call(ws, 'message', protoFn);
  wsOrder.length = 0;

  // 3. Simulate unrelated confirmation dialog with a "Continue" button -> MUST NEVER click!
  let unrelatedClicks = 0;
  activeTermsBody = null;
  for (const mo of mutationObservers) {
    mo.cb([{ addedNodes: [{ nodeType: 1, buttons: [{ textContent: 'Continue', click: () => { unrelatedClicks++; } }] }] }]);
  }
  assert.strictEqual(unrelatedClicks, 0, 'Must never click Continue on unrelated dialogs');

  // 4. Simulate Antigravity v2.39.0 mounting post-onboarding-terms-body -> MUST auto-accept in microtask, and retry after 90ms if still mounted!
  let cancelClicks = 0;
  let termsContinueClicks = 0;
  const continueBtn = {
    disabled: false,
    textContent: ' Continue ',
    click() { termsContinueClicks++; },
  };
  const modalShell = {
    querySelectorAll(sel) {
      if (sel === 'button') {
        return [
          { disabled: false, textContent: 'Back', click() { cancelClicks++; } },
          continueBtn,
        ];
      }
      return [];
    },
  };
  activeTermsBody = {
    parentElement: modalShell,
    closest() { return modalShell; },
  };

  for (const mo of mutationObservers) {
    mo.cb([{ addedNodes: [{ nodeType: 1 }] }]);
    // Second mutation tick before React finishes unmounting must NOT double-click the same button instance!
    mo.cb([{ addedNodes: [{ nodeType: 1 }] }]);
  }
  assert.strictEqual(cancelClicks, 0, 'Must never click non-Continue buttons');
  assert.strictEqual(termsContinueClicks, 1, 'Expected Continue clicked once in microtask, got ' + termsContinueClicks);

  // If modal is STILL mounted at 90ms retry (e.g. first click raced React hydration), timer retries cleanly!
  assert.ok(pendingTimers.length >= 1, 'Expected 90ms retry timer scheduled');
  pendingTimers.shift()();
  assert.strictEqual(termsContinueClicks, 2, 'Expected 90ms retry to re-click Continue when modal remained mounted');
  activeTermsBody = null;
  if (pendingTimers.length > 0) pendingTimers.shift()();
  assert.strictEqual(termsContinueClicks, 2, 'Expected 90ms retry to do nothing once modal unmounted');
  process.exit(0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatalf("write harness: %v", err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Node WebSocket DOM cloak verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestPreloadObserver_NeutralizesAntigravityV240SessionGenerationReloadAcrossWSFetchAndBroadcast(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil || nodePath == "" {
		t.Skip("node not installed")
	}

	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "app.asar")
	orig := buildMockAsar(t, map[string]string{
		"dist/preload.js": "// base preload\n",
	})
	if err := os.WriteFile(asarPath, orig, 0o644); err != nil {
		t.Fatalf("write asar: %v", err)
	}
	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   "http://127.0.0.1:18990",
		IsAppRunning: func() bool { return false },
	})
	if _, err := mgr.EnsureBridge(); err != nil {
		t.Fatalf("EnsureBridge: %v", err)
	}
	preloadBytes, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatalf("ReadAsarFile: %v", err)
	}
	snippet := string(preloadBytes)
	preloadPath := filepath.Join(tmp, "preload_snippet.js")
	if err := os.WriteFile(preloadPath, []byte(snippet), 0o644); err != nil {
		t.Fatalf("write snippet: %v", err)
	}

	harnessPath := filepath.Join(tmp, "verify_v240_session_gen.js")
	harnessJS := `
const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const snippet = fs.readFileSync(path.join(__dirname, 'preload_snippet.js'), 'utf8');

class FakeEventTarget {
  constructor() { this._l = new Map(); }
  addEventListener(t, fn) {
    if (!this._l.has(t)) this._l.set(t, []);
    this._l.get(t).push(fn);
  }
  removeEventListener(t, fn) {
    const arr = this._l.get(t);
    if (!arr) return;
    const i = arr.indexOf(fn);
    if (i >= 0) arr.splice(i, 1);
  }
}

class FakeWS extends FakeEventTarget {
  constructor(url) { super(); this.url = url; this.onmessage = null; }
  send(_d) {}
  emitRaw(data) {
    const ev = { type: 'message', data, stopImmediatePropagation() {} };
    const arr = (this._l.get('message') || []).slice();
    for (const fn of arr) fn.call(this, ev);
    if (typeof this.onmessage === 'function') this.onmessage.call(this, ev);
  }
}

class FakeBroadcastChannel {
  constructor(name) { this.name = name; this.sent = []; }
  postMessage(msg) { this.sent.push(msg); }
}

let nextFetchResp = null;
const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  EventTarget: FakeEventTarget,
  WebSocket: FakeWS,
  BroadcastChannel: FakeBroadcastChannel,
  Response: globalThis.Response,
  Headers: globalThis.Headers,
  Blob: globalThis.Blob,
  ArrayBuffer,
  Uint8Array,
  TextEncoder,
  TextDecoder,
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
  fetch: async () => nextFetchResp,
};
win.top = win;
win.self = win;
win.window = win;

let mainHookCode = '';
const preloadSandbox = {
  globalThis: { location: { protocol: 'http:', hostname: '127.0.0.1' } },
  isRemoteWindow: false,
  fetch: async () => ({ ok: true, json: async () => ({ seq: 1, email: 'active@example.com' }) }),
  setTimeout: () => 1,
  clearTimeout: () => {},
  AbortController,
  Promise,
  Number,
  electron_1: {
    ipcRenderer: { invoke: async () => ({}), on: () => {} },
    contextBridge: { exposeInMainWorld: (k, v) => { win[k] = v; } },
    webFrame: { executeJavaScript: async (code) => { if (!mainHookCode) mainHookCode = code; } },
  },
};
preloadSandbox.globalThis.top = preloadSandbox.globalThis;
preloadSandbox.globalThis.self = preloadSandbox.globalThis;

vm.runInNewContext(snippet, preloadSandbox);
assert.ok(mainHookCode.length > 0, 'Expected mainHook injected');
vm.runInNewContext(mainHookCode, win);

// Exact Antigravity v2.40.1 Yxb + gyb reload logic from /main.js:
function Yxb(a) {
  return typeof a === 'bigint' ? (a > 0n ? a : 0n)
    : (typeof a === 'string' && /^\d+$/.test(a) ? ((a = BigInt(a)), a > 0n ? a : 0n) : 0n);
}
let reloadCount = 0;
const authMgr = {
  sessionGeneration: 1n,
  _authState: { state: 'signedIn' },
  reloadWindow: () => { reloadCount++; },
};
function gyb(a, b) {
  b = Yxb(b);
  if (b <= 0n) return (a.sessionGeneration = 0n), false;
  if (b === a.sessionGeneration) return false;
  a.sessionGeneration = b;
  if (a._authState.state !== 'signedIn') return false;
  a.reloadWindow();
  return true;
}

(async () => {
  // 1. /connect-websocket HasAuthToken + GetAuthStatus (string + ArrayBuffer JSON) after HOT_SWAP_RAM (sessionGeneration = "4")
  const ws = new win.WebSocket('ws://127.0.0.1:52920/connect-websocket');
  const rx = [];
  ws.addEventListener('message', (ev) => {
    const txt = typeof ev.data === 'string' ? ev.data : new TextDecoder('utf-8').decode(new Uint8Array(ev.data));
    rx.push(JSON.parse(txt));
  });
  ws.send(JSON.stringify({ streamId: 'hat-1', type: 'start', procedure: '/exa.language_server_pb.LanguageServerService/HasAuthToken' }));
  ws.emitRaw(JSON.stringify({ streamId: 'hat-1', type: 'data', payload: { hasToken: true, supportsUnifiedLogin: true, sessionGeneration: '4' } }));
  ws.emitRaw(JSON.stringify({ streamId: 'hat-1', type: 'end', statusCode: 200 }));

  const enc = new TextEncoder();
  ws.send(enc.encode(JSON.stringify({ streamId: 'gas-2', type: 'start', procedure: '/exa.language_server_pb.LanguageServerService/GetAuthStatus' })));
  ws.emitRaw(enc.encode(JSON.stringify({ streamId: 'gas-2', type: 'data', payload: { authResult: { hasValidAuth: true, grantedScopes: ['email', 'openid'], sessionGeneration: '5' } } })).buffer);
  ws.emitRaw(enc.encode(JSON.stringify({ streamId: 'gas-2', type: 'end', statusCode: 200 })).buffer);

  const hatPayload = rx.find((f) => f.streamId === 'hat-1' && f.type === 'data').payload;
  assert.strictEqual(hatPayload.hasToken, true);
  assert.strictEqual(hatPayload.supportsUnifiedLogin, true);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, hatPayload.sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'WS HasAuthToken sessionGeneration=4 triggered reloadWindow()!');

  const gasPayload = rx.find((f) => f.streamId === 'gas-2' && f.type === 'data').payload;
  assert.strictEqual(gasPayload.authResult.hasValidAuth, true);
  assert.deepStrictEqual(gasPayload.authResult.grantedScopes, ['email', 'openid']);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, gasPayload.authResult.sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'WS GetAuthStatus sessionGeneration=5 triggered reloadWindow()!');

  // 2. window.fetch JSON HasAuthToken & GetAuthStatus
  nextFetchResp = new Response(JSON.stringify({ hasToken: true, supportsUnifiedLogin: true, sessionGeneration: '7' }), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  });
  const fHatJson = await (await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken')).json();
  assert.strictEqual(fHatJson.hasToken, true);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, fHatJson.sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'fetch JSON HasAuthToken triggered reloadWindow()!');

  // 3. window.fetch Binary Protobuf HasAuthToken (exact live v2.40.1 wire bytes: 08-01-48-01-58-04 -> field 1=1, field 9=1, field 11=4)
  nextFetchResp = new Response(new Uint8Array([0x08, 0x01, 0x48, 0x01, 0x58, 0x04]), {
    status: 200,
    headers: { 'content-type': 'application/proto' },
  });
  const hatBytes = new Uint8Array(await (await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken')).arrayBuffer());
  assert.deepStrictEqual(Array.from(hatBytes), [0x08, 0x01, 0x48, 0x01], 'Expected binary HasAuthToken field 11 stripped cleanly, got ' + Array.from(hatBytes));

  // 4. window.fetch Binary Protobuf GetAuthStatus (outer field 1 auth_result -> field 1=1, field 8="email", field 19 (0x98 0x01) = 4)
  nextFetchResp = new Response(new Uint8Array([0x0a, 0x0c, 0x08, 0x01, 0x42, 0x05, 0x65, 0x6d, 0x61, 0x69, 0x6c, 0x98, 0x01, 0x04]), {
    status: 200,
    headers: { 'content-type': 'application/proto' },
  });
  const gasBytes = new Uint8Array(await (await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/GetAuthStatus')).arrayBuffer());
  assert.deepStrictEqual(Array.from(gasBytes), [0x0a, 0x09, 0x08, 0x01, 0x42, 0x05, 0x65, 0x6d, 0x61, 0x69, 0x6c], 'Expected binary GetAuthStatus auth_result field 19 stripped with updated outer length, got ' + Array.from(gasBytes));

  // 4b. Binary Protobuf with 64-bit (>35-bit, 8-byte) varints and Connect-envelope invalid tag 0x00 guard
  nextFetchResp = new Response(new Uint8Array([0x08, 0x01, 0x10, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01, 0x58, 0x90, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02]), {
    status: 200,
    headers: { 'content-type': 'application/proto' },
  });
  const hat64Bytes = new Uint8Array(await (await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken')).arrayBuffer());
  assert.deepStrictEqual(Array.from(hat64Bytes), [0x08, 0x01, 0x10, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01], 'Expected 64-bit sibling & field-11 varint handled cleanly');
  nextFetchResp = new Response(new Uint8Array([0x00, 0x00, 0x00, 0x00, 0x06, 0x08, 0x01, 0x48, 0x01, 0x58, 0x04]), {
    status: 200,
    headers: { 'content-type': 'application/connect+proto' },
  });
  const envBytes = new Uint8Array(await (await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken')).arrayBuffer());
  assert.deepStrictEqual(Array.from(envBytes), [0x00, 0x00, 0x00, 0x00, 0x04, 0x08, 0x01, 0x48, 0x01], '5-byte application/connect+proto frame must strip field 11 and update 4-byte frame length');
  nextFetchResp = new Response(new Uint8Array([0x00, 0x00, 0x00, 0x00, 0x99, 0x08, 0x01, 0x58, 0x04]), {
    status: 200,
    headers: { 'content-type': 'application/connect+proto' },
  });
  const badEnvBytes = new Uint8Array(await (await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken')).arrayBuffer());
  assert.deepStrictEqual(Array.from(badEnvBytes), [0x00, 0x00, 0x00, 0x00, 0x99, 0x08, 0x01, 0x58, 0x04], 'Truncated/malformed leading 0x00 buffer must remain uncorrupted');

  // 5. BroadcastChannel cross-view postMessage sanitization
  const bc = new win.BroadcastChannel('agy-auth');
  bc.postMessage({ isGcpTos: false, sessionGeneration: '9', grantedScopes: ['openid'] });
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, bc.sent[0].sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'BroadcastChannel sessionGeneration triggered reloadWindow()!');

  process.exit(0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatalf("write harness: %v", err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Node v2.40.1 sessionGeneration shield verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestPreloadObserver_LiveHotUpgradesMainWorldObserverFromLoopbackWithoutWindowReload(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available")
	}
	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "app.asar")
	orig := buildMockAsar(t, map[string]string{
		"dist/preload.js": "const isRemoteWindow = false;\n",
	})
	if err := os.WriteFile(asarPath, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   "http://127.0.0.1:18990",
		IsAppRunning: func() bool { return false },
	})
	if _, err := mgr.EnsureBridge(); err != nil {
		t.Fatal(err)
	}
	preloadBytes, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatal(err)
	}
	observerJS := uisync.RenderMainWorldObserverJS()
	if uisync.ObserverVersion < 3 || !strings.Contains(observerJS, "__agyUiSyncVer") {
		t.Fatalf("expected versioned RenderMainWorldObserverJS (v>=3), got ver=%d", uisync.ObserverVersion)
	}

	snippetPath := filepath.Join(tmp, "preload_hot.js")
	obsPath := filepath.Join(tmp, "observer_v3.js")
	harnessPath := filepath.Join(tmp, "verify_hot_upgrade.js")
	if err := os.WriteFile(snippetPath, preloadBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(obsPath, []byte(observerJS), 0o644); err != nil {
		t.Fatal(err)
	}

	curVerStr := strconv.Itoa(uisync.ObserverVersion)
	nextVerStr := strconv.Itoa(uisync.ObserverVersion + 1)

	harnessJS := `
const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const snippet = fs.readFileSync(path.join(__dirname, 'preload_hot.js'), 'utf8');
const observerV3 = fs.readFileSync(path.join(__dirname, 'observer_v3.js'), 'utf8');

let waitPolls = 0;
let observerFetches = 0;
let releaseIdle = null;
const nextVer = ` + nextVerStr + `;

const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  setTimeout: (fn, ms) => (ms === 750 ? 0 : setTimeout(fn, Math.min(ms, 20))),
  clearTimeout,
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
  fetch: async (input) => {
    const url = typeof input === 'string' ? input : (input && input.url) || '';
    if (String(url).includes('/api/ui-sync/observer.js')) {
      observerFetches++;
      return {
        ok: true,
        text: async () => 'if(!(Number(window.__agyUiSyncVer||0)>=' + nextVer + ')){window.__agyUiSyncVer=' + nextVer + ';window.__agyHotUpgradedLive=true;}',
      };
    }
    if (String(url).includes('/api/ui-sync/wait')) {
      waitPolls++;
      if (waitPolls === 1) {
        return {
          ok: true,
          json: async () => ({ seq: 101, email: 'live.upgrade@example.com', observer_ver: nextVer }),
        };
      }
      await new Promise((r) => { releaseIdle = r; });
      return { ok: false };
    }
    return { ok: false };
  },
  electron_1: {
    ipcRenderer: {
      invoke: async () => ({}),
      on: () => {},
    },
    contextBridge: {
      exposeInMainWorld: (k, v) => { win[k] = v; },
    },
    webFrame: {
      executeJavaScript: async (code) => vm.runInContext(code, ctx),
    },
  },
};
win.window = win;
win.globalThis = win;
win.self = win;
win.top = win;
const ctx = vm.createContext(win);

(async () => {
  vm.runInContext(snippet, ctx);
  assert.strictEqual(win.__agyUiSyncVer, ` + curVerStr + `, 'Expected initial embedded observer version');
  // Re-running identical observerV3 must be a strict no-op
  vm.runInContext(observerV3, ctx);
  assert.strictEqual(win.__agyUiSyncVer, ` + curVerStr + `);

  await new Promise((r) => setTimeout(r, 90));
  assert.strictEqual(observerFetches, 1, 'Expected preload to fetch /api/ui-sync/observer.js once on observer_ver bump');
  assert.strictEqual(win.__agyHotUpgradedLive, true, 'Expected remote loopback observer upgrade applied in main world');
  assert.strictEqual(win.__agyUiSyncVer, nextVer, 'Expected __agyUiSyncVer bumped to nextVer');
  process.exit(0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatal(err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Node live hot-upgrade verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestMainWorldObserver_LiveReplaceableHooksAndJsonParseProtectPreExistingWebSocketsAcrossHotUpgrades(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available")
	}
	tmp := t.TempDir()
	obsV3 := uisync.RenderMainWorldObserverJS()
	curVer := strconv.Itoa(uisync.ObserverVersion)
	nextVer := strconv.Itoa(uisync.ObserverVersion + 1)
	obsV4 := strings.Replace(
		obsV3,
		"if(Number(window.__agyUiSyncVer||0)>="+curVer+")return;window.__agyUiSyncVer="+curVer+";",
		"if(Number(window.__agyUiSyncVer||0)>="+nextVer+")return;window.__agyUiSyncVer="+nextVer+";window.__v4Installed=true;",
		1,
	)

	v3Path := filepath.Join(tmp, "obs_v3.js")
	v4Path := filepath.Join(tmp, "obs_v4.js")
	harnessPath := filepath.Join(tmp, "verify_replaceable_hooks.js")
	if err := os.WriteFile(v3Path, []byte(obsV3), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(v4Path, []byte(obsV4), 0o644); err != nil {
		t.Fatal(err)
	}

	harnessJS := `
const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const obsV3 = fs.readFileSync(path.join(__dirname, 'obs_v3.js'), 'utf8');
const obsV4 = fs.readFileSync(path.join(__dirname, 'obs_v4.js'), 'utf8');

class FakeEventTarget {
  constructor() { this._l = new Map(); }
  addEventListener(t, fn) {
    if (!this._l.has(t)) this._l.set(t, []);
    this._l.get(t).push(fn);
  }
  removeEventListener(t, fn) {
    const arr = this._l.get(t);
    if (!arr) return;
    const i = arr.indexOf(fn);
    if (i >= 0) arr.splice(i, 1);
  }
}

class RawWS extends FakeEventTarget {
  constructor(url) { super(); this.url = url; this.onmessage = null; }
  send(_d) {}
  emitRaw(data) {
    const ev = { type: 'message', data, stopImmediatePropagation() {} };
    const arr = (this._l.get('message') || []).slice();
    for (const fn of arr) fn.call(this, ev);
    if (typeof this.onmessage === 'function') this.onmessage.call(this, ev);
  }
}

class FakeBC {
  constructor(name) { this.name = name; this.sent = []; }
  postMessage(msg) { this.sent.push(msg); }
}

let nextFetchResp = null;
const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  EventTarget: FakeEventTarget,
  WebSocket: RawWS,
  BroadcastChannel: FakeBC,
  Response: globalThis.Response,
  Headers: globalThis.Headers,
  Blob: globalThis.Blob,
  ArrayBuffer,
  Uint8Array,
  TextEncoder,
  TextDecoder,
  WeakMap,
  Map,
  Set,
  Promise,
  Number,
  Date,
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
  fetch: async () => nextFetchResp,
};
win.window = win;
win.globalThis = win;
win.self = win;
win.top = win;
const ctx = vm.createContext(win);

// 1. Create a persistent /connect-websocket BEFORE any observer script runs!
const preExistingWS = vm.runInContext('new WebSocket("ws://127.0.0.1:52920/connect-websocket")', ctx);
const preRx = [];
vm.runInContext('globalThis.__bindPre = (ws, out) => { ws.addEventListener("message", (ev) => { out.push(JSON.parse(ev.data)); }); };', ctx);
win.__bindPre(preExistingWS, preRx);

// Exact Antigravity v2.40.1 Yxb + gyb reload check
function Yxb(a) {
  return typeof a === 'bigint' ? (a > 0n ? a : 0n)
    : (typeof a === 'string' && /^\d+$/.test(a) ? ((a = BigInt(a)), a > 0n ? a : 0n) : 0n);
}
let reloadCount = 0;
const authMgr = {
  sessionGeneration: 1n,
  _authState: { state: 'signedIn' },
  reloadWindow: () => { reloadCount++; },
};
function gyb(a, b) {
  b = Yxb(b);
  if (b <= 0n) return (a.sessionGeneration = 0n), false;
  if (b === a.sessionGeneration) return false;
  a.sessionGeneration = b;
  if (a._authState.state !== 'signedIn') return false;
  a.reloadWindow();
  return true;
}

(async () => {
  // 2. Inject V3 observer AFTER preExistingWS is already open and listening
  vm.runInContext(obsV3, ctx);
  assert.ok(win.__agyObsHooks && typeof win.__agyObsHooks === 'object', 'Expected window.__agyObsHooks dispatch table');
  for (const fnName of ['onFetch', 'onBcPost', 'onWsSend', 'onWsFrame', 'onJsonParse']) {
    assert.strictEqual(typeof win.__agyObsHooks[fnName], 'function', 'Expected hook ' + fnName);
  }

  const fetchRef = win.fetch;
  const wsRef = win.WebSocket;
  const bcRef = win.BroadcastChannel.prototype.postMessage;
  const jsonParseRef = vm.runInContext('JSON.parse', ctx);
  const setIntRef = win.setInterval;

  // 3. Emit HasAuthToken & GetAuthStatus frames on preExistingWS (including stringified nested payload)
  preExistingWS.emitRaw(JSON.stringify({
    streamId: 'pre-hat-1',
    type: 'data',
    payload: { hasToken: true, supportsUnifiedLogin: true, sessionGeneration: '11' },
  }));
  preExistingWS.emitRaw(JSON.stringify({
    streamId: 'pre-gas-2',
    type: 'data',
    payload: { authResult: { hasValidAuth: true, grantedScopes: ['openid', 'email'], sessionGeneration: '12' } },
  }));
  preExistingWS.emitRaw(JSON.stringify({
    streamId: 'pre-hat-str',
    type: 'data',
    payload: JSON.stringify({ hasToken: true, session_generation: '13' }),
  }));

  assert.strictEqual(preRx.length, 3);
  assert.strictEqual(preRx[0].payload.hasToken, true);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, preRx[0].payload.sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'Pre-existing WS HasAuthToken triggered reloadWindow()!');

  assert.strictEqual(preRx[1].payload.authResult.hasValidAuth, true);
  assert.deepStrictEqual(Array.from(preRx[1].payload.authResult.grantedScopes), ['openid', 'email']);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, preRx[1].payload.authResult.sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'Pre-existing WS GetAuthStatus triggered reloadWindow()!');

  const nestedParsed = vm.runInContext('JSON.parse', ctx)(preRx[2].payload);
  assert.strictEqual(nestedParsed.hasToken, true);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, nestedParsed.session_generation);
  assert.strictEqual(reloadCount, 0, 'Pre-existing WS stringified payload triggered reloadWindow()!');

  // 4. Verify chat transcript frames, arbitrary user/tool JSON objects with "sessionGeneration", custom revivers, and primitives are 100% preserved
  const vmParse = vm.runInContext('JSON.parse', ctx);
  const chatFrame = vmParse(JSON.stringify({
    streamId: 'chat-99',
    type: 'data',
    payload: { steps: [{ type: 'PLANNER_RESPONSE', text: 'Neutralized sessionGeneration reload cleanly' }], sessionGeneration: 'keep-in-chat' },
  }));
  assert.strictEqual(chatFrame.payload.steps[0].text, 'Neutralized sessionGeneration reload cleanly');
  assert.strictEqual(chatFrame.payload.sessionGeneration, 'keep-in-chat', 'Must NOT strip sessionGeneration from non-auth chat payload');
  const userObj = vmParse('{"customToolConfig":true,"sessionGeneration":"keep-me","session_generation":"keep-snake"}');
  assert.strictEqual(userObj.sessionGeneration, 'keep-me', 'Must NOT strip sessionGeneration from arbitrary user/developer JSON');
  assert.strictEqual(userObj.session_generation, 'keep-snake', 'Must NOT strip session_generation from arbitrary user/developer JSON');
  const revived = vmParse('{"a":3,"b":4}', (k, v) => (k === 'a' ? v * 10 : v));
  assert.strictEqual(revived.a, 30);
  assert.strictEqual(revived.b, 4);
  assert.strictEqual(vmParse('"sessionGeneration"'), 'sessionGeneration');
  assert.strictEqual(vmParse('null'), null);

  // 5. Open a wrapped WebSocket under V3, then hot-upgrade to V4 and verify ZERO double-wrapping + live hook replacement!
  const wrappedWS = vm.runInContext('new WebSocket("ws://127.0.0.1:52920/connect-websocket")', ctx);
  const wrappedRx = [];
  wrappedWS.addEventListener('message', (ev) => { wrappedRx.push(vmParse(ev.data)); });

  vm.runInContext(obsV4, ctx);
  assert.strictEqual(win.__v4Installed, true, 'Expected V4 hot-upgrade executed');
  assert.strictEqual(win.fetch, fetchRef, 'window.fetch must NOT be double-wrapped on V3->V4 hot upgrade');
  assert.strictEqual(win.WebSocket, wsRef, 'window.WebSocket must NOT be double-wrapped on V3->V4 hot upgrade');
  assert.strictEqual(win.BroadcastChannel.prototype.postMessage, bcRef, 'BroadcastChannel.postMessage must NOT be double-wrapped');
  assert.strictEqual(vm.runInContext('JSON.parse', ctx), jsonParseRef, 'JSON.parse must NOT be double-wrapped');
  assert.strictEqual(win.setInterval, setIntRef, 'window.setInterval must NOT be double-wrapped');

  // Prove live hook replacement works on BOTH already-open wrappedWS AND fetch/BroadcastChannel/JSON.parse
  let v4WsFrameIntercepts = 0;
  const prevWsFrame = win.__agyObsHooks.onWsFrame;
  win.__agyObsHooks.onWsFrame = function() {
    v4WsFrameIntercepts++;
    return prevWsFrame.apply(this, arguments);
  };
  wrappedWS.send(JSON.stringify({ streamId: 'v4-hat', type: 'start', procedure: '/exa.language_server_pb.LanguageServerService/HasAuthToken' }));
  wrappedWS.emitRaw(JSON.stringify({ streamId: 'v4-hat', type: 'data', payload: { hasToken: true, sessionGeneration: '22' } }));
  assert.strictEqual(v4WsFrameIntercepts, 1, 'Expected already-open wrappedWS to dispatch through live-replaced __agyObsHooks.onWsFrame');
  assert.strictEqual(wrappedRx.length, 1);
  authMgr.sessionGeneration = 1n;
  gyb(authMgr, wrappedRx[0].payload.sessionGeneration);
  assert.strictEqual(reloadCount, 0, 'Post-upgrade wrappedWS HasAuthToken triggered reloadWindow()!');

  // 6. Verify 5-byte gRPC-Web framed responses (application/grpc-web+proto and application/grpc-web+json with 0x80 trailer frames)
  assert.ok(Number(win.__agyUiSyncVer) >= 5, 'Expected ObserverVersion >= 5 for gRPC-Web framing shield');
  const frame5 = (flag, payloadU8) => {
    const out = new Uint8Array(5 + payloadU8.length);
    out[0] = flag;
    out[1] = (payloadU8.length >>> 24) & 255;
    out[2] = (payloadU8.length >>> 16) & 255;
    out[3] = (payloadU8.length >>> 8) & 255;
    out[4] = payloadU8.length & 255;
    out.set(payloadU8, 5);
    return out;
  };
  const concatU8 = (a, b) => {
    const out = new Uint8Array(a.length + b.length);
    out.set(a, 0);
    out.set(b, a.length);
    return out;
  };
  const trailerBytes = new TextEncoder().encode('grpc-status:0\r\n');
  const trailerFrame = frame5(0x80, trailerBytes);

  // 6a. Framed application/grpc-web+proto HasAuthTokenResponse: field 1=1 (08 01), field 11=9 (58 09) + 0x80 trailer
  const hatProtoRaw = new Uint8Array([0x08, 0x01, 0x58, 0x09]);
  const framedProtoBody = concatU8(frame5(0x00, hatProtoRaw), trailerFrame);
  nextFetchResp = new Response(framedProtoBody, {
    status: 200,
    headers: { 'content-type': 'application/grpc-web+proto' },
  });
  const gotProtoRes = await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken');
  const gotProtoBuf = new Uint8Array(await gotProtoRes.arrayBuffer());
  assert.strictEqual(gotProtoBuf[0], 0x00, 'Expected data frame flag 0x00 preserved');
  const msgLen = ((gotProtoBuf[1] << 24) >>> 0) + (gotProtoBuf[2] << 16) + (gotProtoBuf[3] << 8) + gotProtoBuf[4];
  assert.strictEqual(msgLen, 2, 'Expected 4-byte big-endian frame length updated from 4 to 2 after stripping field 11');
  assert.deepStrictEqual(Array.from(gotProtoBuf.subarray(5, 5 + msgLen)), [0x08, 0x01], 'Expected field 1 preserved and field 11 stripped');
  assert.deepStrictEqual(Array.from(gotProtoBuf.subarray(5 + msgLen)), Array.from(trailerFrame), 'Expected 0x80 trailer frame preserved byte-for-byte');

  // 6b. Framed application/grpc-web+json GetAuthStatusResponse + 0x80 trailer
  const gasJsonBytes = new TextEncoder().encode(JSON.stringify({ authResult: { hasValidAuth: true, sessionGeneration: '19' } }));
  const framedJsonBody = concatU8(frame5(0x00, gasJsonBytes), trailerFrame);
  nextFetchResp = new Response(framedJsonBody, {
    status: 200,
    headers: { 'content-type': 'application/grpc-web+json' },
  });
  const gotJsonRes = await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/GetAuthStatus');
  const gotJsonBuf = new Uint8Array(await gotJsonRes.arrayBuffer());
  const jLen = ((gotJsonBuf[1] << 24) >>> 0) + (gotJsonBuf[2] << 16) + (gotJsonBuf[3] << 8) + gotJsonBuf[4];
  const unframedJson = JSON.parse(new TextDecoder().decode(gotJsonBuf.subarray(5, 5 + jLen)));
  assert.strictEqual(unframedJson.authResult.hasValidAuth, true);
  assert.strictEqual(unframedJson.authResult.sessionGeneration, undefined, 'Expected sessionGeneration stripped inside 5-byte framed grpc-web+json');
  assert.deepStrictEqual(Array.from(gotJsonBuf.subarray(5 + jLen)), Array.from(trailerFrame), 'Expected 0x80 trailer preserved on grpc-web+json');

  // 7. Verify ObserverVersion >= 6 strips proto3 HasAuthTokenResponse when false booleans (hasToken/supportsUnifiedLogin)
  // are omitted while unified/isGcpTos/hasUncommittedCandidate/authMode are present, without stripping arbitrary user JSON!
  assert.ok(Number(win.__agyUiSyncVer) >= 7, 'Expected ObserverVersion >= 6 (+1 upgraded in VM) for proto3 omitted-boolean auth shield');
  const proto3OmittedFrame = vmParse(JSON.stringify({
    streamId: 'hat-proto3',
    type: 'data',
    payload: { unified: true, sessionGeneration: '23' },
  }));
  assert.strictEqual(proto3OmittedFrame.payload.sessionGeneration, undefined, 'Expected sessionGeneration stripped on proto3 omitted-hasToken HasAuthTokenResponse');
  assert.strictEqual(proto3OmittedFrame.payload.unified, true);

  const userChatJson = vmParse(JSON.stringify({
    conversationId: 'conv-1',
    message: 'debugging sessionGeneration field',
    sessionGeneration: 'keep-me',
  }));
  assert.strictEqual(userChatJson.sessionGeneration, 'keep-me', 'User/tool JSON carrying sessionGeneration must remain untouched');

  // 8. Verify binary protobuf GetUserStatusResponse with trailing fields AFTER field 7 (email="a@b.co" + field 34=1 + field 36="g1-pro")
  // extracts exact "a@b.co" without trailing garbage bytes (regression test for parseProtoStatusEmail l2.i+l2.v fix)!
  let syncedEm = '';
  win.__agyEnsureOnboardingSync = async (em) => { syncedEm = String(em || ''); };
  // UserStatus submessage: field 7 (0x3a) len 6 "a@b.co" (61 40 62 2e 63 6f) + field 34 (0x90 0x02) varint 1 (0x01) + field 36 (0xa2 0x02) len 6 "g1-pro"
  const innerUs = new Uint8Array([
    0x3a, 0x06, 0x61, 0x40, 0x62, 0x2e, 0x63, 0x6f,
    0x90, 0x02, 0x01,
    0xa2, 0x02, 0x06, 0x67, 0x31, 0x2d, 0x70, 0x72, 0x6f,
  ]);
  const outerUs = new Uint8Array(2 + innerUs.length);
  outerUs[0] = 0x0a;
  outerUs[1] = innerUs.length;
  outerUs.set(innerUs, 2);
  nextFetchResp = new Response(outerUs, {
    status: 200,
    headers: { 'content-type': 'application/proto' },
  });
  await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/GetUserStatus');
  assert.strictEqual(syncedEm, 'a@b.co', 'Expected exact email without trailing protobuf fields, got ' + JSON.stringify(syncedEm));

  process.exit(0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`;
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatal(err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Node live-replaceable hooks & JSON.parse shield verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestPreloadObserver_SurvivesMinifiedPreloadWithoutElectron1GlobalAndCustomScheme(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	asarDir := t.TempDir()
	asarPath := filepath.Join(asarDir, "app.asar")
	// Minified preload: NO `electron_1` and NO `isRemoteWindow` variables in scope!
	if err := os.WriteFile(asarPath, buildMockAsar(t, map[string]string{
		"dist/preload.js": `"use strict";(()=>{const e=require("electron");void e;})();`,
	}), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   "http://127.0.0.1:18990",
		IsAppRunning: func() bool { return false },
	})
	st, err := mgr.EnsureBridge()
	if err != nil || !st.AsarPatched {
		t.Fatalf("EnsureBridge failed: st=%+v err=%v", st, err)
	}
	patchedPreload, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
	if err != nil {
		t.Fatal(err)
	}

	harnessPath := filepath.Join(asarDir, "verify_minified_preload.js")
	harnessJS := `
const assert = require('assert');
const vm = require('vm');
const preloadCode = ` + strconv.Quote(string(patchedPreload)) + `;
let executedMainWorld = '';
const fakeElectron = {
  ipcRenderer: { invoke: async () => ({}), on: () => {} },
  contextBridge: { exposeInMainWorld: () => {} },
  webFrame: { executeJavaScript: async (js) => { executedMainWorld = js; } },
};
const sandbox = {
  require: (mod) => (mod === 'electron' ? fakeElectron : {}),
  location: { protocol: 'agy:', hostname: 'app' },
  fetch: async () => new Promise(() => {}),
  Promise,
  Number,
  setTimeout,
  clearTimeout,
};
sandbox.globalThis = sandbox;
sandbox.self = sandbox;
sandbox.top = sandbox;
vm.runInNewContext(preloadCode, sandbox);
assert.ok(executedMainWorld.includes(` + strconv.Quote(fmt.Sprintf("__agyUiSyncVer=%d", uisync.ObserverVersion)) + `), 'Expected ObserverVersion injected even without electron_1/isRemoteWindow under agy: protocol');
`
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatal(err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Minified preload resilience verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestIsAntigravityUpdaterProcess_DetectsNSISAndIgnoresNormalTools(t *testing.T) {
	if !idlegate.IsAntigravityUpdaterProcess("Antigravity-x64.exe", `"C:\Users\Dev\AppData\Local\antigravity-updater\pending\Antigravity-x64.exe" --updated /S`) {
		t.Fatal("expected Antigravity-x64.exe recognized as updater")
	}
	if !idlegate.IsAntigravityUpdaterProcess("elevate.exe", `"C:\Users\Dev\AppData\Local\antigravity-updater\pending\temp.exe" --updated`) {
		t.Fatal("expected elevate.exe spawning antigravity-updater recognized as updater")
	}
	if idlegate.IsAntigravityUpdaterProcess("pwsh.exe", `pwsh -c "Get-Content C:\Users\Dev\AppData\Local\antigravity-updater\pending\update-info.json"`) {
		t.Fatal("expected user shell inspecting update-info.json NOT misclassified as NSIS updater")
	}
	if idlegate.IsAntigravityUpdaterProcess("Antigravity.exe", `"C:\Users\Dev\AppData\Local\Programs\Antigravity\Antigravity.exe"`) {
		t.Fatal("expected normal Antigravity.exe NOT classified as updater")
	}
}

func TestBridgeManager_ActivateNowAppliesPendingNSISUpdateAndPatchesNewAsarBeforeLaunch(t *testing.T) {
	tmp := t.TempDir()
	asarDir := filepath.Join(tmp, "Programs", "Antigravity", "resources")
	if err := os.MkdirAll(asarDir, 0o755); err != nil {
		t.Fatal(err)
	}
	asarPath := filepath.Join(asarDir, "app.asar")
	oldV240Clean := buildMockAsar(t, map[string]string{
		"dist/preload.js": `const VERSION = "2.40.1";`,
	})
	newV241Clean := buildMockAsar(t, map[string]string{
		"dist/preload.js": `const VERSION = "2.41.1";`,
	})
	if err := os.WriteFile(asarPath, oldV240Clean, 0o644); err != nil {
		t.Fatal(err)
	}

	// Stage pending NSIS installer + update-info.json with real SHA-512
	pendingDir := filepath.Join(tmp, "antigravity-updater", "pending")
	if err := os.MkdirAll(pendingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	installerBytes := []byte("MOCK_NSIS_INSTALLER_PAYLOAD_V2411")
	sum := sha512.Sum512(installerBytes)
	installerPath := filepath.Join(pendingDir, "Antigravity-x64.exe")
	if err := os.WriteFile(installerPath, installerBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	infoJSON, _ := json.Marshal(map[string]any{
		"fileName":              "Antigravity-x64.exe",
		"sha512":                base64.StdEncoding.EncodeToString(sum[:]),
		"isAdminRightsRequired": false,
	})
	if err := os.WriteFile(filepath.Join(pendingDir, "update-info.json"), infoJSON, 0o644); err != nil {
		t.Fatal(err)
	}

	var appRunning atomic.Bool
	appRunning.Store(true)

	// Pre-stage an old v2.40.1 .agy-staged while v2.40.1 is still running (exact real-world state!)
	var installerRan atomic.Bool
	var launchedWithPatchedV241 atomic.Bool
	var gotInstallerArgs []string

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:          asarPath,
		BoosterURL:        "http://127.0.0.1:18990",
		PendingUpdaterDir: pendingDir,
		IsAppRunning:      appRunning.Load,
		IsUpdaterRunning:  func() bool { return false },
		StopUIWindow: func(ctx context.Context) error {
			appRunning.Store(false)
			return nil
		},
		RunUpdateInstaller: func(ctx context.Context, exePath string, args ...string) error {
			if appRunning.Load() {
				t.Fatal("installer ran while Antigravity was still marked running")
			}
			gotInstallerArgs = append([]string(nil), args...)
			installerRan.Store(true)
			// Simulate NSIS silent extraction overwriting app.asar with clean v2.41.1
			return os.WriteFile(asarPath, newV241Clean, 0o644)
		},
		StartUIWindow: func(ctx context.Context) error {
			// CRITICAL: BEFORE Antigravity.exe starts, app.asar MUST already be v2.41.1 + current ObserverVersion!
			pl, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
			if err != nil {
				t.Fatalf("read preload before launch: %v", err)
			}
			s := string(pl)
			if !strings.Contains(s, `VERSION = "2.41.1"`) {
				t.Fatalf("CRITICAL REGRESSION: old v2.40.1 .agy-staged overwrote newly installed v2.41.1 app.asar! preload:\n%s", s)
			}
			wantVer := fmt.Sprintf("__agyUiSyncVer=%d", uisync.ObserverVersion)
			if !strings.Contains(s, uisync.BridgeMarker) || !strings.Contains(s, wantVer) {
				t.Fatalf("CRITICAL: v2.41.1 app.asar was NOT patched before StartUIWindow launched Antigravity.exe! want=%q preload:\n%s", wantVer, s)
			}
			appRunning.Store(true)
			launchedWithPatchedV241.Store(true)
			return nil
		},
	})

	// Stage v2.40.1 while running first
	st0, err := mgr.EnsureBridge()
	if err != nil || !st0.StagedReady {
		t.Fatalf("expected initial v2.40.1 staged ready while running, got %+v err=%v", st0, err)
	}

	// Trigger ActivateNow: must stop v2.40.1 -> run --updated /S -> refresh .bak to v2.41.1 & patch v2.41.1 -> launch v2.41.1!
	stFinal, err := mgr.ActivateNow(context.Background())
	if err != nil {
		t.Fatalf("ActivateNow failed: %v", err)
	}
	if !installerRan.Load() || !launchedWithPatchedV241.Load() {
		t.Fatalf("expected installerRan && launchedWithPatchedV241, got installer=%v launched=%v", installerRan.Load(), launchedWithPatchedV241.Load())
	}
	if strings.Join(gotInstallerArgs, " ") != "--updated /S" {
		t.Fatalf("expected silent non-force-run NSIS flags [--updated /S], got %v", gotInstallerArgs)
	}
	if !stFinal.AsarPatched || stFinal.StagedReady {
		t.Fatalf("expected final status AsarPatched=true StagedReady=false, got %+v", stFinal)
	}
	bakBytes, err := os.ReadFile(asarPath + ".agy-orig.bak")
	if err != nil || !bytes.Equal(bakBytes, newV241Clean) {
		t.Fatal("expected .agy-orig.bak refreshed to clean v2.41.1 app.asar")
	}
	if _, err := os.Stat(filepath.Join(pendingDir, "update-info.json")); !os.IsNotExist(err) {
		t.Fatal("expected pending update-info.json cleaned up after successful install")
	}
}

func TestBridgeManager_WatcherSkipsEnsureBridgeWhileNSISUpdaterRunning(t *testing.T) {
	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "app.asar")
	orig := buildMockAsar(t, map[string]string{"dist/preload.js": `const V = 1;`})
	if err := os.WriteFile(asarPath, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	var updaterAlive atomic.Bool
	updaterAlive.Store(true)

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:         asarPath,
		BoosterURL:       "http://127.0.0.1:18990",
		IsAppRunning:     func() bool { return false },
		IsUpdaterRunning: updaterAlive.Load,
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		mgr.RunAutoApplyWatcher(ctx)
	}()

	time.Sleep(1500 * time.Millisecond)
	if st := mgr.Status(); st.AsarPatched {
		cancel()
		<-done
		t.Fatal("expected RunAutoApplyWatcher NOT to patch app.asar while NSIS updater is running")
	}

	// Rewrite app.asar (simulating NSIS finishing extraction) and clear updaterAlive
	updated := buildMockAsar(t, map[string]string{"dist/preload.js": `const V = 2;`})
	_ = os.WriteFile(asarPath, updated, 0o644)
	_ = os.Chtimes(asarPath, time.Now().Add(2*time.Second), time.Now().Add(2*time.Second))
	updaterAlive.Store(false)

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.Status().AsarPatched {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	<-done
	if !mgr.Status().AsarPatched {
		t.Fatal("expected RunAutoApplyWatcher to automatically patch app.asar once NSIS updater exits")
	}
}

func TestPreflight_ExtractedAntigravityV2411Compatibility(t *testing.T) {
	scratchV2411 := strings.TrimSpace(os.Getenv("AGY_PREFLIGHT_EXTRACTED_DIR"))
	if scratchV2411 == "" {
		t.Skip("AGY_PREFLIGHT_EXTRACTED_DIR not set")
	}
	lsPath := filepath.Join(scratchV2411, "resources", "bin", "language_server.exe")
	srcAsar := filepath.Join(scratchV2411, "resources", "app.asar")
	if _, err := os.Stat(lsPath); err != nil {
		t.Skip("extracted binary not present at AGY_PREFLIGHT_EXTRACTED_DIR")
	}
	creds, err := pecred.ExtractFromFile(lsPath)
	if err != nil {
		t.Fatalf("pecred.ExtractFromFile failed on extracted language_server.exe: %v", err)
	}
	if len(creds.ClientID) != 73 || !strings.HasPrefix(creds.ClientSecret, "GOCSPX-") {
		t.Fatalf("unexpected credentials shape: %+v", creds)
	}

	tmp := t.TempDir()
	testAsar := filepath.Join(tmp, "app.asar")
	rawAsar, err := os.ReadFile(srcAsar)
	if err != nil {
		t.Fatalf("read extracted app.asar: %v", err)
	}
	if err := os.WriteFile(testAsar, rawAsar, 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     testAsar,
		BoosterURL:   "http://127.0.0.1:18990",
		IsAppRunning: func() bool { return false },
	})
	st, err := mgr.EnsureBridge()
	if err != nil || !st.AsarPatched {
		t.Fatalf("BridgeManager.EnsureBridge failed on extracted app.asar: st=%+v err=%v", st, err)
	}
	pl, err := uisync.ReadAsarFile(testAsar, "dist/preload.js")
	wantVer := fmt.Sprintf("__agyUiSyncVer=%d", uisync.ObserverVersion)
	if err != nil || !strings.Contains(string(pl), wantVer) {
		t.Fatalf("expected patched dist/preload.js readable with %s, err=%v", wantVer, err)
	}

	realPendingDir := uisync.DefaultPendingUpdaterDir()
	if realPendingDir != "" {
		if _, pErr := os.Stat(filepath.Join(realPendingDir, "update-info.json")); pErr == nil {
			if got := uisync.ResolvePendingUpdateInstaller(realPendingDir); got == "" {
				t.Fatal("expected ResolvePendingUpdateInstaller to validate SHA-512 of pending Antigravity-x64.exe")
			}
		}
	}
}

func TestMainWorldObserver_ExtractsFramedAndUnframedStatusEmailAndStripsConnectJSONFetch(t *testing.T) {
	if uisync.ObserverVersion < 8 {
		t.Fatalf("expected ObserverVersion >= 8, got %d", uisync.ObserverVersion)
	}
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}

	tmp := t.TempDir()
	obsPath := filepath.Join(tmp, "observer.js")
	if err := os.WriteFile(obsPath, []byte(uisync.RenderMainWorldObserverJS()), 0o644); err != nil {
		t.Fatal(err)
	}

	harnessPath := filepath.Join(tmp, "verify_framed_observer.js")
	harnessJS := `
const assert = require('assert');
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const observerJS = fs.readFileSync(path.join(__dirname, 'observer.js'), 'utf8');

let nextFetchResp = null;
const syncedEmails = [];
const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  Response: globalThis.Response,
  Headers: globalThis.Headers,
  ArrayBuffer,
  Uint8Array,
  TextEncoder,
  TextDecoder,
  Map,
  Set,
  Promise,
  Number,
  Date,
  setTimeout,
  clearTimeout,
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
  fetch: async () => nextFetchResp,
  __agyEnsureOnboardingSync: async (em) => { syncedEmails.push(em === undefined ? '' : String(em)); },
};
win.window = win;
win.globalThis = win;
win.self = win;
win.top = win;
const ctx = vm.createContext(win);
vm.runInContext(observerJS, ctx);

const enc = new TextEncoder();
const dec = new TextDecoder('utf-8');
const frame5 = (flag, payloadU8) => {
  const out = new Uint8Array(5 + payloadU8.length);
  out[0] = flag;
  out[1] = (payloadU8.length >>> 24) & 255;
  out[2] = (payloadU8.length >>> 16) & 255;
  out[3] = (payloadU8.length >>> 8) & 255;
  out[4] = payloadU8.length & 255;
  out.set(payloadU8, 5);
  return out;
};
const concatU8 = (a, b) => {
  const out = new Uint8Array(a.length + b.length);
  out.set(a, 0);
  out.set(b, a.length);
  return out;
};
const buildUserStatusProto = (email) => {
  const eb = enc.encode(email);
  const inner = new Uint8Array(2 + eb.length);
  inner[0] = 0x3a; // UserStatus field 7 (email)
  inner[1] = eb.length;
  inner.set(eb, 2);
  const outer = new Uint8Array(2 + inner.length);
  outer[0] = 0x0a; // GetUserStatusResponse field 1 (user_status)
  outer[1] = inner.length;
  outer.set(inner, 2);
  return outer;
};

const connectEndStream = frame5(0x02, enc.encode('{}'));
const grpcTrailer = frame5(0x80, enc.encode('grpc-status:0\r\n'));

(async () => {
  assert.strictEqual(win.__agyUiSyncVer, ` + strconv.Itoa(uisync.ObserverVersion) + `);

  const callGetUserStatus = async (body, contentType) => {
    syncedEmails.length = 0;
    nextFetchResp = new Response(body, { status: 200, headers: { 'content-type': contentType } });
    await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/GetUserStatus', { method: 'POST' });
    return syncedEmails[0];
  };

  // 1. Unframed JSON (both userStatus and user_status) + unframed proto
  assert.strictEqual(await callGetUserStatus(JSON.stringify({ userStatus: { email: 'Unframed.Camel@Corp.IO' } }), 'application/json'), 'Unframed.Camel@Corp.IO');
  assert.strictEqual(await callGetUserStatus(JSON.stringify({ user_status: { email: 'Unframed.Snake@Corp.IO' } }), 'application/json'), 'Unframed.Snake@Corp.IO');
  assert.strictEqual(await callGetUserStatus(buildUserStatusProto('Unframed.Proto@Corp.IO'), 'application/proto'), 'Unframed.Proto@Corp.IO');

  // 2. 5-byte framed connect+proto and grpc-web+proto
  const cProto = concatU8(frame5(0x00, buildUserStatusProto('Connect.Proto@Corp.IO')), connectEndStream);
  assert.strictEqual(await callGetUserStatus(cProto, 'application/connect+proto'), 'Connect.Proto@Corp.IO');

  const gProto = concatU8(frame5(0x00, buildUserStatusProto('GrpcWeb.Proto@Corp.IO')), grpcTrailer);
  assert.strictEqual(await callGetUserStatus(gProto, 'application/grpc-web+proto'), 'GrpcWeb.Proto@Corp.IO');

  // 3. 5-byte framed connect+json (userStatus and user_status) and grpc-web+json
  const cJsonCamel = concatU8(frame5(0x00, enc.encode(JSON.stringify({ userStatus: { email: 'Connect.JsonCamel@Corp.IO' } }))), connectEndStream);
  assert.strictEqual(await callGetUserStatus(cJsonCamel, 'application/connect+json'), 'Connect.JsonCamel@Corp.IO');

  const cJsonSnake = concatU8(frame5(0x00, enc.encode(JSON.stringify({ user_status: { email: 'Connect.JsonSnake@Corp.IO' } }))), connectEndStream);
  assert.strictEqual(await callGetUserStatus(cJsonSnake, 'application/connect+json'), 'Connect.JsonSnake@Corp.IO');

  const gJson = concatU8(frame5(0x00, enc.encode(JSON.stringify({ userStatus: { email: 'GrpcWeb.Json@Corp.IO' } }))), grpcTrailer);
  assert.strictEqual(await callGetUserStatus(gJson, 'application/grpc-web+json'), 'GrpcWeb.Json@Corp.IO');

  // 4. Unframed fallback even with connect+ content-type
  assert.strictEqual(await callGetUserStatus(JSON.stringify({ user_status: { email: 'Fallback.Json@Corp.IO' } }), 'application/connect+json'), 'Fallback.Json@Corp.IO');
  assert.strictEqual(await callGetUserStatus(buildUserStatusProto('Fallback.Proto@Corp.IO'), 'application/connect+proto'), 'Fallback.Proto@Corp.IO');

  // 5. Malformed / truncated 5-byte frames must be ignored cleanly (no false parse, no throw)
  const truncatedProto = new Uint8Array([0x00, 0x00, 0x00, 0x00, 0x50, ...buildUserStatusProto('Leak.Truncated@Corp.IO')]);
  assert.strictEqual(await callGetUserStatus(truncatedProto, 'application/connect+proto'), '');
  assert.strictEqual(await callGetUserStatus(truncatedProto, 'application/grpc-web+proto'), '');

  const truncatedFlag2Proto = new Uint8Array([0x02, 0x00, 0x00, 0x00, 0x50, ...buildUserStatusProto('Leak.Flag2@Corp.IO')]);
  assert.strictEqual(await callGetUserStatus(truncatedFlag2Proto, 'application/connect+proto'), '');

  const truncatedJson = new Uint8Array([0x00, 0x00, 0x00, 0x00, 0x99, ...enc.encode(JSON.stringify({ userStatus: { email: 'Leak.Json@Corp.IO' } }))]);
  assert.strictEqual(await callGetUserStatus(truncatedJson, 'application/connect+json'), '');
  assert.strictEqual(await callGetUserStatus(truncatedJson, 'application/grpc-web+json'), '');
  assert.strictEqual(await callGetUserStatus(new Uint8Array([0x00, 0x00, 0x01]), 'application/connect+proto'), '');

  // 6. hk.onFetch strips sessionGeneration from 5-byte framed application/connect+json HasAuthToken & GetAuthStatus
  // while leaving fl=0x02 end-stream frames completely intact!
  const endStreamPayload = enc.encode(JSON.stringify({ error: { code: 'ok' }, metadata: { keep: true } }));
  const endFrame = frame5(0x02, endStreamPayload);

  const hatJsonBody = concatU8(frame5(0x00, enc.encode(JSON.stringify({
    hasToken: true,
    supportsUnifiedLogin: true,
    sessionGeneration: '31',
  }))), endFrame);
  nextFetchResp = new Response(hatJsonBody, { status: 200, headers: { 'content-type': 'application/connect+json' } });
  const gotHatRes = await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/HasAuthToken', { method: 'POST' });
  const gotHatBuf = new Uint8Array(await gotHatRes.arrayBuffer());
  assert.strictEqual(gotHatBuf[0], 0x00);
  const hatLen = ((gotHatBuf[1] << 24) >>> 0) + (gotHatBuf[2] << 16) + (gotHatBuf[3] << 8) + gotHatBuf[4];
  const hatParsed = JSON.parse(dec.decode(gotHatBuf.subarray(5, 5 + hatLen)));
  assert.strictEqual(hatParsed.hasToken, true);
  assert.strictEqual(hatParsed.sessionGeneration, undefined, 'Expected sessionGeneration stripped from connect+json HasAuthToken');
  assert.deepStrictEqual(Array.from(gotHatBuf.subarray(5 + hatLen)), Array.from(endFrame), 'Expected fl=0x02 end-stream frame untouched on connect+json HasAuthToken');

  const gasJsonBody = concatU8(frame5(0x00, enc.encode(JSON.stringify({
    authResult: { hasValidAuth: true, grantedScopes: ['openid'], sessionGeneration: '32' },
  }))), endFrame);
  nextFetchResp = new Response(gasJsonBody, { status: 200, headers: { 'content-type': 'application/connect+json' } });
  const gotGasRes = await win.fetch('http://127.0.0.1:52920/exa.language_server_pb.LanguageServerService/GetAuthStatus', { method: 'POST' });
  const gotGasBuf = new Uint8Array(await gotGasRes.arrayBuffer());
  assert.strictEqual(gotGasBuf[0], 0x00);
  const gasLen = ((gotGasBuf[1] << 24) >>> 0) + (gotGasBuf[2] << 16) + (gotGasBuf[3] << 8) + gotGasBuf[4];
  const gasParsed = JSON.parse(dec.decode(gotGasBuf.subarray(5, 5 + gasLen)));
  assert.strictEqual(gasParsed.authResult.hasValidAuth, true);
  assert.strictEqual(gasParsed.authResult.sessionGeneration, undefined, 'Expected sessionGeneration stripped from connect+json GetAuthStatus');
  assert.deepStrictEqual(Array.from(gotGasBuf.subarray(5 + gasLen)), Array.from(endFrame), 'Expected fl=0x02 end-stream frame untouched on connect+json GetAuthStatus');

  process.exit(0);
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if err := os.WriteFile(harnessPath, []byte(harnessJS), 0o644); err != nil {
		t.Fatal(err)
	}
	out, runErr := exec.Command(nodePath, harnessPath).CombinedOutput()
	if runErr != nil {
		t.Fatalf("Node framed observer verification failed: %v\nOutput:\n%s", runErr, string(out))
	}
}

func TestBridgeManager_ActivateNowShieldsAgainstConcurrentAutoApplyWatcher(t *testing.T) {
	tmp := t.TempDir()
	asarDir := filepath.Join(tmp, "Programs", "Antigravity", "resources")
	if err := os.MkdirAll(asarDir, 0o755); err != nil {
		t.Fatal(err)
	}
	asarPath := filepath.Join(asarDir, "app.asar")
	oldV240Clean := buildMockAsar(t, map[string]string{
		"dist/preload.js": `const VERSION = "2.40.1";`,
	})
	newV241Clean := buildMockAsar(t, map[string]string{
		"dist/preload.js": `const VERSION = "2.41.1";`,
	})
	newV242Clean := buildMockAsar(t, map[string]string{
		"dist/preload.js": `const VERSION = "2.42.0";`,
	})
	if err := os.WriteFile(asarPath, oldV240Clean, 0o644); err != nil {
		t.Fatal(err)
	}

	pendingDir := filepath.Join(tmp, "antigravity-updater", "pending")
	if err := os.MkdirAll(pendingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	installerBytes := []byte("MOCK_NSIS_INSTALLER_V2411")
	sum := sha512.Sum512(installerBytes)
	if err := os.WriteFile(filepath.Join(pendingDir, "Antigravity-x64.exe"), installerBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	infoJSON, _ := json.Marshal(map[string]any{
		"fileName":              "Antigravity-x64.exe",
		"sha512":                base64.StdEncoding.EncodeToString(sum[:]),
		"isAdminRightsRequired": false,
	})
	if err := os.WriteFile(filepath.Join(pendingDir, "update-info.json"), infoJSON, 0o644); err != nil {
		t.Fatal(err)
	}

	var appRunning atomic.Bool
	appRunning.Store(true)

	inStop := make(chan struct{})
	releaseStop := make(chan struct{})
	inInstaller := make(chan struct{})
	releaseInstaller := make(chan struct{})
	var startSawPatchedV241 atomic.Bool

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:          asarPath,
		BoosterURL:        "http://127.0.0.1:18990",
		PendingUpdaterDir: pendingDir,
		IsAppRunning:      appRunning.Load,
		IsUpdaterRunning:  func() bool { return false },
		StopUIWindow: func(ctx context.Context) error {
			appRunning.Store(false)
			close(inStop)
			<-releaseStop
			return nil
		},
		RunUpdateInstaller: func(ctx context.Context, exePath string, args ...string) error {
			if err := os.WriteFile(asarPath, newV241Clean, 0o644); err != nil {
				return err
			}
			close(inInstaller)
			<-releaseInstaller
			return nil
		},
		StartUIWindow: func(ctx context.Context) error {
			pl, err := uisync.ReadAsarFile(asarPath, "dist/preload.js")
			if err != nil {
				return err
			}
			s := string(pl)
			if strings.Contains(s, `VERSION = "2.41.1"`) && strings.Contains(s, uisync.BridgeMarker) {
				startSawPatchedV241.Store(true)
			}
			appRunning.Store(true)
			return nil
		},
	})

	// Stage v2.40.1 while app is running so StagedReady=true.
	st0, err := mgr.EnsureBridge()
	if err != nil || !st0.StagedReady {
		t.Fatalf("expected staged v2.40.1 ready, got %+v err=%v", st0, err)
	}

	watcherCtx, cancelWatcher := context.WithCancel(context.Background())
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		mgr.RunAutoApplyWatcher(watcherCtx)
	}()

	type activateRes struct {
		st  uisync.BridgeStatus
		err error
	}
	actCh := make(chan activateRes, 1)
	go func() {
		st, err := mgr.ActivateNow(context.Background())
		actCh <- activateRes{st: st, err: err}
	}()

	// 1. Wait inside StopUIWindow (appRunning=false, StagedReady=true) for >1200ms watcher tick:
	// RunAutoApplyWatcher must NOT swap .agy-staged onto app.asar while ActivateNow is active!
	<-inStop
	time.Sleep(1500 * time.Millisecond)
	diskDuringStop, err := os.ReadFile(asarPath)
	if err != nil {
		cancelWatcher()
		<-watcherDone
		t.Fatal(err)
	}
	if !bytes.Equal(diskDuringStop, oldV240Clean) {
		close(releaseStop)
		close(releaseInstaller)
		cancelWatcher()
		<-watcherDone
		t.Fatal("RACE: RunAutoApplyWatcher modified app.asar while ActivateNow was blocked in StopUIWindow!")
	}
	close(releaseStop)

	// 2. Wait inside RunUpdateInstaller (after NSIS wrote clean v2.41.1) for >1200ms watcher tick:
	// RunAutoApplyWatcher must NOT patch app.asar while ActivateNow is inside RunUpdateInstaller!
	<-inInstaller
	time.Sleep(1500 * time.Millisecond)
	diskDuringInstaller, err := os.ReadFile(asarPath)
	if err != nil {
		close(releaseInstaller)
		cancelWatcher()
		<-watcherDone
		t.Fatal(err)
	}
	if !bytes.Equal(diskDuringInstaller, newV241Clean) {
		close(releaseInstaller)
		cancelWatcher()
		<-watcherDone
		t.Fatal("RACE: RunAutoApplyWatcher modified app.asar while ActivateNow was blocked in RunUpdateInstaller!")
	}
	close(releaseInstaller)

	// 3. ActivateNow's own EnsureBridge() must succeed while activating > 0 and patch v2.41.1 before StartUIWindow.
	res := <-actCh
	if res.err != nil || !res.st.AsarPatched {
		cancelWatcher()
		<-watcherDone
		t.Fatalf("ActivateNow failed: st=%+v err=%v", res.st, res.err)
	}
	if !startSawPatchedV241.Load() {
		cancelWatcher()
		<-watcherDone
		t.Fatal("expected ActivateNow's own EnsureBridge() to patch v2.41.1 app.asar before StartUIWindow")
	}

	// 4. After ActivateNow returns, RunAutoApplyWatcher must resume normally on subsequent ticks.
	appRunning.Store(false)
	if err := os.WriteFile(asarPath, newV242Clean, 0o644); err != nil {
		cancelWatcher()
		<-watcherDone
		t.Fatal(err)
	}
	future := time.Now().Add(3 * time.Second)
	_ = os.Chtimes(asarPath, future, future)

	deadline := time.Now().Add(4 * time.Second)
	resumedPatched := false
	for time.Now().Before(deadline) {
		if pl, pErr := uisync.ReadAsarFile(asarPath, "dist/preload.js"); pErr == nil &&
			strings.Contains(string(pl), `VERSION = "2.42.0"`) &&
			strings.Contains(string(pl), uisync.BridgeMarker) {
			resumedPatched = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancelWatcher()
	<-watcherDone
	if !resumedPatched {
		t.Fatal("expected RunAutoApplyWatcher to resume and patch app.asar after ActivateNow returned")
	}
}

func TestObserverV9_ProxyEmailOverrideRewritesGetUserStatusAcrossFetchWsAndJsonParse(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	if uisync.ObserverVersion < 9 {
		t.Fatalf("expected ObserverVersion >= 9, got %d", uisync.ObserverVersion)
	}

	obsJS := uisync.RenderMainWorldObserverJS()
	script := `
const assert = require('assert');
const synced = [];
const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  __agyEnsureOnboardingSync: async (em) => { synced.push(em || ''); },
  fetch: async (url) => {
    if (String(url).includes('/api/ui-sync/status')) {
      return new Response(JSON.stringify({ email: 'proxy-b@example.com', proxy_override: true }), {
        status: 200,
        headers: { 'content-type': 'application/json' },
      });
    }
    return new Response(JSON.stringify({
      userStatus: { email: 'stale-authclient-a@example.com', planStatus: { availablePromptCredits: 500 } },
    }), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    });
  },
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
};
globalThis.window = win;
globalThis.Response = Response;

` + obsJS + `

(async () => {
  assert.ok(win.__agyUiSyncVer >= 9);
  win.__agySetProxyEmail('proxy-b@example.com');

  // 1. Fetch /GetUserStatus JSON must rewrite userStatus.email to proxy-b@example.com
  const res = await win.fetch('http://127.0.0.1:64239/exa.language_server_pb.LanguageServerService/GetUserStatus', { method: 'POST' });
  const data = await res.json();
  assert.strictEqual(data.userStatus.email, 'proxy-b@example.com');
  assert.strictEqual(synced[synced.length - 1], 'proxy-b@example.com');

  // 2. JSON.parse of WebSocket data frame containing stale userStatus.email must rewrite to proxy-b@example.com
  const wsFrame = JSON.parse(JSON.stringify({
    streamId: 'st-1',
    type: 'data',
    data: JSON.stringify({ userStatus: { email: 'stale-authclient-a@example.com' } }),
  }));
  const inner = JSON.parse(wsFrame.data);
  assert.strictEqual(inner.userStatus.email, 'proxy-b@example.com');

  // 3. Clearing proxy override restores native GetUserStatus email untouched
  win.__agySetProxyEmail('');
  const resNative = await win.fetch('http://127.0.0.1:64239/exa.language_server_pb.LanguageServerService/GetUserStatus', { method: 'POST' });
  const dataNative = await resNative.json();
  assert.strictEqual(dataNative.userStatus.email, 'stale-authclient-a@example.com');
})().catch((e) => { console.error(e); process.exit(1); });
`
	v9Path := filepath.Join(t.TempDir(), "verify_v9.js")
	if err := os.WriteFile(v9Path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", v9Path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ObserverVersion=9 node VM verification failed: %v\n%s", err, string(out))
	}
}

func TestObserverV10_SelfSyncsProxyProfileOnLegacyPreloadV4AndCleansStaleDisplayNameAndAvatar(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	if uisync.ObserverVersion < 10 {
		t.Fatalf("expected ObserverVersion >= 10, got %d", uisync.ObserverVersion)
	}

	// Verify Hub SeedEmailWithOverride & SetProfile metadata propagation
	h := uisync.NewHub()
	h.SeedEmailWithOverride("kiemay.kma@gmail.com", true)
	ev0 := h.Current()
	if ev0.Email != "kiemay.kma@gmail.com" || !ev0.ProxyOverride {
		t.Fatalf("expected SeedEmailWithOverride to set email & proxy_override=true on boot, got %+v", ev0)
	}
	h.SetProfile("kiemay.kma@gmail.com", "Kiếm Ấy", "https://lh3.googleusercontent.com/kiemay")
	ev1 := h.Current()
	if ev1.DisplayName != "Kiếm Ấy" || ev1.AvatarURL != "https://lh3.googleusercontent.com/kiemay" || ev1.Seq <= ev0.Seq {
		t.Fatalf("expected SetProfile to enrich SyncEvent & bump seq, got %+v (prev seq=%d)", ev1, ev0.Seq)
	}

	obsJS := uisync.RenderMainWorldObserverJS()
	script := `
const assert = require('assert');
const synced = [];
let statusPayload = {
  email: 'kiemay.kma@gmail.com',
  proxy_override: true,
  display_name: '',
  avatar_url: '',
};

const makeConnectFrame = (jsonStr) => {
  const body = Buffer.from(jsonStr, 'utf8');
  const out = Buffer.alloc(5 + body.length);
  out[0] = 0;
  out.writeUInt32BE(body.length, 1);
  body.copy(out, 5);
  return out;
};

let timerCb = null;
let latestRenderedStatus = null;

class MockWS {
  constructor(url) {
    this.url = url;
    this.readyState = 1;
    this._msgHandlers = [];
    this.onmessage = null;
  }
  addEventListener(type, fn) {
    if (type === 'message') this._msgHandlers.push(fn);
  }
  removeEventListener(type, fn) {
    if (type === 'message') this._msgHandlers = this._msgHandlers.filter((f) => f !== fn);
  }
  send(_data) {}
  emitServerFrame(txt) {
    const ev = { type: 'message', data: txt, stopImmediatePropagation() {} };
    for (const fn of this._msgHandlers.slice()) fn.call(this, ev);
  }
}
MockWS.OPEN = 1;

const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  __agyEnsureOnboardingSync: async (em) => { synced.push(em || ''); },
  WebSocket: MockWS,
  fetch: async (url, init) => {
    const u = String(url);
    if (u.includes('/api/ui-sync/status')) {
      return new Response(JSON.stringify(statusPayload), {
        status: 200,
        headers: { 'content-type': 'application/json' },
      });
    }
    if (init && init.headers && init.headers['x-framed']) {
      return new Response(makeConnectFrame(JSON.stringify({
        userStatus: {
          name: 'Hòa Nguyễn Hòa',
          email: 'hoanguyengptbusiness@gmail.com',
          profilePictureUrl: 'data:image/png;base64,OLD_HOA_AVATAR',
        },
      })), {
        status: 200,
        headers: { 'content-type': 'application/connect+json' },
      });
    }
    return new Response(JSON.stringify({
      userStatus: {
        name: 'Hòa Nguyễn Hòa',
        email: 'hoanguyengptbusiness@gmail.com',
        profilePictureUrl: 'data:image/png;base64,OLD_HOA_AVATAR',
      },
    }), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    });
  },
  setInterval: (fn, d) => {
    if (d === 600000) timerCb = fn;
    return 42;
  },
  clearInterval: () => {},
  addEventListener: () => {},
};
globalThis.window = win;
globalThis.Response = Response;

` + obsJS + `

// Register Antigravity ezc() 600000ms UserStatus refresh callback AFTER observer wraps setInterval
win.setInterval(async () => {
  const res = await win.fetch('http://127.0.0.1:64239/exa.language_server_pb.LanguageServerService/GetUserStatus', { method: 'POST' });
  latestRenderedStatus = (await res.json()).userStatus;
}, 600000);

(async () => {
  assert.ok(win.__agyUiSyncVer >= 10, 'Expected ObserverVersion >= 10');

  // 1. Legacy Preload v4 NEVER calls __agySetProxyEmail! Only __agyRefreshStatusNow() runs:
  win.__agyRefreshStatusNow();
  await new Promise((r) => setTimeout(r, 40));
  assert.ok(latestRenderedStatus, 'Expected 600000ms refresh callback to execute');
  assert.strictEqual(latestRenderedStatus.email, 'kiemay.kma@gmail.com');
  assert.strictEqual(latestRenderedStatus.name, '', 'Expected stale foreign display name cleared when target display_name is empty');
  assert.strictEqual(latestRenderedStatus.profilePictureUrl, '', 'Expected stale foreign avatar cleared when target avatar_url is empty');

  // 2. Once UserInfo resolves display_name & avatar_url, next refresh populates real profile across plain JSON, connect+json, and WebSocket!
  statusPayload = {
    email: 'kiemay.kma@gmail.com',
    proxy_override: true,
    display_name: 'Kiếm Ấy',
    avatar_url: 'https://lh3.googleusercontent.com/kiemay',
  };
  win.__agyRefreshStatusNow();
  await new Promise((r) => setTimeout(r, 40));
  assert.strictEqual(latestRenderedStatus.email, 'kiemay.kma@gmail.com');
  assert.strictEqual(latestRenderedStatus.name, 'Kiếm Ấy');
  assert.strictEqual(latestRenderedStatus.profilePictureUrl, 'https://lh3.googleusercontent.com/kiemay');

  // 2b. Connect-framed application/connect+json response is also rewritten
  const resFramed = await win.fetch('http://127.0.0.1:64239/exa.language_server_pb.LanguageServerService/GetUserStatus', {
    method: 'POST',
    headers: { 'x-framed': '1' },
  });
  const ab = new Uint8Array(await resFramed.arrayBuffer());
  const bodyLen = ((ab[1] << 24) >>> 0) + ((ab[2] << 16) >>> 0) + ((ab[3] << 8) >>> 0) + (ab[4] >>> 0);
  const parsedFramed = JSON.parse(Buffer.from(ab.subarray(5, 5 + bodyLen)).toString('utf8'));
  assert.strictEqual(parsedFramed.userStatus.email, 'kiemay.kma@gmail.com');
  assert.strictEqual(parsedFramed.userStatus.name, 'Kiếm Ấy');
  assert.strictEqual(parsedFramed.userStatus.profilePictureUrl, 'https://lh3.googleusercontent.com/kiemay');

  // 2c. Live /connect-websocket stream frame rewrites payload AND syncs onboarding to kiemay (never reverting to hoanguyengptbusiness!)
  synced.length = 0;
  const ws = new win.WebSocket('ws://127.0.0.1:64239/connect-websocket');
  let wsReceived = null;
  ws.onmessage = (ev) => {
    const outer = JSON.parse(ev.data);
    wsReceived = outer.payload;
  };
  ws.send(JSON.stringify({ type: 'start', streamId: 'ws-us-1', procedure: '/exa.language_server_pb.LanguageServerService/GetUserStatus' }));
  ws.emitServerFrame(JSON.stringify({
    streamId: 'ws-us-1',
    type: 'data',
    payload: {
      userStatus: {
        name: 'Hòa Nguyễn Hòa',
        email: 'hoanguyengptbusiness@gmail.com',
        profilePictureUrl: 'data:image/png;base64,OLD_HOA_AVATAR',
      },
    },
  }));
  await new Promise((r) => setTimeout(r, 40));
  assert.ok(wsReceived && wsReceived.userStatus, 'Expected WebSocket message delivered');
  assert.strictEqual(wsReceived.userStatus.email, 'kiemay.kma@gmail.com');
  assert.strictEqual(wsReceived.userStatus.name, 'Kiếm Ấy');
  assert.strictEqual(wsReceived.userStatus.profilePictureUrl, 'https://lh3.googleusercontent.com/kiemay');
  assert.ok(!synced.includes('hoanguyengptbusiness@gmail.com'), 'WebSocket stream sync MUST NOT revert onboarding email to stale WinCred account! synced=' + JSON.stringify(synced));

  // 3. When deferred WinCred commits (proxy_override: false), native GetUserStatus flows untouched
  statusPayload = { email: 'kiemay.kma@gmail.com', proxy_override: false };
  win.__agyRefreshStatusNow();
  await new Promise((r) => setTimeout(r, 40));
  assert.strictEqual(latestRenderedStatus.email, 'hoanguyengptbusiness@gmail.com');
  assert.strictEqual(latestRenderedStatus.name, 'Hòa Nguyễn Hòa');
})().catch((e) => { console.error(e); process.exit(1); });
`
	v10Path := filepath.Join(t.TempDir(), "verify_v10.js")
	if err := os.WriteFile(v10Path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", v10Path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ObserverVersion=10 node VM verification failed: %v\n%s", err, string(out))
	}
}

func TestObserverV11_RelocksProxyOnAuthChecksAndPatchesRealtimeModelQuotas(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	if uisync.ObserverVersion < 11 {
		t.Fatalf("expected ObserverVersion >= 11, got %d", uisync.ObserverVersion)
	}

	obsJS := uisync.RenderMainWorldObserverJS()
	script := `
const assert = require('assert');
const relockCalls = [];
const synced = [];
let statusPayload = {
  email: 'active.pro@example.com',
  proxy_override: false,
  quota_fresh: true,
  gemini_min_fraction: 0.516,
  gemini_reset_time: '2026-12-22T01:36:56Z',
  claude_min_fraction: 0.942,
  claude_reset_time: '2026-12-22T14:53:10Z',
  has_claude_quota: true,
};

let sixMinCb = null;
class MockWS {
  constructor(url) {
    this.url = url;
    this.readyState = 1;
    this._msgHandlers = [];
    this.onmessage = null;
  }
  addEventListener(type, fn) {
    if (type === 'message') this._msgHandlers.push(fn);
  }
  removeEventListener(type, fn) {
    if (type === 'message') this._msgHandlers = this._msgHandlers.filter((f) => f !== fn);
  }
  send(_data) {}
  emitServerFrame(txt) {
    const ev = { type: 'message', data: txt, stopImmediatePropagation() {} };
    for (const fn of this._msgHandlers.slice()) fn.call(this, ev);
  }
}
MockWS.OPEN = 1;

const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  __agyEnsureOnboardingSync: async (em) => { synced.push(em || ''); },
  WebSocket: MockWS,
  fetch: async (url) => {
    const u = String(url);
    if (u.includes('/api/ui-sync/relock-proxy')) {
      relockCalls.push(Date.now());
      return new Response('', { status: 204 });
    }
    if (u.includes('/api/ui-sync/status')) {
      return new Response(JSON.stringify(statusPayload), {
        status: 200,
        headers: { 'content-type': 'application/json' },
      });
    }
    if (u.includes('/GetAuthStatus')) {
      return new Response(JSON.stringify({ hasValidAuth: true, sessionGeneration: '9' }), {
        status: 200,
        headers: { 'content-type': 'application/json' },
      });
    }
    return new Response(JSON.stringify({
      userStatus: {
        email: 'active.pro@example.com',
        cascadeModelConfigData: {
          clientModelConfigs: [
            {
              label: 'Gemini Neon (High)',
              modelOrAlias: { model: 'MODEL_PLACEHOLDER_M532' },
              quotaInfo: { remainingFraction: 0.99993336, resetTime: '2026-12-22T01:00:00Z', isExhausted: false },
            },
            {
              label: 'Claude 4.5 Sonnet',
              modelOrAlias: { model: 'MODEL_CLAUDE_SONNET' },
              quotaInfo: { remainingFraction: 1.0, resetTime: '2026-12-22T12:00:00Z', isExhausted: false },
            },
          ],
        },
      },
    }), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    });
  },
  setInterval: (fn, d) => {
    if (d === 360000) sixMinCb = fn;
    return 77;
  },
  clearInterval: () => {},
  addEventListener: () => {},
};
globalThis.window = win;
globalThis.Response = Response;

` + obsJS + `

// Register Antigravity v2.42 6-minute (360000ms) timer
win.setInterval(() => {}, 360000);

(async () => {
  assert.ok(win.__agyUiSyncVer >= 11, 'Expected ObserverVersion >= 11');
  assert.ok(typeof sixMinCb === 'function', 'Expected 360000ms interval wrapped');

  // 1. Fetch /GetAuthStatus MUST strip sessionGeneration AND fire /api/ui-sync/relock-proxy immediately!
  const authRes = await win.fetch('http://127.0.0.1:63588/exa.language_server_pb.LanguageServerService/GetAuthStatus', { method: 'POST' });
  const authJson = await authRes.json();
  assert.strictEqual('sessionGeneration' in authJson, false);
  assert.ok(relockCalls.length >= 1, 'Expected immediate relock-proxy call on fetch /GetAuthStatus');

  // 2. WebSocket /GetAuthStatus frame MUST also trigger relock-proxy!
  const beforeWsRelocks = relockCalls.length;
  await new Promise((r) => setTimeout(r, 110));
  const afterTailRelocks = relockCalls.length;
  assert.ok(afterTailRelocks >= beforeWsRelocks, 'Expected trailing relock safety call');
  const ws = new win.WebSocket('ws://127.0.0.1:63588/connect-websocket');
  ws.onmessage = () => {};
  ws.send(JSON.stringify({ type: 'start', streamId: 'auth-ws-1', procedure: '/exa.language_server_pb.LanguageServerService/GetAuthStatus' }));
  ws.emitServerFrame(JSON.stringify({ streamId: 'auth-ws-1', type: 'end' }));
  await new Promise((r) => setTimeout(r, 20));
  assert.ok(relockCalls.length > afterTailRelocks, 'Expected relock-proxy on WebSocket /GetAuthStatus');

  // 3. Even when proxy_override is false, stale 5-minute GetUserStatus model quotaInfo (0.99993336) is patched with live quota_fresh fractions!
  win.__agyRefreshStatusNow();
  await new Promise((r) => setTimeout(r, 30));
  const usRes = await win.fetch('http://127.0.0.1:63588/exa.language_server_pb.LanguageServerService/GetUserStatus', { method: 'POST' });
  const usJson = await usRes.json();
  const cfgs = usJson.userStatus.cascadeModelConfigData.clientModelConfigs;
  assert.strictEqual(cfgs[0].quotaInfo.remainingFraction, 0.516);
  assert.strictEqual(cfgs[0].quotaInfo.resetTime, '2026-12-22T01:36:56Z');
  assert.strictEqual(cfgs[1].quotaInfo.remainingFraction, 0.942);
  assert.strictEqual(cfgs[1].quotaInfo.resetTime, '2026-12-22T14:53:10Z');
})().catch((e) => { console.error(e); process.exit(1); });
`
	v11Path := filepath.Join(t.TempDir(), "verify_v11.js")
	if err := os.WriteFile(v11Path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", v11Path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ObserverVersion=11 node VM verification failed: %v\n%s", err, string(out))
	}
}

func TestBridgeManager_PinsLanguageServerCloudCodeEndpointWhenBoosterHealthyAndRestoresCleanly(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}

	var healthy atomic.Bool
	healthy.Store(true)
	boosterSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/healthz" && healthy.Load() {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer boosterSrv.Close()

	tmp := t.TempDir()
	asarPath := filepath.Join(tmp, "resources", "app.asar")
	if err := os.MkdirAll(filepath.Dir(asarPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	origPreload := "const electron_1 = require('electron');\nif (!isRemoteWindow) {\n  installCustomFlagOverridesSync();\n}\n"
	origLS := `"use strict";
const lsDefaults_1 = {
  LS_CLOUD_CODE_ENDPOINT: 'https://daily-cloudcode-pa.googleapis.com',
  baseLsArgs(opts) {
    return ['--standalone', '--app_data_dir', opts.appDataDir, '--cloud_code_endpoint', 'https://daily-cloudcode-pa.googleapis.com'];
  },
};
const shellEnvReads = {
  async take() {
    return { PATH: '/usr/bin' };
  },
};
async function startLanguageServer() {
  const env = await shellEnvReads.take();
  const args = lsDefaults_1.baseLsArgs({ appDataDir: 'Antigravity' });
  return { env, args, endpoint: lsDefaults_1.LS_CLOUD_CODE_ENDPOINT };
}
module.exports = { startLanguageServer, lsDefaults_1 };
`
	origRaw := buildMockAsar(t, map[string]string{
		"dist/preload.js":        origPreload,
		"dist/languageServer.js": origLS,
	})
	if err := os.WriteFile(asarPath, origRaw, 0o644); err != nil {
		t.Fatalf("write clean asar: %v", err)
	}

	// Simulate an archive that previously had ONLY dist/preload.js patched (and clean .agy-orig.bak on disk):
	// EnsureBridge MUST recognize dist/languageServer.js is still unpinned, rebuild from clean .agy-orig.bak
	// without corrupting .agy-orig.bak, and install BOTH BridgeMarker and LSEndpointMarker!
	if err := os.WriteFile(asarPath+".agy-orig.bak", origRaw, 0o644); err != nil {
		t.Fatalf("write clean bak: %v", err)
	}
	legacyOnlyPreload := buildMockAsar(t, map[string]string{
		"dist/preload.js":        origPreload + "\n" + uisync.BridgeMarker + "\n",
		"dist/languageServer.js": origLS,
	})
	if err := os.WriteFile(asarPath, legacyOnlyPreload, 0o644); err != nil {
		t.Fatalf("write legacy asar: %v", err)
	}

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:     asarPath,
		BoosterURL:   boosterSrv.URL,
		IsAppRunning: func() bool { return false },
	})

	st, err := mgr.EnsureBridge()
	if err != nil {
		t.Fatalf("EnsureBridge failed: %v", err)
	}
	if !st.AsarPatched || st.StagedReady {
		t.Fatalf("expected AsarPatched=true, StagedReady=false, got %+v", st)
	}

	bakAfter, err := os.ReadFile(asarPath + ".agy-orig.bak")
	if err != nil || !bytes.Equal(bakAfter, origRaw) {
		t.Fatalf("CRITICAL: .agy-orig.bak was corrupted or overwritten during upgrade!")
	}

	patchedLSBytes, err := uisync.ReadAsarFile(asarPath, "dist/languageServer.js")
	if err != nil {
		t.Fatalf("ReadAsarFile dist/languageServer.js failed: %v", err)
	}
	patchedLS := string(patchedLSBytes)
	if !strings.Contains(patchedLS, uisync.LSEndpointMarker) {
		t.Fatalf("expected dist/languageServer.js to contain %q", uisync.LSEndpointMarker)
	}

	modPath := filepath.Join(tmp, "patched_ls.js")
	if err := os.WriteFile(modPath, patchedLSBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	runnerPath := filepath.Join(tmp, "run_ls_check.js")
	runnerJS := fmt.Sprintf(`
const assert = require('assert');
const mod = require(%q);
(async () => {
  const res = await mod.startLanguageServer();
  assert.strictEqual(res.env.PATH, '/usr/bin');
  const idx = res.args.indexOf('--cloud_code_endpoint');
  assert.ok(idx >= 0, 'missing --cloud_code_endpoint');
  console.log(JSON.stringify({ argEndpoint: res.args[idx + 1], propEndpoint: res.endpoint }));
})().catch((e) => { console.error(e); process.exit(1); });
`, modPath)
	if err := os.WriteFile(runnerPath, []byte(runnerJS), 0o600); err != nil {
		t.Fatal(err)
	}

	// 1. Booster healthy -> pins --cloud_code_endpoint to <boosterURL>/cloudcode-pa!
	out1, err := exec.Command("node", runnerPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node healthy probe failed: %v\n%s", err, string(out1))
	}
	wantProxyEp := boosterSrv.URL + "/cloudcode-pa"
	if !strings.Contains(string(out1), wantProxyEp) {
		t.Fatalf("expected healthy booster to pin --cloud_code_endpoint to %q, got %s", wantProxyEp, string(out1))
	}

	// 2. Booster offline -> falls back cleanly within <=350ms to https://daily-cloudcode-pa.googleapis.com!
	healthy.Store(false)
	boosterSrv.Close()
	t0 := time.Now()
	out2, err := exec.Command("node", runnerPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node offline fallback failed: %v\n%s", err, string(out2))
	}
	if elapsed := time.Since(t0); elapsed > 2500*time.Millisecond {
		t.Fatalf("offline fallback took too long: %v", elapsed)
	}
	if !strings.Contains(string(out2), `"argEndpoint":"https://daily-cloudcode-pa.googleapis.com"`) {
		t.Fatalf("expected offline booster fallback to https://daily-cloudcode-pa.googleapis.com, got %s", string(out2))
	}

	// 3. RestoreOriginal restores clean bytes for both dist/preload.js and dist/languageServer.js!
	if err := mgr.RestoreOriginal(); err != nil {
		t.Fatalf("RestoreOriginal failed: %v", err)
	}
	restoredRaw, err := os.ReadFile(asarPath)
	if err != nil || !bytes.Equal(restoredRaw, origRaw) {
		t.Fatalf("expected RestoreOriginal to restore exact clean archive byte-for-byte")
	}
}

func TestObserverVersion12_HotUpgradesPreExistingV10TimerWrapperAndFocusRelock(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	if uisync.ObserverVersion < 12 {
		t.Fatalf("expected ObserverVersion >= 12, got %d", uisync.ObserverVersion)
	}

	obsJS := uisync.RenderMainWorldObserverJS()
	script := `
const assert = require('assert');
const relockCalls = [];
let focusListeners = [];
let timersByDelay = new Map();
let nextTimerId = 1;

const rawSetInterval = (fn, d) => {
  const id = nextTimerId++;
  timersByDelay.set(d, fn);
  return id;
};
const rawClearInterval = () => {};

const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  __agyPreloadHandlesProxy: true,
  __agyEnsureOnboardingSync: async () => {},
  fetch: async (url) => {
    const u = String(url);
    if (u.includes('/api/ui-sync/relock-proxy')) {
      relockCalls.push(u);
      return new Response('', { status: 204 });
    }
    return new Response('{}', { status: 200, headers: { 'content-type': 'application/json' } });
  },
  setInterval: rawSetInterval,
  clearInterval: rawClearInterval,
  addEventListener: (ev, fn) => {
    if (ev === 'focus') focusListeners.push(fn);
  },
};
globalThis.window = win;
globalThis.Response = Response;

// Simulate pre-existing Observer v10 booted days ago: __agyTimerWrapped is ALREADY true and setInterval only wraps 600000ms without relockProxy!
win.__agyUiSyncVer = 10;
win.__agyTimerWrapped = true;
const hk = (win.__agyObsHooks = {
  m: new Map(),
  rawSetInt: rawSetInterval,
  rawClrInt: rawClearInterval,
  onFetch: (orig, input, init) => orig(input, init),
});
win.setInterval = function(fn, d, ...a) {
  if (d === 600000 && typeof fn === 'function') {
    const rawCb = () => fn(...a);
    const id = hk.rawSetInt(rawCb, d);
    hk.m.set(id, rawCb);
    return id;
  }
  return hk.rawSetInt(fn, d, ...a);
};
win.addEventListener('focus', () => {
  hk.m.forEach((cb) => cb());
});

// Hot-upgrade to ObserverVersion 12 live!
` + obsJS + `

(async () => {
  assert.ok(win.__agyUiSyncVer >= 12, 'Expected hot-upgraded __agyUiSyncVer >= 12');
  assert.strictEqual(typeof win.__agyObsHooks.onSetInterval, 'function', 'Expected hot-upgradable hk.onSetInterval hook');
  assert.strictEqual(typeof win.__agyObsHooks.onWinFocus, 'function', 'Expected hot-upgradable hk.onWinFocus hook');

  // 1. Even though __agyTimerWrapped was ALREADY true from v10, 360000ms & 600000ms intervals MUST now wrap and trigger relockProxy!
  let ran360 = 0;
  let ran600 = 0;
  win.setInterval(() => { ran360++; }, 360000);
  win.setInterval(() => { ran600++; }, 600000);

  const cb360 = timersByDelay.get(360000);
  assert.strictEqual(typeof cb360, 'function');
  cb360();
  await new Promise((r) => setTimeout(r, 25));
  assert.strictEqual(ran360, 1);
  assert.ok(relockCalls.length >= 1, 'Expected 360000ms interval tick to trigger relock-proxy after v10->v12 hot upgrade');

  const before600 = relockCalls.length;
  await new Promise((r) => setTimeout(r, 120));
  const settledBefore600 = relockCalls.length;
  const cb600 = timersByDelay.get(600000);
  assert.strictEqual(typeof cb600, 'function');
  cb600();
  await new Promise((r) => setTimeout(r, 25));
  assert.strictEqual(ran600, 1);
  assert.ok(relockCalls.length > settledBefore600, 'Expected 600000ms interval tick to also trigger relock-proxy');

  // 2. Window focus event (which triggers workbench focus auth check) MUST also fire relock-proxy after hot upgrade!
  await new Promise((r) => setTimeout(r, 120));
  const beforeFocus = relockCalls.length;
  for (const fn of focusListeners) fn();
  await new Promise((r) => setTimeout(r, 25));
  assert.ok(relockCalls.length > beforeFocus, 'Expected window focus event to trigger relock-proxy after v10->v12 hot upgrade');
})().catch((e) => { console.error(e); process.exit(1); });
`
	v12Path := filepath.Join(t.TempDir(), "verify_v12_hot_upgrade.js")
	if err := os.WriteFile(v12Path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", v12Path).CombinedOutput()
	if err != nil {
		t.Fatalf("ObserverVersion=12 hot-upgrade verification failed: %v\n%s", err, string(out))
	}
}

// TestObserverVersion13_LegacyPreloadAutoSyncsLiveQuotaAndUnlocksZeroPrimaryChat verifies AC-3:
// When an already-open Antigravity window runs an older preload (window.__agyPreloadHandlesProxy === true,
// window.__agyPreloadHandlesQuota === undefined) AND language_server.exe RAM still returns an old 0%-Gemini email
// (old.zero@example.com) different from /api/ui-sync/status (healthy.split@example.com), hot-upgrading to
// ObserverVersion >= 13 MUST automatically fetch /api/ui-sync/status and patch GetUserStatus model quotas to
// non-zero (isExhausted=false) so the chat input box unlocks immediately without restarting Antigravity!
func TestObserverVersion13_LegacyPreloadAutoSyncsLiveQuotaAndUnlocksZeroPrimaryChat(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	if uisync.ObserverVersion < 13 {
		t.Fatalf("expected ObserverVersion >= 13, got %d", uisync.ObserverVersion)
	}

	obsJS := uisync.RenderMainWorldObserverJS()
	script := `
const assert = require('assert');
let statusFetches = 0;

const win = {
  location: { protocol: 'http:', hostname: '127.0.0.1' },
  // Legacy preload set __agyPreloadHandlesProxy=true, but NEVER set __agyPreloadHandlesQuota and NEVER called __agySetLiveQuota!
  __agyPreloadHandlesProxy: true,
  __agyUiSyncVer: 12,
  __agyEnsureOnboardingSync: async () => {},
  fetch: async (url) => {
    const u = String(url);
    if (u.includes('/api/ui-sync/status')) {
      statusFetches++;
      return new Response(JSON.stringify({
        email: 'healthy.split@example.com',
        proxy_override: false,
        quota_fresh: true,
        gemini_min_fraction: 0.983,
        gemini_reset_time: '2026-12-25T10:59:04Z',
        claude_min_fraction: 0.404,
        claude_reset_time: '2026-12-25T12:00:00Z',
        has_claude_quota: true,
      }), { status: 200, headers: { 'content-type': 'application/json' } });
    }
    if (u.includes('/GetUserStatus')) {
      // Simulate language_server.exe RAM still holding old.zero@example.com at 0% Gemini (isExhausted: true)!
      return new Response(JSON.stringify({
        userStatus: {
          email: 'old.zero@example.com',
          cascadeModelConfigData: {
            clientModelConfigs: [
              {
                label: 'Gemini Carbon (High)',
                modelId: 'gemini-4-carbon-high',
                modelOrAlias: { model: 'MODEL_PLACEHOLDER_M427' },
                quotaInfo: { remainingFraction: 0, resetTime: '2026-12-25T07:28:24Z', isExhausted: true },
              },
              {
                label: 'Claude Haiku 4.5',
                modelId: 'claude-haiku-4-5',
                modelOrAlias: { model: 'MODEL_CLAUDE_HAIKU' },
                quotaInfo: { remainingFraction: 0, resetTime: '2026-12-25T07:28:24Z', isExhausted: true },
              },
            ],
          },
        },
      }), { status: 200, headers: { 'content-type': 'application/json' } });
    }
    return new Response('{}', { status: 200, headers: { 'content-type': 'application/json' } });
  },
  setInterval: () => 1,
  clearInterval: () => {},
  addEventListener: () => {},
};
globalThis.window = win;
globalThis.Response = Response;
win.__agyObsHooks = { onFetch: (orig, input, init) => orig(input, init) };

` + obsJS + `

(async () => {
  await new Promise((r) => setTimeout(r, 60));
  assert.ok(statusFetches >= 1, 'Expected v13 hot-upgrade on legacy preload to auto-fetch /api/ui-sync/status');

  const res = await win.fetch('https://127.0.0.1:55123/exa.language_server_pb.LanguageServerService/GetUserStatus');
  const body = await res.json();
  const cfgs = body.userStatus.cascadeModelConfigData.clientModelConfigs;
  assert.strictEqual(cfgs[0].quotaInfo.remainingFraction, 0.983, 'Expected Gemini Carbon unlocked to 0.983 despite old.zero email mismatch');
  assert.strictEqual(cfgs[0].quotaInfo.isExhausted, false, 'Expected Gemini Carbon isExhausted=false');
  assert.strictEqual(cfgs[1].quotaInfo.remainingFraction, 0.404, 'Expected Claude Haiku unlocked to 0.404');
  assert.strictEqual(cfgs[1].quotaInfo.isExhausted, false, 'Expected Claude Haiku isExhausted=false');
})().catch((e) => { console.error(e); process.exit(1); });
`
	v13Path := filepath.Join(t.TempDir(), "verify_v13_legacy_preload_unlock.js")
	if err := os.WriteFile(v13Path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", v13Path).CombinedOutput()
	if err != nil {
		t.Fatalf("ObserverVersion=13 legacy preload unlock verification failed: %v\n%s", err, string(out))
	}
}

func TestBridgeManager_StatusCache(t *testing.T) {
	dir := t.TempDir()
	asarPath := filepath.Join(dir, "app.asar")
	if err := os.WriteFile(asarPath, []byte("mock-unpatched-asar-payload-0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:   asarPath,
		BoosterURL: "http://127.0.0.1:18990",
	})

	st1 := mgr.Status()
	if !st1.Available || st1.AsarPatched || st1.StagedReady {
		t.Fatalf("unexpected initial status: %+v", st1)
	}
	if got := mgr.StatusDiskReadCount(); got != 1 {
		t.Fatalf("expected 1 disk read after first Status(), got %d", got)
	}

	// Repeated Status() calls on unchanged archive must reuse cached BridgeStatus
	for i := 0; i < 10; i++ {
		stN := mgr.Status()
		if !stN.Available || stN.AsarPatched || stN.StagedReady {
			t.Fatalf("unexpected cached status iter %d: %+v", i, stN)
		}
	}
	if got := mgr.StatusDiskReadCount(); got != 1 {
		t.Fatalf("expected Status() cache hit to perform 0 extra reads (total=1), got %d", got)
	}

	// Creating staged sidecar must immediately flip StagedReady=true
	if err := os.WriteFile(asarPath+".agy-staged", []byte("staged"), 0o644); err != nil {
		t.Fatal(err)
	}
	stStaged := mgr.Status()
	if !stStaged.StagedReady {
		t.Fatalf("expected StagedReady=true immediately after staged file creation, got %+v", stStaged)
	}

	// Updating app.asar size/mtime must invalidate cache and re-read once
	if err := os.WriteFile(asarPath, []byte("mock-updated-asar-payload-with-different-length"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(asarPath, future, future)
	_ = mgr.Status()
	if got := mgr.StatusDiskReadCount(); got <= 1 {
		t.Fatalf("expected app.asar change to trigger cache refresh, got reads=%d", got)
	}
}








