//go:build windows

package idlegate

import (
	"fmt"
	"testing"
	"time"
)

func TestSingletonMutexExists(t *testing.T) {
	name := fmt.Sprintf(`Local\AGY_Test_Exists_%d`, time.Now().UnixNano())
	if SingletonMutexExists(name) {
		t.Fatal("must not exist before creation")
	}
	if SingletonMutexExists(name) {
		t.Fatal("probe must not create the mutex")
	}
	lock, already, err := AcquireSingletonMutex(name)
	if err != nil || already {
		t.Fatalf("acquire: already=%v err=%v", already, err)
	}
	if !SingletonMutexExists(name) {
		t.Fatal("must exist while held")
	}
	_ = lock.Close()
	if SingletonMutexExists(name) {
		t.Fatal("must vanish after release")
	}
	if SingletonMutexExists("  ") {
		t.Fatal("empty name")
	}
	if DefaultWatchdogMutexName() == DefaultBoosterSingletonMutexName() {
		t.Fatal("watchdog mutex must differ from daemon mutex")
	}
}
