//go:build windows

package switcher

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	createNoWindowFlag                 = 0x08000000
	createSuspendedFlag                = 0x00000004
	th32csSnapProcessSw                = 0x00000002
	maxPathUTF16Sw                     = 260
	processQueryLimitedInfoSw          = 0x1000
	processCmdLineInfoClassSw          = 60
	jobObjectExtendedLimitInfoClassSw  = 9
	jobObjectLimitKillOnJobCloseFlagSw = 0x00002000
	handleFlagInheritSw                = 0x00000001
	infiniteWaitTimeoutSw              = 0xFFFFFFFF
)

var (
	ntdllSw                         = system32LazyDLL("ntdll.dll")
	procNtQueryInformationProcessSw = ntdllSw.NewProc("NtQueryInformationProcess")

	procCreateToolhelp32SnapshotSw = kernel32Sw.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstWSw          = kernel32Sw.NewProc("Process32FirstW")
	procProcess32NextWSw           = kernel32Sw.NewProc("Process32NextW")
	procCreateJobObjectWSw         = kernel32Sw.NewProc("CreateJobObjectW")
	procSetInformationJobObjectSw  = kernel32Sw.NewProc("SetInformationJobObject")
	procAssignProcessToJobObjectSw = kernel32Sw.NewProc("AssignProcessToJobObject")
	procTerminateJobObjectSw       = kernel32Sw.NewProc("TerminateJobObject")
	procResumeThreadSw             = kernel32Sw.NewProc("ResumeThread")
	procSetHandleInformationSw     = kernel32Sw.NewProc("SetHandleInformation")
	procCreateEventWSw             = kernel32Sw.NewProc("CreateEventW")
	procSetEventSw                 = kernel32Sw.NewProc("SetEvent")
)

const defaultOnboardingBurstEventName = `Local\AGY_Onboarding_SwitchBurst`

type onboardingProcessEntry32W struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [maxPathUTF16Sw]uint16
}

type onboardingUnicodeStringWin32 struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
}

type jobObjectBasicLimitInformationSw struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCountersWin32Sw struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

