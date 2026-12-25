//go:build windows

package idlegate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

func system32DLL(name string) *syscall.LazyDLL {
	root := os.Getenv("SystemRoot")
	if strings.TrimSpace(root) == "" {
		root = `C:\Windows`
	}
	return syscall.NewLazyDLL(filepath.Join(root, "System32", name))
}

var (
	kernel32                 = system32DLL("kernel32.dll")
	procCreateToolhelp32Snap = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW      = kernel32.NewProc("Process32FirstW")
	procProcess32NextW       = kernel32.NewProc("Process32NextW")
	procOpenProcess               = kernel32.NewProc("OpenProcess")
	procGetExitCodeProcess        = kernel32.NewProc("GetExitCodeProcess")
	procQueryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")
	procCloseHandle               = kernel32.NewProc("CloseHandle")
	procLstrlenA             = kernel32.NewProc("lstrlenA")

	ntdll                         = system32DLL("ntdll.dll")
	procNtQueryInformationProcess = ntdll.NewProc("NtQueryInformationProcess")
	procRtlMoveMemory             = ntdll.NewProc("RtlMoveMemory")

	winsqlite3            = system32DLL("winsqlite3.dll")
	procSQLiteOpenV2      = winsqlite3.NewProc("sqlite3_open_v2")
	procSQLiteCloseV2     = winsqlite3.NewProc("sqlite3_close_v2")
	procSQLiteBusyTimeout = winsqlite3.NewProc("sqlite3_busy_timeout")
	procSQLitePrepareV2   = winsqlite3.NewProc("sqlite3_prepare_v2")
	procSQLiteStep        = winsqlite3.NewProc("sqlite3_step")
	procSQLiteColumnText  = winsqlite3.NewProc("sqlite3_column_text")
	procSQLiteFinalize    = winsqlite3.NewProc("sqlite3_finalize")
)

const (
	th32csSnapProcess = 0x00000002
	maxPathUTF16      = 260

	sqliteOK           = 0
	sqliteRow          = 100
	sqliteOpenReadOnly = 0x00000001
	sqliteOpenURI      = 0x00000040
)

type processEntry32W struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [maxPathUTF16]uint16
}

var (
	cmdCacheMu sync.Mutex
	cmdCache   = map[uint32]string{}
)

func snapshotProcessEntries() ([]ProcessInfo, map[uint32]struct{}, error) {
	snap, _, callErr := procCreateToolhelp32Snap.Call(uintptr(th32csSnapProcess), 0)
	if snap == ^uintptr(0) || snap == 0 {
		return nil, nil, fmt.Errorf("CreateToolhelp32Snapshot: %w", callErr)
	}
	defer procCloseHandle.Call(snap)

	var entry processEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))

	ret, _, callErr := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return nil, nil, fmt.Errorf("Process32FirstW: %w", callErr)
	}

	var procs []ProcessInfo
	livePIDs := make(map[uint32]struct{}, 256)
	for {
		exe := syscall.UTF16ToString(entry.ExeFile[:])
		livePIDs[entry.ProcessID] = struct{}{}
		procs = append(procs, ProcessInfo{
			PID:     entry.ProcessID,
			PPID:    entry.ParentProcessID,
			ExeName: exe,
		})
		entry.Size = uint32(unsafe.Sizeof(entry))
		more, _, _ := procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if more == 0 {
			break
		}
	}
	return procs, livePIDs, nil
}

// HasProcessRunning checks via Win32 Toolhelp snapshot whether any process matches exeName (case-insensitive).
func HasProcessRunning(exeName string) (bool, error) {
	target := strings.TrimSpace(exeName)
	if target == "" {
		return false, nil
	}
	procs, _, err := snapshotProcessEntries()
	if err != nil {
		return false, err
	}
	for i := range procs {
		if strings.EqualFold(procs[i].ExeName, target) {
			return true, nil
		}
	}
	return false, nil
}

// HasAntigravityUpdaterRunning reports whether an Antigravity NSIS installer or updater helper is actively running.
func HasAntigravityUpdaterRunning() (bool, error) {
	procs, _, err := snapshotProcessEntries()
	if err != nil {
		return false, err
	}
	for i := range procs {
		if IsAntigravityUpdaterProcess(procs[i].ExeName, "") {
			return true, nil
		}
		base := strings.ToLower(strings.TrimSpace(filepath.Base(procs[i].ExeName)))
		if base == "elevate.exe" || base == "au_.exe" || strings.HasSuffix(base, ".tmp") {
			cmd := queryProcessCommandLineWin32(procs[i].PID)
			if IsAntigravityUpdaterProcess(procs[i].ExeName, cmd) {
				return true, nil
			}
		}
	}
	return false, nil
}

