package uisync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"as-oauth-booster/internal/idlegate"
)

// BridgeMarker identifies preload bundles configured with the V2 preventive IPC storage + UI status observer.
const BridgeMarker = "/* AGY_ZERO_RELOAD_UI_SYNC_V2 */"

const bridgeMarkerPrefix = "/* AGY_ZERO_RELOAD_UI_SYNC_V"

// LSEndpointMarker identifies dist/languageServer.js bundles configured with health-probed --cloud_code_endpoint pinning.
const LSEndpointMarker = "/* AGY_LS_ENDPOINT_PIN_V1 */"

const lsEndpointMarkerPrefix = "/* AGY_LS_ENDPOINT_PIN_V"

const asarBlockSize = 4 * 1024 * 1024

// BridgeConfig configures paths and lifecycle callbacks for BridgeManager.
type BridgeConfig struct {
	AsarPath           string
	BoosterURL         string
	PendingUpdaterDir  string
	IsAppRunning       func() bool
	IsUpdaterRunning   func() bool
	StopUIWindow       func(ctx context.Context) error
	RunUpdateInstaller func(ctx context.Context, exePath string, args ...string) error
	StartUIWindow      func(ctx context.Context) error
	RestartUIWindow    func(ctx context.Context) error
}

// BridgeStatus summarizes on-disk archive state for API telemetry.
type BridgeStatus struct {
	Available   bool   `json:"available"`
	AsarPatched bool   `json:"asar_patched"`
	StagedReady bool   `json:"staged_ready"`
	BackupReady bool   `json:"backup_ready"`
	LastMessage string `json:"last_message,omitempty"`
}

type fileStatKey struct {
	exists  bool
	size    int64
	modNano int64
}

type statusCacheKey struct {
	asarPath   string
	boosterURL string
	asar       fileStatKey
	backup     fileStatKey
	staged     fileStatKey
}

func statFileKey(path string) fileStatKey {
	info, err := os.Stat(path)
	if err != nil {
		return fileStatKey{}
	}
	return fileStatKey{
		exists:  true,
		size:    info.Size(),
		modNano: info.ModTime().UnixNano(),
	}
}

// BridgeManager manages non-disruptive staging, atomic swap, and backup restoration of the UI bundle.
type BridgeManager struct {
	mu              sync.Mutex
	activating      atomic.Int32
	cfg             BridgeConfig
	hasStatusCache  bool
	statusKey       statusCacheKey
	cachedStatus    BridgeStatus
	statusDiskReads atomic.Int64
}

// StatusDiskReadCount returns how many times Status() read app.asar from disk.
func (m *BridgeManager) StatusDiskReadCount() int64 {
	if m == nil {
		return 0
	}
	return m.statusDiskReads.Load()
}

func (m *BridgeManager) invalidateStatusCacheLocked() {
	m.hasStatusCache = false
}

// DefaultAntigravityAsarPath locates the standard local installation archive path on Windows.
func DefaultAntigravityAsarPath() string {
	localApp := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(localApp) == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			localApp = filepath.Join(home, "AppData", "Local")
		}
	}
	if localApp == "" {
		return ""
	}
	p := filepath.Join(localApp, "Programs", "Antigravity", "resources", "app.asar")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return p
}

// DefaultPendingUpdaterDir returns electron-updater's pending NSIS download folder on Windows.
func DefaultPendingUpdaterDir() string {
	localApp := os.Getenv("LOCALAPPDATA")
	if strings.TrimSpace(localApp) == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			localApp = filepath.Join(home, "AppData", "Local")
		}
	}
	if localApp == "" {
		return ""
	}
	return filepath.Join(localApp, "antigravity-updater", "pending")
}

type pendingUpdateInfo struct {
	FileName string `json:"fileName"`
	Sha512   string `json:"sha512"`
}