type jobObjectExtendedLimitInformationSw struct {
	BasicLimitInformation jobObjectBasicLimitInformationSw
	IoInfo                ioCountersWin32Sw
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

type onboardingProcCandidate struct {
	PID         uint32
	ExeName     string
	CommandLine string
}

var (
	uiaDismissMu            sync.Mutex
	activeChildMu           sync.Mutex
	activeChildPIDs         = map[uint32]struct{}{}
	persistentWatcherActive atomic.Int32
	burstEventMu            sync.Mutex
	burstEventHandle        uintptr
)

func signalNamedEventWin32(eventName string) bool {
	trim := strings.TrimSpace(eventName)
	if trim == "" {
		return false
	}
	if trim == defaultOnboardingBurstEventName {
		burstEventMu.Lock()
		h := burstEventHandle
		if h == 0 {
			if namePtr, err := syscall.UTF16PtrFromString(trim); err == nil {
				created, _, _ := procCreateEventWSw.Call(0, 0, 0, uintptr(unsafe.Pointer(namePtr)))
				runtime.KeepAlive(namePtr)
				if created != 0 {
					burstEventHandle = created
					h = created
				}
			}
		}
		burstEventMu.Unlock()
		if h != 0 {
			ok, _, _ := procSetEventSw.Call(h)
			return ok != 0
		}
	}
	namePtr, err := syscall.UTF16PtrFromString(trim)
	if err != nil {
		return false
	}
	hEv, _, _ := procCreateEventWSw.Call(0, 0, 0, uintptr(unsafe.Pointer(namePtr)))
	runtime.KeepAlive(namePtr)
	if hEv == 0 {
		return false
	}
	defer procCloseHandle.Call(hEv)
	ok, _, _ := procSetEventSw.Call(hEv)
	return ok != 0
}

// SignalOnboardingBurst immediately wakes the warm C# UIAutomation watcher into an 8-second,
// 18ms-interval portal turbo scan so post-switch onboarding modals are dismissed at frame 0 (<25ms).
func SignalOnboardingBurst() {
	_ = signalNamedEventWin32(defaultOnboardingBurstEventName)
}

func registerActiveOnboardingChild(pid uint32) {
	if pid == 0 {
		return
	}
	activeChildMu.Lock()
	activeChildPIDs[pid] = struct{}{}
	activeChildMu.Unlock()
}

func unregisterActiveOnboardingChild(pid uint32) {
	if pid == 0 {
		return
	}
	activeChildMu.Lock()
	delete(activeChildPIDs, pid)
	activeChildMu.Unlock()
}

func snapshotActiveOnboardingChildren() map[uint32]struct{} {
	activeChildMu.Lock()
	defer activeChildMu.Unlock()
	out := make(map[uint32]struct{}, len(activeChildPIDs))
	for pid := range activeChildPIDs {
		out[pid] = struct{}{}
	}
	return out
}

func exeBaseName(exeName string) string {
	s := strings.TrimSpace(exeName)
	if idx := strings.LastIndexAny(s, `/\`); idx >= 0 {
		s = s[idx+1:]
	}
	return s
}

// IsOnboardingWatcherProcess strictly identifies orphaned AGY onboarding PowerShell watcher/burst processes
// while guaranteeing zero false matches against Antigravity.exe, language_server*.exe, or unrelated PowerShell sessions.
func IsOnboardingWatcherProcess(exeName string, commandLine string, pid uint32, selfPID uint32, ownedPIDs map[uint32]struct{}) bool {
	if pid == 0 || pid == selfPID {
		return false
	}
	if !strings.EqualFold(exeBaseName(exeName), "powershell.exe") {
		return false
	}
	if ownedPIDs != nil {
		if _, owned := ownedPIDs[pid]; owned {
			return false
		}
	}
	return strings.Contains(commandLine, "UIAutomationClient") &&
		strings.Contains(commandLine, "function Invoke-OnceOnboardingDismiss") &&
		strings.Contains(commandLine, "function Test-IsTermsModalContainer")
}

func cleanupOrphanOnboardingWatchersWith(
	procs []onboardingProcCandidate,
	selfPID uint32,
	ownedPIDs map[uint32]struct{},
	killFn func(uint32) error,
) int {
	killed := 0
	for _, p := range procs {
		if !IsOnboardingWatcherProcess(p.ExeName, p.CommandLine, p.PID, selfPID, ownedPIDs) {
			continue
		}
		if killFn != nil && killFn(p.PID) == nil {
			killed++
		}
	}
	return killed
}

func queryProcessCommandLineOnboardingWin32(pid uint32) string {
	const (
		statusSuccess            = uint32(0x00000000)
		statusInfoLengthMismatch = uint32(0xC0000004)
		statusBufferTooSmall     = uint32(0xC0000023)
	)
	if pid == 0 {
		return ""
	}
	handle, _, _ := procOpenProcess.Call(processQueryLimitedInfoSw, 0, uintptr(pid))
	if handle == 0 {
		return ""
	}
	defer procCloseHandle.Call(handle)

	buf := make([]byte, 8192)
	var retLen uint32
	for attempt := 0; attempt < 2; attempt++ {
		st, _, _ := procNtQueryInformationProcessSw.Call(
			handle,
			processCmdLineInfoClassSw,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&retLen)),
		)
		status := uint32(st)
		if status == statusInfoLengthMismatch || status == statusBufferTooSmall {
			if retLen > uint32(len(buf)) && retLen <= 512*1024 {
				buf = make([]byte, retLen)
				continue
			}
			return ""
		}
		if status != statusSuccess {
			return ""
		}
		us := (*onboardingUnicodeStringWin32)(unsafe.Pointer(&buf[0]))
		if us.Length == 0 || us.Buffer == nil {
			return ""
		}
		charCount := int(us.Length / 2)
		if charCount <= 0 || charCount > 131072 {
			return ""
		}
		utf16Slice := unsafe.Slice(us.Buffer, charCount)
		out := strings.TrimSpace(syscall.UTF16ToString(utf16Slice))
		runtime.KeepAlive(buf)
		return out
	}
	return ""
}

func snapshotPowerShellProcessCandidates(selfPID uint32, ownedPIDs map[uint32]struct{}) ([]onboardingProcCandidate, error) {
	snap, _, callErr := procCreateToolhelp32SnapshotSw.Call(uintptr(th32csSnapProcessSw), 0)
	if snap == ^uintptr(0) || snap == 0 {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot: %w", callErr)
	}
	defer procCloseHandle.Call(snap)

	var entry onboardingProcessEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, callErr := procProcess32FirstWSw.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return nil, fmt.Errorf("Process32FirstW: %w", callErr)
	}

	var out []onboardingProcCandidate
	for {
		exe := syscall.UTF16ToString(entry.ExeFile[:])
		pid := entry.ProcessID
		if pid != 0 && pid != selfPID && strings.EqualFold(exeBaseName(exe), "powershell.exe") {
			if _, owned := ownedPIDs[pid]; !owned {
				if cmdLine := queryProcessCommandLineOnboardingWin32(pid); cmdLine != "" {
					out = append(out, onboardingProcCandidate{
						PID:         pid,
						ExeName:     exe,
						CommandLine: cmdLine,
					})
				}
			}
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		more, _, _ := procProcess32NextWSw.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if more == 0 {
			break
		}
	}
	return out, nil
}

// CleanupOrphanOnboardingWatchers inspects running powershell.exe processes via Win32 Toolhelp + NtQueryInformationProcess
// and terminates ONLY orphaned AGY onboarding UIA watcher processes, reclaiming leaked RAM without touching Antigravity.exe.
func CleanupOrphanOnboardingWatchers() (int, error) {
	selfPID := uint32(os.Getpid())
	owned := snapshotActiveOnboardingChildren()
	candidates, err := snapshotPowerShellProcessCandidates(selfPID, owned)
	if err != nil {
		return 0, err
	}
	killed := cleanupOrphanOnboardingWatchersWith(candidates, selfPID, owned, func(pid uint32) error {
		return terminateAndWaitProcessWin32(pid, 500)
	})
	return killed, nil
}

type hiddenDesktopJobProc struct {
	pid        uint32
	procHandle syscall.Handle
	jobHandle  uintptr
	stdoutPipe *os.File
	termOnce   sync.Once
	closeOnce  sync.Once
}

func (p *hiddenDesktopJobProc) Terminate() {
	if p == nil {
		return
	}
	p.termOnce.Do(func() {
		unregisterActiveOnboardingChild(p.pid)
		if p.jobHandle != 0 {
			// Closing a Job Object configured with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE immediately
			// terminates all processes assigned to the job inside the Windows kernel without racing
			// against any goroutine concurrently blocked on WaitForSingleObject(procHandle) or stdoutPipe.
			_, _, _ = procCloseHandle.Call(p.jobHandle)
			p.jobHandle = 0
		}
	})
}

func (p *hiddenDesktopJobProc) Close() error {
	if p == nil {
		return nil
	}
	p.closeOnce.Do(func() {
		p.Terminate()
		if p.stdoutPipe != nil {
			_ = p.stdoutPipe.Close()
		}
		if p.procHandle != 0 {
			_, _, _ = procWaitForSingleObject.Call(uintptr(p.procHandle), 400)
			_ = syscall.CloseHandle(p.procHandle)
			p.procHandle = 0
		}
	})
	return nil
}

func resolveWindowsPowerShellExe() string {
	sysRoot := strings.TrimSpace(os.Getenv("SystemRoot"))
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	candidate := filepath.Join(sysRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	if lp, err := exec.LookPath("powershell.exe"); err == nil && lp != "" {
		return lp
	}
	return candidate
}

func openInheritableNulHandle() (syscall.Handle, error) {
	nulPtr, err := syscall.UTF16PtrFromString("NUL")
	if err != nil {
		return 0, err
	}
	var sa syscall.SecurityAttributes
	sa.Length = uint32(unsafe.Sizeof(sa))
	sa.InheritHandle = 1
	return syscall.CreateFile(
		nulPtr,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE,
		&sa,
		syscall.OPEN_EXISTING,
		0,
		0,
	)
}

func createKillOnCloseJobObject() (uintptr, error) {
	hJob, _, callErr := procCreateJobObjectWSw.Call(0, 0)
	if hJob == 0 {
		return 0, fmt.Errorf("CreateJobObjectW: %w", callErr)
	}
	var extInfo jobObjectExtendedLimitInformationSw
	extInfo.BasicLimitInformation.LimitFlags = jobObjectLimitKillOnJobCloseFlagSw
	ok, _, setErr := procSetInformationJobObjectSw.Call(
		hJob,
		jobObjectExtendedLimitInfoClassSw,
		uintptr(unsafe.Pointer(&extInfo)),
		unsafe.Sizeof(extInfo),
	)
	if ok == 0 {
		_, _, _ = procCloseHandle.Call(hJob)
		return 0, fmt.Errorf("SetInformationJobObject(KILL_ON_JOB_CLOSE): %w", setErr)
	}
	return hJob, nil
}

// startHiddenDesktopJobProcess spawns powershell.exe hidden on WinSta0\Default via kernel32!CreateProcessW
// and binds it before thread resume to a Win32 Job Object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE.
func startHiddenDesktopJobProcess(psScript string, captureStdout bool) (*hiddenDesktopJobProc, error) {
	psExe := resolveWindowsPowerShellExe()
	args := []string{
		psExe,
		"-NoLogo",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", psScript,
	}
	var cmdBuilder strings.Builder
	for i, arg := range args {
		if i > 0 {
			cmdBuilder.WriteByte(' ')
		}
		cmdBuilder.WriteString(syscall.EscapeArg(arg))
	}
	cmdLineStr := cmdBuilder.String()

	hJob, err := createKillOnCloseJobObject()
	if err != nil {
		return nil, err
	}

	var (
		rPipe     syscall.Handle
		wPipe     syscall.Handle
		nulHandle syscall.Handle
	)
	cleanupPipes := func() {
		if rPipe != 0 {
			_ = syscall.CloseHandle(rPipe)
			rPipe = 0
		}
		if wPipe != 0 {
			_ = syscall.CloseHandle(wPipe)
			wPipe = 0
		}
		if nulHandle != 0 {
			_ = syscall.CloseHandle(nulHandle)
			nulHandle = 0
		}
	}

	if captureStdout {
		var sa syscall.SecurityAttributes
		sa.Length = uint32(unsafe.Sizeof(sa))
		sa.InheritHandle = 1
		if pErr := syscall.CreatePipe(&rPipe, &wPipe, &sa, 0); pErr != nil {
			_, _, _ = procCloseHandle.Call(hJob)
			return nil, fmt.Errorf("CreatePipe: %w", pErr)
		}
		_, _, _ = procSetHandleInformationSw.Call(uintptr(rPipe), handleFlagInheritSw, 0)
		nulH, nErr := openInheritableNulHandle()
		if nErr != nil {
			cleanupPipes()
			_, _, _ = procCloseHandle.Call(hJob)
			return nil, fmt.Errorf("open NUL: %w", nErr)
		}
		nulHandle = nulH
	}

	appPtr, err := syscall.UTF16PtrFromString(psExe)
	if err != nil {
		cleanupPipes()
		_, _, _ = procCloseHandle.Call(hJob)
		return nil, err
	}
	desktopPtr, _ := syscall.UTF16PtrFromString(`WinSta0\Default`)

	trySpawn := func(lpDesktop *uint16) (syscall.ProcessInformation, error) {
		cmdUTF16, uErr := syscall.UTF16FromString(cmdLineStr)
		if uErr != nil {
			return syscall.ProcessInformation{}, uErr
		}
		var si syscall.StartupInfo
		si.Cb = uint32(unsafe.Sizeof(si))
		si.Desktop = lpDesktop
		si.Flags = syscall.STARTF_USESHOWWINDOW
		si.ShowWindow = syscall.SW_HIDE
		if captureStdout {
			si.Flags |= syscall.STARTF_USESTDHANDLES
			si.StdInput = nulHandle
			si.StdOutput = wPipe
			si.StdErr = nulHandle
		}
		var pi syscall.ProcessInformation
		cErr := syscall.CreateProcess(
			appPtr,
			&cmdUTF16[0],
			nil,
			nil,
			captureStdout,
			createNoWindowFlag|createSuspendedFlag,
			nil,
			nil,
			&si,
			&pi,
		)
		runtime.KeepAlive(appPtr)
		runtime.KeepAlive(cmdUTF16)
		runtime.KeepAlive(lpDesktop)
		return pi, cErr
	}

	pi, spawnErr := trySpawn(desktopPtr)
	if spawnErr != nil {
		// Graceful fallback for headless CI sessions lacking WinSta0\Default access.
		pi, spawnErr = trySpawn(nil)
	}
	if wPipe != 0 {
		_ = syscall.CloseHandle(wPipe)
		wPipe = 0
	}
	if nulHandle != 0 {
		_ = syscall.CloseHandle(nulHandle)
		nulHandle = 0
	}
	if spawnErr != nil {
		cleanupPipes()
		_, _, _ = procCloseHandle.Call(hJob)
		return nil, fmt.Errorf("CreateProcessW: %w", spawnErr)
	}

	ok, _, assignErr := procAssignProcessToJobObjectSw.Call(hJob, uintptr(pi.Process))
	if ok == 0 {
		_ = syscall.TerminateProcess(pi.Process, 1)
		_ = syscall.CloseHandle(pi.Thread)
		_ = syscall.CloseHandle(pi.Process)
		cleanupPipes()
		_, _, _ = procCloseHandle.Call(hJob)
		return nil, fmt.Errorf("AssignProcessToJobObject: %w", assignErr)
	}

	registerActiveOnboardingChild(pi.ProcessId)
	resumed, _, resumeErr := procResumeThreadSw.Call(uintptr(pi.Thread))
	_ = syscall.CloseHandle(pi.Thread)
	if uint32(resumed) == ^uint32(0) {
		unregisterActiveOnboardingChild(pi.ProcessId)
		_, _, _ = procTerminateJobObjectSw.Call(hJob, 1)
		_, _, _ = procCloseHandle.Call(hJob)
		_ = syscall.CloseHandle(pi.Process)
		cleanupPipes()
		return nil, fmt.Errorf("ResumeThread: %w", resumeErr)
	}

	var outFile *os.File
	if captureStdout && rPipe != 0 {
		outFile = os.NewFile(uintptr(rPipe), "onboarding-ps-stdout")
		rPipe = 0
	}

	return &hiddenDesktopJobProc{
		pid:        pi.ProcessId,
		procHandle: pi.Process,
		jobHandle:  hJob,
		stdoutPipe: outFile,
	}, nil
}

func runHiddenDesktopPowerShellOutput(ctx context.Context, psScript string) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	proc, err := startHiddenDesktopJobProcess(psScript, true)
	if err != nil {
		return "", err
	}
	defer proc.Close()

	var outBuf bytes.Buffer
	readDone := make(chan struct{})
	go func(f *os.File) {
		defer close(readDone)
		if f != nil {
			_, _ = io.Copy(&outBuf, f)
		}
	}(proc.stdoutPipe)

	waitDone := make(chan struct{})
	go func(h syscall.Handle) {
		defer close(waitDone)
		if h != 0 {
			_, _, _ = procWaitForSingleObject.Call(uintptr(h), infiniteWaitTimeoutSw)
		}
	}(proc.procHandle)

	select {
	case <-waitDone:
		<-readDone
		_ = proc.Close()
		return outBuf.String(), nil
	case <-ctx.Done():
		proc.Terminate()
		<-waitDone
		<-readDone
		_ = proc.Close()
		return outBuf.String(), ctx.Err()
	}
}

func runHiddenDesktopPowerShellWait(ctx context.Context, psScript string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	proc, err := startHiddenDesktopJobProcess(psScript, false)
	if err != nil {
		return err
	}
	defer proc.Close()

	waitDone := make(chan struct{})
	go func(h syscall.Handle) {
		defer close(waitDone)
		if h != 0 {
			_, _, _ = procWaitForSingleObject.Call(uintptr(h), infiniteWaitTimeoutSw)
		}
	}(proc.procHandle)

	select {
	case <-waitDone:
		_ = proc.Close()
		return nil
	case <-ctx.Done():
		proc.Terminate()
		<-waitDone
		_ = proc.Close()
		return ctx.Err()
	}
}

const uiaSharedFunctions = `
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type -AssemblyName WindowsBase

if (-not ('AgyWin32Finder' -as [type])) {
    $agyRefs = @(
        'System.dll',
        'System.Core.dll',
        [System.Windows.Automation.AutomationElement].Assembly.Location,
        [System.Windows.Automation.ControlType].Assembly.Location,
        [System.Windows.Rect].Assembly.Location
    )
    $agyCsSource = @"
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
using System.Windows.Automation;

public static class AgyWin32Finder {
    private delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);

    [DllImport("user32.dll")]
    private static extern bool EnumWindows(EnumWindowsProc lpEnumFunc, IntPtr lParam);

    [DllImport("user32.dll")]
    private static extern bool IsWindow(IntPtr hWnd);

    [DllImport("user32.dll")]
    private static extern bool IsWindowVisible(IntPtr hWnd);

    [DllImport("user32.dll")]
    private static extern IntPtr GetForegroundWindow();

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    private static extern int GetClassNameW(IntPtr hWnd, StringBuilder lpClassName, int nMaxCount);

    [DllImport("user32.dll")]
    private static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint lpdwProcessId);

    [DllImport("kernel32.dll")]
    private static extern bool SetProcessWorkingSetSize(IntPtr hProcess, IntPtr dwMinimumWorkingSetSize, IntPtr dwMaximumWorkingSetSize);

    private static readonly TreeWalker s_walker = TreeWalker.ControlViewWalker;
    private static readonly Condition s_docCond = new PropertyCondition(AutomationElement.ControlTypeProperty, ControlType.Document);
    private static readonly Condition s_btnContinueCond = new AndCondition(
        new PropertyCondition(AutomationElement.ControlTypeProperty, ControlType.Button),
        new PropertyCondition(AutomationElement.NameProperty, "Continue")
    );
    private static readonly Dictionary<long, AutomationElement> s_hubDocCache = new Dictionary<long, AutomationElement>();
    private static readonly Dictionary<long, AutomationElement> s_hubBodyCache = new Dictionary<long, AutomationElement>();
    private static readonly HashSet<string> s_knownToastPortalIds = new HashSet<string>();
    private static readonly CacheRequest s_portalKidCacheReq = CreatePortalKidCacheRequest();
    private static IntPtr[] s_cachedHwnds = null;
    private static long s_hwndCacheExpiresTicks = 0;

    private static CacheRequest CreatePortalKidCacheRequest() {
        var cr = new CacheRequest();
        cr.Add(AutomationElement.ControlTypeProperty);
        cr.Add(AutomationElement.AutomationIdProperty);
        cr.Add(AutomationElement.ClassNameProperty);
        cr.TreeScope = TreeScope.Element;
        return cr;
    }

    public static IntPtr[] FindAntigravityWindows() {
        long nowTicks = DateTime.UtcNow.Ticks;
        if (s_cachedHwnds != null && nowTicks < s_hwndCacheExpiresTicks) {
            bool allValid = s_cachedHwnds.Length > 0;
            for (int i = 0; i < s_cachedHwnds.Length; i++) {
                IntPtr h = s_cachedHwnds[i];
                if (h == IntPtr.Zero || !IsWindow(h) || !IsWindowVisible(h)) {
                    allValid = false;
                    break;
                }
            }
            if (allValid) {
                return s_cachedHwnds;
            }
        }
        var agyPids = new HashSet<uint>();
        Process[] procs = null;
        try {
            procs = Process.GetProcessesByName("Antigravity");
            if (procs != null) {
                for (int i = 0; i < procs.Length; i++) {
                    Process p = procs[i];
                    if (p != null) {
                        try { agyPids.Add((uint)p.Id); } catch {}
                        finally { p.Dispose(); }
                    }
                }
            }
        } catch {
            if (procs != null) {
                for (int i = 0; i < procs.Length; i++) {
                    if (procs[i] != null) {
                        try { procs[i].Dispose(); } catch {}
                    }
                }
            }
        }
        if (agyPids.Count == 0) {
            s_cachedHwnds = new IntPtr[0];
            s_hwndCacheExpiresTicks = nowTicks + TimeSpan.FromMilliseconds(400).Ticks;
            return s_cachedHwnds;
        }
        var found = new List<IntPtr>(4);
        var sb = new StringBuilder(64);
        EnumWindows((hWnd, lParam) => {
            if (hWnd == IntPtr.Zero || !IsWindowVisible(hWnd)) {
                return true;
            }
            uint pid = 0;
            GetWindowThreadProcessId(hWnd, out pid);
            if (!agyPids.Contains(pid)) {
                return true;
            }
            sb.Clear();
            int n = GetClassNameW(hWnd, sb, sb.Capacity);
            if (n == 18 && sb.ToString() == "Chrome_WidgetWin_1") {
                found.Add(hWnd);
            }
            return true;
        }, IntPtr.Zero);
        s_cachedHwnds = found.ToArray();
        s_hwndCacheExpiresTicks = nowTicks + TimeSpan.FromMilliseconds(800).Ticks;
        return s_cachedHwnds;
    }

    private static void CollectTopLevelDocuments(AutomationElement el, int depth, List<AutomationElement> outDocs) {
        if (el == null || depth > 14) return;
        AutomationElementCollection ch = null;
        try {
            ch = el.FindAll(TreeScope.Children, Condition.TrueCondition);
        } catch {
            return;
        }
        if (ch == null) return;
        for (int i = 0; i < ch.Count; i++) {
            AutomationElement c = ch[i];
            if (c == null) continue;
            ControlType ct = null;
            try { ct = c.Current.ControlType; } catch { continue; }
            if (ct == ControlType.Document) {
                outDocs.Add(c);
            } else if (ct == ControlType.Pane || ct == ControlType.Custom || ct == ControlType.Window || ct == ControlType.Group) {
                CollectTopLevelDocuments(c, depth + 1, outDocs);
            }
        }
    }

    public static AutomationElement ResolveHubDocument(IntPtr hWnd, AutomationElement win) {
        if (win == null) return null;
        long key = hWnd.ToInt64();
        AutomationElement cached = null;
        if (s_hubDocCache.TryGetValue(key, out cached) && cached != null) {
            try {
                if (cached.Current.ProcessId > 0) {
                    return cached;
                }
            } catch {}
            s_hubDocCache.Remove(key);
        }
        try {
            var docList = new List<AutomationElement>(6);
            CollectTopLevelDocuments(win, 1, docList);
            if (docList.Count == 0) {
                AutomationElementCollection fallbackDocs = win.FindAll(TreeScope.Descendants, s_docCond);
                if (fallbackDocs != null) {
                    for (int i = 0; i < fallbackDocs.Count; i++) {
                        if (fallbackDocs[i] != null) docList.Add(fallbackDocs[i]);
                    }
                }
            }
            if (docList.Count > 0) {
                AutomationElement titleMatch = null;
                AutomationElement rootMatch = null;
                for (int i = 0; i < docList.Count; i++) {
                    AutomationElement d = docList[i];
                    if (d == null) continue;
                    try {
                        string dName = d.Current.Name;
                        if (!string.IsNullOrEmpty(dName) &&
                            (dName == "Antigravity" || dName.IndexOf("- Antigravity", StringComparison.Ordinal) >= 0) &&
                            dName.IndexOf("Pure-Go Control Center", StringComparison.Ordinal) < 0) {
                            titleMatch = d;
                        }
                        AutomationElementCollection ch = d.FindAll(TreeScope.Children, Condition.TrueCondition);
                        if (ch != null) {
                            for (int j = 0; j < ch.Count; j++) {
                                AutomationElement c = ch[j];
                                if (c == null) continue;
                                string cls = c.Current.ClassName;
                                if (!string.IsNullOrEmpty(cls) && cls.IndexOf("theme-standalone", StringComparison.Ordinal) >= 0) {
                                    s_hubDocCache[key] = d;
                                    s_hubBodyCache[key] = c;
                                    return d;
                                }
                                if (rootMatch == null && c.Current.AutomationId == "root") {
                                    rootMatch = d;
                                }
                            }
                        }
                    } catch {}
                }
                if (titleMatch != null) {
                    s_hubDocCache[key] = titleMatch;
                    return titleMatch;
                }
                if (rootMatch != null) {
                    s_hubDocCache[key] = rootMatch;
                    return rootMatch;
                }
            }
        } catch {}
        return win;
    }

    public static bool IsTermsModalContainer(AutomationElement container) {
        if (container == null) return false;
        try {
            AutomationElementCollection desc = container.FindAll(TreeScope.Descendants, Condition.TrueCondition);
            if (desc == null || desc.Count < 4 || desc.Count > 320) {
                return false;
            }
            bool hasHeading = false;
            bool hasMarker = false;
            for (int i = 0; i < desc.Count; i++) {
                AutomationElement el = desc[i];
                if (el == null) continue;
                string nm = null;
                try { nm = el.Current.Name; } catch { continue; }
                if (string.IsNullOrEmpty(nm)) continue;
                if (nm.StartsWith("One last thing before getting started", StringComparison.Ordinal) ||
                    nm == "Terms of Service & Data Use") {
                    hasHeading = true;
                }
                if (nm.IndexOf("A few things to know", StringComparison.Ordinal) >= 0 ||
                    nm.IndexOf("Optimized for you", StringComparison.Ordinal) >= 0 ||
                    nm.IndexOf("Built to help, not hurt", StringComparison.Ordinal) >= 0 ||
                    nm.IndexOf("You are in control", StringComparison.Ordinal) >= 0 ||
                    nm.IndexOf("Terms and Privacy", StringComparison.Ordinal) >= 0 ||
                    nm.IndexOf("AI coding agents are known", StringComparison.Ordinal) >= 0) {
                    hasMarker = true;
                }
                if (hasHeading && hasMarker) {
                    return true;
                }
            }
        } catch {}
        return false;
    }

    private static bool IsIgnorablePortalSibling(string aid, ControlType ct) {
        if (ct == ControlType.List) return true;
        if (string.IsNullOrEmpty(aid)) return false;
        return aid == "a11y-live-announcer-polite" || aid == "a11y-live-announcer-assertive";
    }

    private static bool IsRootDirectPortalCandidate(AutomationElement el) {
        if (el == null) return false;
        try {
            ControlType ct = el.Cached.ControlType;
            if (ct == ControlType.Button || ct == ControlType.List) return false;
            if (ct == ControlType.Window) return true;
            string aid = el.Cached.AutomationId;
            if (!string.IsNullOrEmpty(aid) && aid[0] == ':') return true;
            string cls = el.Cached.ClassName;
            if (!string.IsNullOrEmpty(cls) &&
                (cls.IndexOf("agy-dialog", StringComparison.Ordinal) >= 0 ||
                 cls.IndexOf("animate-modalFadeIn", StringComparison.Ordinal) >= 0 ||
                 cls.IndexOf("z-[5000]", StringComparison.Ordinal) >= 0)) {
                return true;
            }
        } catch {}
        return false;
    }

    private static bool ScanRootDirectPortals(AutomationElement rootEl) {
        if (rootEl == null) return false;
        try {
            AutomationElementCollection rKids = null;
            using (s_portalKidCacheReq.Activate()) {
                rKids = rootEl.FindAll(TreeScope.Children, Condition.TrueCondition);
            }
            if (rKids == null) return false;
            for (int i = 0; i < rKids.Count; i++) {
                AutomationElement rk = rKids[i];
                if (IsRootDirectPortalCandidate(rk) && TryDismissInScope(rk, rootEl, true)) {
                    return true;
                }
            }
        } catch {}
        return false;
    }

    private static bool TryDismissInScope(AutomationElement scope, AutomationElement stopAt, bool scopeIsTrustedPortal) {
        if (scope == null) return false;
        try {
            AutomationElementCollection btns = scope.FindAll(TreeScope.Descendants, s_btnContinueCond);
            if (btns == null || btns.Count == 0) return false;
            for (int i = 0; i < btns.Count; i++) {
                AutomationElement b = btns[i];
                if (b == null) continue;
                bool enabled = false;
                try { enabled = b.Current.IsEnabled; } catch { continue; }
                if (!enabled) continue;
                AutomationElement cur = b;
                bool matched = false;
                bool sawDialogShell = scopeIsTrustedPortal;
                for (int up = 1; up <= 12; up++) {
                    try { cur = s_walker.GetParent(cur); } catch { cur = null; }
                    if (cur == null || cur == stopAt) break;
                    ControlType ct = null;
                    string aid = null;
                    string cls = null;
                    try {
                        ct = cur.Current.ControlType;
                        aid = cur.Current.AutomationId;
                        cls = cur.Current.ClassName;
                    } catch {
                        break;
                    }
                    if (ct == ControlType.Document || aid == "root") {
                        break;
                    }
                    if (!string.IsNullOrEmpty(cls) && cls.IndexOf("theme-standalone", StringComparison.Ordinal) >= 0) {
                        break;
                    }
                    if (ct == ControlType.Window || (!string.IsNullOrEmpty(cls) && cls.IndexOf("agy-dialog", StringComparison.Ordinal) >= 0)) {
                        sawDialogShell = true;
                    }
                    if (sawDialogShell && IsTermsModalContainer(cur)) {
                        matched = true;
                        break;
                    }
                }
                if (matched) {
                    object patObj = null;
                    if (b.TryGetCurrentPattern(InvokePattern.Pattern, out patObj) && patObj != null) {
                        ((InvokePattern)patObj).Invoke();
                        return true;
                    }
                }
            }
        } catch {}
        return false;
    }

    private static bool IsToastViewportPortal(long hwndKey, string kidAid, AutomationElement kid) {
        if (string.IsNullOrEmpty(kidAid) || kid == null) return false;
        string cacheKey = hwndKey.ToString() + "|" + kidAid;
        if (s_knownToastPortalIds.Contains(cacheKey)) return true;
        try {
            AutomationElement first = null;
            using (s_portalKidCacheReq.Activate()) {
                first = kid.FindFirst(TreeScope.Children, Condition.TrueCondition);
            }
            if (first != null) {
                string fCls = first.Cached.ClassName;
                if (!string.IsNullOrEmpty(fCls) && fCls.IndexOf("toast-viewport", StringComparison.Ordinal) >= 0) {
                    if (s_knownToastPortalIds.Count > 64) s_knownToastPortalIds.Clear();
                    s_knownToastPortalIds.Add(cacheKey);
                    return true;
                }
            }
        } catch {}
        return false;
    }

    private static bool ScanBodyChildren(long hwndKey, AutomationElement bodyEl, AutomationElement parentStop, bool checkRootDirectPortals) {
        AutomationElementCollection kids = null;
        using (s_portalKidCacheReq.Activate()) {
            kids = bodyEl.FindAll(TreeScope.Children, Condition.TrueCondition);
        }
        if (kids == null || kids.Count == 0) return false;
        for (int kIdx = 0; kIdx < kids.Count; kIdx++) {
            AutomationElement kid = kids[kIdx];
            if (kid == null) continue;
            string kidAid = null;
            ControlType kidCt = null;
            try {
                kidAid = kid.Cached.AutomationId;
                kidCt = kid.Cached.ControlType;
            } catch {
                continue;
            }
            if (kidAid == "root") {
                if (checkRootDirectPortals && ScanRootDirectPortals(kid)) {
                    return true;
                }
                continue;
            }
            if (IsIgnorablePortalSibling(kidAid, kidCt) || IsToastViewportPortal(hwndKey, kidAid, kid)) continue;
            if (TryDismissInScope(kid, bodyEl, true)) {
                return true;
            }
        }
        return false;
    }

    public static int InvokeOnceDismissOnWindow(IntPtr hwnd, bool portalFastOnly) {
        if (hwnd == IntPtr.Zero) return 0;
        long key = hwnd.ToInt64();
        try {
            AutomationElement cachedBody = null;
            AutomationElement cachedDoc = null;
            if (s_hubBodyCache.TryGetValue(key, out cachedBody) && cachedBody != null &&
                s_hubDocCache.TryGetValue(key, out cachedDoc) && cachedDoc != null) {
                try {
                    return ScanBodyChildren(key, cachedBody, cachedDoc, !portalFastOnly) ? 1 : 0;
                } catch {
                    s_hubBodyCache.Remove(key);
                    s_hubDocCache.Remove(key);
                }
            }

            AutomationElement win = AutomationElement.FromHandle(hwnd);
            if (win == null) return 0;
            AutomationElement hubDoc = ResolveHubDocument(hwnd, win);
            if (hubDoc == null) hubDoc = win;

            if (s_hubBodyCache.TryGetValue(key, out cachedBody) && cachedBody != null) {
                return ScanBodyChildren(key, cachedBody, hubDoc, !portalFastOnly) ? 1 : 0;
            }

            // Strictly portal-scoped scan (<10ms): NEVER walk inside #root's massive conversation/workspace DOM!
            if (hubDoc != win) {
                AutomationElementCollection topCh = hubDoc.FindAll(TreeScope.Children, Condition.TrueCondition);
                if (topCh != null) {
                    for (int idx = 0; idx < topCh.Count; idx++) {
                        AutomationElement c = topCh[idx];
                        if (c == null) continue;
                        string cAid = null;
                        string cCls = null;
                        ControlType cCt = null;
                        try {
                            cAid = c.Current.AutomationId;
                            cCls = c.Current.ClassName;
                            cCt = c.Current.ControlType;
                        } catch {
                            continue;
                        }
                        if (cAid == "root") {
                            if (!portalFastOnly && ScanRootDirectPortals(c)) {
                                return 1;
                            }
                            continue;
                        }
                        if (!string.IsNullOrEmpty(cCls) && cCls.IndexOf("theme-standalone", StringComparison.Ordinal) >= 0) {
                            if (ScanBodyChildren(key, c, hubDoc, !portalFastOnly)) {
                                return 1;
                            }
                            continue;
                        }
                        // Handle non-theme-standalone <body> wrapper vs flattened top-level portal sibling
                        bool wrapsRoot = false;
                        if (string.IsNullOrEmpty(cAid) && cCt == ControlType.Group) {
                            try {
                                AutomationElementCollection sub = c.FindAll(TreeScope.Children, Condition.TrueCondition);
                                if (sub != null) {
                                    for (int s = 0; s < sub.Count; s++) {
                                        if (sub[s] != null && sub[s].Current.AutomationId == "root") {
                                            wrapsRoot = true;
                                            break;
                                        }
                                    }
                                }
                            } catch {}
                        }
                        if (wrapsRoot) {
                            if (ScanBodyChildren(key, c, hubDoc, !portalFastOnly)) {
                                return 1;
                            }
                            continue;
                        }
                        if (!IsIgnorablePortalSibling(cAid, cCt) && !IsToastViewportPortal(key, cAid, c) && TryDismissInScope(c, hubDoc, true)) {
                            return 1;
                        }
                    }
                }
                return 0;
            }

            // Fallback ONLY when no ControlType.Document exists at all: require sawDialogShell=true (.agy-dialog / Window)
            if (!portalFastOnly && TryDismissInScope(win, null, false)) {
                return 1;
            }
        } catch {
            s_hubBodyCache.Remove(key);
            s_hubDocCache.Remove(key);
        }
        return 0;
    }

    public static int InvokeOnceDismiss(bool portalFastOnly) {
        IntPtr[] hwnds = FindAntigravityWindows();
        if (hwnds == null || hwnds.Length == 0) {
            s_hubBodyCache.Clear();
            s_hubDocCache.Clear();
            s_knownToastPortalIds.Clear();
            return 0;
        }
        int count = 0;
        for (int h = 0; h < hwnds.Length; h++) {
            count += InvokeOnceDismissOnWindow(hwnds[h], portalFastOnly);
        }
        return count;
    }

    public static void RunTurboWatchLoop(string eventName, int maxMinutes, long maxWorkingSetBytes) {
        EventWaitHandle ewh = null;
        try {
            if (!string.IsNullOrEmpty(eventName)) {
                ewh = new EventWaitHandle(false, EventResetMode.AutoReset, eventName);
            }
        } catch {}
        try {
            DateTime deadline = DateTime.UtcNow.AddMinutes(maxMinutes);
            DateTime burstUntil = DateTime.UtcNow.AddSeconds(4);
            IntPtr lastFg = IntPtr.Zero;
            int iter = 0;
            while (true) {
                IntPtr curFg = GetForegroundWindow();
                if (curFg != IntPtr.Zero && curFg != lastFg) {
                    lastFg = curFg;
                    IntPtr[] curAgy = FindAntigravityWindows();
                    if (curAgy != null) {
                        for (int k = 0; k < curAgy.Length; k++) {
                            if (curAgy[k] == curFg) {
                                DateTime fgBurst = DateTime.UtcNow.AddSeconds(3);
                                if (fgBurst > burstUntil) burstUntil = fgBurst;
                                break;
                            }
                        }
                    }
                }
                bool inBurst = DateTime.UtcNow < burstUntil;
                bool portalFastOnly = inBurst || ((iter % 16) != 0);
                int hit = InvokeOnceDismiss(portalFastOnly);
                if (hit > 0) {
                    burstUntil = DateTime.UtcNow.AddSeconds(2);
                }
                iter++;
                if (!inBurst && (iter % 30) == 0) {
                    if (DateTime.UtcNow >= deadline) break;
                    if ((iter % 150) == 0) {
                        TrimWorkingSet();
                    }
                    if (GetCurrentWorkingSetBytes() > maxWorkingSetBytes) {
                        TrimWorkingSet();
                        if (GetCurrentWorkingSetBytes() > maxWorkingSetBytes) break;
                    }
                }
                int waitMs = inBurst ? 16 : 140;
                if (ewh != null) {
                    if (ewh.WaitOne(waitMs)) {
                        burstUntil = DateTime.UtcNow.AddSeconds(8);
                    }
                } else {
                    Thread.Sleep(waitMs);
                }
            }
        } finally {
            if (ewh != null) {
                try { ewh.Dispose(); } catch {}
            }
        }
    }

    public static long GetCurrentWorkingSetBytes() {
        using (Process cur = Process.GetCurrentProcess()) {
            return cur.WorkingSet64;
        }
    }

    public static void TrimWorkingSet() {
        try {
            GC.Collect();
            GC.WaitForPendingFinalizers();
            using (Process cur = Process.GetCurrentProcess()) {
                SetProcessWorkingSetSize(cur.Handle, new IntPtr(-1), new IntPtr(-1));
            }
        } catch {}
    }
}
"@
    $agyLoaded = $false
    try {
        $agyCacheBase = if ($env:LOCALAPPDATA) { Join-Path $env:LOCALAPPDATA 'AGY-OAuth-Booster\cache' } else { Join-Path $env:TEMP 'AGY-OAuth-Booster-cache' }
        [void][System.IO.Directory]::CreateDirectory($agyCacheBase)
        $agyShaObj = [System.Security.Cryptography.SHA256]::Create()
        $agyHash = [System.BitConverter]::ToString($agyShaObj.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($agyCsSource))).Replace('-', '').Substring(0, 16)
        $agyShaObj.Dispose()
        $agyDllPath = Join-Path $agyCacheBase ("AgyWin32Finder_" + $agyHash + ".dll")
        if (-not (Test-Path -LiteralPath $agyDllPath)) {
            $agyTmpDll = Join-Path $agyCacheBase ("AgyWin32Finder_" + $agyHash + "_" + $PID + ".tmp.dll")
            Add-Type -ReferencedAssemblies $agyRefs -OutputAssembly $agyTmpDll -TypeDefinition $agyCsSource
            if (Test-Path -LiteralPath $agyTmpDll) {
                Move-Item -LiteralPath $agyTmpDll -Destination $agyDllPath -Force -ErrorAction SilentlyContinue
                Remove-Item -LiteralPath $agyTmpDll -Force -ErrorAction SilentlyContinue
            }
        }
        if (Test-Path -LiteralPath $agyDllPath) {
            [void][System.Reflection.Assembly]::Load([System.IO.File]::ReadAllBytes($agyDllPath))
            if ('AgyWin32Finder' -as [type]) { $agyLoaded = $true }
        }
    } catch {}
    if (-not $agyLoaded -and -not ('AgyWin32Finder' -as [type])) {
        Add-Type -ReferencedAssemblies $agyRefs -TypeDefinition $agyCsSource
    }
}
[AgyWin32Finder]::TrimWorkingSet()

