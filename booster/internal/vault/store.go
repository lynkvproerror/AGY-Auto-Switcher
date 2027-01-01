package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var reFileUnsafe = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

// AccountInput represents a newly authorized or refreshed Google Antigravity account.
type AccountInput struct {
	Email        string
	AccessToken  string
	RefreshToken string
	IDToken      string
	ExpiresIn    int64
	Expiry       time.Time
	Tier         string
	ProjectID    string
	Status       string
	FamilyRole   string
	FamilyOwner  string
	FamilyNote   string
}

// StoredSummary represents an authenticated account present in the store.
type StoredSummary struct {
	Email       string   `json:"email"`
	Tier        string   `json:"tier,omitempty"`
	Status      string   `json:"status"`
	FamilyRole  string   `json:"family_role,omitempty"`
	FamilyOwner string   `json:"family_owner,omitempty"`
	FamilyNote  string   `json:"family_note,omitempty"`
	SavedAt     float64  `json:"saved_at"`
	StoreDirs   []string `json:"store_dirs"`
}

// DraftSummary represents an unauthenticated [Cần OAuth] placeholder in discovered_accounts/.
type DraftSummary struct {
	Email     string   `json:"email"`
	ScannedAt float64  `json:"scanned_at"`
	StoreDirs []string `json:"store_dirs"`
}

// StoreOverview aggregates all target stores, authenticated accounts, and [Cần OAuth] drafts.
type StoreOverview struct {
	StoreDirs    []string        `json:"store_dirs"`
	Accounts     []StoredSummary `json:"accounts"`
	UnauthDrafts []DraftSummary  `json:"unauth_drafts"`
}

// CleanupResult summarizes removed [Cần OAuth] draft files.
type CleanupResult struct {
	RemovedCount int      `json:"removed_count"`
	RemovedFiles []string `json:"removed_files"`
}