// ResolvePendingUpdateInstaller inspects pendingDir/update-info.json and returns the verified NSIS installer path
// (verifying full SHA-512 digest when present so partial or corrupted downloads are never executed).
func ResolvePendingUpdateInstaller(pendingDir string) string {
	dir := strings.TrimSpace(pendingDir)
	if dir == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(dir, "update-info.json"))
	if err != nil {
		return ""
	}
	var info pendingUpdateInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return ""
	}
	fn := strings.TrimSpace(info.FileName)
	if fn == "" || filepath.Base(fn) != fn || !strings.HasSuffix(strings.ToLower(fn), ".exe") {
		return ""
	}
	full := filepath.Join(dir, fn)
	st, err := os.Stat(full)
	if err != nil || st.IsDir() || st.Size() <= 0 {
		return ""
	}
	if expB64 := strings.TrimSpace(info.Sha512); expB64 != "" {
		expBytes, decErr := base64.StdEncoding.DecodeString(expB64)
		if decErr != nil {
			expBytes, decErr = base64.RawStdEncoding.DecodeString(strings.TrimRight(expB64, "="))
		}
		if decErr != nil || len(expBytes) != sha512.Size {
			return ""
		}
		f, openErr := os.Open(full)
		if openErr != nil {
			return ""
		}
		h := sha512.New()
		_, cpErr := io.Copy(h, f)
		_ = f.Close()
		if cpErr != nil || !bytes.Equal(h.Sum(nil), expBytes) {
			return ""
		}
	}
	return full
}

func defaultRunPendingInstaller(ctx context.Context, exePath string, args ...string) error {
	cmd := exec.CommandContext(ctx, exePath, args...)
	cmd.Dir = filepath.Dir(exePath)
	hideConsoleWindow(cmd)
	return cmd.Run()
}

// ApplyPendingNSISUpdate silently executes a verified pending Antigravity NSIS update with [--updated /S]
// (omitting --force-run so Antigravity.exe does NOT auto-launch before BridgeManager patches the new app.asar).
func ApplyPendingNSISUpdate(
	ctx context.Context,
	pendingDir string,
	runFn func(ctx context.Context, exePath string, args ...string) error,
) (bool, error) {
	installer := ResolvePendingUpdateInstaller(pendingDir)
	if installer == "" {
		return false, nil
	}
	if runFn == nil {
		runFn = defaultRunPendingInstaller
	}
	installCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		installCtx, cancel = context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
	}
	if err := runFn(installCtx, installer, "--updated", "/S"); err != nil {
		return false, err
	}
	_ = os.Remove(filepath.Join(pendingDir, "update-info.json"))
	_ = os.Remove(installer)
	return true, nil
}

// isCurrentBridgeOnly reports true strictly when the V2 BridgeMarker is present with no legacy V1 block.
func isCurrentBridgeOnly(preload string) bool {
	return strings.Contains(preload, BridgeMarker) && strings.Count(preload, bridgeMarkerPrefix) == 1
}

// isExactBridgeInstalled reports true strictly when preload contains the exact rendered V2 observer snippet
// for boosterURL with no duplicate or legacy bridge blocks.
func isExactBridgeInstalled(preload string, boosterURL string) bool {
	if !isCurrentBridgeOnly(preload) {
		return false
	}
	return strings.Contains(preload, strings.TrimSpace(renderPreloadObserverSnippet(boosterURL)))
}

// stripAnyBridgeBlock defensively removes any existing AGY_ZERO_RELOAD_UI_SYNC_V* block through EOF
// so V1 and V2 can never execute concurrently inside the same dist/preload.js.
func stripAnyBridgeBlock(preload string) string {
	idx := strings.Index(preload, bridgeMarkerPrefix)
	if idx < 0 {
		return preload
	}
	cleaned := strings.TrimRight(preload[:idx], "\r\n")
	if cleaned == "" {
		return ""
	}
	return cleaned + "\n"
}

