//go:build windows

package systray

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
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
	kernel32               = system32DLL("kernel32.dll")
	procGetModuleHandle    = kernel32.NewProc("GetModuleHandleW")
	procGetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")

	user32                         = system32DLL("user32.dll")
	procOpenDesktopW               = user32.NewProc("OpenDesktopW")
	procSetThreadDesktop           = user32.NewProc("SetThreadDesktop")
	procCloseDesktop               = user32.NewProc("CloseDesktop")
	procGetThreadDesktop           = user32.NewProc("GetThreadDesktop")
	procGetUserObjectInformationW  = user32.NewProc("GetUserObjectInformationW")
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")
	procDestroyWindow              = user32.NewProc("DestroyWindow")
	procGetMessageW                = user32.NewProc("GetMessageW")
	procTranslateMessage           = user32.NewProc("TranslateMessage")
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")
	procPostMessageW               = user32.NewProc("PostMessageW")
	procSendMessageW               = user32.NewProc("SendMessageW")
	procSendMessageTimeoutW        = user32.NewProc("SendMessageTimeoutW")
	procPostQuitMessage            = user32.NewProc("PostQuitMessage")
	procRegisterWindowMessageW     = user32.NewProc("RegisterWindowMessageW")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procCreateIconFromResourceEx   = user32.NewProc("CreateIconFromResourceEx")
	procLoadIconW                  = user32.NewProc("LoadIconW")
	procDestroyIcon                = user32.NewProc("DestroyIcon")
	procCreatePopupMenu            = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                = user32.NewProc("AppendMenuW")
	procSetMenuDefaultItem         = user32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenu             = user32.NewProc("TrackPopupMenu")
	procDestroyMenu                = user32.NewProc("DestroyMenu")
	procGetCursorPos               = user32.NewProc("GetCursorPos")
	procSetForegroundWindow        = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop           = user32.NewProc("BringWindowToTop")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procShowWindow                 = user32.NewProc("ShowWindow")
	procShowWindowAsync            = user32.NewProc("ShowWindowAsync")
	procIsWindow                   = user32.NewProc("IsWindow")
	procIsWindowVisible            = user32.NewProc("IsWindowVisible")
	procIsIconic                   = user32.NewProc("IsIconic")
	procEnumWindows                = user32.NewProc("EnumWindows")
	procEnumDesktopWindows         = user32.NewProc("EnumDesktopWindows")
	procAllowSetForegroundWindow   = user32.NewProc("AllowSetForegroundWindow")
	procSetProcessDpiAwarenessCtx  = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware         = user32.NewProc("SetProcessDPIAware")
	procGetWindowTextW              = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW        = user32.NewProc("GetWindowTextLengthW")
	procInternalGetWindowText       = user32.NewProc("InternalGetWindowText")
	procIsHungAppWindow             = user32.NewProc("IsHungAppWindow")
	procGetClassNameW               = user32.NewProc("GetClassNameW")
	procChangeWindowMessageFilterEx = user32.NewProc("ChangeWindowMessageFilterEx")

	shell32              = system32DLL("shell32.dll")
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	advapi32             = system32DLL("advapi32.dll")
	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegEnumKeyExW    = advapi32.NewProc("RegEnumKeyExW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")
)

const (
	wmNull            = 0x0000
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016
	wmContextMenu     = 0x007B
	wmLButtonUp       = 0x0202
	wmLButtonDblClk   = 0x0203
	wmRButtonUp       = 0x0205
	wmApp             = 0x8000

	asfwAny = 0xFFFFFFFF

	hkeyCurrentUser    = uintptr(0x80000001)
	keyRead            = 0x20019
	keySetValue        = 0x0002
	regSz              = 1
	regExpandSz        = 2
	regDword           = 4
	regErrSuccess      = 0
	regErrFileNotFound = 2

	wmTrayCallback  = wmApp + 1
	wmTrayUpdateTip = wmApp + 2
	wmTrayShutdown  = wmApp + 3
	wmTrayRetryAdd  = wmApp + 4
	wmTrayReAdd     = wmApp + 5

	trayIconUID = 1

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	swHide           = 0
	swShowNoActivate = 4
	swShow           = 5
	swMinimize       = 6
	swRestore        = 9

	wsOverlapped       = 0x00000000
	wsOverlappedWindow = 0x00CF0000
	wsExToolWindow     = 0x00000080

	smCxSmIcon     = 49
	smCySmIcon     = 50
	idiApplication = 32512

	mfString    = 0x00000000
	mfGrayed    = 0x00000001
	mfDisabled  = 0x00000002
	mfChecked   = 0x00000008
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	swpNoSize         = 0x0001
	swpNoMove         = 0x0002
	swpShowWindow     = 0x0040
	swpAsyncWindowPos = 0x4000

	wmGetText       = 0x000D
	smtoBlock       = 0x0001
	smtoAbortIfHung = 0x0002

	errorClassAlreadyExists = syscall.Errno(1410)

	cmdShowWindow       = 1001
	cmdHideWindow       = 1002
	cmdToggleAutoSwitch = 1003
	cmdToggleAutostart  = 1004
	cmdRefreshQuotas    = 1005
	cmdOpenBrowserTab   = 1006
	cmdQuitApp          = 1009
)

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type notifyIconDataW struct {
	CbSize            uint32
	HWnd              uintptr
	UID               uint32
	UFlags            uint32
	UCallbackMessage  uint32
	HIcon             uintptr
	SzTip             [128]uint16
	DwState           uint32
	DwStateMask       uint32
	SzInfo            [256]uint16
	UVersionOrTimeout uint32
	SzInfoTitle       [64]uint16
	DwInfoFlags       uint32
	GuidItem          winGUID
	HBalloonIcon      uintptr
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winPoint struct {
	X int32
	Y int32
}

type winMsg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

var (
	callbacksOnce       sync.Once
	wndProcCallback     uintptr
	enumWindowsCallback uintptr
	trayClassNameUTF16  *uint16
	taskbarCreatedMsgID uint32

	trayRegistryMu     sync.RWMutex
	trayByHWND         = map[uintptr]*Manager{}
	pendingCreatingMu  sync.Mutex
	pendingCreatingMgr *Manager

	enumWinMu         sync.Mutex
	activeEnumVisitor func(hwnd uintptr) bool
)

const trayWindowClassName = "AGYAutoSwitcherTrayHiddenWnd"

func enablePerMonitorDPIAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4 = ^uintptr(3)
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		if ok, _, _ := procSetProcessDpiAwarenessCtx.Call(^uintptr(3)); ok != 0 {
			return
		}
	}
	if procSetProcessDPIAware.Find() == nil {
		_, _, _ = procSetProcessDPIAware.Call()
	}
}

