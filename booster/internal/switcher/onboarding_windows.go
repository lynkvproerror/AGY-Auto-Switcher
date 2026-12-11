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
)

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
	uiaDismissMu    sync.Mutex
	activeChildMu   sync.Mutex
	activeChildPIDs = map[uint32]struct{}{}
)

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

if (-not ('AgyWin32Finder' -as [type])) {
    Add-Type -TypeDefinition @"
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;

public static class AgyWin32Finder {
    private delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);

    [DllImport("user32.dll")]
    private static extern bool EnumWindows(EnumWindowsProc lpEnumFunc, IntPtr lParam);

    [DllImport("user32.dll")]
    private static extern bool IsWindowVisible(IntPtr hWnd);

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    private static extern int GetClassNameW(IntPtr hWnd, StringBuilder lpClassName, int nMaxCount);

    [DllImport("user32.dll")]
    private static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint lpdwProcessId);

    [DllImport("kernel32.dll")]
    private static extern bool SetProcessWorkingSetSize(IntPtr hProcess, IntPtr dwMinimumWorkingSetSize, IntPtr dwMaximumWorkingSetSize);

    public static IntPtr[] FindAntigravityWindows() {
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
            return new IntPtr[0];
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
        return found.ToArray();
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
}
[AgyWin32Finder]::TrimWorkingSet()

$walker = [System.Windows.Automation.TreeWalker]::ControlViewWalker
$docCond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Document
)
$btnCond = New-Object System.Windows.Automation.AndCondition(
    (New-Object System.Windows.Automation.PropertyCondition(
        [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
        [System.Windows.Automation.ControlType]::Button
    )),
    (New-Object System.Windows.Automation.PropertyCondition(
        [System.Windows.Automation.AutomationElement]::NameProperty,
        'Continue'
    ))
)
$hubRootCache = @{}

function Resolve-AgyHubSearchRoot($hwnd, $win) {
    $key = $hwnd.ToInt64()
    if ($hubRootCache.ContainsKey($key)) {
        $cached = $hubRootCache[$key]
        if ($null -ne $cached) {
            try {
                if ($cached.Current.ProcessId -gt 0 -and $cached.Current.ClassName -like '*theme-standalone*') {
                    return $cached
                }
            } catch {}
        }
        $null = $hubRootCache.Remove($key)
    }
    $docs = $win.FindAll([System.Windows.Automation.TreeScope]::Descendants, $docCond)
    if ($null -ne $docs -and $docs.Count -gt 0) {
        foreach ($d in $docs) {
            $ch = $d.FindAll([System.Windows.Automation.TreeScope]::Children, [System.Windows.Automation.Condition]::TrueCondition)
            if ($null -eq $ch) { continue }
            foreach ($c in $ch) {
                if ($c.Current.ClassName -like '*theme-standalone*') {
                    $hubRootCache[$key] = $c
                    return $c
                }
            }
        }
    }
    return $win
}

function Test-IsTermsModalContainer($container) {
    if ($null -eq $container) { return $false }
    $desc = $container.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition)
    if ($desc.Count -lt 5 -or $desc.Count -gt 130) { return $false }
    $hasHeading = $false
    $hasMarker = $false
    foreach ($el in $desc) {
        $ct = $el.Current.ControlType.ProgrammaticName
        $nm = $el.Current.Name
        if ([string]::IsNullOrEmpty($nm)) { continue }
        if (($ct -eq 'ControlType.Text' -or $ct -eq 'ControlType.Heading') -and
            ($nm.StartsWith('One last thing before getting started') -or $nm -eq 'Terms of Service & Data Use')) {
            $hasHeading = $true
        }
        if ($ct -eq 'ControlType.Text' -and
            ($nm -eq 'A few things to know, and a couple settings to review.' -or
             $nm -eq 'A few things to know.' -or
             $nm -eq 'Optimized for you' -or
             $nm -eq 'Built to help, not hurt' -or
             $nm -eq 'Terms and Privacy:')) {
            $hasMarker = $true
        }
        if ($hasHeading -and $hasMarker) { return $true }
    }
    return $false
}

function Invoke-OnceOnboardingDismiss() {
    $hwnds = [AgyWin32Finder]::FindAntigravityWindows()
    if ($null -eq $hwnds -or $hwnds.Length -eq 0) {
        $hubRootCache.Clear()
        return 0
    }
    $count = 0
    foreach ($hwnd in $hwnds) {
        $w = [System.Windows.Automation.AutomationElement]::FromHandle($hwnd)
        if ($null -eq $w) { continue }
        $root = Resolve-AgyHubSearchRoot $hwnd $w
        $btns = $root.FindAll([System.Windows.Automation.TreeScope]::Descendants, $btnCond)
        if ($null -eq $btns -or $btns.Count -eq 0) { continue }
        foreach ($b in $btns) {
            if (-not $b.Current.IsEnabled) { continue }
            $cur = $b
            $matchedModal = $false
            for ($up = 1; $up -le 9; $up++) {
                $cur = $walker.GetParent($cur)
                if ($null -eq $cur -or $cur -eq $w) { break }
                if (Test-IsTermsModalContainer $cur) {
                    $matchedModal = $true
                    break
                }
            }
            if ($matchedModal) {
                $pat = $b.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern)
                if ($null -ne $pat) {
                    $pat.Invoke()
                    $count++
                    break
                }
            }
        }
    }
    return $count
}
`

const uiaDismissBurstScript = uiaSharedFunctions + `
$dismissed = 0
for ($pass = 1; $pass -le 25; $pass++) {
    $c = Invoke-OnceOnboardingDismiss
    if ($c -gt 0) {
        $dismissed += $c
        break
    }
    if ($pass -lt 25) { Start-Sleep -Milliseconds 300 }
}
Write-Output $dismissed
`

const uiaPersistentWatchScript = uiaSharedFunctions + `
$deadline = (Get-Date).AddMinutes(30)
$iter = 0
while ($true) {
    $null = Invoke-OnceOnboardingDismiss
    $iter++
    if (($iter % 20) -eq 0) {
        if ((Get-Date) -ge $deadline) { break }
        if (($iter % 100) -eq 0) {
            [AgyWin32Finder]::TrimWorkingSet()
        }
        if ([AgyWin32Finder]::GetCurrentWorkingSetBytes() -gt 125829120) {
            [AgyWin32Finder]::TrimWorkingSet()
            if ([AgyWin32Finder]::GetCurrentWorkingSetBytes() -gt 125829120) { break }
        }
    }
    Start-Sleep -Milliseconds 300
}
`

// DismissOnboardingModal runs a fast scoped UIA scan on WinSta0\Default inside a kill-on-close Job Object
// and clicks Continue strictly inside Antigravity's onboarding terms modal.
func DismissOnboardingModal(ctx context.Context) (int, error) {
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
// Job-bound, <40 MB scoped C# EnumWindows + UIA watcher polling every 300ms on WinSta0\Default,
// recycling cleanly every 30 minutes (or >120 MB WorkingSet) so COM UIA caches never grow unbounded.
func RunOnboardingPopupWatcher(ctx context.Context) {
	_, _ = CleanupOrphanOnboardingWatchers()
	for {
		if ctx.Err() != nil {
			return
		}
		startedAt := time.Now()
		_ = runHiddenDesktopPowerShellWait(ctx, uiaPersistentWatchScript)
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