func renderLanguageServerEndpointSnippet(boosterURL string) string {
	base := strings.TrimRight(strings.TrimSpace(boosterURL), "/")
	if base == "" {
		base = "http://127.0.0.1:18990"
	}
	return fmt.Sprintf(`%s
;(function () {
  try {
    if (typeof lsDefaults_1 !== 'object' || !lsDefaults_1) return;
    const base = %q;
    const proxyEp = base + "/cloudcode-pa";
    const defaultEp = (typeof lsDefaults_1.LS_CLOUD_CODE_ENDPOINT === 'string' && lsDefaults_1.LS_CLOUD_CODE_ENDPOINT.indexOf('127.0.0.1') === -1 && lsDefaults_1.LS_CLOUD_CODE_ENDPOINT.indexOf('localhost') === -1)
      ? lsDefaults_1.LS_CLOUD_CODE_ENDPOINT
      : "https://daily-cloudcode-pa.googleapis.com";
    const netMod = base.indexOf('https:') === 0 ? require('https') : require('http');
    function probeBooster(timeoutMs) {
      return new Promise((done) => {
        let settled = false;
        const finish = (ok) => { if (!settled) { settled = true; done(ok); } };
        try {
          const req = netMod.get(base + "/api/healthz", { timeout: timeoutMs }, (res) => {
            res.resume();
            finish(res.statusCode >= 200 && res.statusCode < 300);
          });
          req.on('error', () => finish(false));
          req.on('timeout', () => { try { req.destroy(); } catch (_) {} finish(false); });
        } catch (_) {
          finish(false);
        }
      });
    }
    if (typeof shellEnvReads === 'object' && shellEnvReads && typeof shellEnvReads.take === 'function' && !shellEnvReads.take.__agyPinned) {
      const origTake = shellEnvReads.take.bind(shellEnvReads);
      const wrappedTake = async function (...a) {
        const [envRes, alive] = await Promise.all([origTake(...a), probeBooster(350)]);
        lsDefaults_1.LS_CLOUD_CODE_ENDPOINT = alive ? proxyEp : defaultEp;
        return envRes;
      };
      wrappedTake.__agyPinned = true;
      shellEnvReads.take = wrappedTake;
    }
    if (typeof lsDefaults_1.baseLsArgs === 'function' && !lsDefaults_1.baseLsArgs.__agyPinned) {
      const origBaseArgs = lsDefaults_1.baseLsArgs;
      const wrappedArgs = function (opts) {
        const out = origBaseArgs.call(this, opts);
        if (Array.isArray(out)) {
          const idx = out.indexOf('--cloud_code_endpoint');
          if (idx >= 0 && idx + 1 < out.length) {
            out[idx + 1] = lsDefaults_1.LS_CLOUD_CODE_ENDPOINT || defaultEp;
          }
        }
        return out;
      };
      wrappedArgs.__agyPinned = true;
      lsDefaults_1.baseLsArgs = wrappedArgs;
    }
  } catch (_) {}
})();`, LSEndpointMarker, base)
}

func isCurrentLSEndpointOnly(lsJS string) bool {
	return strings.Contains(lsJS, LSEndpointMarker) && strings.Count(lsJS, lsEndpointMarkerPrefix) == 1
}

func isExactLSEndpointInstalled(lsJS string, boosterURL string) bool {
	if !isCurrentLSEndpointOnly(lsJS) {
		return false
	}
	return strings.Contains(lsJS, strings.TrimSpace(renderLanguageServerEndpointSnippet(boosterURL)))
}

func stripAnyLSEndpointBlock(lsJS string) string {
	idx := strings.Index(lsJS, lsEndpointMarkerPrefix)
	if idx < 0 {
		return lsJS
	}
	cleaned := strings.TrimRight(lsJS[:idx], "\r\n")
	if cleaned == "" {
		return ""
	}
	return cleaned + "\n"
}

func isArchiveBridgeInstalledBytes(raw []byte, boosterURL string) bool {
	preloadBytes, err := readAsarFileFromBytes(raw, "dist/preload.js")
	if err != nil || !isExactBridgeInstalled(string(preloadBytes), boosterURL) {
		return false
	}
	if lsBytes, lsErr := readAsarFileFromBytes(raw, "dist/languageServer.js"); lsErr == nil {
		if !isExactLSEndpointInstalled(string(lsBytes), boosterURL) {
			return false
		}
	}
	return true
}

func archiveHasAnyBridgeBytes(raw []byte) bool {
	if pl, err := readAsarFileFromBytes(raw, "dist/preload.js"); err == nil && strings.Contains(string(pl), bridgeMarkerPrefix) {
		return true
	}
	if ls, err := readAsarFileFromBytes(raw, "dist/languageServer.js"); err == nil && strings.Contains(string(ls), lsEndpointMarkerPrefix) {
		return true
	}
	return false
}

// IsBridgeInstalled reports whether asarPath currently contains the latest V2 UI Sync bridge (and no legacy V1 block).
func IsBridgeInstalled(asarPath string) bool {
	if strings.TrimSpace(asarPath) == "" {
		return false
	}
	raw, err := os.ReadFile(asarPath)
	if err != nil {
		return false
	}
	preload, err := readAsarFileFromBytes(raw, "dist/preload.js")
	if err != nil || !isCurrentBridgeOnly(string(preload)) {
		return false
	}
	if ls, lsErr := readAsarFileFromBytes(raw, "dist/languageServer.js"); lsErr == nil {
		if !isCurrentLSEndpointOnly(string(ls)) {
			return false
		}
	}
	return true
}