func initWin32CallbacksOnce() {
	callbacksOnce.Do(func() {
		enablePerMonitorDPIAwareness()
		wndProcCallback = syscall.NewCallback(trayWndProc)
		enumWindowsCallback = syscall.NewCallback(enumWindowsProc)
		trayClassNameUTF16, _ = syscall.UTF16PtrFromString(trayWindowClassName)
		if tbName, err := syscall.UTF16PtrFromString("TaskbarCreated"); err == nil {
			msg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(tbName)))
			taskbarCreatedMsgID = uint32(msg)
		}
	})
}

// AllowForegroundActivation grants any background daemon process permission to bring the Control Center window
// to foreground when woken up by a user-initiated second instance launch.
func AllowForegroundActivation() {
	_, _, _ = procAllowSetForegroundWindow.Call(uintptr(asfwAny))
}

func enumWindowsProc(hwnd, _ uintptr) uintptr {
	if activeEnumVisitor != nil {
		if !activeEnumVisitor(hwnd) {
			return 0
		}
	}
	return 1
}

func getWindowTextNonBlocking(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	// InternalGetWindowText copies tagWND.strName directly from the Win32 kernel window object without
	// sending cross-process WM_GETTEXT messages, so it never deadlocks on hung/suspended foreign HWNDs.
	// When n == 0, the kernel window title is genuinely empty — NEVER fall through to synchronous
	// GetWindowTextLengthW/GetWindowTextW (which sends blocking cross-process WM_GETTEXTLENGTH).
	if procInternalGetWindowText.Find() == nil {
		var kbuf [512]uint16
		n, _, _ := procInternalGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&kbuf[0])), uintptr(len(kbuf)))
		if n > 0 && int(n) < len(kbuf) {
			return syscall.UTF16ToString(kbuf[:n])
		}
		return ""
	}
	if procIsHungAppWindow.Find() == nil {
		if hung, _, _ := procIsHungAppWindow.Call(hwnd); hung != 0 {
			return ""
		}
	}
	if procSendMessageTimeoutW.Find() == nil {
		var buf [512]uint16
		var copied uintptr
		ok, _, _ := procSendMessageTimeoutW.Call(
			hwnd,
			wmGetText,
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(smtoBlock|smtoAbortIfHung),
			80,
			uintptr(unsafe.Pointer(&copied)),
		)
		if ok != 0 && copied > 0 && int(copied) < len(buf) {
			return syscall.UTF16ToString(buf[:copied])
		}
	}
	return ""
}

func getWindowText(hwnd uintptr) string {
	return getWindowTextNonBlocking(hwnd)
}

func getWindowClassName(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func isWindowValid(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	r, _, _ := procIsWindow.Call(hwnd)
	return r != 0
}

func isWindowVisible(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

func isWindowMinimized(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	r, _, _ := procIsIconic.Call(hwnd)
	return r != 0
}

func isCurrentThreadDefaultDesktop() bool {
	const uoiName = 2
	tid, _, _ := procGetCurrentThreadId.Call()
	curDesk, _, _ := procGetThreadDesktop.Call(tid)
	if curDesk == 0 {
		return false
	}
	var buf [128]uint16
	var needed uint32
	ok, _, _ := procGetUserObjectInformationW.Call(
		curDesk,
		uoiName,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)*2),
		uintptr(unsafe.Pointer(&needed)),
	)
	return ok != 0 && strings.EqualFold(syscall.UTF16ToString(buf[:]), "Default")
}

func findMatchingTopLevelWindow(matcher WindowMatcherFunc) uintptr {
	initWin32CallbacksOnce()
	if matcher == nil {
		matcher = IsControlCenterAppWindow
	}

	enumWinMu.Lock()
	defer enumWinMu.Unlock()

	var matchedVisible, matchedAny uintptr
	activeEnumVisitor = func(hwnd uintptr) bool {
		cls := getWindowClassName(hwnd)
		if cls == "" {
			return true
		}
		title := getWindowText(hwnd)
		if title == "" {
			return true
		}
		if matcher(title, cls) {
			if matchedAny == 0 {
				matchedAny = hwnd
			}
			if isWindowVisible(hwnd) {
				matchedVisible = hwnd
				return false // Prefer visible match immediately
			}
		}
		return true
	}
	_, _, _ = procEnumWindows.Call(enumWindowsCallback, 0)
	// If the calling goroutine runs on an OS thread not attached to WinSta0\Default (e.g., an HTTP handler or background service thread),
	// also inspect WinSta0\Default directly via EnumDesktopWindows so the user's interactive Control Center window is always found.
	if matchedVisible == 0 && matchedAny == 0 && !isCurrentThreadDefaultDesktop() {
		const desktopEnumAccess = 0x0001 | 0x0040 // DESKTOP_READOBJECTS | DESKTOP_ENUMERATE
		if defName, err := syscall.UTF16PtrFromString("Default"); err == nil {
			hDesk, _, _ := procOpenDesktopW.Call(uintptr(unsafe.Pointer(defName)), 0, 0, desktopEnumAccess)
			if hDesk != 0 {
				_, _, _ = procEnumDesktopWindows.Call(hDesk, enumWindowsCallback, 0)
				_, _, _ = procCloseDesktop.Call(hDesk)
			}
		}
	}
	activeEnumVisitor = nil

	if matchedVisible != 0 {
		return matchedVisible
	}
	return matchedAny
}