// HasAntigravityDesktopRunning reports whether any Electron desktop/renderer Antigravity.exe process is running,
// ignoring orphaned ELECTRON_RUN_AS_NODE sidecar_sdk Node workers that remain alive after the IDE window closes.
func HasAntigravityDesktopRunning() (bool, error) {
	procs, _, err := snapshotProcessEntries()
	if err != nil {
		return false, err
	}
	for i := range procs {
		if !strings.EqualFold(procs[i].ExeName, "Antigravity.exe") {
			continue
		}
		cmd := queryProcessCommandLineWin32(procs[i].PID)
		if IsAntigravityDesktopProcess(procs[i].ExeName, cmd) {
			return true, nil
		}
	}
	return false, nil
}

// FindLanguageServerPIDs returns all running Antigravity language_server PIDs on the current Windows host.
func FindLanguageServerPIDs() ([]uint32, error) {
	procs, _, err := snapshotProcessEntries()
	if err != nil {
		return nil, err
	}
	var pids []uint32
	for i := range procs {
		if isLanguageServerName(procs[i].ExeName) {
			pids = append(pids, procs[i].PID)
		}
	}
	return pids, nil
}

func defaultScanProcesses() ([]ProcessInfo, error) {
	procs, livePIDs, err := snapshotProcessEntries()
	if err != nil {
		return nil, err
	}

	// Enrich descendants of language_server with cached CommandLines so permanent
	// sidecar_sdk / MCP servers (including multi-hop python/node children) are excluded.
	enrichLanguageServerDescendantCmdLines(procs, livePIDs)
	return procs, nil
}

func enrichLanguageServerDescendantCmdLines(procs []ProcessInfo, livePIDs map[uint32]struct{}) {
	byParent := make(map[uint32][]int, len(procs))
	var queue []uint32
	visited := make(map[uint32]bool)
	for i := range procs {
		byParent[procs[i].PPID] = append(byParent[procs[i].PPID], i)
		if isLanguageServerName(procs[i].ExeName) {
			visited[procs[i].PID] = true
			queue = append(queue, procs[i].PID)
		}
	}
	if len(queue) == 0 {
		return
	}

	var descIndices []int
	for len(queue) > 0 {
		ppid := queue[0]
		queue = queue[1:]
		for _, idx := range byParent[ppid] {
			pid := procs[idx].PID
			if pid == 0 || visited[pid] {
				continue
			}
			visited[pid] = true
			queue = append(queue, pid)
			if !isIgnoredHelperName(procs[idx].ExeName) {
				descIndices = append(descIndices, idx)
			}
		}
	}
	if len(descIndices) == 0 {
		return
	}

	var needQuery []int
	cmdCacheMu.Lock()
	for pid := range cmdCache {
		if _, alive := livePIDs[pid]; !alive {
			delete(cmdCache, pid)
		}
	}
	for _, idx := range descIndices {
		if cached, ok := cmdCache[procs[idx].PID]; ok {
			procs[idx].CommandLine = cached
		} else {
			needQuery = append(needQuery, idx)
		}
	}
	cmdCacheMu.Unlock()

	if len(needQuery) == 0 {
		return
	}

	cmdByPID := make(map[uint32]string, len(needQuery))
	for _, idx := range needQuery {
		if cmd := queryProcessCommandLineWin32(procs[idx].PID); cmd != "" {
			cmdByPID[procs[idx].PID] = cmd
			procs[idx].CommandLine = cmd
		}
	}
	if len(cmdByPID) == 0 {
		return
	}

	cmdCacheMu.Lock()
	for pid, cmd := range cmdByPID {
		cmdCache[pid] = cmd
	}
	cmdCacheMu.Unlock()
}

type unicodeStringWin32 struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
}