// NewBridgeManager creates a BridgeManager with production defaults for omitted callbacks.
func NewBridgeManager(cfg BridgeConfig) *BridgeManager {
	if strings.TrimSpace(cfg.BoosterURL) == "" {
		cfg.BoosterURL = "http://127.0.0.1:18990"
	}
	if strings.TrimSpace(cfg.PendingUpdaterDir) == "" {
		defAsar := DefaultAntigravityAsarPath()
		if defAsar != "" && strings.EqualFold(filepath.Clean(cfg.AsarPath), filepath.Clean(defAsar)) {
			cfg.PendingUpdaterDir = DefaultPendingUpdaterDir()
		}
	}
	if cfg.IsAppRunning == nil {
		cfg.IsAppRunning = func() bool {
			alive, _ := idlegate.HasAntigravityDesktopRunning()
			return alive
		}
	}
	if cfg.IsUpdaterRunning == nil {
		cfg.IsUpdaterRunning = func() bool {
			alive, _ := idlegate.HasAntigravityUpdaterRunning()
			return alive
		}
	}
	if cfg.RunUpdateInstaller == nil {
		cfg.RunUpdateInstaller = defaultRunPendingInstaller
	}
	return &BridgeManager{cfg: cfg}
}

func defaultStopAntigravity(drainLanguageServer bool) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		killCmd := exec.CommandContext(ctx, "taskkill", "/IM", "Antigravity.exe")
		hideConsoleWindow(killCmd)
		_ = killCmd.Run()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			alive, _ := idlegate.HasAntigravityDesktopRunning()
			if !alive {
				break
			}
			time.Sleep(150 * time.Millisecond)
		}
		if alive, _ := idlegate.HasAntigravityDesktopRunning(); alive {
			forceCmd := exec.CommandContext(ctx, "taskkill", "/F", "/IM", "Antigravity.exe")
			hideConsoleWindow(forceCmd)
			_ = forceCmd.Run()
			forceDeadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(forceDeadline) {
				if stillAlive, _ := idlegate.HasAntigravityDesktopRunning(); !stillAlive {
					break
				}
				time.Sleep(120 * time.Millisecond)
			}
		}
		if drainLanguageServer {
			lsDeadline := time.Now().Add(2500 * time.Millisecond)
			for time.Now().Before(lsDeadline) {
				pids, _ := idlegate.FindLanguageServerPIDs()
				if len(pids) == 0 {
					break
				}
				time.Sleep(150 * time.Millisecond)
			}
			if pids, _ := idlegate.FindLanguageServerPIDs(); len(pids) > 0 {
				for _, pid := range pids {
					fc := exec.CommandContext(ctx, "taskkill", "/F", "/PID", strconv.FormatUint(uint64(pid), 10))
					hideConsoleWindow(fc)
					_ = fc.Run()
				}
				waitExit := time.Now().Add(2 * time.Second)
				for time.Now().Before(waitExit) {
					if rem, _ := idlegate.FindLanguageServerPIDs(); len(rem) == 0 {
						break
					}
					time.Sleep(120 * time.Millisecond)
				}
			}
		}
		return nil
	}
}

func defaultStartAntigravity(asarPath string) func(ctx context.Context) error {
	return func(_ context.Context) error {
		exePath := filepath.Join(filepath.Dir(filepath.Dir(asarPath)), "Antigravity.exe")
		if _, err := os.Stat(exePath); err == nil {
			cmd := exec.Command(exePath)
			cmd.Dir = filepath.Dir(exePath)
			return cmd.Start()
		}
		return nil
	}
}

func (m *BridgeManager) backupPath() string {
	return m.cfg.AsarPath + ".agy-orig.bak"
}

func (m *BridgeManager) stagedPath() string {
	return m.cfg.AsarPath + ".agy-staged"
}

// ReadAsarFile reads a single relative file entry (e.g. "dist/preload.js") from a Chromium Pickle ASAR file.
func ReadAsarFile(asarPath string, relPath string) ([]byte, error) {
	raw, err := os.ReadFile(asarPath)
	if err != nil {
		return nil, err
	}
	return readAsarFileFromBytes(raw, relPath)
}

