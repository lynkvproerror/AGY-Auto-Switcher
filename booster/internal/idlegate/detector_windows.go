//go:build windows

package idlegate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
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
	procCloseHandle          = kernel32.NewProc("CloseHandle")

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

	pidFilters := make([]string, 0, len(needQuery))
	for _, idx := range needQuery {
		pidFilters = append(pidFilters, fmt.Sprintf("ProcessId=%d", procs[idx].PID))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	psCmd := fmt.Sprintf(
		"Get-CimInstance Win32_Process -Filter '%s' | Select-Object ProcessId,CommandLine | ConvertTo-Json -Compress",
		strings.Join(pidFilters, " OR "),
	)
	out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", psCmd).Output()
	if err != nil {
		return
	}

	type wmiRow struct {
		ProcessID   uint32 `json:"ProcessId"`
		CommandLine string `json:"CommandLine"`
	}
	var rows []wmiRow
	trimmed := strings.TrimSpace(string(out))
	if strings.HasPrefix(trimmed, "[") {
		_ = json.Unmarshal([]byte(trimmed), &rows)
	} else if strings.HasPrefix(trimmed, "{") {
		var single wmiRow
		if json.Unmarshal([]byte(trimmed), &single) == nil {
			rows = append(rows, single)
		}
	}

	cmdByPID := make(map[uint32]string, len(rows))
	cmdCacheMu.Lock()
	for _, r := range rows {
		if strings.TrimSpace(r.CommandLine) != "" {
			cmdCache[r.ProcessID] = r.CommandLine
			cmdByPID[r.ProcessID] = r.CommandLine
		}
	}
	cmdCacheMu.Unlock()

	for _, idx := range needQuery {
		if cmd, ok := cmdByPID[procs[idx].PID]; ok {
			procs[idx].CommandLine = cmd
		}
	}
}

func defaultConversationDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "antigravity", "conversation_summaries.db")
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

	query := "SELECT last_modified_time FROM conversation_summaries WHERE status = 'CASCADE_RUN_STATUS_RUNNING' AND killed = 0\x00"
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
		if ok && !parsed.Before(freshSince) {
			activeCount++
		}
	}
	return activeCount, nil
}

func cStringToString(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}
	var buf []byte
	for i := uintptr(0); i < 128; i++ {
		b := *(*byte)(unsafe.Pointer(ptr + i))
		if b == 0 {
			break
		}
		buf = append(buf, b)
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
