package guiwatch

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestProExitWatcher_WaitsUntilSeenAliveThenDebouncesExit(t *testing.T) {
	// Sequence:
	// 1-3: false (Pro is still starting up -> MUST NOT trigger exit)
	// 4:   true  (Pro started -> seenAlive becomes true)
	// 5:   false (1st miss < MissThreshold=2 -> MUST NOT trigger yet)
	// 6:   true  (transient blip recovered -> missCount resets to 0)
	// 7:   err   (transient probe error -> MUST NOT increment or reset seenAlive)
	// 8:   false (1st miss)
	// 9:   false (2nd consecutive miss -> MUST trigger OnProExited once)
	type probe struct {
		alive bool
		err   error
	}
	seq := []probe{
		{false, nil},
		{false, nil},
		{false, nil},
		{true, nil},
		{false, nil},
		{true, nil},
		{false, errors.New("transient snapshot error")},
		{false, nil},
		{false, nil},
	}

	var idx atomic.Int32
	var exitedCount atomic.Int32
	exitCh := make(chan struct{}, 2)

	w := &ProExitWatcher{
		PollInterval:  10 * time.Millisecond,
		MissThreshold: 2,
		CheckAlive: func() (bool, error) {
			i := int(idx.Add(1)) - 1
			if i >= len(seq) {
				return false, nil
			}
			return seq[i].alive, seq[i].err
		},
		OnProExited: func() {
			exitedCount.Add(1)
			exitCh <- struct{}{}
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	w.Run(ctx)

	if exitedCount.Load() != 1 {
		t.Fatalf("expected OnProExited called once, got %d", exitedCount.Load())
	}
	if int(idx.Load()) != len(seq) {
		t.Fatalf("expected watcher to stop on step %d (exited at miss threshold), ran %d probes", len(seq), idx.Load())
	}
}

func TestProExitWatcher_StopsCleanlyOnContextCancelWithoutFalseExit(t *testing.T) {
	var exitedCount atomic.Int32
	w := &ProExitWatcher{
		PollInterval:  10 * time.Millisecond,
		MissThreshold: 2,
		CheckAlive: func() (bool, error) {
			return false, nil
		},
		OnProExited: func() {
			exitedCount.Add(1)
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	w.Run(ctx)

	if exitedCount.Load() != 0 {
		t.Fatalf("expected zero OnProExited calls when Pro was never observed alive, got %d", exitedCount.Load())
	}
}
