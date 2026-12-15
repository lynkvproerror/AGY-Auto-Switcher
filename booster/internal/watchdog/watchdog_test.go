package watchdog

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeEnv struct {
	alive    []bool // scripted probe results; last value repeats
	idx      int
	quit     bool
	launches int
	sleeps   []time.Duration
	now      time.Time
	launchFn func() error
	onLaunch func(f *fakeEnv)
}

func (f *fakeEnv) probe() bool {
	if len(f.alive) == 0 {
		return false
	}
	v := f.alive[len(f.alive)-1]
	if f.idx < len(f.alive) {
		v = f.alive[f.idx]
	}
	f.idx++
	return v
}

func (f *fakeEnv) cfg(maxSleeps int, cancel context.CancelFunc) Config {
	return Config{
		Interval:     3 * time.Second,
		DeadConfirms: 2,
		MinBackoff:   2 * time.Second,
		MaxBackoff:   60 * time.Second,
		HealthyReset: 120 * time.Second,
		DaemonAlive:  f.probe,
		UserQuit:     func() bool { return f.quit },
		Launch: func() error {
			f.launches++
			if f.onLaunch != nil {
				f.onLaunch(f)
			}
			if f.launchFn != nil {
				return f.launchFn()
			}
			return nil
		},
		Now: func() time.Time { return f.now },
		Sleep: func(ctx context.Context, d time.Duration) bool {
			f.sleeps = append(f.sleeps, d)
			f.now = f.now.Add(d)
			if len(f.sleeps) >= maxSleeps {
				cancel()
				return false
			}
			return true
		},
	}
}

func TestRestartsAfterConfirmedDeath(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeEnv{alive: []bool{true, false, false, true}, now: time.Unix(0, 0)}
	res := Run(ctx, f.cfg(6, cancel))
	if f.launches != 1 {
		t.Fatalf("launches=%d want 1", f.launches)
	}
	if res != ResultCancelled {
		t.Fatalf("res=%v", res)
	}
}

func TestSingleDeadProbeIsGraceNotRestart(t *testing.T) {
	// AC-7: UIPI handoff gap = one dead probe; must not spawn a duplicate.
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeEnv{alive: []bool{true, false, true, false, true}, now: time.Unix(0, 0)}
	Run(ctx, f.cfg(8, cancel))
	if f.launches != 0 {
		t.Fatalf("launches=%d want 0", f.launches)
	}
}

func TestUserQuitStopsWatchdog(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := &fakeEnv{alive: []bool{true, false}, quit: true, now: time.Unix(0, 0)}
	res := Run(ctx, f.cfg(50, cancel))
	if res != ResultUserQuit {
		t.Fatalf("res=%v want user quit", res)
	}
	if f.launches != 0 {
		t.Fatalf("launches=%d want 0", f.launches)
	}
}

func TestUserQuitWhileAliveDoesNotStop(t *testing.T) {
	// Marker present but daemon alive (e.g. a fresh manual start racing marker removal): keep watching.
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeEnv{alive: []bool{true}, quit: true, now: time.Unix(0, 0)}
	res := Run(ctx, f.cfg(5, cancel))
	if res != ResultCancelled {
		t.Fatalf("res=%v", res)
	}
}

func TestCrashLoopBackoffGrowsAndCaps(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeEnv{alive: []bool{false}, now: time.Unix(0, 0)}
	Run(ctx, f.cfg(200, cancel))
	if f.launches < 5 {
		t.Fatalf("launches=%d, watchdog must never give up", f.launches)
	}
	var maxSleep time.Duration
	var sawBackoff4 bool
	for _, s := range f.sleeps {
		if s > maxSleep {
			maxSleep = s
		}
		if s == 4*time.Second {
			sawBackoff4 = true
		}
	}
	if maxSleep != 60*time.Second {
		t.Fatalf("max sleep=%v want 60s cap", maxSleep)
	}
	if !sawBackoff4 {
		t.Fatalf("backoff did not grow: %v", f.sleeps)
	}
}

func TestBackoffResetsAfterHealthyUptime(t *testing.T) {
	b := newBackoff(2*time.Second, 60*time.Second)
	for i := 0; i < 10; i++ {
		b.next()
	}
	if b.peek() != 60*time.Second {
		t.Fatalf("peek=%v", b.peek())
	}
	b.reset()
	if got := b.next(); got != 2*time.Second {
		t.Fatalf("after reset next=%v", got)
	}
}

func TestLaunchErrorStillRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeEnv{alive: []bool{false}, now: time.Unix(0, 0), launchFn: func() error { return errors.New("boom") }}
	Run(ctx, f.cfg(40, cancel))
	if f.launches < 2 {
		t.Fatalf("launches=%d want retries after error", f.launches)
	}
}

func TestEventsReported(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeEnv{alive: []bool{false, false, true}, now: time.Unix(0, 0)}
	cfg := f.cfg(6, cancel)
	var events []string
	cfg.OnEvent = func(msg string) { events = append(events, msg) }
	Run(ctx, cfg)
	if len(events) == 0 {
		t.Fatal("expected restart events to be reported")
	}
}

func TestInvalidConfig(t *testing.T) {
	if res := Run(context.Background(), Config{}); res != ResultInvalidConfig {
		t.Fatalf("res=%v", res)
	}
}
