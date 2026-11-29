package guiwatch

import (
	"context"
	"sync"
	"time"
)

// ProExitWatcher monitors whether AGY_Auto_Switcher_Pro.exe is alive and triggers OnProExited
// once the GUI process has been observed running and subsequently exits for MissThreshold checks.
type ProExitWatcher struct {
	PollInterval  time.Duration
	MissThreshold int
	CheckAlive    func() (bool, error)
	OnProExited   func()

	exitOnce sync.Once
}

// Run polls CheckAlive until ctx is cancelled or OnProExited fires after a confirmed exit.
func (w *ProExitWatcher) Run(ctx context.Context) {
	if w == nil || w.CheckAlive == nil {
		return
	}
	interval := w.PollInterval
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	threshold := w.MissThreshold
	if threshold <= 0 {
		threshold = 2
	}

	seenAlive := false
	missCount := 0

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			alive, err := w.CheckAlive()
			if err != nil {
				// Ignore transient snapshot errors without discarding seenAlive or miscounting misses.
				continue
			}
			if alive {
				seenAlive = true
				missCount = 0
				continue
			}
			if !seenAlive {
				// Startup grace: do not exit before the companion GUI has actually launched.
				continue
			}
			missCount++
			if missCount >= threshold {
				w.exitOnce.Do(func() {
					if w.OnProExited != nil {
						w.OnProExited()
					}
				})
				return
			}
		}
	}
}