func readAsarFileFromBytes(raw []byte, relPath string) ([]byte, error) {
	meta, baseOffset, err := parseAsarHeader(raw)
	if err != nil {
		return nil, err
	}
	entry, err := lookupAsarEntry(meta, relPath)
	if err != nil {
		return nil, err
	}
	off, sz, err := parseEntryBounds(entry)
	if err != nil {
		return nil, err
	}
	start := baseOffset + off
	end := start + sz
	if start < 0 || end > len(raw) || start > end {
		return nil, fmt.Errorf("asar entry %s out of bounds (%d..%d > %d)", relPath, start, end, len(raw))
	}
	out := make([]byte, sz)
	copy(out, raw[start:end])
	return out, nil
}

func parseAsarHeader(raw []byte) (map[string]any, int, error) {
	if len(raw) < 16 {
		return nil, 0, errors.New("tệp ASAR quá ngắn")
	}
	u0 := binary.LittleEndian.Uint32(raw[0:4])
	u1 := binary.LittleEndian.Uint32(raw[4:8])
	jsonLen := binary.LittleEndian.Uint32(raw[12:16])
	if u0 != 4 {
		return nil, 0, fmt.Errorf("định dạng pickle header không hợp lệ (u0=%d)", u0)
	}
	baseOffset := 8 + int(u1)
	if int(16+jsonLen) > len(raw) || baseOffset > len(raw) {
		return nil, 0, errors.New("kích thước ASAR header vượt quá độ dài tệp")
	}
	var meta map[string]any
	if err := json.Unmarshal(raw[16:16+jsonLen], &meta); err != nil {
		return nil, 0, err
	}
	return meta, baseOffset, nil
}

func lookupAsarEntry(meta map[string]any, relPath string) (map[string]any, error) {
	parts := strings.Split(strings.Trim(relPath, "/"), "/")
	cur := meta
	for i, part := range parts {
		filesObj, ok := cur["files"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("thiếu nhánh files tại %s", part)
		}
		child, ok := filesObj[part].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("không tìm thấy mục %s trong ASAR", relPath)
		}
		if i == len(parts)-1 {
			return child, nil
		}
		cur = child
	}
	return nil, fmt.Errorf("đường dẫn rỗng")
}

func parseEntryBounds(entry map[string]any) (int, int, error) {
	var sz int
	switch v := entry["size"].(type) {
	case float64:
		sz = int(v)
	case int:
		sz = v
	default:
		return 0, 0, errors.New("thiếu trường size")
	}
	var off int
	switch v := entry["offset"].(type) {
	case string:
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return 0, 0, err
		}
		off = parsed
	case float64:
		off = int(v)
	default:
		return 0, 0, errors.New("thiếu trường offset")
	}
	return off, sz, nil
}

func computeIntegrityMap(data []byte) map[string]any {
	fullSum := sha256.Sum256(data)
	blocks := make([]string, 0, (len(data)/asarBlockSize)+1)
	if len(data) == 0 {
		blocks = append(blocks, hex.EncodeToString(fullSum[:]))
	} else {
		for pos := 0; pos < len(data); pos += asarBlockSize {
			end := pos + asarBlockSize
			if end > len(data) {
				end = len(data)
			}
			bSum := sha256.Sum256(data[pos:end])
			blocks = append(blocks, hex.EncodeToString(bSum[:]))
		}
	}
	return map[string]any{
		"algorithm": "SHA256",
		"hash":      hex.EncodeToString(fullSum[:]),
		"blockSize": asarBlockSize,
		"blocks":    blocks,
	}
}