func showWindowBoundedWait(hwnd uintptr, cmd uintptr, wantVisible bool, maxWait time.Duration) {
	if hwnd == 0 {
		return
	}
	if procShowWindowAsync.Find() == nil {
		_, _, _ = procShowWindowAsync.Call(hwnd, cmd)
		deadline := time.Now().Add(maxWait)
		for time.Now().Before(deadline) {
			curVis := isWindowVisible(hwnd) && !isWindowMinimized(hwnd)
			if curVis == wantVisible {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		return
	}
	_, _, _ = procShowWindow.Call(hwnd, cmd)
}

func bringWindowToFront(hwnd uintptr) {
	if !isWindowValid(hwnd) {
		return
	}
	if !isWindowVisible(hwnd) {
		showWindowBoundedWait(hwnd, swShow, true, 60*time.Millisecond)
	}
	if isWindowMinimized(hwnd) {
		showWindowBoundedWait(hwnd, swRestore, true, 60*time.Millisecond)
	}
	const (
		hwndTopMost   = ^uintptr(0)
		hwndNoTopMost = ^uintptr(1)
		flags         = uintptr(swpNoMove | swpNoSize | swpShowWindow | swpAsyncWindowPos)
	)
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopMost, 0, 0, 0, 0, flags)
	_, _, _ = procSetWindowPos.Call(hwnd, hwndNoTopMost, 0, 0, 0, 0, flags)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
}

// ShowExistingOrLaunch unhides, restores, and focuses an existing Control Center --app window if present,
// or calls launchFn(uiURL) when no window currently exists.
func ShowExistingOrLaunch(uiURL string, launchFn func(string) error) error {
	if hwnd := findMatchingTopLevelWindow(IsControlCenterAppWindow); hwnd != 0 {
		bringWindowToFront(hwnd)
		return nil
	}
	if launchFn != nil {
		return launchFn(uiURL)
	}
	return nil
}

func regReadString(hKey uintptr, valueName string) (string, bool) {
	namePtr, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return "", false
	}
	var valType uint32
	var byteLen uint32
	ret, _, _ := procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(namePtr)),
		0,
		uintptr(unsafe.Pointer(&valType)),
		0,
		uintptr(unsafe.Pointer(&byteLen)),
	)
	if ret != regErrSuccess || (valType != regSz && valType != regExpandSz) || byteLen == 0 || byteLen > 16384 {
		return "", false
	}
	u16Len := (byteLen + 1) / 2
	buf := make([]uint16, u16Len+1)
	byteCap := uint32(len(buf) * 2)
	ret, _, _ = procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(namePtr)),
		0,
		uintptr(unsafe.Pointer(&valType)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&byteCap)),
	)
	if ret != regErrSuccess {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func regReadDWORD(hKey uintptr, valueName string) (uint32, bool, uintptr) {
	namePtr, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return 0, false, 0
	}
	var valType uint32
	var raw [4]byte
	byteLen := uint32(len(raw))
	ret, _, _ := procRegQueryValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(namePtr)),
		0,
		uintptr(unsafe.Pointer(&valType)),
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(unsafe.Pointer(&byteLen)),
	)
	if ret != regErrSuccess || valType != regDword || byteLen != 4 {
		return 0, false, ret
	}
	return binary.LittleEndian.Uint32(raw[:]), true, regErrSuccess
}

// ensureTaskbarIconPromoted inspects Windows 11's per-user HKCU\Control Panel\NotifyIconSettings
// entries for selfExe and sets IsPromoted=1 ONLY when IsPromoted has never been set yet (ERROR_FILE_NOT_FOUND).
// If the user ever manually unpins the icon in Windows Settings (which writes IsPromoted=0), it respects 0.
func ensureTaskbarIconPromoted(selfExe string, uid uint32) (promotedNow bool, isPromoted bool, foundKey bool) {
	if strings.TrimSpace(selfExe) == "" {
		var err error
		selfExe, err = os.Executable()
		if err != nil || strings.TrimSpace(selfExe) == "" {
			return false, false, false
		}
	}
	parentPath, err := syscall.UTF16PtrFromString(`Control Panel\NotifyIconSettings`)
	if err != nil {
		return false, false, false
	}
	isPromotedName, err := syscall.UTF16PtrFromString("IsPromoted")
	if err != nil {
		return false, false, false
	}

	var hParent uintptr
	ret, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(parentPath)),
		0,
		keyRead,
		uintptr(unsafe.Pointer(&hParent)),
	)
	if ret != regErrSuccess || hParent == 0 {
		return false, false, false
	}
	defer procRegCloseKey.Call(hParent)

	for idx := uint32(0); idx < 4096; idx++ {
		var nameBuf [256]uint16
		nameLen := uint32(len(nameBuf))
		rEnum, _, _ := procRegEnumKeyExW.Call(
			hParent,
			uintptr(idx),
			uintptr(unsafe.Pointer(&nameBuf[0])),
			uintptr(unsafe.Pointer(&nameLen)),
			0, 0, 0, 0,
		)
		if rEnum != regErrSuccess {
			break
		}
		subName := syscall.UTF16ToString(nameBuf[:nameLen])
		subPtr, err := syscall.UTF16PtrFromString(subName)
		if err != nil {
			continue
		}

		var hSub uintptr
		canWrite := true
		rOpen, _, _ := procRegOpenKeyExW.Call(
			hParent,
			uintptr(unsafe.Pointer(subPtr)),
			0,
			keyRead|keySetValue,
			uintptr(unsafe.Pointer(&hSub)),
		)
		if rOpen != regErrSuccess {
			canWrite = false
			rOpen, _, _ = procRegOpenKeyExW.Call(
				hParent,
				uintptr(unsafe.Pointer(subPtr)),
				0,
				keyRead,
				uintptr(unsafe.Pointer(&hSub)),
			)
			if rOpen != regErrSuccess || hSub == 0 {
				continue
			}
		}

		exeVal, hasExe := regReadString(hSub, "ExecutablePath")
		if !hasExe || !MatchesNotifyIconExecutable(exeVal, selfExe) {
			_, _, _ = procRegCloseKey.Call(hSub)
			continue
		}
		if subUID, hasUID, _ := regReadDWORD(hSub, "UID"); hasUID && uid != 0 && subUID != uid {
			_, _, _ = procRegCloseKey.Call(hSub)
			continue
		}

		foundKey = true
		curVal, exists, qRet := regReadDWORD(hSub, "IsPromoted")
		if exists {
			if curVal != 0 {
				isPromoted = true
			}
		} else if qRet == regErrFileNotFound && canWrite {
			var one [4]byte
			binary.LittleEndian.PutUint32(one[:], 1)
			rSet, _, _ := procRegSetValueExW.Call(
				hSub,
				uintptr(unsafe.Pointer(isPromotedName)),
				0,
				regDword,
				uintptr(unsafe.Pointer(&one[0])),
				4,
			)
			if rSet == regErrSuccess {
				promotedNow = true
				isPromoted = true
			}
		}
		_, _, _ = procRegCloseKey.Call(hSub)
	}
	return promotedNow, isPromoted, foundKey
}