type nestedTokenJSON struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
	Expiry       string `json:"expiry"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
}

type tokenDataJSON struct {
	Token        *nestedTokenJSON `json:"token"`
	IDToken      string           `json:"id_token,omitempty"`
	AuthMethod   string           `json:"auth_method"`
	IDTokenEmail string           `json:"id_token_email"`
}

type storedEnvelopeJSON struct {
	Email       string         `json:"email"`
	Tier        string         `json:"tier,omitempty"`
	ProjectID   string         `json:"project_id,omitempty"`
	Status      string         `json:"status"`
	FamilyRole  string         `json:"family_role,omitempty"`
	FamilyOwner string         `json:"family_owner,omitempty"`
	FamilyNote  string         `json:"family_note,omitempty"`
	SavedAt     float64        `json:"saved_at"`
	TokenData   *tokenDataJSON `json:"token_data"`
}

// NormalizeFamilyRole standardizes family role codes to "owner", "member", "individual", or "".
func NormalizeFamilyRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner", "manager", "chu_fam", "chủ fam":
		return "owner"
	case "member", "shared", "thanh_vien", "thành viên":
		return "member"
	case "individual", "solo", "personal", "ca_nhan", "cá nhân":
		return "individual"
	default:
		return ""
	}
}

type discoveredEnvelopeJSON struct {
	Email     string  `json:"email"`
	ScannedAt float64 `json:"scanned_at"`
	Added     bool    `json:"added,omitempty"`
}

type cachedCredEntry struct {
	size       int64
	modNano    int64
	cred       StoredCredential
	hasRefresh bool
	valid      bool
}

type cachedDiscEntry struct {
	size    int64
	modNano int64
	env     discoveredEnvelopeJSON
	valid   bool
}

// MultiStore synchronizes AS Auto Switcher account files across one or more store directories.
type MultiStore struct {
	mu        sync.Mutex
	storeDirs []string
	credCache map[string]cachedCredEntry
	discCache map[string]cachedDiscEntry
	diskReads atomic.Int64
}

// CacheDiskReadCount returns the cumulative number of account/discovered JSON files read from disk.
func (m *MultiStore) CacheDiskReadCount() int64 {
	if m == nil {
		return 0
	}
	return m.diskReads.Load()
}

func cachePathKey(path string) string {
	return strings.ToLower(filepath.Clean(path))
}

func (m *MultiStore) invalidateCredCacheLocked(path string) {
	if m.credCache != nil {
		delete(m.credCache, cachePathKey(path))
	}
}

func (m *MultiStore) invalidateDiscCacheLocked(path string) {
	if m.discCache != nil {
		delete(m.discCache, cachePathKey(path))
	}
}

func (m *MultiStore) readCachedCredLocked(full string, ent os.DirEntry) (StoredCredential, bool, bool) {
	key := cachePathKey(full)
	info, err := ent.Info()
	if err == nil && m.credCache != nil {
		if ce, ok := m.credCache[key]; ok && ce.size == info.Size() && ce.modNano == info.ModTime().UnixNano() {
			return ce.cred, ce.hasRefresh, ce.valid
		}
	}
	m.diskReads.Add(1)
	raw, readErr := os.ReadFile(full)
	if readErr != nil {
		return StoredCredential{}, false, false
	}
	cred, hasRefresh := parseStoredCredentialRaw(raw)
	if err == nil {
		if m.credCache == nil {
			m.credCache = map[string]cachedCredEntry{}
		}
		m.credCache[key] = cachedCredEntry{
			size:       info.Size(),
			modNano:    info.ModTime().UnixNano(),
			cred:       cred,
			hasRefresh: hasRefresh,
			valid:      true,
		}
	}
	return cred, hasRefresh, true
}

func (m *MultiStore) readCachedDiscoveredLocked(full string, ent os.DirEntry) (discoveredEnvelopeJSON, bool) {
	key := cachePathKey(full)
	info, err := ent.Info()
	if err == nil && m.discCache != nil {
		if de, ok := m.discCache[key]; ok && de.size == info.Size() && de.modNano == info.ModTime().UnixNano() {
			return de.env, de.valid
		}
	}
	m.diskReads.Add(1)
	raw, readErr := os.ReadFile(full)
	if readErr != nil {
		return discoveredEnvelopeJSON{}, false
	}
	var d discoveredEnvelopeJSON
	valid := json.Unmarshal(raw, &d) == nil
	if err == nil {
		if m.discCache == nil {
			m.discCache = map[string]cachedDiscEntry{}
		}
		m.discCache[key] = cachedDiscEntry{
			size:    info.Size(),
			modNano: info.ModTime().UnixNano(),
			env:     d,
			valid:   valid,
		}
	}
	return d, valid
}

func (m *MultiStore) pruneCacheForDirLocked(dir string, seen map[string]bool, disc bool) {
	prefix := strings.ToLower(filepath.Clean(dir)) + string(os.PathSeparator)
	if disc {
		for k := range m.discCache {
			if strings.HasPrefix(k, prefix) && !seen[k] {
				delete(m.discCache, k)
			}
		}
		return
	}
	for k := range m.credCache {
		if strings.HasPrefix(k, prefix) && !seen[k] {
			delete(m.credCache, k)
		}
	}
}

// DiscoverProductionStores resolves the single canonical production Antigravity account store directory
// (eliminating redundant legacy release_pkg and old MSI mirror directories).
func DiscoverProductionStores(repoRoot string) []string {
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

	// 1. Explicit AS_DATA_DIR override if configured in environment
	if envData := strings.TrimSpace(os.Getenv("AS_DATA_DIR")); envData != "" {
		add(filepath.Join(envData, "accounts_store", "antigravity"))
		return dirs
	}

	// 2. Canonical repo-root store (single source of truth)
	if strings.TrimSpace(repoRoot) != "" {
		hasRepoMarker := false
		for _, marker := range []string{"go.mod", "booster", "accounts_store"} {
			if _, err := os.Stat(filepath.Join(repoRoot, marker)); err == nil {
				hasRepoMarker = true
				break
			}
		}
		if hasRepoMarker {
			add(filepath.Join(repoRoot, "accounts_store", "antigravity"))
			return dirs
		}
	}

	// 3. Standalone fallback only when running outside a repo workspace
	if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
		add(filepath.Join(localApp, "Programs", "AGY_Auto_Switcher", "accounts_store", "antigravity"))
	}
	return dirs
}

// DiscoverDefaultStores detects active AS Auto Switcher Antigravity store directories (including sandbox if present).
func DiscoverDefaultStores(repoRoot string) []string {
	dirs := DiscoverProductionStores(repoRoot)
	seen := map[string]bool{}
	for _, d := range dirs {
		seen[strings.ToLower(d)] = true
	}
	sbDir, err := filepath.Abs(filepath.Join(repoRoot, "sandbox_runtime", "antigravity_store"))
	if err == nil {
		if st, statErr := os.Stat(filepath.Join(repoRoot, "sandbox_runtime")); statErr == nil && st.IsDir() {
			if !seen[strings.ToLower(sbDir)] {
				dirs = append(dirs, sbDir)
			}
		}
	}
	return dirs
}

// NewMultiStore creates a MultiStore targeting the specified store directories.
func NewMultiStore(storeDirs []string) *MultiStore {
	cleaned := make([]string, 0, len(storeDirs))
	seen := map[string]bool{}
	for _, d := range storeDirs {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		abs, err := filepath.Abs(d)
		if err != nil {
			abs = filepath.Clean(d)
		}
		key := strings.ToLower(abs)
		if !seen[key] {
			seen[key] = true
			cleaned = append(cleaned, abs)
		}
	}
	return &MultiStore{storeDirs: cleaned}
}

// StoreDirs returns the configured target store directories.
func (m *MultiStore) StoreDirs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.storeDirs))
	copy(out, m.storeDirs)
	return out
}

// HasAuthenticatedAccount returns true if any configured store holds a valid refresh_token for email.
func (m *MultiStore) HasAuthenticatedAccount(email string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	target := strings.ToLower(strings.TrimSpace(email))
	if target == "" {
		return false
	}
	fname, err := sanitizeEmailFilename(target)
	if err != nil {
		return false
	}
	for _, dir := range m.storeDirs {
		if raw, readErr := os.ReadFile(filepath.Join(dir, fname)); readErr == nil {
			em, _, _, _, hasRefresh := extractRefreshTokenFromRaw(raw)
			if hasRefresh && (em == "" || em == target) {
				return true
			}
		}
	}
	return false
}

func sanitizeEmailFilename(email string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(email))
	if norm == "" || !strings.Contains(norm, "@") {
		return "", errors.New("địa chỉ email không hợp lệ")
	}
	safe := reFileUnsafe.ReplaceAllString(norm, "_")
	safe = strings.Trim(safe, ". ")
	if safe == "" {
		return "", errors.New("tên tệp tài khoản rỗng sau chuẩn hóa")
	}
	return safe + ".json", nil
}

func writeJSONAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp.%d", path, time.Now().UnixNano())
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// SaveAuthenticatedAccount writes a ready-to-use [✓ Đã OAuth] account envelope across all target stores.
func (m *MultiStore) SaveAuthenticatedAccount(in AccountInput) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" {
		return errors.New("thiếu địa chỉ email tài khoản")
	}
	if strings.TrimSpace(in.RefreshToken) == "" {
		return errors.New("thiếu refresh_token cho tài khoản")
	}

	fname, err := sanitizeEmailFilename(email)
	if err != nil {
		return err
	}

	exp := in.Expiry
	if exp.IsZero() {
		secs := in.ExpiresIn
		if secs <= 0 {
			secs = 3599
		}
		exp = time.Now().Add(time.Duration(secs) * time.Second)
	}
	nowUnix := float64(time.Now().UnixNano()) / 1e9

	explicitStatus := strings.ToLower(strings.TrimSpace(in.Status))
	initialStatus := "on"
	if explicitStatus == "off" {
		initialStatus = "off"
	}

	famRole := NormalizeFamilyRole(in.FamilyRole)
	famOwner := strings.ToLower(strings.TrimSpace(in.FamilyOwner))
	famNote := strings.TrimSpace(in.FamilyNote)

	// Check across all stores first so existing status ("off"), tier, project_id, and family metadata are preserved across token refreshes!
	for _, dir := range m.storeDirs {
		if prevBytes, readErr := os.ReadFile(filepath.Join(dir, fname)); readErr == nil {
			var prev storedEnvelopeJSON
			if json.Unmarshal(prevBytes, &prev) == nil {
				if explicitStatus == "" && strings.EqualFold(strings.TrimSpace(prev.Status), "off") {
					initialStatus = "off"
				}
				if strings.TrimSpace(in.Tier) == "" && prev.Tier != "" {
					in.Tier = prev.Tier
				}
				if strings.TrimSpace(in.ProjectID) == "" && prev.ProjectID != "" {
					in.ProjectID = prev.ProjectID
				}
				if famRole == "" && prev.FamilyRole != "" {
					famRole = NormalizeFamilyRole(prev.FamilyRole)
				}
				if famOwner == "" && prev.FamilyOwner != "" {
					famOwner = strings.ToLower(strings.TrimSpace(prev.FamilyOwner))
				}
				if famNote == "" && prev.FamilyNote != "" {
					famNote = strings.TrimSpace(prev.FamilyNote)
				}
			}
		}
	}

	env := storedEnvelopeJSON{
		Email:       email,
		Tier:        strings.TrimSpace(in.Tier),
		ProjectID:   strings.TrimSpace(in.ProjectID),
		Status:      initialStatus,
		FamilyRole:  famRole,
		FamilyOwner: famOwner,
		FamilyNote:  famNote,
		SavedAt:     nowUnix,
		TokenData: &tokenDataJSON{
			Token: &nestedTokenJSON{
				AccessToken:  strings.TrimSpace(in.AccessToken),
				TokenType:    "Bearer",
				RefreshToken: strings.TrimSpace(in.RefreshToken),
				Expiry:       exp.Format(time.RFC3339Nano),
				ExpiresIn:    in.ExpiresIn,
			},
			// Omit raw JWT IDToken so Windows Credential Manager blob stays ~550 bytes (well under 2560-byte Win32 CredWriteW limit)
			AuthMethod:   "consumer",
			IDTokenEmail: email,
		},
	}

	disc := discoveredEnvelopeJSON{
		Email:     email,
		ScannedAt: nowUnix,
		Added:     true,
	}

	for _, dir := range m.storeDirs {
		accPath := filepath.Join(dir, fname)
		if err := writeJSONAtomic(accPath, env); err != nil {
			return fmt.Errorf("lỗi ghi tệp tài khoản %s: %w", accPath, err)
		}
		m.invalidateCredCacheLocked(accPath)
		discPath := filepath.Join(dir, "discovered_accounts", fname)
		if err := writeJSONAtomic(discPath, disc); err != nil {
			return fmt.Errorf("lỗi cập nhật discovered_accounts %s: %w", discPath, err)
		}
		m.invalidateDiscCacheLocked(discPath)
	}
	return nil
}

// StoredCredential holds token fields parsed from a stored authenticated account file.
type StoredCredential struct {
	Email        string
	Tier         string
	ProjectID    string
	Status       string
	FamilyRole   string
	FamilyOwner  string
	FamilyNote   string
	SavedAt      float64
	AccessToken  string
	RefreshToken string
	Expiry       time.Time
}

func parseStoredCredentialRaw(raw []byte) (StoredCredential, bool) {
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return StoredCredential{}, false
	}
	var out StoredCredential
	out.Email, _ = generic["email"].(string)
	out.Email = strings.ToLower(strings.TrimSpace(out.Email))
	out.Tier, _ = generic["tier"].(string)
	out.ProjectID, _ = generic["project_id"].(string)
	out.Status, _ = generic["status"].(string)
	if fr, ok := generic["family_role"].(string); ok {
		out.FamilyRole = NormalizeFamilyRole(fr)
	}
	if fo, ok := generic["family_owner"].(string); ok {
		out.FamilyOwner = strings.ToLower(strings.TrimSpace(fo))
	}
	if fn, ok := generic["family_note"].(string); ok {
		out.FamilyNote = strings.TrimSpace(fn)
	}
	out.SavedAt, _ = generic["saved_at"].(float64)

	td, _ := generic["token_data"].(map[string]any)
	if td != nil {
		if at, ok := td["access_token"].(string); ok && strings.TrimSpace(at) != "" {
			out.AccessToken = strings.TrimSpace(at)
		}
		if rt, ok := td["refresh_token"].(string); ok && strings.TrimSpace(rt) != "" {
			out.RefreshToken = strings.TrimSpace(rt)
		}
		if tk, ok := td["token"].(map[string]any); ok && tk != nil {
			if at, ok2 := tk["access_token"].(string); ok2 && strings.TrimSpace(at) != "" {
				out.AccessToken = strings.TrimSpace(at)
			}
			if rt, ok2 := tk["refresh_token"].(string); ok2 && strings.TrimSpace(rt) != "" {
				out.RefreshToken = strings.TrimSpace(rt)
			}
			if expStr, ok2 := tk["expiry"].(string); ok2 && strings.TrimSpace(expStr) != "" {
				if parsed, parseErr := time.Parse(time.RFC3339Nano, strings.TrimSpace(expStr)); parseErr == nil {
					out.Expiry = parsed
				}
			}
		}
	}
	return out, out.RefreshToken != ""
}

func extractRefreshTokenFromRaw(raw []byte) (email string, tier string, status string, savedAt float64, hasRefresh bool) {
	cred, ok := parseStoredCredentialRaw(raw)
	return cred.Email, cred.Tier, cred.Status, cred.SavedAt, ok
}

func isTemporaryStoreFilename(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(low, "acc_tmp_") || strings.Contains(low, ".tmp.") || strings.HasSuffix(low, ".tmp")
}

// ListAccountCredentials returns deduplicated stored OAuth credentials across all stores.
func (m *MultiStore) ListAccountCredentials() ([]StoredCredential, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	byEmail := map[string]StoredCredential{}
	for _, dir := range m.storeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			m.pruneCacheForDirLocked(dir, map[string]bool{}, false)
			continue
		}
		seen := make(map[string]bool, len(entries))
		for _, ent := range entries {
			if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			full := filepath.Join(dir, ent.Name())
			seen[cachePathKey(full)] = true
			cred, hasRefresh, ok := m.readCachedCredLocked(full, ent)
			if !ok || cred.Email == "" || !hasRefresh {
				continue
			}
			prev, exists := byEmail[cred.Email]
			// Strictly prefer newer SavedAt first so a fresh SetAccountStatus("off") is NEVER overwritten by an older mirror record with a slightly later Expiry!
			if !exists || cred.SavedAt > prev.SavedAt || (cred.SavedAt == prev.SavedAt && cred.Expiry.After(prev.Expiry)) {
				if cred.Tier == "" && exists {
					cred.Tier = prev.Tier
				}
				if cred.ProjectID == "" && exists {
					cred.ProjectID = prev.ProjectID
				}
				if cred.FamilyRole == "" && exists {
					cred.FamilyRole = prev.FamilyRole
				}
				if cred.FamilyOwner == "" && exists {
					cred.FamilyOwner = prev.FamilyOwner
				}
				if cred.FamilyNote == "" && exists {
					cred.FamilyNote = prev.FamilyNote
				}
				byEmail[cred.Email] = cred
			}
		}
	}

	out := make([]StoredCredential, 0, len(byEmail))
	for _, c := range byEmail {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Email < out[j].Email })
	return out, nil
}

// Inspect scans all configured store directories and classifies authenticated accounts vs [Cần OAuth] drafts.
func (m *MultiStore) Inspect() (StoreOverview, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	accMap := map[string]*StoredSummary{}
	draftMap := map[string]*DraftSummary{}

	for _, dir := range m.storeDirs {
		entries, err := os.ReadDir(dir)
		if err == nil {
			seen := make(map[string]bool, len(entries))
			for _, ent := range entries {
				if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
					continue
				}
				full := filepath.Join(dir, ent.Name())
				seen[cachePathKey(full)] = true
				cred, hasRefresh, ok := m.readCachedCredLocked(full, ent)
				if !ok {
					continue
				}
				if cred.Email != "" && hasRefresh {
					cur, ok := accMap[cred.Email]
					if !ok {
						cur = &StoredSummary{
							Email:       cred.Email,
							Tier:        cred.Tier,
							Status:      cred.Status,
							FamilyRole:  cred.FamilyRole,
							FamilyOwner: cred.FamilyOwner,
							FamilyNote:  cred.FamilyNote,
							SavedAt:     cred.SavedAt,
						}
						accMap[cred.Email] = cur
					}
					if cur.Tier == "" && cred.Tier != "" {
						cur.Tier = cred.Tier
					}
					if cur.FamilyRole == "" && cred.FamilyRole != "" {
						cur.FamilyRole = cred.FamilyRole
					}
					if cur.FamilyOwner == "" && cred.FamilyOwner != "" {
						cur.FamilyOwner = cred.FamilyOwner
					}
					if cur.FamilyNote == "" && cred.FamilyNote != "" {
						cur.FamilyNote = cred.FamilyNote
					}
					if cred.SavedAt > cur.SavedAt {
						cur.SavedAt = cred.SavedAt
						if cred.Status != "" {
							cur.Status = cred.Status
						}
						if cred.Tier != "" {
							cur.Tier = cred.Tier
						}
						if cred.FamilyRole != "" {
							cur.FamilyRole = cred.FamilyRole
						}
						if cred.FamilyOwner != "" {
							cur.FamilyOwner = cred.FamilyOwner
						}
						if cred.FamilyNote != "" {
							cur.FamilyNote = cred.FamilyNote
						}
					}
					cur.StoreDirs = append(cur.StoreDirs, dir)
				}
			}
			m.pruneCacheForDirLocked(dir, seen, false)
		} else {
			m.pruneCacheForDirLocked(dir, map[string]bool{}, false)
		}

		discDir := filepath.Join(dir, "discovered_accounts")
		discEntries, err := os.ReadDir(discDir)
		if err == nil {
			seenDisc := make(map[string]bool, len(discEntries))
			for _, ent := range discEntries {
				if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
					continue
				}
				fullDisc := filepath.Join(discDir, ent.Name())
				seenDisc[cachePathKey(fullDisc)] = true
				d, ok := m.readCachedDiscoveredLocked(fullDisc, ent)
				if !ok {
					continue
				}
				em := strings.ToLower(strings.TrimSpace(d.Email))
				if em == "" {
					em = strings.TrimSuffix(ent.Name(), ".json")
				}
				if _, isAuth := accMap[em]; isAuth {
					continue
				}
				dr, ok := draftMap[em]
				if !ok {
					dr = &DraftSummary{Email: em, ScannedAt: d.ScannedAt}
					draftMap[em] = dr
				}
				dr.StoreDirs = append(dr.StoreDirs, dir)
			}
			m.pruneCacheForDirLocked(discDir, seenDisc, true)
		} else {
			m.pruneCacheForDirLocked(discDir, map[string]bool{}, true)
		}
	}

	out := StoreOverview{
		StoreDirs:    append([]string(nil), m.storeDirs...),
		Accounts:     make([]StoredSummary, 0, len(accMap)),
		UnauthDrafts: make([]DraftSummary, 0, len(draftMap)),
	}
	for _, a := range accMap {
		out.Accounts = append(out.Accounts, *a)
	}
	for _, d := range draftMap {
		out.UnauthDrafts = append(out.UnauthDrafts, *d)
	}
	sort.Slice(out.Accounts, func(i, j int) bool { return out.Accounts[i].Email < out.Accounts[j].Email })
	sort.Slice(out.UnauthDrafts, func(i, j int) bool { return out.UnauthDrafts[i].Email < out.UnauthDrafts[j].Email })
	return out, nil
}

// CleanupUnauthDrafts deletes all unauthenticated [Cần OAuth] discovered files while keeping authenticated accounts intact.
func (m *MultiStore) CleanupUnauthDrafts() (CleanupResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	authEmails := map[string]bool{}
	for _, dir := range m.storeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			raw, readErr := os.ReadFile(filepath.Join(dir, ent.Name()))
			if readErr != nil {
				continue
			}
			email, _, _, _, hasRefresh := extractRefreshTokenFromRaw(raw)
			if email != "" && hasRefresh {
				authEmails[email] = true
			}
		}
	}

	var res CleanupResult
	for _, dir := range m.storeDirs {
		// Remove leftover atomic temporary files (acc_tmp_*.json / *.tmp.*); NEVER remove root <email>.json files
		if rootEntries, err := os.ReadDir(dir); err == nil {
			for _, ent := range rootEntries {
				if ent.IsDir() {
					continue
				}
				if isTemporaryStoreFilename(ent.Name()) {
					full := filepath.Join(dir, ent.Name())
					if os.Remove(full) == nil {
						res.RemovedCount++
						res.RemovedFiles = append(res.RemovedFiles, full)
					}
				}
			}
		}

		// Remove discovered_accounts/*.json that do not correspond to an authenticated account
		discDir := filepath.Join(dir, "discovered_accounts")
		discEntries, err := os.ReadDir(discDir)
		if err != nil {
			continue
		}
		for _, ent := range discEntries {
			if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			full := filepath.Join(discDir, ent.Name())
			raw, readErr := os.ReadFile(full)
			em := strings.ToLower(strings.TrimSuffix(ent.Name(), ".json"))
			if readErr == nil {
				var d discoveredEnvelopeJSON
				if json.Unmarshal(raw, &d) == nil && strings.TrimSpace(d.Email) != "" {
					em = strings.ToLower(strings.TrimSpace(d.Email))
				}
			}
			if !authEmails[em] {
				if os.Remove(full) == nil {
					res.RemovedCount++
					res.RemovedFiles = append(res.RemovedFiles, full)
				}
			}
		}
	}
	return res, nil
}

// SyncExistingAccountsAcrossStores copies any authenticated <email>.json present in one store to all other configured stores.
func (m *MultiStore) SyncExistingAccountsAcrossStores() (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	type bestRecord struct {
		fname   string
		raw     []byte
		email   string
		status  string
		savedAt float64
	}
	bestByEmail := map[string]bestRecord{}

	for _, dir := range m.storeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			raw, readErr := os.ReadFile(filepath.Join(dir, ent.Name()))
			if readErr != nil {
				continue
			}
			email, _, status, savedAt, hasRefresh := extractRefreshTokenFromRaw(raw)
			if email != "" && hasRefresh {
				prev, exists := bestByEmail[email]
				if !exists || savedAt >= prev.savedAt {
					bestByEmail[email] = bestRecord{
						fname:   ent.Name(),
						raw:     raw,
						email:   email,
						status:  strings.ToLower(strings.TrimSpace(status)),
						savedAt: savedAt,
					}
				}
			}
		}
	}

	copied := 0
	nowUnix := float64(time.Now().UnixNano()) / 1e9
	for _, rec := range bestByEmail {
		for _, dir := range m.storeDirs {
			dst := filepath.Join(dir, rec.fname)
			needWrite := true
			if existing, err := os.ReadFile(dst); err == nil {
				_, _, exStatus, exSavedAt, hasRefresh := extractRefreshTokenFromRaw(existing)
				if hasRefresh && exSavedAt >= rec.savedAt && strings.EqualFold(strings.TrimSpace(exStatus), rec.status) {
					needWrite = false
				}
			}
			if needWrite {
				if err := os.MkdirAll(dir, 0o700); err != nil {
					return copied, err
				}
				if err := os.WriteFile(dst, rec.raw, 0o600); err != nil {
					return copied, err
				}
				m.invalidateCredCacheLocked(dst)
				discDst := filepath.Join(dir, "discovered_accounts", rec.fname)
				_ = writeJSONAtomic(discDst, discoveredEnvelopeJSON{
					Email:     rec.email,
					ScannedAt: nowUnix,
					Added:     true,
				})
				m.invalidateDiscCacheLocked(discDst)
				copied++
			}
		}
	}

	return copied, nil
}

// GetAccountCredential returns the latest stored OAuth credential for a specific email.
func (m *MultiStore) GetAccountCredential(email string) (StoredCredential, error) {
	target := strings.ToLower(strings.TrimSpace(email))
	if target == "" {
		return StoredCredential{}, errors.New("thiếu địa chỉ email tài khoản")
	}
	all, err := m.ListAccountCredentials()
	if err != nil {
		return StoredCredential{}, err
	}
	for _, c := range all {
		if strings.EqualFold(c.Email, target) {
			return c, nil
		}
	}
	return StoredCredential{}, fmt.Errorf("không tìm thấy tài khoản %s trong kho lưu trữ", target)
}

// SetAccountStatus updates an account's status ("on" or "off") across all configured stores while preserving tokens and metadata.
func (m *MultiStore) SetAccountStatus(email string, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	target := strings.ToLower(strings.TrimSpace(email))
	st := strings.ToLower(strings.TrimSpace(status))
	if st != "on" && st != "off" {
		return fmt.Errorf("trạng thái không hợp lệ: %s (chỉ chấp nhận 'on' hoặc 'off')", status)
	}
	fname, err := sanitizeEmailFilename(target)
	if err != nil {
		return err
	}
	updatedAny := false
	nowUnix := float64(time.Now().UnixNano()) / 1e9
	var templateGeneric map[string]any
	missingDirs := make([]string, 0)

	for _, dir := range m.storeDirs {
		matchedInDir := false
		// Scan all JSON files in dir so even legacy/non-canonical filenames for this email get updated
		if entries, err := os.ReadDir(dir); err == nil {
			for _, ent := range entries {
				if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
					continue
				}
				p := filepath.Join(dir, ent.Name())
				raw, readErr := os.ReadFile(p)
				if readErr != nil {
					continue
				}
				var generic map[string]any
				if json.Unmarshal(raw, &generic) != nil {
					continue
				}
				emField, _ := generic["email"].(string)
				if !strings.EqualFold(strings.TrimSpace(emField), target) && !strings.EqualFold(ent.Name(), fname) {
					continue
				}
				generic["status"] = st
				generic["saved_at"] = nowUnix
				if err := writeJSONAtomic(p, generic); err != nil {
					return err
				}
				m.invalidateCredCacheLocked(p)
				if templateGeneric == nil {
					templateGeneric = generic
				}
				matchedInDir = true
				updatedAny = true
			}
		}
		if !matchedInDir {
			missingDirs = append(missingDirs, dir)
		}
	}
	if !updatedAny {
		return fmt.Errorf("không tìm thấy tệp tài khoản %s để đổi trạng thái", target)
	}
	// Ensure mirrors that lacked the file also receive the updated status record immediately
	if templateGeneric != nil {
		for _, dir := range missingDirs {
			dst := filepath.Join(dir, fname)
			_ = writeJSONAtomic(dst, templateGeneric)
			m.invalidateCredCacheLocked(dst)
		}
	}
	return nil
}

// UpdateAccountTierAndProject atomically syncs an account's live subscription tier (e.g. "PRO" -> "FREE" downgrade
// or "FREE" -> "PRO"/"ULTRA" upgrade) and Cloud Code project_id across all stores ONLY when changed, while
// strictly preserving the account's existing status ("on" / "off") and OAuth tokens.
func (m *MultiStore) UpdateAccountTierAndProject(email string, tier string, projectID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	target := strings.ToLower(strings.TrimSpace(email))
	normTier := strings.ToUpper(strings.TrimSpace(tier))
	normProj := strings.TrimSpace(projectID)
	if target == "" || (normTier == "" && normProj == "") {
		return nil
	}
	fname, err := sanitizeEmailFilename(target)
	if err != nil {
		return err
	}
	nowUnix := float64(time.Now().UnixNano()) / 1e9

	for _, dir := range m.storeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			p := filepath.Join(dir, ent.Name())
			raw, readErr := os.ReadFile(p)
			if readErr != nil {
				continue
			}
			var generic map[string]any
			if json.Unmarshal(raw, &generic) != nil {
				continue
			}
			emField, _ := generic["email"].(string)
			if !strings.EqualFold(strings.TrimSpace(emField), target) && !strings.EqualFold(ent.Name(), fname) {
				continue
			}

			curTier, _ := generic["tier"].(string)
			curProj, _ := generic["project_id"].(string)
			changed := false
			if normTier != "" && !strings.EqualFold(strings.TrimSpace(curTier), normTier) {
				generic["tier"] = normTier
				changed = true
			}
			if normProj != "" && strings.TrimSpace(curProj) != normProj {
				generic["project_id"] = normProj
				changed = true
			}
			if !changed {
				continue
			}
			generic["saved_at"] = nowUnix
			if err := writeJSONAtomic(p, generic); err != nil {
				return err
			}
			m.invalidateCredCacheLocked(p)
		}
	}
	return nil
}

// SetAccountFamilyInfo updates family_role ("owner" | "member" | "individual" | ""), family_owner, and family_note
// across all configured stores while preserving tokens, tier, and status. When overwrite is false, existing
// non-empty family_role records are never overwritten.
func (m *MultiStore) SetAccountFamilyInfo(email string, role string, owner string, note string, overwrite bool) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	target := strings.ToLower(strings.TrimSpace(email))
	if target == "" {
		return false, errors.New("thiếu địa chỉ email tài khoản")
	}
	normRole := NormalizeFamilyRole(role)
	if strings.TrimSpace(role) != "" && normRole == "" {
		return false, fmt.Errorf("vai trò Family không hợp lệ: %s", role)
	}
	normOwner := strings.ToLower(strings.TrimSpace(owner))
	normNote := strings.TrimSpace(note)
	if normRole != "member" && normOwner == target {
		normOwner = ""
	}

	fname, err := sanitizeEmailFilename(target)
	if err != nil {
		return false, err
	}
	nowUnix := float64(time.Now().UnixNano()) / 1e9
	foundAny := false
	changedAny := false

	for _, dir := range m.storeDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.IsDir() || isTemporaryStoreFilename(ent.Name()) || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
				continue
			}
			p := filepath.Join(dir, ent.Name())
			raw, readErr := os.ReadFile(p)
			if readErr != nil {
				continue
			}
			var generic map[string]any
			if json.Unmarshal(raw, &generic) != nil {
				continue
			}
			emField, _ := generic["email"].(string)
			if !strings.EqualFold(strings.TrimSpace(emField), target) && !strings.EqualFold(ent.Name(), fname) {
				continue
			}
			foundAny = true
			curRoleRaw, _ := generic["family_role"].(string)
			curRole := NormalizeFamilyRole(curRoleRaw)
			curOwner, _ := generic["family_owner"].(string)
			curNote, _ := generic["family_note"].(string)

			if !overwrite && curRole != "" {
				continue
			}
			if curRole == normRole && strings.EqualFold(strings.TrimSpace(curOwner), normOwner) && strings.TrimSpace(curNote) == normNote {
				continue
			}

			if normRole == "" {
				delete(generic, "family_role")
			} else {
				generic["family_role"] = normRole
			}
			if normOwner == "" {
				delete(generic, "family_owner")
			} else {
				generic["family_owner"] = normOwner
			}
			if normNote == "" {
				delete(generic, "family_note")
			} else {
				generic["family_note"] = normNote
			}
			generic["saved_at"] = nowUnix
			if err := writeJSONAtomic(p, generic); err != nil {
				return changedAny, err
			}
			m.invalidateCredCacheLocked(p)
			changedAny = true
		}
	}
	if !foundAny {
		return false, fmt.Errorf("không tìm thấy tài khoản %s trong kho lưu trữ", target)
	}
	return changedAny, nil
}