func buildUpdatedAsarBytes(origRaw []byte, boosterURL string) ([]byte, bool, error) {
	if isArchiveBridgeInstalledBytes(origRaw, boosterURL) {
		return origRaw, true, nil
	}
	meta, baseOffset, err := parseAsarHeader(origRaw)
	if err != nil {
		return nil, false, err
	}
	preloadEntry, err := lookupAsarEntry(meta, "dist/preload.js")
	if err != nil {
		return nil, false, err
	}
	off, sz, err := parseEntryBounds(preloadEntry)
	if err != nil {
		return nil, false, err
	}
	start := baseOffset + off
	end := start + sz
	if start < 0 || end > len(origRaw) {
		return nil, false, errors.New("preload.js nằm ngoài phạm vi payload")
	}
	origPreload := string(origRaw[start:end])

	cleanPreload := stripAnyBridgeBlock(origPreload)
	newPreload := []byte(cleanPreload + "\n" + renderPreloadObserverSnippet(boosterURL) + "\n")
	payload := origRaw[baseOffset:]
	nextOffset := len(payload)

	preloadEntry["size"] = len(newPreload)
	preloadEntry["offset"] = strconv.Itoa(nextOffset)
	preloadEntry["integrity"] = computeIntegrityMap(newPreload)
	nextOffset += len(newPreload)

	var newLS []byte
	if lsEntry, lsErr := lookupAsarEntry(meta, "dist/languageServer.js"); lsErr == nil {
		lsOff, lsSz, lsBoundsErr := parseEntryBounds(lsEntry)
		if lsBoundsErr != nil {
			return nil, false, lsBoundsErr
		}
		lsStart := baseOffset + lsOff
		lsEnd := lsStart + lsSz
		if lsStart < 0 || lsEnd > len(origRaw) {
			return nil, false, errors.New("languageServer.js nằm ngoài phạm vi payload")
		}
		cleanLS := stripAnyLSEndpointBlock(string(origRaw[lsStart:lsEnd]))
		newLS = []byte(cleanLS + "\n" + renderLanguageServerEndpointSnippet(boosterURL) + "\n")
		lsEntry["size"] = len(newLS)
		lsEntry["offset"] = strconv.Itoa(nextOffset)
		lsEntry["integrity"] = computeIntegrityMap(newLS)
		nextOffset += len(newLS)
	}

	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return nil, false, err
	}
	jsonLen := uint32(len(metaBytes))
	alignedLen := (jsonLen + 3) & ^uint32(3)
	u2 := alignedLen + 4
	u1 := u2 + 4

	var out bytes.Buffer
	out.Grow(int(16+alignedLen) + len(payload) + len(newPreload) + len(newLS))
	_ = binary.Write(&out, binary.LittleEndian, uint32(4))
	_ = binary.Write(&out, binary.LittleEndian, u1)
	_ = binary.Write(&out, binary.LittleEndian, u2)
	_ = binary.Write(&out, binary.LittleEndian, jsonLen)
	out.Write(metaBytes)
	for out.Len() < int(16+alignedLen) {
		out.WriteByte(0)
	}
	out.Write(payload)
	out.Write(newPreload)
	if len(newLS) > 0 {
		out.Write(newLS)
	}
	return out.Bytes(), false, nil
}