// Manager manages the native Windows System Tray icon and Control Center window visibility toggling.
type Manager struct {
	cfg Config

	mu             sync.Mutex
	running        bool
	iconRegistered bool
	iconPromoted   bool
	closed         bool
	hwnd           uintptr
	hIcon          uintptr
	ownsIcon       bool
	latestTip      string
	doneCh         chan struct{}

	winMu             sync.Mutex
	cachedTargetHWND  uintptr
	lastLaunchAt      time.Time
	lastClickToggleAt time.Time
	ignoreNextLBtnUp  bool
	lastWinExists     atomic.Bool
	lastWinVisible    atomic.Bool
	pendingHideTarget atomic.Uintptr
}

// New creates a Pure-Go Windows System Tray & Window Toggle manager.
func New(cfg Config) *Manager {
	if cfg.WindowMatcher == nil {
		cfg.WindowMatcher = IsControlCenterAppWindow
	}
	if len(cfg.IconICO) == 0 {
		cfg.IconICO = EmbeddedIconICO
	}
	tip := strings.TrimSpace(cfg.Tooltip)
	if tip == "" {
		tip = "AGY Auto Switcher — Pure-Go Control Center"
	}
	return &Manager{
		cfg:       cfg,
		latestTip: tip,
		doneCh:    make(chan struct{}),
	}
}

// HWND returns the underlying Win32 hidden tray window handle (0 if not running).
func (m *Manager) HWND() uintptr {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.hwnd
}

// TaskbarCreatedMsg returns the registered Win32 "TaskbarCreated" broadcast message ID.
func (m *Manager) TaskbarCreatedMsg() uint32 {
	initWin32CallbacksOnce()
	return taskbarCreatedMsgID
}

func createTrayHIcon(icoBytes []byte) (uintptr, bool) {
	cx, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	cy, _, _ := procGetSystemMetrics.Call(smCySmIcon)
	if cx == 0 {
		cx = 16
	}
	if cy == 0 {
		cy = cx
	}
	if entries, err := ParseICOEntries(icoBytes); err == nil {
		if best, ok := SelectBestICOEntry(entries, int(cx), int(cy)); ok && len(best.Data) > 0 {
			hIcon, _, _ := procCreateIconFromResourceEx.Call(
				uintptr(unsafe.Pointer(&best.Data[0])),
				uintptr(len(best.Data)),
				1, // fIcon = TRUE
				0x00030000,
				cx,
				cy,
				0, // LR_DEFAULTCOLOR
			)
			if hIcon != 0 {
				return hIcon, true
			}
		}
	}
	fallback, _, _ := procLoadIconW.Call(0, idiApplication)
	return fallback, false
}

func attachThreadToInteractiveDefaultDesktop() uintptr {
	const (
		uoiName = 2
		// DESKTOP_READOBJECTS | DESKTOP_CREATEWINDOW | DESKTOP_CREATEMENU | DESKTOP_ENUMERATE | DESKTOP_WRITEOBJECTS
		desktopAccess = 0x0001 | 0x0002 | 0x0004 | 0x0040 | 0x0080
	)
	tid, _, _ := procGetCurrentThreadId.Call()
	curDesk, _, _ := procGetThreadDesktop.Call(tid)
	if curDesk != 0 {
		var buf [128]uint16
		var needed uint32
		ok, _, _ := procGetUserObjectInformationW.Call(
			curDesk,
			uoiName,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)*2),
			uintptr(unsafe.Pointer(&needed)),
		)
		if ok != 0 && strings.EqualFold(syscall.UTF16ToString(buf[:]), "Default") {
			return 0
		}
	}
	defName, err := syscall.UTF16PtrFromString("Default")
	if err != nil {
		return 0
	}
	hDesk, _, _ := procOpenDesktopW.Call(uintptr(unsafe.Pointer(defName)), 0, 0, desktopAccess)
	if hDesk == 0 {
		return 0
	}
	ok, _, _ := procSetThreadDesktop.Call(hDesk)
	if ok == 0 {
		_, _, _ = procCloseDesktop.Call(hDesk)
		return 0
	}
	return hDesk
}