// queryProcessCommandLineWin32 reads a live process command line directly via Win32
// OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION) + NtQueryInformationProcess(ProcessCommandLineInformation=60),
// eliminating PowerShell/WMI process spawns.
func queryProcessCommandLineWin32(pid uint32) string {
	const (
		processQueryLimitedInfo = 0x1000
		processCmdLineInfoClass = 60
		statusSuccess           = uint32(0x00000000)
		statusInfoLengthMismatch = uint32(0xC0000004)
		statusBufferTooSmall    = uint32(0xC0000023)
	)
	if pid == 0 {
		return ""
	}
	handle, _, _ := procOpenProcess.Call(processQueryLimitedInfo, 0, uintptr(pid))
	if handle == 0 {
		return ""
	}
	defer procCloseHandle.Call(handle)

	buf := make([]byte, 4096)
	var retLen uint32
	for attempt := 0; attempt < 2; attempt++ {
		st, _, _ := procNtQueryInformationProcess.Call(
			handle,
			processCmdLineInfoClass,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&retLen)),
		)
		status := uint32(st)
		if status == statusInfoLengthMismatch || status == statusBufferTooSmall {
			if retLen > uint32(len(buf)) && retLen <= 256*1024 {
				buf = make([]byte, retLen)
				continue
			}
			return ""
		}
		if status != statusSuccess {
			return ""
		}
		us := (*unicodeStringWin32)(unsafe.Pointer(&buf[0]))
		if us.Length == 0 || us.Buffer == nil {
			return ""
		}
		charCount := int(us.Length / 2)
		if charCount <= 0 || charCount > 32768 {
			return ""
		}
		utf16Slice := unsafe.Slice(us.Buffer, charCount)
		out := strings.TrimSpace(syscall.UTF16ToString(utf16Slice))
		runtime.KeepAlive(buf)
		return out
	}
	return ""
}

func defaultConversationDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "antigravity", "conversation_summaries.db")
}

// DefaultDaemonDir returns ~/.gemini/antigravity/daemon where hub_*.json descriptors reside.
func DefaultDaemonDir() string {
	return defaultDaemonDir()
}

// DefaultBrainDir returns ~/.gemini/antigravity/brain where conversation transcripts live.
func DefaultBrainDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "antigravity", "brain")
}

// IsProcessAlive reports whether pid is currently running on Windows.
func IsProcessAlive(pid uint32) bool {
	return isProcessAliveWin32(pid)
}

// IsLanguageServerProcessAlive reports whether pid is currently running AND belongs to an Antigravity language_server*
// executable (preventing recycled Windows PIDs in stale ~/.gemini/antigravity/daemon/hub_*.json files from being
// mistaken for live language_server Connect-RPC hubs).
func IsLanguageServerProcessAlive(pid uint32) bool {
	return isLanguageServerProcessAliveWin32(pid)
}

func defaultQueryMidTurnTurns(now time.Time) (int, error) {
	return InspectBrainMidTurnTurns(DefaultBrainDir(), now, DefaultMidTurnTranscriptWindow), nil
}

func defaultQueryQuotaStalled(now time.Time) (bool, error) {
	_, stalled := InspectBrainTurnActivity(DefaultBrainDir(), now, 60*time.Second)
	return stalled, nil
}

func defaultQueryQuotaStalledDetailed(now time.Time) (bool, time.Time, error) {
	_, stalled, stalledAt := InspectBrainTurnActivityDetailed(DefaultBrainDir(), now, 60*time.Second)
	return stalled, stalledAt, nil
}

const (
	defaultUserStatusSummaryFreshTTL = 1200 * time.Millisecond
	defaultUserStatusSummaryStaleTTL = 12 * time.Second
	defaultUserStatusSummaryTimeout  = 4500 * time.Millisecond
)

type summaryFlight struct {
	done chan struct{}
	res  *UserQuotaCreditsSummary
}

var (
	defaultSummaryMu       sync.Mutex
	defaultSummaryCached   *UserQuotaCreditsSummary
	defaultSummaryCachedAt time.Time
	defaultSummaryInFlight *summaryFlight
)

// InvalidateDefaultUserStatusSummaryCache clears the short-lived QueryDefaultUserStatusSummary cache
// so post-HotSwap / post-Recycle account checks observe the newly loaded language_server RAM session immediately.
func InvalidateDefaultUserStatusSummaryCache() {
	defaultSummaryMu.Lock()
	defaultSummaryCached = nil
	defaultSummaryCachedAt = time.Time{}
	defaultSummaryMu.Unlock()
}

