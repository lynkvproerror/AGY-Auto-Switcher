package uisync_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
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
  await new Promise((r) => setTimeout(r, 140));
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