// Start launches the dedicated Win32 GUI message loop thread and adds the AGY icon to the Windows Taskbar tray.
func (m *Manager) Start(ctx context.Context) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return nil
	}
	if m.closed {
		m.mu.Unlock()
		return fmt.Errorf("systray manager already closed")
	}
	m.mu.Unlock()

	initWin32CallbacksOnce()
	errCh := make(chan error, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(m.doneCh)

		var switchedDesk uintptr
		if m.cfg.AttachInteractiveDesktop {
			switchedDesk = attachThreadToInteractiveDefaultDesktop()
			if switchedDesk != 0 {
				defer procCloseDesktop.Call(switchedDesk)
			}
		}

		hInst, _, _ := procGetModuleHandle.Call(0)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   wndProcCallback,
			HInstance:     hInst,
			LpszClassName: trayClassNameUTF16,
		}
		atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 && regErr != errorClassAlreadyExists {
			errCh <- fmt.Errorf("RegisterClassExW: %w", regErr)
			return
		}

		winName, _ := syscall.UTF16PtrFromString("AGYAutoSwitcherTray")
		pendingCreatingMu.Lock()
		pendingCreatingMgr = m
		hwnd, _, createErr := procCreateWindowExW.Call(
			uintptr(wsExToolWindow),
			uintptr(unsafe.Pointer(trayClassNameUTF16)),
			uintptr(unsafe.Pointer(winName)),
			uintptr(wsOverlapped),
			0, 0, 0, 0,
			0, // Top-level hidden window (NOT HWND_MESSAGE) so it receives TaskbarCreated broadcasts!
			0,
			hInst,
			0,
		)
		if hwnd != 0 {
			trayRegistryMu.Lock()
			trayByHWND[hwnd] = m
			trayRegistryMu.Unlock()
		}
		pendingCreatingMgr = nil
		pendingCreatingMu.Unlock()

		if hwnd == 0 {
			errCh <- fmt.Errorf("CreateWindowExW: %w", createErr)
			return
		}
		allowTrayUIPIMessages(hwnd)

		hIcon, ownsIcon := createTrayHIcon(m.cfg.IconICO)

		m.mu.Lock()
		m.hwnd = hwnd
		m.hIcon = hIcon
		m.ownsIcon = ownsIcon
		tip := m.latestTip
		m.mu.Unlock()

		// Pre-promote existing NotifyIconSettings entry (if present from an earlier run) BEFORE NIM_ADD
		// because Windows 11 Explorer evaluates IsPromoted during NIM_ADD.
		if m.cfg.PromoteOnTaskbar {
			_, prom, _ := ensureTaskbarIconPromoted("", trayIconUID)
			m.mu.Lock()
			m.iconPromoted = prom
			m.mu.Unlock()
		}

		addedErr := m.shellNotifyIconOnThread(nimAdd, hwnd, hIcon, tip)
		if addedErr != nil {
			time.Sleep(120 * time.Millisecond)
			addedErr = m.shellNotifyIconOnThread(nimAdd, hwnd, hIcon, tip)
		}

		m.mu.Lock()
		m.running = true
		m.iconRegistered = (addedErr == nil)
		needRetry := !m.iconRegistered
		m.mu.Unlock()

		if addedErr == nil {
			m.syncTaskbarPromotionAsync(hwnd)
		}
		errCh <- nil

		if needRetry {
			go func(targetHWND uintptr) {
				ticker := time.NewTicker(2 * time.Second)
				defer ticker.Stop()
				for attempt := 0; attempt < 15; attempt++ {
					select {
					case <-m.doneCh:
						return
					case <-ticker.C:
						m.mu.Lock()
						already := m.iconRegistered || m.closed
						m.mu.Unlock()
						if already {
							return
						}
						_, _, _ = procPostMessageW.Call(targetHWND, wmTrayRetryAdd, 0, 0)
					}
				}
			}(hwnd)
		}

		defer func() {
			_ = m.shellNotifyIconOnThread(nimDelete, hwnd, 0, "")
			trayRegistryMu.Lock()
			delete(trayByHWND, hwnd)
			trayRegistryMu.Unlock()

			m.mu.Lock()
			m.running = false
			m.iconRegistered = false
			m.hwnd = 0
			iconToFree := uintptr(0)
			if m.ownsIcon && m.hIcon != 0 {
				iconToFree = m.hIcon
			}
			m.hIcon = 0
			m.ownsIcon = false
			m.mu.Unlock()

			if iconToFree != 0 {
				_, _, _ = procDestroyIcon.Call(iconToFree)
			}
		}()

		var msg winMsg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()

	if err := <-errCh; err != nil {
		return err
	}

	if ctx != nil {
		go func() {
			select {
			case <-ctx.Done():
				_ = m.Close()
			case <-m.doneCh:
			}
		}()
	}
	return nil
}

func allowTrayUIPIMessages(hwnd uintptr) bool {
	if hwnd == 0 || procChangeWindowMessageFilterEx.Find() != nil {
		return false
	}
	const msgfltAllow = 1
	okCb, _, _ := procChangeWindowMessageFilterEx.Call(hwnd, wmTrayCallback, msgfltAllow, 0)
	okTb := uintptr(1)
	if taskbarCreatedMsgID != 0 {
		okTb, _, _ = procChangeWindowMessageFilterEx.Call(hwnd, uintptr(taskbarCreatedMsgID), msgfltAllow, 0)
	}
	return okCb != 0 && okTb != 0
}

func (m *Manager) buildNotifyIconData(hwnd, hIcon uintptr, tip string) notifyIconDataW {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = trayIconUID
	nid.UFlags = nifMessage | nifTip
	nid.UCallbackMessage = wmTrayCallback
	if hIcon != 0 {
		nid.UFlags |= nifIcon
		nid.HIcon = hIcon
	}
	encoded := EncodeUTF16Tip(tip, len(nid.SzTip))
	copy(nid.SzTip[:], encoded)
	return nid
}

func (m *Manager) shellNotifyIconOnThread(action uint32, hwnd, hIcon uintptr, tip string) error {
	if hwnd == 0 {
		return nil
	}
	nid := m.buildNotifyIconData(hwnd, hIcon, tip)
	if action == nimDelete {
		nid.UFlags = 0
	}
	ok, _, callErr := procShellNotifyIconW.Call(uintptr(action), uintptr(unsafe.Pointer(&nid)))
	if ok == 0 {
		return fmt.Errorf("Shell_NotifyIconW(0x%x): %w", action, callErr)
	}
	return nil
}

// UpdateTooltip dynamically updates the hover tooltip text on the Windows Taskbar tray icon.
func (m *Manager) UpdateTooltip(tip string) {
	clean := strings.TrimSpace(tip)
	if clean == "" {
		return
	}
	m.mu.Lock()
	changed := m.latestTip != clean
	m.latestTip = clean
	hwnd := m.hwnd
	running := m.running
	m.mu.Unlock()

	if changed && running && hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmTrayUpdateTip, 0, 0)
	}
}