func cloneUserStatusSummary(in *UserQuotaCreditsSummary) *UserQuotaCreditsSummary {
	if in == nil {
		return nil
	}
	cp := *in
	if len(in.SupportedModels) > 0 {
		cp.SupportedModels = append([]string(nil), in.SupportedModels...)
	}
	if len(in.ModelAliases) > 0 {
		cp.ModelAliases = make(map[string]string, len(in.ModelAliases))
		for k, v := range in.ModelAliases {
			cp.ModelAliases[k] = v
		}
	}
	if len(in.ModelPools) > 0 {
		cp.ModelPools = make(map[string]string, len(in.ModelPools))
		for k, v := range in.ModelPools {
			cp.ModelPools[k] = v
		}
	}
	if len(in.LiveObservations) > 0 {
		cp.LiveObservations = append([]LivePoolQuotaObservation(nil), in.LiveObservations...)
	}
	return &cp
}

// QueryDefaultUserStatusSummary fetches the live account's email, credits balance, and min model fraction
// across active Antigravity language_server hubs using singleflight coalescing and a 4.5s cold-cache timeout
// (absorbing the ~3.0s Cloud Code round-trip right after SetCloudCodeURL resetCaches). Returns nil if no live hub responds.
func QueryDefaultUserStatusSummary() *UserQuotaCreditsSummary {
	now := time.Now()
	defaultSummaryMu.Lock()
	if defaultSummaryCached != nil && now.Sub(defaultSummaryCachedAt) < defaultUserStatusSummaryFreshTTL {
		cp := cloneUserStatusSummary(defaultSummaryCached)
		defaultSummaryMu.Unlock()
		return cp
	}
	if defaultSummaryInFlight != nil {
		flight := defaultSummaryInFlight
		defaultSummaryMu.Unlock()
		<-flight.done
		return cloneUserStatusSummary(flight.res)
	}
	flight := &summaryFlight{done: make(chan struct{})}
	defaultSummaryInFlight = flight
	defaultSummaryMu.Unlock()

	var fetched *UserQuotaCreditsSummary
	hubs := ParseLiveDaemonHubs(defaultDaemonDir(), isLanguageServerProcessAliveWin32)
	for _, hub := range hubs {
		ctx, cancel := context.WithTimeout(context.Background(), defaultUserStatusSummaryTimeout)
		sum, err := QueryUserStatusSummaryRPC(ctx, hub.BaseURL(), hub.CSRFToken)
		cancel()
		if err == nil && strings.TrimSpace(sum.Email) != "" {
			cp := sum
			fetched = &cp
			break
		}
	}

	defaultSummaryMu.Lock()
	if fetched != nil {
		defaultSummaryCached = cloneUserStatusSummary(fetched)
		defaultSummaryCachedAt = time.Now()
		flight.res = cloneUserStatusSummary(fetched)
	} else if len(hubs) > 0 && defaultSummaryCached != nil && time.Since(defaultSummaryCachedAt) < defaultUserStatusSummaryStaleTTL {
		flight.res = cloneUserStatusSummary(defaultSummaryCached)
	} else if len(hubs) == 0 {
		defaultSummaryCached = nil
		defaultSummaryCachedAt = time.Time{}
	}
	if defaultSummaryInFlight == flight {
		defaultSummaryInFlight = nil
	}
	close(flight.done)
	defaultSummaryMu.Unlock()

	return cloneUserStatusSummary(flight.res)
}

func defaultDaemonDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "antigravity", "daemon")
}

func isProcessAliveWin32(pid uint32) bool {
	if pid == 0 {
		return false
	}
	const (
		processQueryLimitedInfo = 0x1000
		stillActive             = 259
	)
	h, _, _ := procOpenProcess.Call(processQueryLimitedInfo, 0, uintptr(pid))
	if h == 0 {
		return false
	}
	defer procCloseHandle.Call(h)
	var code uint32
	ok, _, _ := procGetExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&code)))
	return ok != 0 && code == stillActive
}

func isLanguageServerProcessAliveWin32(pid uint32) bool {
	if pid == 0 {
		return false
	}
	const (
		processQueryLimitedInfo = 0x1000
		stillActive             = 259
	)
	h, _, _ := procOpenProcess.Call(processQueryLimitedInfo, 0, uintptr(pid))
	if h == 0 {
		return false
	}
	defer procCloseHandle.Call(h)
	var code uint32
	ok, _, _ := procGetExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&code)))
	if ok == 0 || code != stillActive {
		return false
	}
	var buf [1024]uint16
	size := uint32(len(buf))
	qok, _, _ := procQueryFullProcessImageName.Call(
		h,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if qok == 0 || size == 0 {
		return false
	}
	return isLanguageServerName(syscall.UTF16ToString(buf[:size]))
}

