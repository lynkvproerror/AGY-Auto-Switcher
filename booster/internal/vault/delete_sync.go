package vault

import (
	"context"
	"os"
	"path/filepath"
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

// isMissingFromAtLeastOneStore verifies under m.mu that the canonical <email>.json file genuinely does not exist
// (os.IsNotExist) in at least one configured store directory, preventing false deletions on transient Windows file locks.
func (m *MultiStore) isMissingFromAtLeastOneStore(email string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	fname, err := sanitizeEmailFilename(strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return false
	}
	for _, dir := range m.storeDirs {
		if _, statErr := os.Stat(filepath.Join(dir, fname)); os.IsNotExist(statErr) {
			return true
		}
	}
	return false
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

func (t *DeleteSyncTracker) snapshotCounts() (map[string]int, map[string]bool, int) {
	t.store.mu.Lock()
	defer t.store.mu.Unlock()

	dirs := append([]string(nil), t.store.storeDirs...)
	counts := map[string]int{}
	skippedFiles := map[string]bool{}
	validDirs := 0

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			// If a store directory itself hasn't been created yet (NotExist), count it as an empty store;
			// if os.ReadDir failed due to transient I/O or lock contention, abort this snapshot tick cleanly.
			if os.IsNotExist(err) {
				validDirs++
				continue
			}
			return nil, nil, 0
		}
		validDirs++
		seenInDir := map[string]bool{}
		for _, ent := range entries {
			name := ent.Name()
			if ent.IsDir() || isTemporaryStoreFilename(name) || !strings.HasSuffix(strings.ToLower(name), ".json") {
				continue
			}
			fullPath := filepath.Join(dir, name)
			raw, readErr := os.ReadFile(fullPath)
			if readErr != nil {
				// Only treat confirmed os.IsNotExist as a real deletion; any sharing violation or transient I/O
				// error means the file is still present/in-flight and MUST NOT be counted as deleted.
				if !os.IsNotExist(readErr) {
					skippedFiles[strings.ToLower(name)] = true
				}
				continue
			}
			em, _, _, _, hasRT := extractRefreshTokenFromRaw(raw)
			if em == "" || !hasRT {
				// File exists on disk (not deleted), even if temporarily unreadable/unparseable.
				skippedFiles[strings.ToLower(name)] = true
				continue
			}
			if !seenInDir[em] {
				seenInDir[em] = true
				counts[em]++
			}
		}
	}
	return counts, skippedFiles, validDirs
}

func (t *DeleteSyncTracker) initBaseline() {
	counts, _, totalDirs := t.snapshotCounts()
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

// SyncStep reconciles configured stores additively so missing mirrors heal forward and NEVER deletes authenticated accounts.
func (t *DeleteSyncTracker) SyncStep() []string {
	if t == nil || t.store == nil {
		return nil
	}
	_, _ = t.store.SyncExistingAccountsAcrossStores()
	return nil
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
