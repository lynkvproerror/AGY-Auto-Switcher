//go:build windows

package idlegate

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	procCreateMutexW        = kernel32.NewProc("CreateMutexW")
	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
	procReleaseMutex        = kernel32.NewProc("ReleaseMutex")
	procOpenMutexW          = kernel32.NewProc("OpenMutexW")
)

// DefaultWatchdogMutexName returns the named mutex guarding the single crash-recovery watchdog process.
func DefaultWatchdogMutexName() string {
	user := os.Getenv("USERNAME")
	if strings.TrimSpace(user) == "" {
		user = os.Getenv("USER")
	}
	return `Local\AGY_OAuth_Booster_Watchdog_` + SanitizeMutexUser(user)
}

// SingletonMutexExists probes whether a live process holds the named mutex WITHOUT creating it
// (OpenMutexW), so probing can never race a starting daemon into a false "already running" exit.
// ERROR_ACCESS_DENIED (e.g. Medium-IL prober vs High-IL owner) counts as existing.
func SingletonMutexExists(name string) bool {
	if strings.TrimSpace(name) == "" {
		return false
	}
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	const synchronize = 0x00100000
	h, _, callErr := procOpenMutexW.Call(synchronize, 0, uintptr(unsafe.Pointer(namePtr)))
	if h != 0 {
		_, _, _ = procCloseHandle.Call(h)
		return true
	}
	return callErr == syscall.ERROR_ACCESS_DENIED
}

const (
	waitObject0   = 0x00000000
	waitAbandoned = 0x00000080
	waitTimeout   = 0x00000102
)