func defaultQueryDetailedLiveTurns(freshSince time.Time) (int, int, string, error) {
	return QueryDetailedLiveTurnsFromDirWithSummaryDB(defaultDaemonDir(), defaultConversationDBPath(), isLanguageServerProcessAliveWin32, time.Now().UTC(), freshSince, defaultQueryRunningTurns)
}

func defaultQueryDetailedLiveTurnsAndSteps(freshSince time.Time) (int, int, int, string, error) {
	return QueryDetailedLiveTurnsAndStepsFromDirWithSummaryDB(defaultDaemonDir(), defaultConversationDBPath(), isLanguageServerProcessAliveWin32, time.Now().UTC(), freshSince, defaultQueryRunningTurns)
}

func defaultQueryDetailedLiveTurnsStepsAndTitles(freshSince time.Time) (int, int, int, []string, string, error) {
	return QueryDetailedLiveTurnsStepsAndTitlesFromDirWithSummaryDB(defaultDaemonDir(), defaultConversationDBPath(), isLanguageServerProcessAliveWin32, time.Now().UTC(), freshSince, defaultQueryRunningTurns)
}

func defaultQueryRunningTurns(freshSince time.Time) (int, error) {
	dbPath := defaultConversationDBPath()
	if dbPath == "" {
		return 0, nil
	}
	return QueryActiveRunningTurns(dbPath, freshSince)
}

// QueryActiveRunningTurns reads conversation_summaries.db via Windows System32 winsqlite3.dll
// in read-only URI mode (including active WAL frames) and counts un-killed running turns >= freshSince.
func QueryActiveRunningTurns(dbPath string, freshSince time.Time) (int, error) {
	if _, err := os.Stat(dbPath); err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	if err := winsqlite3.Load(); err != nil {
		return 0, fmt.Errorf("winsqlite3.dll unavailable: %w", err)
	}

	slashPath := filepath.ToSlash(dbPath)
	uri := "file:" + slashPath + "?mode=ro"
	uriBytes := append([]byte(uri), 0)

	var db uintptr
	rc, _, _ := procSQLiteOpenV2.Call(
		uintptr(unsafe.Pointer(&uriBytes[0])),
		uintptr(unsafe.Pointer(&db)),
		uintptr(sqliteOpenReadOnly|sqliteOpenURI),
		0,
	)
	if rc != sqliteOK || db == 0 {
		if db != 0 {
			_, _, _ = procSQLiteCloseV2.Call(db)
		}
		return 0, fmt.Errorf("sqlite3_open_v2 rc=%d", rc)
	}
	defer procSQLiteCloseV2.Call(db)

	_, _, _ = procSQLiteBusyTimeout.Call(db, 200)

	query := "SELECT last_modified_time FROM conversation_summaries WHERE status = 'CASCADE_RUN_STATUS_RUNNING' AND killed = 0 AND not_fully_idle != 0\x00"
	queryBytes := []byte(query)

	var stmt uintptr
	rc, _, _ = procSQLitePrepareV2.Call(
		db,
		uintptr(unsafe.Pointer(&queryBytes[0])),
		uintptr(len(queryBytes)-1),
		uintptr(unsafe.Pointer(&stmt)),
		0,
	)
	if rc != sqliteOK || stmt == 0 {
		// Fallback for older schemas lacking not_fully_idle column.
		fallbackQuery := []byte("SELECT last_modified_time FROM conversation_summaries WHERE status = 'CASCADE_RUN_STATUS_RUNNING' AND killed = 0\x00")
		rc, _, _ = procSQLitePrepareV2.Call(
			db,
			uintptr(unsafe.Pointer(&fallbackQuery[0])),
			uintptr(len(fallbackQuery)-1),
			uintptr(unsafe.Pointer(&stmt)),
			0,
		)
	}
	if rc != sqliteOK || stmt == 0 {
		return 0, fmt.Errorf("sqlite3_prepare_v2 rc=%d", rc)
	}
	defer procSQLiteFinalize.Call(stmt)

	activeCount := 0
	for {
		stepRC, _, _ := procSQLiteStep.Call(stmt)
		if stepRC != sqliteRow {
			break
		}
		txtPtr, _, _ := procSQLiteColumnText.Call(stmt, 0)
		if txtPtr == 0 {
			continue
		}
		ts := cStringToString(txtPtr)
		parsed, ok := parseSQLiteTime(ts)
		if ok && (isZeroOrAncientYearOne(parsed) || !parsed.Before(freshSince)) {
			activeCount++
		}
	}
	return activeCount, nil
}