// RefreshTooltip queries StateProvider and updates the taskbar tray tooltip if changed.
func (m *Manager) RefreshTooltip() {
	if m.cfg.StateProvider == nil {
		return
	}
	st := m.cfg.StateProvider()
	m.UpdateTooltip(FormatTrayTooltip(st, m.cfg.UIURL))
}

func (m *Manager) resolveTargetHWNDLocked() uintptr {
	if m.cachedTargetHWND != 0 && isWindowValid(m.cachedTargetHWND) {
		cls := getWindowClassName(m.cachedTargetHWND)
		title := getWindowText(m.cachedTargetHWND)
		if m.cfg.WindowMatcher(title, cls) {
			return m.cachedTargetHWND
		}
		m.cachedTargetHWND = 0
	}
	found := findMatchingTopLevelWindow(m.cfg.WindowMatcher)
	if found != 0 {
		m.cachedTargetHWND = found
	}
	return found
}

func (m *Manager) syncTaskbarPromotionOnce(targetHWND uintptr) bool {
	if !m.cfg.PromoteOnTaskbar {
		return true
	}
	promotedNow, isPromoted, foundKey := ensureTaskbarIconPromoted("", trayIconUID)
	m.mu.Lock()
	m.iconPromoted = isPromoted
	closed := m.closed
	m.mu.Unlock()
	if promotedNow && !closed && targetHWND != 0 {
		// Windows 11 Explorer reads IsPromoted only at NIM_ADD time (NIM_MODIFY does not move an overflow icon onto Shell_TrayWnd).
		_, _, _ = procPostMessageW.Call(targetHWND, wmTrayReAdd, 0, 0)
	}
	return foundKey
}

func (m *Manager) syncTaskbarPromotionAsync(targetHWND uintptr) {
	if !m.cfg.PromoteOnTaskbar {
		return
	}
	if m.syncTaskbarPromotionOnce(targetHWND) {
		return
	}
	// On very first launch, Windows 11 Explorer may flush the new NotifyIconSettings registry subkey
	// a few hundred milliseconds after Shell_NotifyIconW(NIM_ADD) returns.
	go func() {
		for _, waitDur := range []time.Duration{250 * time.Millisecond, 800 * time.Millisecond, 2000 * time.Millisecond} {
			select {
			case <-m.doneCh:
				return
			case <-time.After(waitDur):
				if m.syncTaskbarPromotionOnce(targetHWND) {
					return
				}
			}
		}
	}()
}

// Status returns the current tray status and live visibility of the Control Center window.
// Uses TryLock on winMu with atomic last-known window visibility fallback so HTTP /api/systray/status
// and /api/status NEVER stall even if a tray action currently holds winMu.
func (m *Manager) Status() Status {
	m.mu.Lock()
	running := m.running
	iconReg := m.iconRegistered
	iconProm := m.iconPromoted
	m.mu.Unlock()

	exists := m.lastWinExists.Load()
	visible := m.lastWinVisible.Load()
	if m.winMu.TryLock() {
		target := m.resolveTargetHWNDLocked()
		exists = target != 0
		visible = exists && isWindowVisible(target) && !isWindowMinimized(target)
		if visible && m.pendingHideTarget.Load() == target {
			visible = false
		} else if !visible && m.pendingHideTarget.Load() == target {
			m.pendingHideTarget.Store(0)
		}
		m.lastWinExists.Store(exists)
		m.lastWinVisible.Store(visible)
		m.winMu.Unlock()
	}

	return Status{
		Supported:      true,
		Running:        running,
		IconRegistered: iconReg,
		IconPromoted:   iconProm,
		WindowExists:   exists,
		WindowVisible:  visible,
	}
}

// ShowWindow shows, restores, and brings the Control Center window to foreground (launching it if not yet open).
func (m *Manager) ShowWindow() (bool, error) {
	m.winMu.Lock()
	target := m.resolveTargetHWNDLocked()
	if target != 0 {
		m.pendingHideTarget.Store(0)
		m.lastWinExists.Store(true)
		m.lastWinVisible.Store(true)
		m.winMu.Unlock()
		bringWindowToFront(target)
		return true, nil
	}

	now := time.Now()
	if now.Sub(m.lastLaunchAt) < 1500*time.Millisecond {
		m.winMu.Unlock()
		return true, nil
	}
	m.lastLaunchAt = now
	openFn := m.cfg.OpenAppWindow
	uiURL := m.cfg.UIURL
	m.winMu.Unlock()

	if openFn == nil {
		return false, nil
	}
	if err := openFn(uiURL); err != nil {
		return false, err
	}
	go func() {
		deadline := time.Now().Add(2500 * time.Millisecond)
		for time.Now().Before(deadline) {
			time.Sleep(100 * time.Millisecond)
			m.winMu.Lock()
			hwnd := m.resolveTargetHWNDLocked()
			if hwnd != 0 {
				m.lastWinExists.Store(true)
				m.lastWinVisible.Store(true)
				m.winMu.Unlock()
				bringWindowToFront(hwnd)
				return
			}
			m.winMu.Unlock()
		}
	}()
	return true, nil
}

// HideWindow hides the Control Center --app window cleanly into the system tray without terminating the app.
func (m *Manager) HideWindow() (bool, error) {
	m.winMu.Lock()
	target := m.resolveTargetHWNDLocked()
	if target == 0 {
		m.lastWinExists.Store(false)
		m.lastWinVisible.Store(false)
		m.winMu.Unlock()
		return false, nil
	}
	wasVis := isWindowVisible(target)
	m.pendingHideTarget.Store(target)
	m.lastWinExists.Store(true)
	m.lastWinVisible.Store(false)
	m.winMu.Unlock()
	if wasVis {
		showWindowBoundedWait(target, swHide, false, 60*time.Millisecond)
		if !isWindowVisible(target) {
			m.pendingHideTarget.CompareAndSwap(target, 0)
		}
	}
	return true, nil
}

