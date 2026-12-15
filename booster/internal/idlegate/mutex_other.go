//go:build !windows

package idlegate

import (
	"os"
	"strings"
)

type SingletonLock struct{}

func (l *SingletonLock) Close() error { return nil }

func SanitizeMutexUser(user string) string {
	u := strings.ToLower(strings.TrimSpace(user))
	if u == "" {
		return "default"
	}
	var b strings.Builder
	for _, r := range u {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func DefaultBoosterSingletonMutexName() string {
	user := os.Getenv("USERNAME")
	if strings.TrimSpace(user) == "" {
		user = os.Getenv("USER")
	}
	return `Local\AGY_OAuth_Booster_Daemon_` + SanitizeMutexUser(user)
}

func DefaultWatchdogMutexName() string {
	user := os.Getenv("USERNAME")
	if strings.TrimSpace(user) == "" {
		user = os.Getenv("USER")
	}
	return `Local\AGY_OAuth_Booster_Watchdog_` + SanitizeMutexUser(user)
}

func SingletonMutexExists(_ string) bool { return false }

func AcquireSingletonMutex(_ string) (*SingletonLock, bool, error) {
	return &SingletonLock{}, false, nil
}

func TryAcquireNamedMutex(_ string) (bool, func(), error) {
	return true, func() {}, nil
}
