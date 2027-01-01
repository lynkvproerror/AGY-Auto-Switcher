package browserscan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

// BrowserSpec describes an installed Chromium-family browser and its User Data directory.
type BrowserSpec struct {
	Name              string `json:"name"`
	ExePath           string `json:"exe_path"`
	UserDataDir       string `json:"user_data_dir"`
	IsDefaultUserData bool   `json:"is_default_user_data"`
}

// ProfileCandidate represents an unconnected Google account discovered in a local browser profile.
type ProfileCandidate struct {
	Email        string    `json:"email"`
	BrowserName  string    `json:"browser_name"`
	ProfileDir   string    `json:"profile_dir"`
	ProfileName  string    `json:"profile_name"`
	IsPrimary    bool      `json:"is_primary"`
	SignalLevel  string    `json:"signal_level"`  // "high", "medium", "low"
	SignalReason string    `json:"signal_reason"` // human-readable summary
	Verdict      string    `json:"verdict"`       // "", "probing", "added_pro", "auto_imported_pro", "skipped_free", "skipped_forbidden"
	DetectedTier string    `json:"detected_tier,omitempty"`
	Note         string    `json:"note,omitempty"`
	CheckedAt    time.Time `json:"checked_at,omitempty"`
}

// ScanSummary contains the latest profile scan snapshot and aggregate statistics.
type ScanSummary struct {
	Scanning          bool               `json:"scanning"`
	LastScannedAt     time.Time          `json:"last_scanned_at,omitempty"`
	BrowsersFound     int                `json:"browsers_found"`
	ProfilesScanned   int                `json:"profiles_scanned"`
	TotalEmailsFound  int                `json:"total_emails_found"`
	AlreadyConnected  int                `json:"already_connected"`
	AutoImportedCount int                `json:"auto_imported_count"`
	HighSignalCount   int                `json:"high_signal_count"`
	MediumSignalCount int                `json:"medium_signal_count"`
	Candidates        []ProfileCandidate `json:"candidates"`
}

type cachedVerdict struct {
	Verdict      string    `json:"verdict"`
	DetectedTier string    `json:"detected_tier,omitempty"`
	Note         string    `json:"note,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
}

// ScanOptions customizes local browser profile scanning and auxiliary token auto-import.
type ScanOptions struct {
	// IncludeAllTiers bypasses the active rotation tier filter so FREE / disabled-tier / VerifyRequired profiles are onboarded into the vault.
	IncludeAllTiers bool `json:"include_all_tiers"`
}

// ProbeOptions customizes interactive browser OAuth probing and account persistence.
type ProbeOptions struct {
	// IncludeAllTiers saves any Cloud Code eligible or VerifyRequired account regardless of which rotation tiers are currently enabled.
	IncludeAllTiers bool `json:"include_all_tiers"`
}

// DefaultAuxTokenDirs returns standard local auxiliary refresh-token directories plus any repo-relative backup vault.
func DefaultAuxTokenDirs(repoRoot string) []string {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".antigravity_tools", "accounts"),
			filepath.Join(home, ".cockpit_tools", "accounts"),
			filepath.Join(home, ".cockpit_tools", "gemini_accounts"),
		)
	}
	if strings.TrimSpace(repoRoot) != "" {
		dirs = append(dirs, filepath.Join(repoRoot, "release_pkg", "accounts_store", "antigravity"))
	}
	return dirs
}

// ScannerConfig configures the local browser profile discovery and tier-filtered OAuth verifier.
type ScannerConfig struct {
	Store                 *vault.MultiStore
	Flow                  *oauthflow.Manager
	Quotas                *switcher.QuotaStore
	Config                *switcher.ConfigStore
	CachePath             string
	AuxDirs               []string
	CustomBrowsers        []BrowserSpec
	AllowHostDevToolsPort bool
	IncludeWorkspace      bool
	Refresher             switcher.TokenRefresher
	OpenProfileURL        func(spec BrowserSpec, profileDir string, targetURL string) error
}

// IsPersonalGmail returns true if email belongs to consumer @gmail.com or @googlemail.com.
func IsPersonalGmail(email string) bool {
	em := strings.ToLower(strings.TrimSpace(email))
	return strings.HasSuffix(em, "@gmail.com") || strings.HasSuffix(em, "@googlemail.com")
}

func (sc *Scanner) isTierAllowed(tier string) bool {
	t := strings.ToUpper(strings.TrimSpace(tier))
	if sc == nil || sc.cfg.Config == nil {
		return t == "PRO" || t == "ULTRA"
	}
	if t == "" {
		t = "FREE"
	}
	return sc.cfg.Config.Get().IsTierEnabled(t)
}

func (sc *Scanner) isCandidateCurrentlySkipped(verdict string, detectedTier string) bool {
	switch verdict {
	case "skipped_forbidden":
		return true
	case "skipped_free":
		t := strings.TrimSpace(detectedTier)
		if t == "" {
			t = "FREE"
		}
		return !sc.isTierAllowed(t)
	case "skipped_tier":
		return !sc.isTierAllowed(detectedTier)
	default:
		return false
	}
}

func (sc *Scanner) candidateRankWeight(c ProfileCandidate) int {
	if sc.isCandidateCurrentlySkipped(c.Verdict, c.DetectedTier) {
		return 10
	}
	switch c.SignalLevel {
	case "high":
		return 1
	case "medium":
		return 2
	default:
		return 3
	}
}

// Scanner coordinates local browser profile scanning and tier-gated account onboarding.
type Scanner struct {
	cfg          ScannerConfig
	mu           sync.RWMutex
	famSyncMu    sync.Mutex
	cdpConn      *cdpClient
	lastFamSync  FamilySyncSummary
	customOpener bool
	verdicts     map[string]cachedVerdict
	probing      map[string]time.Time
	lastSnap     ScanSummary
	specByEm     map[string]BrowserSpec
	profByEm     map[string]string
}

// NewScanner initializes a Scanner and loads any persisted check verdicts from disk.
func NewScanner(cfg ScannerConfig) *Scanner {
	if cfg.AuxDirs == nil && !testing.Testing() {
		cfg.AuxDirs = DefaultAuxTokenDirs("")
	}
	hasCustomOpener := cfg.OpenProfileURL != nil
	if cfg.OpenProfileURL == nil {
		cfg.OpenProfileURL = defaultOpenProfileURL
	}
	sc := &Scanner{
		cfg:          cfg,
		customOpener: hasCustomOpener,
		verdicts:     make(map[string]cachedVerdict),
		probing:      make(map[string]time.Time),
		specByEm:     make(map[string]BrowserSpec),
		profByEm:     make(map[string]string),
	}
	sc.loadVerdicts()
	return sc
}

func defaultOpenProfileURL(spec BrowserSpec, profileDir string, targetURL string) error {
	if strings.TrimSpace(spec.ExePath) == "" {
		return errors.New("không tìm thấy tệp thực thi của trình duyệt " + spec.Name)
	}
	cleanURL, err := switcher.ValidateMediumIntegrityURL(targetURL)
	if err != nil {
		return err
	}
	var args []string
	if pd := strings.TrimSpace(profileDir); pd != "" {
		args = append(args, fmt.Sprintf("--profile-directory=%s", pd))
	}
	if !spec.IsDefaultUserData && strings.TrimSpace(spec.UserDataDir) != "" {
		args = append(args, fmt.Sprintf("--user-data-dir=%s", spec.UserDataDir))
	}
	args = append(args, cleanURL)
	return switcher.StartMediumIntegrityProcess(spec.ExePath, args, "")
}

func (sc *Scanner) loadVerdicts() {
	if strings.TrimSpace(sc.cfg.CachePath) == "" {
		return
	}
	raw, err := os.ReadFile(sc.cfg.CachePath)
	if err != nil {
		return
	}
	var loaded map[string]cachedVerdict
	if json.Unmarshal(raw, &loaded) == nil && loaded != nil {
		sc.mu.Lock()
		sc.verdicts = loaded
		sc.mu.Unlock()
	}
}

func (sc *Scanner) saveVerdictsLocked() {
	if strings.TrimSpace(sc.cfg.CachePath) == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(sc.cfg.CachePath), 0o755)
	raw, err := json.MarshalIndent(sc.verdicts, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(sc.cfg.CachePath, raw, 0o644)
}

func (sc *Scanner) resolvedBrowsers() []BrowserSpec {
	if sc.cfg.CustomBrowsers != nil {
		return sc.cfg.CustomBrowsers
	}
	if testing.Testing() {
		return nil
	}
	return discoverInstalledBrowsers()
}

func stripWin32ExtendedPathPrefix(p string) string {
	s := strings.TrimSpace(p)
	switch {
	case strings.HasPrefix(strings.ToUpper(s), `\\?\UNC\`):
		return `\\` + s[8:]
	case strings.HasPrefix(s, `\\?\`), strings.HasPrefix(s, `//?/`), strings.HasPrefix(s, `\??\`):
		return s[4:]
	default:
		return s
	}
}