// ToggleWindow hides the Control Center window if currently visible and unminimized, otherwise shows and focuses it.
func (m *Manager) ToggleWindow() (bool, error) {
	m.winMu.Lock()
	target := m.resolveTargetHWNDLocked()
	if target != 0 && isWindowVisible(target) && !isWindowMinimized(target) && m.pendingHideTarget.Load() != target {
		m.pendingHideTarget.Store(target)
		m.lastWinExists.Store(true)
		m.lastWinVisible.Store(false)
		m.winMu.Unlock()
		showWindowBoundedWait(target, swHide, false, 60*time.Millisecond)
		if !isWindowVisible(target) {
			m.pendingHideTarget.CompareAndSwap(target, 0)
		}
		return false, nil
	}
	if target != 0 {
		m.pendingHideTarget.Store(0)
		m.lastWinExists.Store(true)
		m.lastWinVisible.Store(true)
		m.winMu.Unlock()
		bringWindowToFront(target)
		return true, nil
	}
	m.winMu.Unlock()
	return m.ShowWindow()
}

// CloseAppWindow sends WM_CLOSE to the Control Center --app window (whether currently visible or hidden).
func (m *Manager) CloseAppWindow() {
	m.winMu.Lock()
	target := m.resolveTargetHWNDLocked()
	m.cachedTargetHWND = 0
	m.winMu.Unlock()

	if target != 0 && isWindowValid(target) {
		_, _, _ = procPostMessageW.Call(target, wmClose, 0, 0)
	}
}

// Close removes the taskbar tray icon, closes any hidden app window so no invisible HWND leaks, and stops the message pump.
func (m *Manager) Close() error {
	m.mu.Lock()
	if m.closed {
		done := m.doneCh
		wasRunning := m.running
		m.mu.Unlock()
		if wasRunning {
			<-done
		}
		return nil
	}
	m.closed = true
	hwnd := m.hwnd
	running := m.running
	done := m.doneCh
	m.mu.Unlock()

	// Ensure a hidden (SW_HIDE) app window (or one mid-async-hide) is never orphaned invisibly when the tray exits
	m.winMu.Lock()
	target := m.resolveTargetHWNDLocked()
	m.cachedTargetHWND = 0
	m.winMu.Unlock()
	wasHidden := !isWindowVisible(target) || m.pendingHideTarget.Load() == target || !m.lastWinVisible.Load()
	m.pendingHideTarget.Store(0)
	if target != 0 && isWindowValid(target) && wasHidden {
		_, _, _ = procPostMessageW.Call(target, wmClose, 0, 0)
	}

	if running && hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmTrayShutdown, 0, 0)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
	return nil
}

func appendMenuString(hMenu uintptr, flags uint32, id uintptr, label string) {
	ptr, err := syscall.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	_, _, _ = procAppendMenuW.Call(hMenu, uintptr(flags), id, uintptr(unsafe.Pointer(ptr)))
}

func (m *Manager) showContextMenuOnThread(hwnd uintptr) {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	winStatus := m.Status()
	var ms MenuState
	if m.cfg.StateProvider != nil {
		ms = m.cfg.StateProvider()
	}
	ms.WindowVisible = winStatus.WindowVisible

	if winStatus.WindowVisible {
		appendMenuString(hMenu, mfString, cmdHideWindow, "🙈 Ẩn giao diện xuống khay")
		_, _, _ = procSetMenuDefaultItem.Call(hMenu, cmdHideWindow, 0)
		appendMenuString(hMenu, mfString, cmdShowWindow, "⚡ Đưa giao diện lên trước")
	} else {
		appendMenuString(hMenu, mfString, cmdShowWindow, "⚡ Hiển thị Bảng điều khiển")
		_, _, _ = procSetMenuDefaultItem.Call(hMenu, cmdShowWindow, 0)
	}

	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)

	activeLine := "🎯 AGY Auto Switcher đang trực ngầm"
	if em := strings.TrimSpace(ms.ActiveEmail); em != "" {
		activeLine = fmt.Sprintf("🎯 Đang dùng: %s", em)
	}
	appendMenuString(hMenu, mfString|mfGrayed|mfDisabled, 0, activeLine)

	autoFlags := uint32(mfString)
	if ms.AutoSwitchEnabled {
		autoFlags |= mfChecked
	}
	appendMenuString(hMenu, autoFlags, cmdToggleAutoSwitch, "🔄 Tự động chuyển tài khoản (Auto-Switch)")

	if ms.AutostartSupported || m.cfg.OnToggleAutostart != nil {
		startFlags := uint32(mfString)
		if ms.AutostartEnabled {
			startFlags |= mfChecked
		}
		appendMenuString(hMenu, startFlags, cmdToggleAutostart, "🚀 Khởi động ngầm cùng Windows")
	}

	if m.cfg.OnRefreshQuotas != nil {
		appendMenuString(hMenu, mfString, cmdRefreshQuotas, "📊 Cập nhật Quota toàn bộ ngay")
	}
	if m.cfg.OpenBrowserTab != nil && strings.TrimSpace(m.cfg.UIURL) != "" {
		appendMenuString(hMenu, mfString, cmdOpenBrowserTab, "🌐 Mở trên trình duyệt Web")
	}

	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	appendMenuString(hMenu, mfString, cmdQuitApp, "❌ Thoát hoàn toàn AGY Auto Switcher")

	var pt winPoint
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

	// Required by MSDN KB135788 so clicking outside dismisses the tray popup menu cleanly
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		hMenu,
		uintptr(tpmReturnCmd|tpmRightButton|tpmNoNotify),
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		hwnd,
		0,
	)
	_, _, _ = procPostMessageW.Call(hwnd, wmNull, 0, 0)

	if cmd != 0 {
		go m.dispatchMenuCommand(uint32(cmd))
	}
}