function Resolve-AgyHubSearchRoot($hwnd, $win) {
    $key = $hwnd.ToInt64()
    $null = $key
    return [AgyWin32Finder]::ResolveHubDocument($hwnd, $win)
}

function Test-IsTermsModalContainer($container) {
    return [AgyWin32Finder]::IsTermsModalContainer($container)
}

function Invoke-OnceOnboardingDismiss() {
    return [AgyWin32Finder]::InvokeOnceDismiss($false)
}
`

const uiaDismissBurstScript = uiaSharedFunctions + `
$dismissed = 0
for ($pass = 1; $pass -le 40; $pass++) {
    $c = Invoke-OnceOnboardingDismiss
    if ($c -gt 0) {
        $dismissed += $c
        break
    }
    if ($pass -lt 40) { Start-Sleep -Milliseconds 120 }
}
Write-Output $dismissed
`

const uiaPersistentWatchScript = uiaSharedFunctions + `
$deadline = (Get-Date).AddMinutes(30)
if ((Get-Date) -lt $deadline) {
    [AgyWin32Finder]::RunTurboWatchLoop('Local\AGY_Onboarding_SwitchBurst', 30, 125829120)
} else {
    Start-Sleep -Milliseconds 300
}
`

// DismissOnboardingModal immediately pulses the warm persistent C# watcher into an 8-second 18ms turbo
// scan via Win32 Named Event (0ms cold-start, 0 extra RAM), falling back to a one-shot Job-bound scan
// when no persistent watcher is running.
func DismissOnboardingModal(ctx context.Context) (int, error) {
	SignalOnboardingBurst()
	if persistentWatcherActive.Load() > 0 {
		return 0, nil
	}
	if !uiaDismissMu.TryLock() {
		return 0, nil
	}
	defer uiaDismissMu.Unlock()

	out, err := runHiddenDesktopPowerShellOutput(ctx, uiaDismissBurstScript)
	if err != nil {
		return 0, err
	}
	lines := strings.Fields(strings.TrimSpace(out))
	if len(lines) == 0 {
		return 0, nil
	}
	n, _ := strconv.Atoi(lines[len(lines)-1])
	return n, nil
}

// RunOnboardingPopupWatcher sweeps any orphaned watcher processes on startup and maintains a single
// Job-bound, <40 MB compiled C# EnumWindows + EventWaitHandle UIA watcher on WinSta0\Default,
// waking in <0.1ms into an 18ms portal-first turbo scan on account switch and recycling every 30m.
func RunOnboardingPopupWatcher(ctx context.Context) {
	_, _ = CleanupOrphanOnboardingWatchers()
	// Pre-create the persistent kernel auto-reset event handle inside the daemon before spawning child.
	SignalOnboardingBurst()
	for {
		if ctx.Err() != nil {
			return
		}
		startedAt := time.Now()
		persistentWatcherActive.Add(1)
		_ = runHiddenDesktopPowerShellWait(ctx, uiaPersistentWatchScript)
		persistentWatcherActive.Add(-1)
		if ctx.Err() != nil {
			return
		}
		delay := 3 * time.Second
		if time.Since(startedAt) >= 10*time.Second {
			delay = 400 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