func candidateHostLocalAppDataDirs() []string {
	var bases []string
	seen := make(map[string]bool)
	addBase := func(raw string) {
		b := strings.TrimSpace(stripWin32ExtendedPathPrefix(raw))
		if b == "" {
			return
		}
		clean := filepath.Clean(b)
		key := strings.ToLower(clean)
		if !seen[key] {
			seen[key] = true
			bases = append(bases, clean)
		}
	}

	addBase(os.Getenv("LOCALAPPDATA"))
	if up := strings.TrimSpace(os.Getenv("USERPROFILE")); up != "" {
		addBase(filepath.Join(up, "AppData", "Local"))
	}
	if cacheDir, err := os.UserCacheDir(); err == nil && cacheDir != "" {
		addBase(cacheDir)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		addBase(filepath.Join(home, "AppData", "Local"))
	}
	return bases
}

func isHostDefaultBrowserUserDataDir(userDataDir string) bool {
	cleaned := strings.TrimSpace(stripWin32ExtendedPathPrefix(userDataDir))
	if cleaned == "" {
		return false
	}
	bases := candidateHostLocalAppDataDirs()
	if len(bases) == 0 {
		return false
	}
	cleaned = filepath.Clean(cleaned)
	stInput, errInput := os.Stat(cleaned)
	evalInput := ""
	if errInput == nil {
		if resolved, rErr := filepath.EvalSymlinks(cleaned); rErr == nil && resolved != "" {
			evalInput = filepath.Clean(stripWin32ExtendedPathPrefix(resolved))
		}
	}

	defaultBrowserRels := [][]string{
		{"Google", "Chrome", "User Data"},
		{"Google", "Chrome Beta", "User Data"},
		{"Google", "Chrome Dev", "User Data"},
		{"Google", "Chrome SxS", "User Data"},
		{"Chromium", "User Data"},
		{"Microsoft", "Edge", "User Data"},
		{"Microsoft", "Edge Beta", "User Data"},
		{"Microsoft", "Edge Dev", "User Data"},
		{"Microsoft", "Edge SxS", "User Data"},
		{"BraveSoftware", "Brave-Browser", "User Data"},
		{"CocCoc", "Browser", "User Data"},
		{"Vivaldi", "User Data"},
		{"Opera Software", "Opera Stable"},
		{"Opera Software", "Opera GX Stable"},
	}

	for _, localApp := range bases {
		for _, rel := range defaultBrowserRels {
			parts := append([]string{localApp}, rel...)
			cand := filepath.Clean(filepath.Join(parts...))
			if strings.EqualFold(cleaned, cand) {
				return true
			}
			if evalInput != "" && strings.EqualFold(evalInput, cand) {
				return true
			}
			if errInput == nil {
				if stCand, errCand := os.Stat(cand); errCand == nil {
					if os.SameFile(stInput, stCand) {
						return true
					}
					if evalInput != "" {
						if resolvedCand, rErr := filepath.EvalSymlinks(cand); rErr == nil && resolvedCand != "" {
							if strings.EqualFold(evalInput, filepath.Clean(stripWin32ExtendedPathPrefix(resolvedCand))) {
								return true
							}
						}
					}
				}
			}
		}
	}
	return false
}