func (m *Manager) dispatchMenuCommand(cmd uint32) {
	switch cmd {
	case cmdShowWindow:
		_, _ = m.ShowWindow()
	case cmdHideWindow:
		_, _ = m.HideWindow()
	case cmdToggleAutoSwitch:
		if m.cfg.OnToggleAutoSwitch != nil {
			_, _ = m.cfg.OnToggleAutoSwitch()
			m.RefreshTooltip()
		}
	case cmdToggleAutostart:
		if m.cfg.OnToggleAutostart != nil {
			_, _ = m.cfg.OnToggleAutostart()
		}
	case cmdRefreshQuotas:
		if m.cfg.OnRefreshQuotas != nil {
			m.cfg.OnRefreshQuotas()
		}
	case cmdOpenBrowserTab:
		if m.cfg.OpenBrowserTab != nil && strings.TrimSpace(m.cfg.UIURL) != "" {
			_ = m.cfg.OpenBrowserTab(m.cfg.UIURL)
		}
	case cmdQuitApp:
		m.CloseAppWindow()
		m.fireQuit(QuitReasonTrayMenu, false)
		_ = m.Close()
	}
}

func (m *Manager) handleTrayMouseMessage(event uint32, hwnd uintptr) {
	switch event {
	case wmLButtonUp:
		m.winMu.Lock()
		if m.ignoreNextLBtnUp {
			m.ignoreNextLBtnUp = false
			m.winMu.Unlock()
			return
		}
		now := time.Now()
		if now.Sub(m.lastClickToggleAt) < 300*time.Millisecond {
			m.winMu.Unlock()
			return
		}
		m.lastClickToggleAt = now
		m.winMu.Unlock()
		_, _ = m.ToggleWindow()

	case wmLButtonDblClk:
		m.winMu.Lock()
		m.ignoreNextLBtnUp = true
		m.lastClickToggleAt = time.Now()
		m.winMu.Unlock()
		_, _ = m.ShowWindow()

	case wmRButtonUp, wmContextMenu:
		m.showContextMenuOnThread(hwnd)
	}
}

func lookupManagerByHWND(hwnd uintptr) *Manager {
	trayRegistryMu.RLock()
	mgr := trayByHWND[hwnd]
	trayRegistryMu.RUnlock()
	if mgr != nil {
		return mgr
	}
	return pendingCreatingMgr
}

func (m *Manager) closeHiddenOrphanAppWindow() {
	m.winMu.Lock()
	target := m.resolveTargetHWNDLocked()
	m.cachedTargetHWND = 0
	m.winMu.Unlock()
	wasHidden := !isWindowVisible(target) || m.pendingHideTarget.Load() == target || !m.lastWinVisible.Load()
	m.pendingHideTarget.Store(0)
	if target != 0 && isWindowValid(target) && wasHidden {
		_, _, _ = procPostMessageW.Call(target, wmClose, 0, 0)
	}
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	mgr := lookupManagerByHWND(hwnd)
	if mgr != nil {
		if taskbarCreatedMsgID != 0 && msg == taskbarCreatedMsgID {
			mgr.mu.Lock()
			hIcon := mgr.hIcon
			tip := mgr.latestTip
			mgr.mu.Unlock()
			if err := mgr.shellNotifyIconOnThread(nimAdd, hwnd, hIcon, tip); err == nil {
				mgr.mu.Lock()
				mgr.iconRegistered = true
				mgr.mu.Unlock()
				mgr.syncTaskbarPromotionAsync(hwnd)
			}
			return 0
		}
		switch msg {
		case wmTrayCallback:
			mgr.handleTrayMouseMessage(uint32(lParam), hwnd)
			return 0
		case wmTrayRetryAdd:
			mgr.mu.Lock()
			hIcon := mgr.hIcon
			tip := mgr.latestTip
			already := mgr.iconRegistered
			mgr.mu.Unlock()
			if !already {
				if err := mgr.shellNotifyIconOnThread(nimAdd, hwnd, hIcon, tip); err == nil {
					mgr.mu.Lock()
					mgr.iconRegistered = true
					mgr.mu.Unlock()
					mgr.syncTaskbarPromotionAsync(hwnd)
				}
			}
			return 0
		case wmTrayReAdd:
			mgr.mu.Lock()
			hIcon := mgr.hIcon
			tip := mgr.latestTip
			closed := mgr.closed
			mgr.mu.Unlock()
			if !closed {
				_ = mgr.shellNotifyIconOnThread(nimDelete, hwnd, 0, "")
				if err := mgr.shellNotifyIconOnThread(nimAdd, hwnd, hIcon, tip); err == nil {
					mgr.mu.Lock()
					mgr.iconRegistered = true
					mgr.mu.Unlock()
				}
			}
			return 0
		case wmTrayUpdateTip:
			mgr.mu.Lock()
			hIcon := mgr.hIcon
			tip := mgr.latestTip
			already := mgr.iconRegistered
			mgr.mu.Unlock()
			if already {
				_ = mgr.shellNotifyIconOnThread(nimModify, hwnd, hIcon, tip)
			} else if err := mgr.shellNotifyIconOnThread(nimAdd, hwnd, hIcon, tip); err == nil {
				mgr.mu.Lock()
				mgr.iconRegistered = true
				mgr.mu.Unlock()
				mgr.syncTaskbarPromotionAsync(hwnd)
			}
			return 0
		case wmQueryEndSession:
			return 1
		case wmEndSession:
			if wParam != 0 {
				_ = mgr.shellNotifyIconOnThread(nimDelete, hwnd, 0, "")
				mgr.closeHiddenOrphanAppWindow()
				mgr.fireQuit(QuitReasonEndSession, true)
			}
			return 0
		case wmClose:
			// External graceful close (e.g. taskkill /IM AGY-OAuth-Booster.exe without /F):
			// clean up tray icon, close any hidden SW_HIDE app window, and notify main daemon to exit cleanly
			// instead of leaving a headless daemon running without a tray icon!
			mgr.mu.Lock()
			mgr.closed = true
			mgr.mu.Unlock()
			_ = mgr.shellNotifyIconOnThread(nimDelete, hwnd, 0, "")
			mgr.closeHiddenOrphanAppWindow()
			mgr.fireQuit(QuitReasonWMClose, true)
			_, _, _ = procDestroyWindow.Call(hwnd)
			return 0
		case wmTrayShutdown:
			_ = mgr.shellNotifyIconOnThread(nimDelete, hwnd, 0, "")
			_, _, _ = procDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			_, _, _ = procPostQuitMessage.Call(0)
			return 0
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}
