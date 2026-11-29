package vault

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DeleteResult summarizes files removed across all configured account stores.
type DeleteResult struct {
	Email                  string `json:"email"`
	RemovedAccountFiles    int    `json:"removed_account_files"`
	RemovedDiscoveredFiles int    `json:"removed_discovered_files"`
}

// DeleteAccountEverywhere permanently deletes both <email>.json and discovered_accounts/<email>.json
// across all configured store directories.
func (m *MultiStore) DeleteAccountEverywhere(email string) (DeleteResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	normalized := strings.ToLower(strings.TrimSpace(email))
	fname, err := sanitizeEmailFilename(normalized)
	if err != nil {
		return DeleteResult{}, err
	}

	res := DeleteResult{Email: normalized}
	for _, dir := range m.storeDirs {
		mainPath := filepath.Join(dir, fname)
		if rmErr := os.Remove(mainPath); rmErr == nil {
			res.RemovedAccountFiles++
		}
		discPath := filepath.Join(dir, "discovered_accounts", fname)
		if rmErr := os.Remove(discPath); rmErr == nil {
			res.RemovedDiscoveredFiles++
		}
	}
	return res, nil
}

// DeleteSyncTracker detects when an authenticated account present in all mirrored stores
// is deleted from one store (e.g., via Pro GUI) and removes the remaining copies everywhere.
type DeleteSyncTracker struct {
	store    *MultiStore
	mu       sync.Mutex
	mirrored map[string]bool
}

// NewDeleteSyncTracker captures the initial set of accounts present across every configured store.
func NewDeleteSyncTracker(store *MultiStore) *DeleteSyncTracker {
	t := &DeleteSyncTracker{
		store:    store,
		mirrored: map[string]bool{},
	}
	t.initBaseline()
	return t
}

func (t *DeleteSyncTracker) snapshotCounts() (map[string]int, int) {
	t.store.mu.Lock()
	dirs := append([]string(nil), t.store.storeDirs...)
	t.store.mu.Unlock()

	counts := map[string]int{}
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		seenInDir := map[string]bool{}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			raw, readErr := os.ReadFile(filepath.Join(dir, ent.Name()))
			if readErr != nil {
				continue
			}
			em, _, _, _, hasRT := extractRefreshTokenFromRaw(raw)
			if em != "" && hasRT && !seenInDir[em] {
				seenInDir[em] = true
				counts[em]++
			}
		}
	}
	return counts, len(dirs)
}

func (t *DeleteSyncTracker) initBaseline() {
	counts, totalDirs := t.snapshotCounts()
	if totalDirs < 2 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for em, c := range counts {
		if c == totalDirs {
			t.mirrored[em] = true
		}
	}
}

// MarkDeleted removes an email from the mirrored baseline after an explicit API delete.
func (t *DeleteSyncTracker) MarkDeleted(email string) {
	em := strings.ToLower(strings.TrimSpace(email))
	t.mu.Lock()
	delete(t.mirrored, em)
	t.mu.Unlock()
}

// SyncStep checks for deletions across mirrored stores and propagates them everywhere.
func (t *DeleteSyncTracker) SyncStep() []string {
	counts, totalDirs := t.snapshotCounts()
	if totalDirs < 2 {
		return nil
	}

	var toDelete []string
	t.mu.Lock()
	for em := range t.mirrored {
		c := counts[em]
		if c == 0 {
			delete(t.mirrored, em)
			continue
		}
		if c < totalDirs {
			toDelete = append(toDelete, em)
			delete(t.mirrored, em)
		}
	}
	for em, c := range counts {
		if c == totalDirs {
			t.mirrored[em] = true
		}
	}
	t.mu.Unlock()

	sort.Strings(toDelete)
	var propagated []string
	for _, em := range toDelete {
		if _, err := t.store.DeleteAccountEverywhere(em); err == nil {
			propagated = append(propagated, em)
		}
	}
	return propagated
}

// Run periodically propagates external cross-store deletions until ctx is cancelled.
func (t *DeleteSyncTracker) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 750 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = t.SyncStep()
		}
	}
}