// Status inspects current on-disk archive, backup, and staged state without modifying files.
func (m *BridgeManager) Status() BridgeStatus {
	if m == nil || strings.TrimSpace(m.cfg.AsarPath) == "" {
		return BridgeStatus{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked()
}

func (m *BridgeManager) statusLocked() BridgeStatus {
	key := statusCacheKey{
		asarPath:   m.cfg.AsarPath,
		boosterURL: m.cfg.BoosterURL,
		asar:       statFileKey(m.cfg.AsarPath),
		backup:     statFileKey(m.backupPath()),
		staged:     statFileKey(m.stagedPath()),
	}
	if m.hasStatusCache && m.statusKey == key {
		return m.cachedStatus
	}
	var st BridgeStatus
	if !key.asar.exists {
		m.statusKey = key
		m.cachedStatus = st
		m.hasStatusCache = true
		return st
	}
	m.statusDiskReads.Add(1)
	raw, err := os.ReadFile(m.cfg.AsarPath)
	if err != nil {
		return st
	}
	st.Available = true
	st.BackupReady = key.backup.exists
	st.StagedReady = key.staged.exists
	st.AsarPatched = isArchiveBridgeInstalledBytes(raw, m.cfg.BoosterURL)
	m.statusKey = key
	m.cachedStatus = st
	m.hasStatusCache = true
	return st
}

// EnsureBridge prepares the V2 UI status observer bundle safely:
// - If V2 is already active on disk (with no legacy V1 block), removes any leftover staged file and returns immediately.
// - NEVER overwrites .agy-orig.bak when app.asar contains any AGY_ZERO_RELOAD_UI_SYNC_V* marker; upgrades V1 -> V2
//   directly from clean .agy-orig.bak (and defensively strips any V* block to EOF if .bak is absent).
// - Saves/refreshes .agy-orig.bak ONLY when app.asar is a clean unpatched upstream archive.
// - If Antigravity.exe is running, writes ONLY to .agy-staged without touching the open archive.
// - If Antigravity.exe is not running, atomically swaps the updated archive into place.
func (m *BridgeManager) EnsureBridge() (BridgeStatus, error) {
	if m == nil || strings.TrimSpace(m.cfg.AsarPath) == "" {
		return BridgeStatus{}, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ensureBridgeLocked()
}

func (m *BridgeManager) ensureBridgeFromWatcher() (BridgeStatus, error) {
	if m == nil || strings.TrimSpace(m.cfg.AsarPath) == "" {
		return BridgeStatus{}, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activating.Load() > 0 {
		return m.statusLocked(), nil
	}
	return m.ensureBridgeLocked()
}

func (m *BridgeManager) ensureBridgeLocked() (BridgeStatus, error) {
	m.invalidateStatusCacheLocked()

	diskRaw, err := os.ReadFile(m.cfg.AsarPath)
	if err != nil {
		if os.IsNotExist(err) {
			return BridgeStatus{}, nil
		}
		return BridgeStatus{}, err
	}

	if _, preloadErr := readAsarFileFromBytes(diskRaw, "dist/preload.js"); preloadErr != nil {
		return m.statusLocked(), preloadErr
	}
	if isArchiveBridgeInstalledBytes(diskRaw, m.cfg.BoosterURL) {
		_ = os.Remove(m.stagedPath())
		st := m.statusLocked()
		st.AsarPatched = true
		st.StagedReady = false
		st.LastMessage = "Đã kích hoạt cầu nối UI Live-Sync V2"
		return st, nil
	}

	diskHasAnyBridge := archiveHasAnyBridgeBytes(diskRaw)
	bakRaw, bakErr := os.ReadFile(m.backupPath())
	hasValidBak := false
	if bakErr == nil && len(bakRaw) > 0 {
		if _, bPlErr := readAsarFileFromBytes(bakRaw, "dist/preload.js"); bPlErr == nil && !archiveHasAnyBridgeBytes(bakRaw) {
			hasValidBak = true
		}
	}

	var sourceRaw []byte
	if diskHasAnyBridge {
		// Legacy V1 (or mixed) archive on disk: NEVER overwrite .agy-orig.bak with bridge-tainted bytes!
		if hasValidBak {
			sourceRaw = bakRaw
		} else {
			sourceRaw = diskRaw
		}
	} else {
		// Clean upstream archive (fresh install or newly updated Antigravity release): refresh .agy-orig.bak if changed.
		sourceRaw = diskRaw
		if !hasValidBak || !bytes.Equal(bakRaw, diskRaw) {
			tmpBak := m.backupPath() + ".tmp"
			if wErr := os.WriteFile(tmpBak, diskRaw, 0o644); wErr == nil {
				_ = os.Rename(tmpBak, m.backupPath())
			}
		}
	}

	built, _, err := buildUpdatedAsarBytes(sourceRaw, m.cfg.BoosterURL)
	if err != nil {
		return m.statusLocked(), err
	}

	staged := m.stagedPath()
	if err := os.WriteFile(staged, built, 0o644); err != nil {
		return m.statusLocked(), err
	}

	if m.cfg.IsAppRunning != nil && m.cfg.IsAppRunning() {
		st := m.statusLocked()
		st.LastMessage = "Đã dựng sẵn cầu nối UI Live-Sync V2 (tự kích hoạt ở lần mở lại Antigravity kế tiếp)"
		return st, nil
	}

	if err := os.Rename(staged, m.cfg.AsarPath); err != nil {
		// Windows sharing violation if app just started -> keep staged file safely for next exit
		st := m.statusLocked()
		st.LastMessage = "Đang chờ cửa sổ Antigravity đóng để áp dụng cầu nối UI Live-Sync V2"
		return st, nil
	}

	st := m.statusLocked()
	st.AsarPatched = true
	st.StagedReady = false
	st.LastMessage = "Đã áp dụng cầu nối UI Live-Sync V2 thành công"
	return st, nil
}

// ActivateNow gracefully stops the UI window (caller must verify IdleGate is 100% idle first!),
// applies any verified pending Antigravity NSIS update (--updated /S without --force-run),
// patches the resulting app.asar atomically BEFORE launch, and relaunches the UI window.
func (m *BridgeManager) ActivateNow(ctx context.Context) (BridgeStatus, error) {
	if m == nil {
		return BridgeStatus{}, nil
	}
	m.activating.Add(1)
	defer m.activating.Add(-1)

	m.mu.Lock()
	restartFn := m.cfg.RestartUIWindow
	stopFn := m.cfg.StopUIWindow
	startFn := m.cfg.StartUIWindow
	runInstallerFn := m.cfg.RunUpdateInstaller
	pendingDir := m.cfg.PendingUpdaterDir
	asarPath := m.cfg.AsarPath
	m.mu.Unlock()

	if restartFn != nil {
		st, err := m.EnsureBridge()
		if err != nil {
			return st, err
		}
		if rErr := restartFn(ctx); rErr != nil {
			return m.Status(), rErr
		}
		return m.EnsureBridge()
	}

	hasPendingUpdate := ResolvePendingUpdateInstaller(pendingDir) != ""
	if !hasPendingUpdate {
		if st, err := m.EnsureBridge(); err != nil {
			return st, err
		}
	}

	if stopFn == nil {
		stopFn = defaultStopAntigravity(hasPendingUpdate)
	}
	if startFn == nil {
		startFn = defaultStartAntigravity(asarPath)
	}

	if stopErr := stopFn(ctx); stopErr != nil {
		return m.Status(), stopErr
	}

	var updateErr error
	if ResolvePendingUpdateInstaller(pendingDir) != "" {
		// Prevent any pre-update .agy-staged archive from overwriting the newly installed app.asar.
		_ = os.Remove(m.stagedPath())
		_, updateErr = ApplyPendingNSISUpdate(ctx, pendingDir, runInstallerFn)
	}

	// Patch app.asar in-place (with short retry on transient Windows AV/indexer file handles) BEFORE launching Antigravity.exe!
	var patchErr error
	patchDeadline := time.Now().Add(4 * time.Second)
	for {
		var st BridgeStatus
		st, patchErr = m.EnsureBridge()
		if (patchErr == nil && st.AsarPatched) || !time.Now().Before(patchDeadline) {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}

	startErr := startFn(ctx)
	finalSt := m.Status()
	if updateErr != nil {
		return finalSt, updateErr
	}
	if patchErr != nil {
		return finalSt, patchErr
	}
	return finalSt, startErr
}

// RestoreOriginal restores the unmodified original archive from backup when Antigravity is closed.
func (m *BridgeManager) RestoreOriginal() error {
	if m == nil || strings.TrimSpace(m.cfg.AsarPath) == "" {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.invalidateStatusCacheLocked()

	if m.cfg.IsAppRunning != nil && m.cfg.IsAppRunning() {
		return errors.New("hãy đóng cửa sổ Antigravity trước khi khôi phục bản gốc")
	}
	bakRaw, err := os.ReadFile(m.backupPath())
	if err != nil {
		return err
	}
	_ = os.Remove(m.stagedPath())
	tmp := m.cfg.AsarPath + ".restore.tmp"
	if err := os.WriteFile(tmp, bakRaw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, m.cfg.AsarPath)
}

// RunAutoApplyWatcher monitors the application lifecycle in the background so any staged bridge
// or post-update archive is automatically applied the instant Antigravity closes or updates,
// pausing cleanly while any Antigravity NSIS installer is actively writing files.
func (m *BridgeManager) RunAutoApplyWatcher(ctx context.Context) {
	if m == nil || strings.TrimSpace(m.cfg.AsarPath) == "" {
		return
	}
	updaterBusy := func() bool {
		return m.cfg.IsUpdaterRunning != nil && m.cfg.IsUpdaterRunning()
	}

	sawUpdaterBusy := updaterBusy() || m.activating.Load() > 0
	if !sawUpdaterBusy {
		_, _ = m.ensureBridgeFromWatcher()
	}

	ticker := time.NewTicker(1200 * time.Millisecond)
	defer ticker.Stop()

	var lastModTime time.Time
	if info, err := os.Stat(m.cfg.AsarPath); err == nil {
		lastModTime = info.ModTime()
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if updaterBusy() || m.activating.Load() > 0 {
				sawUpdaterBusy = true
				continue
			}
			justFinishedUpdate := sawUpdaterBusy
			sawUpdaterBusy = false

			st := m.Status()
			if !st.Available {
				continue
			}
			info, sErr := os.Stat(m.cfg.AsarPath)
			modChanged := sErr == nil && !info.ModTime().Equal(lastModTime)
			if modChanged {
				lastModTime = info.ModTime()
			}
			// Apply immediately when staged is waiting and Antigravity.exe just exited, OR re-stage/patch right after an update!
			if (st.StagedReady && (m.cfg.IsAppRunning == nil || !m.cfg.IsAppRunning())) || ((modChanged || justFinishedUpdate) && !st.AsarPatched) {
				_, _ = m.ensureBridgeFromWatcher()
				if info2, err2 := os.Stat(m.cfg.AsarPath); err2 == nil {
					lastModTime = info2.ModTime()
				}
			}
		}
	}
}
