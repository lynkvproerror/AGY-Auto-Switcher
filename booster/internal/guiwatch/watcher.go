package guiwatch

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"as-oauth-booster/internal/vault"
)

// TimelineWatcher tails AS Auto Switcher's switch_timeline logs in real time and immediately
// launches browser OAuth (with login_hint) whenever the user clicks a [Cần OAuth] card button.
type TimelineWatcher struct {
	timelineDirs       []string
	store              *vault.MultiStore
	onNeedOAuth        func(email string)
	onSwitchTransition func(email string)

	mu            sync.Mutex
	offsets       map[string]int64
	lastTarget    map[string]string
	lastTriggered map[string]time.Time
}

// DiscoverTimelineDirs returns all switch_timeline log directories that AS Auto Switcher may write to.
func DiscoverTimelineDirs(repoRoot string, storeDirs ...string) []string {
	return discoverSubLogDirs(repoRoot, "switch_timeline", storeDirs...)
}

func discoverSubLogDirs(repoRoot string, subDir string, storeDirs ...string) []string {
	var dirs []string
	seen := map[string]bool{}
	add := func(p string) {
		abs, err := filepath.Abs(p)
		if err != nil {
			return
		}
		key := strings.ToLower(abs)
		if !seen[key] {
			seen[key] = true
			dirs = append(dirs, abs)
		}
	}

	// Derive directly from every configured storeDir (both parent accounts_store/logs and grandparent/logs)
	for _, s := range storeDirs {
		if strings.TrimSpace(s) == "" {
			continue
		}
		p1 := filepath.Dir(s)
		add(filepath.Join(p1, "logs", subDir))
		p2 := filepath.Dir(p1)
		add(filepath.Join(p2, "logs", subDir))
	}

	if envData := strings.TrimSpace(os.Getenv("AS_DATA_DIR")); envData != "" {
		add(filepath.Join(envData, "logs", subDir))
		add(filepath.Join(envData, "accounts_store", "logs", subDir))
	}
	add(filepath.Join(repoRoot, "logs", subDir))
	add(filepath.Join(repoRoot, "accounts_store", "logs", subDir))
	add(filepath.Join(repoRoot, "release_pkg", "accounts_store", "logs", subDir))
	add(filepath.Join(repoRoot, "release_pkg", "logs", subDir))
	add(filepath.Join(repoRoot, "sandbox_runtime", "logs", subDir))
	add(filepath.Join(repoRoot, "sandbox_runtime", "as_data", "logs", subDir))
	if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
		add(filepath.Join(localApp, "Programs", "AS_Auto_Switcher", "accounts_store", "logs", subDir))
		add(filepath.Join(localApp, "Programs", "AS_Auto_Switcher", "logs", subDir))
	}
	return dirs
}

// SetOnSwitchTransition attaches a callback fired when a switch executes WINCRED_WRITE/KILL_LS.
func (w *TimelineWatcher) SetOnSwitchTransition(fn func(email string)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.onSwitchTransition = fn
}

// NewTimelineWatcher creates a real-time [Cần OAuth] click watcher.
func NewTimelineWatcher(timelineDirs []string, store *vault.MultiStore, onNeedOAuth func(email string)) *TimelineWatcher {
	return &TimelineWatcher{
		timelineDirs:  timelineDirs,
		store:         store,
		onNeedOAuth:   onNeedOAuth,
		offsets:       map[string]int64{},
		lastTarget:    map[string]string{},
		lastTriggered: map[string]time.Time{},
	}
}

func (w *TimelineWatcher) seedExistingEndOffsets() {
	for _, dir := range w.timelineDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), "_switch_timeline.log") {
				continue
			}
			full := filepath.Join(dir, ent.Name())
			if info, statErr := os.Stat(full); statErr == nil {
				w.offsets[full] = info.Size()
			}
		}
	}
}

func parseSwitchStartTargetEmail(line string) string {
	if !strings.Contains(line, "[SWITCH_START") {
		return ""
	}
	idx := strings.LastIndex(line, " sang ")
	if idx < 0 {
		return ""
	}
	email := strings.ToLower(strings.TrimSpace(line[idx+len(" sang "):]))
	email = strings.Trim(email, ".! \r\n\t\"'")
	if email == "" || !strings.Contains(email, "@") {
		return ""
	}
	return email
}

func (w *TimelineWatcher) pollOnce() {
	for _, dir := range w.timelineDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), "_switch_timeline.log") {
				continue
			}
			full := filepath.Join(dir, ent.Name())
			info, statErr := os.Stat(full)
			if statErr != nil {
				continue
			}

			w.mu.Lock()
			prevOff, tracked := w.offsets[full]
			if !tracked {
				// New log file created AFTER watcher started -> read from byte 0!
				prevOff = 0
			} else if info.Size() < prevOff {
				prevOff = 0
			}
			w.mu.Unlock()

			if info.Size() == prevOff {
				continue
			}

			f, openErr := os.Open(full)
			if openErr != nil {
				continue
			}
			_, _ = f.Seek(prevOff, io.SeekStart)
			reader := bufio.NewReader(f)
			var newPos = prevOff
			for {
				line, readErr := reader.ReadString('\n')
				if len(line) > 0 {
					newPos += int64(len(line))
					if targetEmail := parseSwitchStartTargetEmail(line); targetEmail != "" {
						w.mu.Lock()
						w.lastTarget[full] = targetEmail
						w.mu.Unlock()
						w.handleCandidateEmail(targetEmail, false)
					} else if strings.Contains(line, "[KILL_LS") {
						w.mu.Lock()
						switchTarget := w.lastTarget[full]
						cb := w.onSwitchTransition
						w.mu.Unlock()
						if switchTarget != "" && cb != nil {
							go cb(switchTarget)
						}
					} else if isRevokedAuthSwitchFailure(line) {
						w.mu.Lock()
						revokedTarget := w.lastTarget[full]
						w.mu.Unlock()
						if revokedTarget != "" {
							w.handleCandidateEmail(revokedTarget, true)
						}
					}
				}
				if readErr != nil {
					break
				}
			}
			_ = f.Close()

			w.mu.Lock()
			w.offsets[full] = newPos
			w.mu.Unlock()
		}
	}
}

func isRevokedAuthSwitchFailure(line string) bool {
	if !strings.Contains(line, "[SWITCH_FAILED") {
		return false
	}
	low := strings.ToLower(line)
	return strings.Contains(low, "invalid_grant") ||
		strings.Contains(low, "unauthenticated") ||
		strings.Contains(low, "status 401") ||
		strings.Contains(low, "http 401") ||
		strings.Contains(line, "Đang mở lại OAuth")
}

func (w *TimelineWatcher) handleCandidateEmail(email string, forceReauth bool) {
	if !forceReauth && w.store != nil && w.store.HasAuthenticatedAccount(email) {
		// Account already has a valid refresh_token -> normal Switch button click, do not open OAuth!
		return
	}

	w.mu.Lock()
	last, ok := w.lastTriggered[email]
	if ok && time.Since(last) < 1500*time.Millisecond {
		w.mu.Unlock()
		return
	}
	w.lastTriggered[email] = time.Now()
	w.mu.Unlock()

	if w.onNeedOAuth != nil {
		w.onNeedOAuth(email)
	}
}

// Run polls switch_timeline logs until ctx is cancelled.
func (w *TimelineWatcher) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 80 * time.Millisecond
	}
	w.mu.Lock()
	w.seedExistingEndOffsets()
	w.mu.Unlock()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.pollOnce()
		}
	}
}