func discoverInstalledBrowsers() []BrowserSpec {
	localApp := os.Getenv("LOCALAPPDATA")
	prog := os.Getenv("ProgramFiles")
	prog86 := os.Getenv("ProgramFiles(x86)")

	firstExe := func(paths ...string) string {
		for _, p := range paths {
			if p != "" {
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					return p
				}
			}
		}
		return ""
	}

	defs := []struct {
		name     string
		userData string
		exes     []string
	}{
		{
			name:     "Google Chrome",
			userData: filepath.Join(localApp, "Google", "Chrome", "User Data"),
			exes: []string{
				filepath.Join(prog, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(prog86, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(localApp, "Google", "Chrome", "Application", "chrome.exe"),
			},
		},
		{
			name:     "Microsoft Edge",
			userData: filepath.Join(localApp, "Microsoft", "Edge", "User Data"),
			exes: []string{
				filepath.Join(prog86, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(prog, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(localApp, "Microsoft", "Edge", "Application", "msedge.exe"),
			},
		},
		{
			name:     "Brave",
			userData: filepath.Join(localApp, "BraveSoftware", "Brave-Browser", "User Data"),
			exes: []string{
				filepath.Join(prog, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
				filepath.Join(localApp, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			},
		},
		{
			name:     "Cốc Cốc",
			userData: filepath.Join(localApp, "CocCoc", "Browser", "User Data"),
			exes: []string{
				filepath.Join(prog, "CocCoc", "Browser", "Application", "browser.exe"),
				filepath.Join(localApp, "CocCoc", "Browser", "Application", "browser.exe"),
			},
		},
	}

	var out []BrowserSpec
	for _, d := range defs {
		if st, err := os.Stat(d.userData); err == nil && st.IsDir() {
			out = append(out, BrowserSpec{
				Name:              d.name,
				ExePath:           firstExe(d.exes...),
				UserDataDir:       d.userData,
				IsDefaultUserData: true,
			})
		}
	}
	return out
}

type rawFoundAccount struct {
	email       string
	spec        BrowserSpec
	profileDir  string
	profileName string
	isPrimary   bool
}

func inspectHistorySignals(historyPath string) (string, string) {
	f, err := os.Open(historyPath)
	if err != nil {
		return "low", "Chưa có dữ liệu gói thuê bao"
	}
	defer f.Close()

	const maxBytes = 64 * 1024 * 1024
	buf, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil || len(buf) == 0 {
		return "low", "Chưa có dữ liệu gói thuê bao"
	}

	if bytes.Contains(buf, []byte("antigravity.google/auth-success")) {
		return "high", "Đã từng xác thực Antigravity trên Profile này"
	}
	if bytes.Contains(buf, []byte("one.google.com/welcome")) &&
		(bytes.Contains(buf, []byte("utm_source=gemini")) || bytes.Contains(buf, []byte("g1_landing_page=75"))) {
		return "high", "Có dấu hiệu đăng ký gói Google One AI / Gemini"
	}
	if bytes.Contains(buf, []byte("one.google.com/ai")) && bytes.Contains(buf, []byte("labs.google/flow")) {
		return "high", "Sử dụng Google One AI & Google Flow"
	}
	if bytes.Contains(buf, []byte("Manage your Google One membership")) ||
		bytes.Contains(buf, []byte("one.google.com/manage-membership")) ||
		bytes.Contains(buf, []byte("my_google_subscriptions_card")) {
		return "medium", "Đang có gói thành viên Google One (cần xác minh AI Pro)"
	}
	return "low", "Chưa thấy dấu hiệu gói Google AI Pro"
}

func (sc *Scanner) loadAuxRefreshTokens(skipEmails map[string]bool) map[string]string {
	out := make(map[string]string)
	for _, dir := range sc.cfg.AuxDirs {
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			var obj map[string]any
			if json.Unmarshal(raw, &obj) != nil {
				continue
			}
			em, _ := obj["email"].(string)
			em = strings.ToLower(strings.TrimSpace(em))
			if em == "" || skipEmails[em] || out[em] != "" {
				continue
			}
			if !sc.cfg.IncludeWorkspace && !IsPersonalGmail(em) {
				continue
			}
			rt := ""
			if tok, ok := obj["token"].(map[string]any); ok {
				rt, _ = tok["refresh_token"].(string)
			}
			if rt == "" {
				if tokData, ok := obj["token_data"].(map[string]any); ok {
					rt, _ = tokData["refresh_token"].(string)
					if rt == "" {
						if innerTok, okInner := tokData["token"].(map[string]any); okInner {
							rt, _ = innerTok["refresh_token"].(string)
						}
					}
				}
			}
			if rt == "" {
				rt, _ = obj["refresh_token"].(string)
			}
			if strings.TrimSpace(rt) != "" {
				out[em] = strings.TrimSpace(rt)
			}
		}
	}
	return out
}

// Status returns the current scan snapshot with live probing states and dynamic per-tier filtering overlaid.
func (sc *Scanner) Status() ScanSummary {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	cp := sc.lastSnap
	if len(sc.lastSnap.Candidates) > 0 {
		cp.Candidates = make([]ProfileCandidate, len(sc.lastSnap.Candidates))
		copy(cp.Candidates, sc.lastSnap.Candidates)
		highCnt := 0
		medCnt := 0
		for i := range cp.Candidates {
			em := cp.Candidates[i].Email
			if v, ok := sc.verdicts[em]; ok {
				cp.Candidates[i].Verdict = v.Verdict
				cp.Candidates[i].DetectedTier = v.DetectedTier
				cp.Candidates[i].Note = v.Note
				cp.Candidates[i].CheckedAt = v.CheckedAt
			}
			if t0, active := sc.probing[em]; active && time.Since(t0) < 10*time.Minute {
				if cp.Candidates[i].Verdict != "added_pro" && cp.Candidates[i].Verdict != "auto_imported_pro" {
					cp.Candidates[i].Verdict = "probing"
				}
			}
			c := cp.Candidates[i]
			if c.Verdict != "added_pro" && c.Verdict != "auto_imported_pro" && !sc.isCandidateCurrentlySkipped(c.Verdict, c.DetectedTier) {
				switch c.SignalLevel {
				case "high":
					highCnt++
				case "medium":
					medCnt++
				}
			}
		}
		sort.Slice(cp.Candidates, func(i, j int) bool {
			wi, wj := sc.candidateRankWeight(cp.Candidates[i]), sc.candidateRankWeight(cp.Candidates[j])
			if wi != wj {
				return wi < wj
			}
			return cp.Candidates[i].Email < cp.Candidates[j].Email
		})
		cp.HighSignalCount = highCnt
		cp.MediumSignalCount = medCnt
	}
	return cp
}

// Scan inspects all browser profiles, checks uncached auxiliary refresh tokens, and ranks unconnected accounts.
func (sc *Scanner) Scan(ctx context.Context) (ScanSummary, error) {
	return sc.ScanWithOptions(ctx, ScanOptions{})
}

// ScanWithOptions inspects all browser profiles, auto-importing eligible auxiliary refresh tokens according to opts.
func (sc *Scanner) ScanWithOptions(ctx context.Context, opts ScanOptions) (ScanSummary, error) {
	sc.mu.Lock()
	sc.lastSnap.Scanning = true
	sc.mu.Unlock()

	browsers := sc.resolvedBrowsers()

	connected := make(map[string]bool)
	if sc.cfg.Store != nil {
		if creds, err := sc.cfg.Store.ListAccountCredentials(); err == nil {
			for _, c := range creds {
				connected[strings.ToLower(strings.TrimSpace(c.Email))] = true
			}
		}
	}

	bestByEmail := make(map[string]rawFoundAccount)
	profilesScanned := 0

	recordFound := func(cand rawFoundAccount) {
		if !sc.cfg.IncludeWorkspace && !IsPersonalGmail(cand.email) {
			return
		}
		prev, exists := bestByEmail[cand.email]
		if !exists {
			bestByEmail[cand.email] = cand
			return
		}
		// Prefer primary profile over secondary multi-login session
		if cand.isPrimary && !prev.isPrimary {
			bestByEmail[cand.email] = cand
			return
		}
		if cand.isPrimary == prev.isPrimary && strings.EqualFold(cand.profileName, cand.email) && !strings.EqualFold(prev.profileName, prev.email) {
			bestByEmail[cand.email] = cand
		}
	}

	for _, b := range browsers {
		infoCache := map[string]struct {
			Name     string `json:"name"`
			UserName string `json:"user_name"`
		}{}
		if rawLS, err := os.ReadFile(filepath.Join(b.UserDataDir, "Local State")); err == nil {
			var ls struct {
				Profile struct {
					InfoCache map[string]struct {
						Name     string `json:"name"`
						UserName string `json:"user_name"`
					} `json:"info_cache"`
				} `json:"profile"`
			}
			if json.Unmarshal(rawLS, &ls) == nil && ls.Profile.InfoCache != nil {
				infoCache = ls.Profile.InfoCache
			}
		}

		profSet := make(map[string]bool)
		for pd := range infoCache {
			profSet[pd] = true
		}
		if ents, err := os.ReadDir(b.UserDataDir); err == nil {
			for _, e := range ents {
				if e.IsDir() {
					if _, pErr := os.Stat(filepath.Join(b.UserDataDir, e.Name(), "Preferences")); pErr == nil {
						profSet[e.Name()] = true
					}
				}
			}
		}

		var profDirs []string
		for pd := range profSet {
			profDirs = append(profDirs, pd)
		}
		sort.Strings(profDirs)

		for _, pd := range profDirs {
			profilesScanned++
			ic := infoCache[pd]
			pname := strings.TrimSpace(ic.Name)
			if pname == "" {
				pname = pd
			}
			primaryEm := strings.ToLower(strings.TrimSpace(ic.UserName))
			if strings.Contains(primaryEm, "@") {
				recordFound(rawFoundAccount{
					email:       primaryEm,
					spec:        b,
					profileDir:  pd,
					profileName: pname,
					isPrimary:   true,
				})
			}

			if rawPref, err := os.ReadFile(filepath.Join(b.UserDataDir, pd, "Preferences")); err == nil {
				var pref struct {
					AccountInfo []struct {
						Email string `json:"email"`
					} `json:"account_info"`
				}
				if json.Unmarshal(rawPref, &pref) == nil {
					for _, ai := range pref.AccountInfo {
						em := strings.ToLower(strings.TrimSpace(ai.Email))
						if strings.Contains(em, "@") {
							recordFound(rawFoundAccount{
								email:       em,
								spec:        b,
								profileDir:  pd,
								profileName: pname,
								isPrimary:   em == primaryEm,
							})
						}
					}
				}
			}
		}
	}

	// Check auxiliary refresh tokens in background for unconnected accounts without a cached verdict
	auxTokens := sc.loadAuxRefreshTokens(connected)
	autoImported := 0
	if sc.cfg.Quotas != nil && sc.cfg.Refresher != nil && len(auxTokens) > 0 {
		var toCheck []string
		sc.mu.RLock()
		for em := range bestByEmail {
			if connected[em] || auxTokens[em] == "" {
				continue
			}
			v, hasVerdict := sc.verdicts[em]
			recheckAllowed := opts.IncludeAllTiers || (hasVerdict && (v.Verdict == "skipped_free" || v.Verdict == "skipped_tier") && sc.isTierAllowed(v.DetectedTier))
			if !hasVerdict || recheckAllowed {
				toCheck = append(toCheck, em)
			}
		}
		sc.mu.RUnlock()

		var wg sync.WaitGroup
		sem := make(chan struct{}, 4)
		var muImp sync.Mutex
		for _, em := range toCheck {
			wg.Add(1)
			go func(email string, rt string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				qCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				defer cancel()
				refreshed, rErr := sc.cfg.Refresher(qCtx, rt)
				if rErr != nil {
					return
				}
				q, qErr := sc.cfg.Quotas.FetchAccountQuotaNoSave(qCtx, vault.StoredCredential{
					Email:        email,
					AccessToken:  refreshed.AccessToken,
					RefreshToken: rt,
					Expiry:       refreshed.Expiry,
				}, sc.cfg.Refresher)

				now := time.Now().UTC()
				isVerifyReq := errors.Is(qErr, switcher.ErrQuotaForbidden) && q.Status == "VerifyRequired"
				tierOK := opts.IncludeAllTiers || sc.isTierAllowed(q.Tier)
				canAutoImport := ((qErr == nil && !q.IsForbidden) || (opts.IncludeAllTiers && isVerifyReq)) && tierOK
				if canAutoImport {
					tierNorm := strings.ToUpper(strings.TrimSpace(q.Tier))
					if tierNorm == "" {
						tierNorm = "FREE"
						q.Tier = "FREE"
					}
					if sc.cfg.Store != nil {
						_ = sc.cfg.Store.SaveAuthenticatedAccount(vault.AccountInput{
							Email:        email,
							AccessToken:  refreshed.AccessToken,
							RefreshToken: rt,
							IDToken:      refreshed.IDToken,
							ExpiresIn:    refreshed.ExpiresIn,
							Expiry:       refreshed.Expiry,
							Tier:         tierNorm,
							ProjectID:    q.ProjectID,
						})
					}
					sc.cfg.Quotas.Set(q)
					_ = sc.cfg.Quotas.SaveToDisk()
					muImp.Lock()
					autoImported++
					connected[email] = true
					muImp.Unlock()

					note := "Đã tự động nạp từ token cục bộ có sẵn (" + tierNorm + ")"
					if isVerifyReq {
						note = "Đã tự động nạp từ token cục bộ có sẵn (" + tierNorm + " · Cần mở Verify 1 lần)"
					}
					sc.mu.Lock()
					sc.verdicts[email] = cachedVerdict{
						Verdict:      "auto_imported_pro",
						DetectedTier: tierNorm,
						Note:         note,
						CheckedAt:    now,
					}
					sc.mu.Unlock()
					return
				}

				if sc.cfg.Store == nil || !sc.cfg.Store.HasAuthenticatedAccount(email) {
					sc.cfg.Quotas.Delete(email)
				}
				sc.mu.Lock()
				if (qErr != nil || q.IsForbidden) && !isVerifyReq {
					sc.verdicts[email] = cachedVerdict{
						Verdict:      "skipped_forbidden",
						DetectedTier: "403",
						Note:         "Đã kiểm tra ngầm: Không có quyền truy cập Cloud Code (403)",
						CheckedAt:    now,
					}
				} else if !sc.isTierAllowed(q.Tier) {
					detTier := strings.ToUpper(strings.TrimSpace(q.Tier))
					if detTier == "" {
						detTier = "FREE"
					}
					vCode := "skipped_free"
					vNote := "Đã kiểm tra ngầm token cục bộ: Gói FREE"
					if sc.cfg.Config != nil {
						grp := switcher.CanonicalTierGroup(detTier)
						if grp != switcher.TierGroupFree {
							vCode = "skipped_tier"
						}
						vNote = "Đã kiểm tra ngầm token cục bộ: Gói " + grp + " đang TẮT"
					}
					sc.verdicts[email] = cachedVerdict{
						Verdict:      vCode,
						DetectedTier: detTier,
						Note:         vNote,
						CheckedAt:    now,
					}
				} else if isVerifyReq {
					// Leave verdict empty so allowed-tier accounts awaiting 1-time Google Verify remain visible for interactive OAuth onboarding.
					delete(sc.verdicts, email)
				}
				sc.mu.Unlock()
			}(em, auxTokens[em])
		}
		wg.Wait()
	}

	alreadyConnCount := 0
	highCount := 0
	medCount := 0
	var candidates []ProfileCandidate

	sc.mu.Lock()
	for em, found := range bestByEmail {
		// Always cache browser + profile mapping for BOTH connected and unconnected accounts
		// so 1-click Google Verification ("Mở Verify") can open the exact originating browser profile!
		sc.specByEm[em] = found.spec
		sc.profByEm[em] = found.profileDir
		if connected[em] {
			alreadyConnCount++
			continue
		}

		sigLevel, sigReason := inspectHistorySignals(filepath.Join(found.spec.UserDataDir, found.profileDir, "History"))
		v := sc.verdicts[em]
		if !sc.isCandidateCurrentlySkipped(v.Verdict, v.DetectedTier) {
			switch sigLevel {
			case "high":
				highCount++
			case "medium":
				medCount++
			}
		}
		candidates = append(candidates, ProfileCandidate{
			Email:        em,
			BrowserName:  found.spec.Name,
			ProfileDir:   found.profileDir,
			ProfileName:  found.profileName,
			IsPrimary:    found.isPrimary,
			SignalLevel:  sigLevel,
			SignalReason: sigReason,
			Verdict:      v.Verdict,
			DetectedTier: v.DetectedTier,
			Note:         v.Note,
			CheckedAt:    v.CheckedAt,
		})
	}
	sc.saveVerdictsLocked()

	sort.Slice(candidates, func(i, j int) bool {
		wi, wj := sc.candidateRankWeight(candidates[i]), sc.candidateRankWeight(candidates[j])
		if wi != wj {
			return wi < wj
		}
		return candidates[i].Email < candidates[j].Email
	})

	snap := ScanSummary{
		Scanning:          false,
		LastScannedAt:     time.Now().UTC(),
		BrowsersFound:     len(browsers),
		ProfilesScanned:   profilesScanned,
		TotalEmailsFound:  len(bestByEmail),
		AlreadyConnected:  alreadyConnCount,
		AutoImportedCount: autoImported,
		HighSignalCount:   highCount,
		MediumSignalCount: medCount,
		Candidates:        candidates,
	}
	sc.lastSnap = snap
	sc.mu.Unlock()

	return sc.Status(), nil
}

// ProbeEmails launches independent browser OAuth checks directly in each email's primary browser profile
// and saves accounts matching the currently enabled rotation tiers.
func (sc *Scanner) ProbeEmails(emails []string, proxyURL string) ([]string, error) {
	return sc.ProbeEmailsWithOptions(emails, proxyURL, ProbeOptions{})
}

// ProbeEmailsWithOptions launches independent browser OAuth checks directly in each email's primary browser profile.
// When opts.IncludeAllTiers is true, FREE and disabled-tier accounts (including VerifyRequired) are saved into the vault.
func (sc *Scanner) ProbeEmailsWithOptions(emails []string, proxyURL string, opts ProbeOptions) ([]string, error) {
	if sc.cfg.Flow == nil || sc.cfg.Quotas == nil {
		return nil, errors.New("bộ kiểm tra OAuth / Quota chưa được khởi tạo")
	}

	sc.mu.RLock()
	needInitialScan := len(sc.specByEm) == 0
	sc.mu.RUnlock()
	if needInitialScan {
		_, _ = sc.ScanWithOptions(context.Background(), ScanOptions{IncludeAllTiers: opts.IncludeAllTiers})
	}

	var launched []string
	var lastErr error

	for _, rawEm := range emails {
		targetEm := strings.ToLower(strings.TrimSpace(rawEm))
		if targetEm == "" {
			continue
		}
		sc.mu.RLock()
		spec, okSpec := sc.specByEm[targetEm]
		profDir := sc.profByEm[targetEm]
		sc.mu.RUnlock()
		if !okSpec || profDir == "" {
			lastErr = fmt.Errorf("không tìm thấy Profile trình duyệt cho %s", targetEm)
			continue
		}

		sess, closeFn, err := sc.cfg.Flow.StartIndependentProbeSession(proxyURL, targetEm, func(ctx context.Context, acc oauthflow.AuthorizedAccount) (oauthflow.ProbeCallbackResult, error) {
			actualEm := strings.ToLower(strings.TrimSpace(acc.Email))
			qCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
			defer cancel()

			q, qErr := sc.cfg.Quotas.FetchAccountQuotaNoSave(qCtx, vault.StoredCredential{
				Email:        actualEm,
				AccessToken:  acc.AccessToken,
				RefreshToken: acc.RefreshToken,
				Expiry:       acc.Expiry,
			}, sc.cfg.Refresher)

			now := time.Now().UTC()
			isVerifyReq := errors.Is(qErr, switcher.ErrQuotaForbidden) && q.Status == "VerifyRequired"
			isBanned403 := errors.Is(qErr, switcher.ErrQuotaForbidden) && !isVerifyReq
			if (((qErr == nil && !q.IsForbidden) || isVerifyReq) && (opts.IncludeAllTiers || sc.isTierAllowed(q.Tier))) || (opts.IncludeAllTiers && isBanned403) {
				tierNorm := strings.ToUpper(strings.TrimSpace(q.Tier))
				if tierNorm == "" {
					if isBanned403 {
						tierNorm = "PRO"
					} else {
						tierNorm = "FREE"
					}
					q.Tier = tierNorm
				}
				initSt := ""
				if isBanned403 {
					initSt = "off"
				}
				if sc.cfg.Store != nil {
					if sErr := sc.cfg.Store.SaveAuthenticatedAccount(vault.AccountInput{
						Email:        actualEm,
						AccessToken:  acc.AccessToken,
						RefreshToken: acc.RefreshToken,
						IDToken:      acc.IDToken,
						ExpiresIn:    acc.ExpiresIn,
						Expiry:       acc.Expiry,
						Tier:         tierNorm,
						ProjectID:    q.ProjectID,
						Status:       initSt,
					}); sErr != nil {
						return oauthflow.ProbeCallbackResult{}, sErr
					}
				}
				sc.cfg.Quotas.Set(q)
				_ = sc.cfg.Quotas.SaveToDisk()

				sc.mu.Lock()
				delete(sc.probing, targetEm)
				delete(sc.probing, actualEm)
				note := fmt.Sprintf("Đã nạp gói %s (Gemini %.0f%%)", tierNorm, q.WeeklyFraction*100)
				cbTitle := "✅ Phát hiện gói " + tierNorm + " — Đã tự động nạp vào Switcher!"
				cbMsg := fmt.Sprintf("%s (%s) đã được lưu và đồng bộ hạn mức thành công.", actualEm, tierNorm)
				if isBanned403 {
					note = fmt.Sprintf("Đã nạp vào Tab Bị hạn chế / Ban 403 (%s · trạng thái Tạm tắt)", tierNorm)
					cbTitle = "🚫 Đã lưu tài khoản 403 vào Tab Bị hạn chế / Ban (403)"
					cbMsg = fmt.Sprintf("%s (%s) đang bị hạn chế 403 nên đã được lưu ở trạng thái Tạm tắt trong Tab Bị hạn chế / Ban (403) để bạn theo dõi & kháng nghị.", actualEm, tierNorm)
				} else if isVerifyReq {
					note = fmt.Sprintf("Đã nạp gói %s (Cần bấm Mở Verify 1 lần trên bảng điều khiển)", tierNorm)
					cbTitle = "🔐 Đã nạp gói " + tierNorm + " — Hãy bấm \"Mở Verify\" trên bảng điều khiển để mở khóa!"
					cbMsg = fmt.Sprintf("%s (%s) đã được lưu vào kho; vui lòng bấm nút Mở Verify trên giao diện để xác minh 1 lần với Google.", actualEm, tierNorm)
				} else if q.HasClaudeQuota {
					note = fmt.Sprintf("Đã nạp gói %s (Gemini %.0f%% · Claude %.0f%%)", tierNorm, q.WeeklyFraction*100, q.ClaudeWeeklyFraction*100)
				}
				sc.verdicts[actualEm] = cachedVerdict{
					Verdict:      "added_pro",
					DetectedTier: tierNorm,
					Note:         note,
					CheckedAt:    now,
				}
				if targetEm != actualEm {
					sc.verdicts[targetEm] = sc.verdicts[actualEm]
				}
				sc.saveVerdictsLocked()
				sc.mu.Unlock()

				return oauthflow.ProbeCallbackResult{
					Saved:   true,
					Tier:    tierNorm,
					Title:   cbTitle,
					Message: cbMsg,
				}, nil
			}

			if sc.cfg.Store == nil || !sc.cfg.Store.HasAuthenticatedAccount(actualEm) {
				sc.cfg.Quotas.Delete(actualEm)
			}
			verdictCode := "skipped_free"
			tierLabel := strings.ToUpper(strings.TrimSpace(q.Tier))
			if tierLabel == "" {
				tierLabel = "FREE"
			}
			note := "Gói FREE — đã tự động bỏ qua, không nạp vào Switcher"
			cbTitle := "ℹ️ Không có gói PRO (" + tierLabel + ") — Đã tự động bỏ qua"
			if (qErr != nil || q.IsForbidden) && !isVerifyReq {
				verdictCode = "skipped_forbidden"
				tierLabel = "403"
				note = "Tài khoản không có quyền truy cập Cloud Code (403) — đã tự động bỏ qua"
				cbTitle = "ℹ️ Tài khoản bị từ chối quyền Cloud Code (403) — Đã tự động bỏ qua"
			} else if sc.cfg.Config != nil {
				grp := switcher.CanonicalTierGroup(tierLabel)
				if grp != switcher.TierGroupFree {
					verdictCode = "skipped_tier"
				}
				note = "Gói " + grp + " đang TẮT — đã tự động bỏ qua, không nạp vào Switcher"
				cbTitle = "ℹ️ Gói " + grp + " đang TẮT — Đã tự động bỏ qua"
			}

			sc.mu.Lock()
			delete(sc.probing, targetEm)
			delete(sc.probing, actualEm)
			sc.verdicts[actualEm] = cachedVerdict{
				Verdict:      verdictCode,
				DetectedTier: tierLabel,
				Note:         note,
				CheckedAt:    now,
			}
			if targetEm != actualEm {
				sc.verdicts[targetEm] = sc.verdicts[actualEm]
			}
			sc.saveVerdictsLocked()
			sc.mu.Unlock()

			return oauthflow.ProbeCallbackResult{
				Saved:   false,
				Tier:    tierLabel,
				Title:   cbTitle,
				Message: fmt.Sprintf("Tài khoản %s hiện ở trạng thái %s nên không được nạp vào danh sách luân chuyển.", actualEm, tierLabel),
			}, nil
		})
		if err != nil {
			lastErr = err
			continue
		}

		if openErr := sc.cfg.OpenProfileURL(spec, profDir, sess.AuthURL); openErr != nil {
			closeFn()
			lastErr = openErr
			continue
		}

		sc.mu.Lock()
		sc.probing[targetEm] = time.Now()
		sc.mu.Unlock()
		launched = append(launched, targetEm)
	}

	if len(launched) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return launched, nil
}

// CandidateEmailsBySignal returns unconnected candidate emails matching the requested signal levels
// whose subscription tier has not been excluded as forbidden or currently disabled.
func (sc *Scanner) CandidateEmailsBySignal(includeMedium bool) []string {
	snap := sc.Status()
	var out []string
	for _, c := range snap.Candidates {
		if c.Verdict == "added_pro" || c.Verdict == "auto_imported_pro" || c.Verdict == "probing" || sc.isCandidateCurrentlySkipped(c.Verdict, c.DetectedTier) {
			continue
		}
		if c.SignalLevel == "high" || (includeMedium && c.SignalLevel == "medium") {
			out = append(out, c.Email)
		}
	}
	return out
}

// AllUnconnectedCandidateEmails returns all unconnected browser profile candidate emails (including low-signal and FREE/disabled-tier profiles),
// excluding only profiles currently in flight or already onboarded.
func (sc *Scanner) AllUnconnectedCandidateEmails() []string {
	snap := sc.Status()
	var out []string
	for _, c := range snap.Candidates {
		if c.Verdict == "added_pro" || c.Verdict == "auto_imported_pro" || c.Verdict == "probing" {
			continue
		}
		if sc.cfg.Store != nil && sc.cfg.Store.HasAuthenticatedAccount(c.Email) {
			continue
		}
		out = append(out, c.Email)
	}
	return out
}

// OpenURLForEmail opens targetURL directly inside the local Chromium browser profile signed into email
// (supporting both connected vault accounts and unconnected candidates without heavy SQLite History scans).
func (sc *Scanner) OpenURLForEmail(_ context.Context, email string, targetURL string) (browserName string, profileDir string, matched bool, err error) {
	target := strings.ToLower(strings.TrimSpace(email))
	if target == "" || strings.TrimSpace(targetURL) == "" {
		return "", "", false, errors.New("thiếu email hoặc URL cần mở")
	}

	sc.mu.RLock()
	spec, hasSpec := sc.specByEm[target]
	prof := sc.profByEm[target]
	sc.mu.RUnlock()

	if !hasSpec || prof == "" {
		if found, ok := sc.findFastProfileForEmail(target); ok {
			spec = found.spec
			prof = found.profileDir
			hasSpec = true
			sc.mu.Lock()
			sc.specByEm[target] = spec
			sc.profByEm[target] = prof
			sc.mu.Unlock()
		}
	}

	if !hasSpec || prof == "" {
		return "", "", false, nil
	}
	if openErr := sc.cfg.OpenProfileURL(spec, prof, targetURL); openErr != nil {
		return spec.Name, prof, true, openErr
	}
	return spec.Name, prof, true, nil
}

func (sc *Scanner) findFastProfileForEmail(targetEmail string) (rawFoundAccount, bool) {
	browsers := sc.resolvedBrowsers()
	var best rawFoundAccount
	foundAny := false

	consider := func(cand rawFoundAccount) {
		if !strings.EqualFold(cand.email, targetEmail) {
			return
		}
		if !foundAny || (cand.isPrimary && !best.isPrimary) {
			best = cand
			foundAny = true
		}
	}

	for _, b := range browsers {
		infoCache := map[string]struct {
			Name     string `json:"name"`
			UserName string `json:"user_name"`
		}{}
		if rawLS, err := os.ReadFile(filepath.Join(b.UserDataDir, "Local State")); err == nil {
			var ls struct {
				Profile struct {
					InfoCache map[string]struct {
						Name     string `json:"name"`
						UserName string `json:"user_name"`
					} `json:"info_cache"`
				} `json:"profile"`
			}
			if json.Unmarshal(rawLS, &ls) == nil && ls.Profile.InfoCache != nil {
				infoCache = ls.Profile.InfoCache
			}
		}

		profSet := make(map[string]bool)
		for pd := range infoCache {
			profSet[pd] = true
		}
		if ents, err := os.ReadDir(b.UserDataDir); err == nil {
			for _, e := range ents {
				if e.IsDir() {
					if _, pErr := os.Stat(filepath.Join(b.UserDataDir, e.Name(), "Preferences")); pErr == nil {
						profSet[e.Name()] = true
					}
				}
			}
		}

		for pd := range profSet {
			ic := infoCache[pd]
			primaryEm := strings.ToLower(strings.TrimSpace(ic.UserName))
			if strings.EqualFold(primaryEm, targetEmail) {
				consider(rawFoundAccount{email: primaryEm, spec: b, profileDir: pd, profileName: ic.Name, isPrimary: true})
				if best.isPrimary {
					return best, true
				}
			}
			if rawPref, err := os.ReadFile(filepath.Join(b.UserDataDir, pd, "Preferences")); err == nil {
				var pref struct {
					AccountInfo []struct {
						Email string `json:"email"`
					} `json:"account_info"`
				}
				if json.Unmarshal(rawPref, &pref) == nil {
					for _, ai := range pref.AccountInfo {
						em := strings.ToLower(strings.TrimSpace(ai.Email))
						if strings.EqualFold(em, targetEmail) {
							consider(rawFoundAccount{email: em, spec: b, profileDir: pd, profileName: ic.Name, isPrimary: em == primaryEm})
						}
					}
				}
			}
		}
	}
	return best, foundAny
}
