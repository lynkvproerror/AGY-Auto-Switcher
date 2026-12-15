// Package watchdog implements the crash-recovery supervision loop that keeps the
// AGY Control Center daemon alive while the PC is on (SDD 050).
//
// The loop is intentionally free of OS calls: liveness probing, launching and the
// user-quit marker are injected so the policy (grace period, backoff, user intent)
// is fully unit-testable.
package watchdog

import (
	"context"
	"fmt"
	"time"
)

// Result describes why Run returned.
type Result int

const (
	// ResultCancelled means the context was cancelled.
	ResultCancelled Result = iota
	// ResultUserQuit means the daemon is gone and the user asked it to quit (tray "Thoát").
	ResultUserQuit
	// ResultInvalidConfig means mandatory callbacks were missing.
	ResultInvalidConfig
)

func (r Result) String() string {
	switch r {
	case ResultCancelled:
		return "cancelled"
	case ResultUserQuit:
		return "user-quit"
	case ResultInvalidConfig:
		return "invalid-config"
	}
	return fmt.Sprintf("result(%d)", int(r))
}

// Config wires the supervision policy to real (or fake) probes.
type Config struct {
	Interval     time.Duration // probe interval (default 3s)
	DeadConfirms int           // consecutive dead probes before relaunch (default 2; absorbs UIPI handoff gap)
	MinBackoff   time.Duration // first post-launch wait (default 2s)
	MaxBackoff   time.Duration // cap for crash-loop backoff (default 60s)
	HealthyReset time.Duration // uptime after which backoff resets (default 120s)

	DaemonAlive func() bool  // required
	Launch      func() error // required
	UserQuit    func() bool  // optional: true when the user intentionally quit
	OnEvent     func(msg string)
	Now         func() time.Time
	Sleep       func(ctx context.Context, d time.Duration) bool // returns false when ctx is done
}

type backoff struct {
	min, max, cur time.Duration
}

func newBackoff(min, max time.Duration) *backoff { return &backoff{min: min, max: max, cur: min} }

func (b *backoff) next() time.Duration {
	d := b.cur
	b.cur *= 2
	if b.cur > b.max {
		b.cur = b.max
	}
	return d
}

func (b *backoff) peek() time.Duration { return b.cur }
func (b *backoff) reset()              { b.cur = b.min }

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// Run supervises the daemon until ctx is cancelled or the user intentionally quits.
// It never gives up on a crash-looping daemon; it only slows down (bounded backoff).
func Run(ctx context.Context, cfg Config) Result {
	if cfg.DaemonAlive == nil || cfg.Launch == nil {
		return ResultInvalidConfig
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 3 * time.Second
	}
	if cfg.DeadConfirms <= 0 {
		cfg.DeadConfirms = 2
	}
	if cfg.MinBackoff <= 0 {
		cfg.MinBackoff = 2 * time.Second
	}
	if cfg.MaxBackoff < cfg.MinBackoff {
		cfg.MaxBackoff = 60 * time.Second
		if cfg.MaxBackoff < cfg.MinBackoff {
			cfg.MaxBackoff = cfg.MinBackoff
		}
	}
	if cfg.HealthyReset <= 0 {
		cfg.HealthyReset = 120 * time.Second
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Sleep == nil {
		cfg.Sleep = sleepCtx
	}
	emit := func(format string, a ...any) {
		if cfg.OnEvent != nil {
			cfg.OnEvent(fmt.Sprintf(format, a...))
		}
	}

	bo := newBackoff(cfg.MinBackoff, cfg.MaxBackoff)
	dead := 0
	var lastLaunch time.Time
	restarts := 0
	for {
		if ctx.Err() != nil {
			return ResultCancelled
		}
		if cfg.DaemonAlive() {
			dead = 0
			if !lastLaunch.IsZero() && cfg.Now().Sub(lastLaunch) >= cfg.HealthyReset {
				bo.reset()
				lastLaunch = time.Time{}
			}
			if !cfg.Sleep(ctx, cfg.Interval) {
				return ResultCancelled
			}
			continue
		}

		dead++
		if cfg.UserQuit != nil && cfg.UserQuit() {
			emit("daemon stopped by user (quit marker present) -> watchdog exits")
			return ResultUserQuit
		}
		if dead < cfg.DeadConfirms {
			if !cfg.Sleep(ctx, cfg.Interval) {
				return ResultCancelled
			}
			continue
		}

		dead = 0
		restarts++
		wait := bo.next()
		if err := cfg.Launch(); err != nil {
			emit("restart #%d failed: %v (retry in %s)", restarts, err, maxDur(wait, cfg.Interval))
		} else {
			emit("daemon not running -> restart #%d launched (next check in %s)", restarts, maxDur(wait, cfg.Interval))
		}
		lastLaunch = cfg.Now()
		if !cfg.Sleep(ctx, maxDur(wait, cfg.Interval)) {
			return ResultCancelled
		}
	}
}

func maxDur(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