// SanitizeMutexUser replicates AS_Auto_Switcher_Pro's username sanitizer for SwitchGate mutex names.
func SanitizeMutexUser(user string) string {
	s := strings.TrimSpace(user)
	if s == "" {
		s = "default"
	}
	s = strings.ReplaceAll(s, `\`, "_")
	s = strings.ReplaceAll(s, `/`, "_")
	return s
}

// DefaultSwitchMutexName returns the exact Windows named mutex checked by AS_Auto_Switcher_Pro's SwitchGate.
func DefaultSwitchMutexName() string {
	user := os.Getenv("USERNAME")
	if strings.TrimSpace(user) == "" {
		user = os.Getenv("USER")
	}
	return `Local\AntigravitySwitch_CallerBoundary_` + SanitizeMutexUser(user)
}

// DefaultBoosterSingletonMutexName returns the Windows named mutex guarding single-instance Booster launches.
func DefaultBoosterSingletonMutexName() string {
	user := os.Getenv("USERNAME")
	if strings.TrimSpace(user) == "" {
		user = os.Getenv("USER")
	}
	return `Local\AGY_OAuth_Booster_Singleton_` + SanitizeMutexUser(user)
}

// SingletonLock holds an open Win32 named mutex handle representing an active Booster server instance.
type SingletonLock struct {
	handle uintptr
}

// Close releases the underlying Win32 mutex handle.
func (s *SingletonLock) Close() error {
	if s == nil || s.handle == 0 {
		return nil
	}
	h := s.handle
	s.handle = 0
	_, _, _ = procCloseHandle.Call(h)
	return nil
}

// AcquireSingletonMutex creates or opens name without initial ownership and reports alreadyRunning=true
// when another live process already holds the singleton handle (ERROR_ALREADY_EXISTS = 183).
func AcquireSingletonMutex(name string) (*SingletonLock, bool, error) {
	if strings.TrimSpace(name) == "" {
		return nil, false, fmt.Errorf("empty singleton mutex name")
	}
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, false, fmt.Errorf("UTF16PtrFromString: %w", err)
	}
	const errorAlreadyExists = syscall.Errno(183)
	handle, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
	if handle == 0 {
		if callErr == syscall.ERROR_ACCESS_DENIED {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("CreateMutexW(%s): %w", name, callErr)
	}
	if callErr == errorAlreadyExists {
		_, _, _ = procCloseHandle.Call(handle)
		return nil, true, nil
	}
	return &SingletonLock{handle: handle}, false, nil
}

type mutexCmdKind int

const (
	cmdLockNowait mutexCmdKind = iota
	cmdUnlock
	cmdClose
)

type mutexCmd struct {
	kind  mutexCmdKind
	reply chan mutexReply
}

type mutexReply struct {
	acquired bool
	err      error
}

// MutexHolder binds Windows mutex ownership to a single pinned OS thread (`runtime.LockOSThread`),
// avoiding Go scheduler thread migrations that would trigger ERROR_NOT_OWNER on ReleaseMutex.
type MutexHolder struct {
	name   string
	cmdCh  chan mutexCmd
	doneCh chan struct{}
}

// NewMutexHolder creates/opens the Windows named mutex on a dedicated OS-locked worker goroutine.
func NewMutexHolder(name string) (*MutexHolder, error) {
	if name == "" {
		return nil, fmt.Errorf("empty mutex name")
	}
	initCh := make(chan error, 1)
	h := &MutexHolder{
		name:   name,
		cmdCh:  make(chan mutexCmd),
		doneCh: make(chan struct{}),
	}

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(h.doneCh)

		namePtr, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			initCh <- fmt.Errorf("UTF16PtrFromString: %w", err)
			return
		}
		handle, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
		if handle == 0 {
			initCh <- fmt.Errorf("CreateMutexW(%s): %w", name, callErr)
			return
		}
		initCh <- nil

		owned := false
		defer func() {
			if owned {
				_, _, _ = procReleaseMutex.Call(handle)
			}
			_, _, _ = procCloseHandle.Call(handle)
		}()

		for cmd := range h.cmdCh {
			switch cmd.kind {
			case cmdLockNowait:
				if owned {
					cmd.reply <- mutexReply{acquired: true}
					continue
				}
				rc, _, waitErr := procWaitForSingleObject.Call(handle, 0)
				switch uint32(rc) {
				case waitObject0, waitAbandoned:
					owned = true
					cmd.reply <- mutexReply{acquired: true}
				case waitTimeout:
					cmd.reply <- mutexReply{acquired: false}
				default:
					cmd.reply <- mutexReply{err: fmt.Errorf("WaitForSingleObject(0): rc=0x%x err=%w", rc, waitErr)}
				}
			case cmdUnlock:
				if !owned {
					cmd.reply <- mutexReply{}
					continue
				}
				ok, _, relErr := procReleaseMutex.Call(handle)
				if ok == 0 {
					cmd.reply <- mutexReply{err: fmt.Errorf("ReleaseMutex: %w", relErr)}
					continue
				}
				owned = false
				cmd.reply <- mutexReply{}
			case cmdClose:
				if owned {
					_, _, _ = procReleaseMutex.Call(handle)
					owned = false
				}
				cmd.reply <- mutexReply{}
				return
			}
		}
	}()

	if err := <-initCh; err != nil {
		return nil, err
	}
	return h, nil
}

// LockNowait tries to acquire the named mutex without blocking.
func (h *MutexHolder) LockNowait() (bool, error) {
	reply := make(chan mutexReply, 1)
	select {
	case h.cmdCh <- mutexCmd{kind: cmdLockNowait, reply: reply}:
	case <-h.doneCh:
		return false, fmt.Errorf("mutex holder closed")
	}
	res := <-reply
	return res.acquired, res.err
}

// Unlock releases the named mutex if currently held.
func (h *MutexHolder) Unlock() error {
	reply := make(chan mutexReply, 1)
	select {
	case h.cmdCh <- mutexCmd{kind: cmdUnlock, reply: reply}:
	case <-h.doneCh:
		return nil
	}
	res := <-reply
	return res.err
}

// Close releases any owned lock and closes the Win32 handle.
func (h *MutexHolder) Close() error {
	reply := make(chan mutexReply, 1)
	select {
	case h.cmdCh <- mutexCmd{kind: cmdClose, reply: reply}:
		<-reply
		<-h.doneCh
	case <-h.doneCh:
	}
	return nil
}

// TryAcquireNamedMutex performs a non-blocking test acquisition against name, returning a release closure if acquired.
func TryAcquireNamedMutex(name string) (bool, func(), error) {
	holder, err := NewMutexHolder(name)
	if err != nil {
		return false, nil, err
	}
	acquired, err := holder.LockNowait()
	if err != nil || !acquired {
		_ = holder.Close()
		return false, nil, err
	}
	return true, func() { _ = holder.Close() }, nil
}