// QueryNotFullyIdleSummaryRows reads un-killed conversation_summaries.db rows where not_fully_idle != 0 via winsqlite3.dll
// in read-only URI mode (including active WAL frames). Returns nil, nil if dbPath does not exist or lacks not_fully_idle.
func QueryNotFullyIdleSummaryRows(dbPath string) ([]NotFullyIdleSummaryRow, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, nil
	}
	if _, err := os.Stat(dbPath); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if err := winsqlite3.Load(); err != nil {
		return nil, fmt.Errorf("winsqlite3.dll unavailable: %w", err)
	}

	slashPath := filepath.ToSlash(dbPath)
	uri := "file:" + slashPath + "?mode=ro"
	uriBytes := append([]byte(uri), 0)

	var db uintptr
	rc, _, _ := procSQLiteOpenV2.Call(
		uintptr(unsafe.Pointer(&uriBytes[0])),
		uintptr(unsafe.Pointer(&db)),
		uintptr(sqliteOpenReadOnly|sqliteOpenURI),
		0,
	)
	if rc != sqliteOK || db == 0 {
		if db != 0 {
			_, _, _ = procSQLiteCloseV2.Call(db)
		}
		return nil, fmt.Errorf("sqlite3_open_v2 rc=%d", rc)
	}
	defer procSQLiteCloseV2.Call(db)

	_, _, _ = procSQLiteBusyTimeout.Call(db, 200)

	titledQuery := []byte("SELECT conversation_id, parent_conversation_id, nesting_depth, status, last_modified_time, title FROM conversation_summaries WHERE not_fully_idle != 0 AND killed = 0\x00")
	hasTitleCol := true
	var stmt uintptr
	rc, _, _ = procSQLitePrepareV2.Call(
		db,
		uintptr(unsafe.Pointer(&titledQuery[0])),
		uintptr(len(titledQuery)-1),
		uintptr(unsafe.Pointer(&stmt)),
		0,
	)
	if rc != sqliteOK || stmt == 0 {
		hasTitleCol = false
		fullQuery := []byte("SELECT conversation_id, parent_conversation_id, nesting_depth, status, last_modified_time FROM conversation_summaries WHERE not_fully_idle != 0 AND killed = 0\x00")
		rc, _, _ = procSQLitePrepareV2.Call(
			db,
			uintptr(unsafe.Pointer(&fullQuery[0])),
			uintptr(len(fullQuery)-1),
			uintptr(unsafe.Pointer(&stmt)),
			0,
		)
	}
	if rc != sqliteOK || stmt == 0 {
		minQuery := []byte("SELECT conversation_id, '', 0, status, last_modified_time FROM conversation_summaries WHERE not_fully_idle != 0 AND killed = 0\x00")
		rc, _, _ = procSQLitePrepareV2.Call(
			db,
			uintptr(unsafe.Pointer(&minQuery[0])),
			uintptr(len(minQuery)-1),
			uintptr(unsafe.Pointer(&stmt)),
			0,
		)
	}
	if rc != sqliteOK || stmt == 0 {
		return nil, nil
	}
	defer procSQLiteFinalize.Call(stmt)

	readCol := func(col int) string {
		ptr, _, _ := procSQLiteColumnText.Call(stmt, uintptr(col))
		if ptr == 0 {
			return ""
		}
		return strings.TrimSpace(cStringToString(ptr))
	}

	var rows []NotFullyIdleSummaryRow
	for {
		stepRC, _, _ := procSQLiteStep.Call(stmt)
		if stepRC != sqliteRow {
			break
		}
		cid := readCol(0)
		if cid == "" {
			continue
		}
		depth, _ := strconv.Atoi(readCol(2))
		var title string
		if hasTitleCol {
			title = readCol(5)
		}
		rows = append(rows, NotFullyIdleSummaryRow{
			ConversationID:       cid,
			ParentConversationID: readCol(1),
			NestingDepth:         depth,
			Status:               readCol(3),
			LastModifiedTime:     readCol(4),
			Title:                title,
		})
	}
	return rows, nil
}

func cStringToString(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}
	n, _, _ := procLstrlenA.Call(ptr)
	if n == 0 {
		return ""
	}
	if n > 256 {
		n = 256
	}
	buf := make([]byte, n)
	_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, n)
	for len(buf) > 0 && !utf8.Valid(buf) {
		buf = buf[:len(buf)-1]
	}
	return string(buf)
}

func parseSQLiteTime(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
