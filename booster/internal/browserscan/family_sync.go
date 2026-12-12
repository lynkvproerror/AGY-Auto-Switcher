package browserscan

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

var (
	reEmailInPage      = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@(?:gmail\.com|googlemail\.com|[a-z0-9.\-]+\.[a-z]{2,10})`)
	reWizMember        = regexp.MustCompile(`(?i)"([a-z0-9._%+\-]+@(?:gmail\.com|googlemail\.com|[a-z0-9.\-]+\.[a-z]{2,10}))"\s*\]\s*,\s*([0-9]+)`)
	reSignedInLabel    = regexp.MustCompile(`(?i)(?:Tài khoản Google|Google Account)[^"<>]{0,80}\(([a-z0-9._%+\-]+@(?:gmail\.com|googlemail\.com|[a-z0-9.\-]+\.[a-z]{2,10}))\)`)
	reUnicodeHexPrefix = regexp.MustCompile(`(?i)^(?:\\?u00[0-9a-f]{2}|%3d|%22)+`)
	reGaiaMemberAnchor = regexp.MustCompile(`(?is)/?family/member/g/([0-9]{15,25})["'?][^>]*>(.*?)</a>`)
	reGaiaMemberHref   = regexp.MustCompile(`(?i)/?family/member/g/([0-9]{15,25})`)
)

// FamilyPageResult captures the parsed live Google Family state for a specific signed-in account.
type FamilyPageResult struct {
	SelfEmail       string   `json:"self_email"`
	Role            string   `json:"role"` // "owner", "member", "individual", or ""
	OwnerEmail      string   `json:"owner_email,omitempty"`
	MemberEmails    []string `json:"member_emails,omitempty"`
	MemberGaiaIDs   []string `json:"member_gaia_ids,omitempty"`
	TotalMembers    int      `json:"total_members,omitempty"`
	Unauthenticated bool     `json:"unauthenticated,omitempty"`
}

// FamilySyncSummary reports the status of the latest live Chromium CDP Family role sync.
type FamilySyncSummary struct {
	Running         bool      `json:"running"`
	Available       bool      `json:"available"`
	ProfilesChecked int       `json:"profiles_checked"`
	AccountsUpdated int       `json:"accounts_updated"`
	LastSyncedAt    time.Time `json:"last_synced_at,omitempty"`
	Note            string    `json:"note,omitempty"`
}

var vietRuneFold = strings.NewReplacer(
	"à", "a", "á", "a", "ả", "a", "ã", "a", "ạ", "a",
	"ă", "a", "ằ", "a", "ắ", "a", "ẳ", "a", "ẵ", "a", "ặ", "a",
	"â", "a", "ầ", "a", "ấ", "a", "ẩ", "a", "ẫ", "a", "ậ", "a",
	"è", "e", "é", "e", "ẻ", "e", "ẽ", "e", "ẹ", "e",
	"ê", "e", "ề", "e", "ế", "e", "ể", "e", "ễ", "e", "ệ", "e",
	"ì", "i", "í", "i", "ỉ", "i", "ĩ", "i", "ị", "i",
	"ò", "o", "ó", "o", "ỏ", "o", "õ", "o", "ọ", "o",
	"ô", "o", "ồ", "o", "ố", "o", "ổ", "o", "ỗ", "o", "ộ", "o",
	"ơ", "o", "ờ", "o", "ớ", "o", "ở", "o", "ỡ", "o", "ợ", "o",
	"ù", "u", "ú", "u", "ủ", "u", "ũ", "u", "ụ", "u",
	"ư", "u", "ừ", "u", "ứ", "u", "ử", "u", "ữ", "u", "ự", "u",
	"ỳ", "y", "ý", "y", "ỷ", "y", "ỹ", "y", "ỵ", "y",
	"đ", "d",
)

func foldVietnameseASCII(s string) string {
	low := vietRuneFold.Replace(strings.ToLower(s))
	var b strings.Builder
	b.Grow(len(low))
	for _, r := range low {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func cleanCandidateEmail(em string) string {
	e := strings.ToLower(strings.TrimSpace(em))
	e = reUnicodeHexPrefix.ReplaceAllString(e, "")
	return strings.Trim(e, ". \t\r\n\"'<>=")
}

func isLikelyRealAccountEmail(em string) bool {
	e := cleanCandidateEmail(em)
	if e == "" || !strings.Contains(e, "@") {
		return false
	}
	for _, badSuffix := range []string{
		".png", ".jpg", ".jpeg", ".svg", ".webp", ".js", ".css",
		"@google.com", "@gstatic.com",
		"@group.calendar.google.com", "@calendar.google.com", "@resource.calendar.google.com",
		"@noreply.google.com", "@accounts.google.com",
	} {
		if strings.HasSuffix(e, badSuffix) {
			return false
		}
	}
	if strings.HasPrefix(e, "family") && strings.Contains(e, "calendar.google.com") {
		return false
	}
	return true
}

// ParseGoogleFamilyPage classifies a Google Family page DOM/HTML snapshot into "owner", "member", "individual", or unauthenticated.
func ParseGoogleFamilyPage(selfEmail string, finalURL string, innerText string, rawHTML string) FamilyPageResult {
	return ParseGoogleFamilyPageWithGaia(selfEmail, finalURL, innerText, rawHTML, nil)
}

// ParseGoogleFamilyPageWithGaia classifies a Google Family page DOM/HTML snapshot and maps `/family/member/g/<gaia_id>` links using gaiaToEmail.
func ParseGoogleFamilyPageWithGaia(selfEmail string, finalURL string, innerText string, rawHTML string, gaiaToEmail map[string]string) FamilyPageResult {
	self := cleanCandidateEmail(selfEmail)
	if self == "" {
		if m := reSignedInLabel.FindStringSubmatch(rawHTML); len(m) >= 2 {
			self = cleanCandidateEmail(m[1])
		}
	}
	res := FamilyPageResult{SelfEmail: self}

	uLow := strings.ToLower(strings.TrimSpace(finalURL))
	if strings.Contains(uLow, "accounts.google.com/v3/signin") ||
		strings.Contains(uLow, "accounts.google.com/servicelogin") ||
		strings.Contains(uLow, "accounts.google.com/interactivelogin") {
		res.Unauthenticated = true
		return res
	}

	foldedTxt := foldVietnameseASCII(innerText)
	hasDeleteGroup := strings.Contains(foldedTxt, "xoa nhom gia dinh") ||
		strings.Contains(foldedTxt, "delete family group") ||
		strings.Contains(foldedTxt, "gui loi moi") ||
		strings.Contains(foldedTxt, "send invitations")
	hasLeaveGroup := strings.Contains(foldedTxt, "roi khoi nhom gia dinh") ||
		strings.Contains(foldedTxt, "leave family group")
	hasManagerLabel := strings.Contains(foldedTxt, "nguoi quan ly gia dinh") ||
		strings.Contains(foldedTxt, "family manager")
	hasCreatePrompt := strings.Contains(uLow, "/family/create") ||
		strings.Contains(uLow, "families.google") ||
		strings.Contains(foldedTxt, "tao nhom gia dinh") ||
		strings.Contains(foldedTxt, "create a family group") ||
		strings.Contains(foldedTxt, "bat dau su dung nhom gia dinh")

	if !hasDeleteGroup && !hasLeaveGroup && !hasManagerLabel && hasCreatePrompt {
		res.Role = "individual"
		return res
	}

	// Extract emails & manager markers from Wiz AF_initDataCallback HTML, Gaia ID anchors, and visible text
	allEmailsSet := map[string]bool{}
	var wizardOwner string

	for _, m := range reWizMember.FindAllStringSubmatch(rawHTML, -1) {
		em := cleanCandidateEmail(m[1])
		roleCode := strings.TrimSpace(m[2])
		if !isLikelyRealAccountEmail(em) {
			continue
		}
		allEmailsSet[em] = true
		if roleCode == "1" && wizardOwner == "" {
			wizardOwner = em
		}
	}

	for _, rawEm := range reEmailInPage.FindAllString(innerText+"\n"+rawHTML, -1) {
		em := cleanCandidateEmail(rawEm)
		if isLikelyRealAccountEmail(em) {
			allEmailsSet[em] = true
		}
	}

	// Parse `/family/member/g/<gaia_id>` links so members whose Gmail is hidden on family/details still resolve via gaiaToEmail!
	gaiaOrder := []string{}
	gaiaSeen := map[string]bool{}
	var gaiaOwnerEmail string
	var ownerGaiaID string

	for _, gm := range reGaiaMemberAnchor.FindAllStringSubmatch(rawHTML, -1) {
		gid := strings.TrimSpace(gm[1])
		anchorFold := foldVietnameseASCII(gm[2])
		if gid == "" {
			continue
		}
		if !gaiaSeen[gid] {
			gaiaSeen[gid] = true
			gaiaOrder = append(gaiaOrder, gid)
		}
		isMgrAnchor := strings.Contains(anchorFold, "nguoi quan ly gia dinh") || strings.Contains(anchorFold, "family manager")
		if isMgrAnchor && ownerGaiaID == "" {
			ownerGaiaID = gid
		}
		if mapped := cleanCandidateEmail(gaiaToEmail[gid]); isLikelyRealAccountEmail(mapped) {
			allEmailsSet[mapped] = true
			if isMgrAnchor && gaiaOwnerEmail == "" {
				gaiaOwnerEmail = mapped
			}
		}
	}
	for _, gm := range reGaiaMemberHref.FindAllStringSubmatch(rawHTML, -1) {
		gid := strings.TrimSpace(gm[1])
		if gid != "" && !gaiaSeen[gid] {
			gaiaSeen[gid] = true
			gaiaOrder = append(gaiaOrder, gid)
		}
		if mapped := cleanCandidateEmail(gaiaToEmail[gid]); isLikelyRealAccountEmail(mapped) {
			allEmailsSet[mapped] = true
		}
	}

	// Line-proximity scan on visible innerText to pair "Người quản lý gia đình" / "Family manager" with the preceding email
	lines := strings.Split(innerText, "\n")
	textOwner := ""
	for idx, line := range lines {
		ll := foldVietnameseASCII(strings.TrimSpace(line))
		if strings.Contains(ll, "nguoi quan ly gia dinh") || strings.Contains(ll, "family manager") {
			for back := idx; back >= 0 && back >= idx-3; back-- {
				if found := reEmailInPage.FindString(lines[back]); found != "" {
					em := cleanCandidateEmail(found)
					if isLikelyRealAccountEmail(em) {
						textOwner = em
						break
					}
				}
			}
			if textOwner == "" && idx >= 1 {
				prevLine := foldVietnameseASCII(lines[idx-1])
				if strings.Contains(prevLine, "(ban)") || strings.Contains(prevLine, "(you)") {
					textOwner = self
				}
			}
			break
		}
	}

	ownerEm := wizardOwner
	if ownerEm == "" {
		ownerEm = gaiaOwnerEmail
	}
	if ownerEm == "" {
		ownerEm = textOwner
	}

	switch {
	case hasLeaveGroup:
		res.Role = "member"
		if ownerEm != "" && ownerEm != self {
			res.OwnerEmail = ownerEm
		}
	case hasDeleteGroup || (ownerEm != "" && ownerEm == self):
		res.Role = "owner"
		res.OwnerEmail = self
	case ownerEm != "" && ownerEm != self:
		res.Role = "member"
		res.OwnerEmail = ownerEm
	case hasManagerLabel:
		res.Role = "owner"
		res.OwnerEmail = self
	default:
		if strings.Contains(uLow, "/family") {
			res.Role = "individual"
		}
		return res
	}

	var members []string
	for em := range allEmailsSet {
		if em == res.OwnerEmail || (res.Role == "owner" && em == self) {
			continue
		}
		members = append(members, em)
	}
	sort.Strings(members)
	res.MemberEmails = members

	var memGaias []string
	for _, gid := range gaiaOrder {
		if gid == ownerGaiaID {
			continue
		}
		if mapped := cleanCandidateEmail(gaiaToEmail[gid]); mapped != "" && (mapped == res.OwnerEmail || (res.Role == "owner" && mapped == self)) {
			continue
		}
		memGaias = append(memGaias, gid)
	}
	res.MemberGaiaIDs = memGaias

	nonOwnerCount := len(members)
	if len(memGaias) > nonOwnerCount {
		nonOwnerCount = len(memGaias)
	}
	res.TotalMembers = 1 + nonOwnerCount
	return res
}

// ApplyFamilySyncResults writes live Family classifications to MultiStore, propagates member roles across
// the store, and automatically clears stale member tags for ex-members no longer in an owner's live roster.
func ApplyFamilySyncResults(store *vault.MultiStore, results []FamilyPageResult) int {
	if store == nil || len(results) == 0 {
		return 0
	}
	creds, err := store.ListAccountCredentials()
	if err != nil {
		return 0
	}
	credByEmail := make(map[string]vault.StoredCredential, len(creds))
	for _, c := range creds {
		credByEmail[strings.ToLower(strings.TrimSpace(c.Email))] = c
	}

	updated := 0
	for _, r := range results {
		if r.Unauthenticated || r.Role == "" || r.SelfEmail == "" {
			continue
		}
		switch r.Role {
		case "individual":
			if _, ok := credByEmail[r.SelfEmail]; ok {
				if chg, sErr := store.SetAccountFamilyInfo(r.SelfEmail, "individual", "", "Chính chủ độc lập", true); sErr == nil && chg {
					updated++
				}
			}
		case "member":
			if _, ok := credByEmail[r.SelfEmail]; ok {
				note := "Thành viên nhóm Family"
				if r.OwnerEmail != "" {
					note = "Nhận share từ Chủ Fam: " + r.OwnerEmail
				}
				if chg, sErr := store.SetAccountFamilyInfo(r.SelfEmail, "member", r.OwnerEmail, note, true); sErr == nil && chg {
					updated++
				}
			}
			if r.OwnerEmail != "" {
				if _, okOwner := credByEmail[r.OwnerEmail]; okOwner {
					ownerNote := "Chủ Fam Google AI Pro"
					if len(r.MemberEmails) > 0 {
						ownerNote = fmt.Sprintf("Chủ Fam (%d/6 · share: %s)", 1+len(r.MemberEmails), strings.Join(r.MemberEmails, ", "))
					}
					if chg, sErr := store.SetAccountFamilyInfo(r.OwnerEmail, "owner", "", ownerNote, true); sErr == nil && chg {
						updated++
					}
				}
				for _, sib := range r.MemberEmails {
					sibEm := strings.ToLower(strings.TrimSpace(sib))
					if sibEm == "" || sibEm == r.SelfEmail || sibEm == r.OwnerEmail {
						continue
					}
					if _, okSib := credByEmail[sibEm]; okSib {
						if chg, sErr := store.SetAccountFamilyInfo(sibEm, "member", r.OwnerEmail, "Nhận share từ Chủ Fam: "+r.OwnerEmail, true); sErr == nil && chg {
							updated++
						}
					}
				}
			}
		case "owner":
			ownerEm := r.SelfEmail
			activeMemSet := make(map[string]bool, len(r.MemberEmails))
			for _, m := range r.MemberEmails {
				em := cleanCandidateEmail(m)
				if isLikelyRealAccountEmail(em) && em != ownerEm {
					activeMemSet[em] = true
				}
			}

			var cleanMemList []string
			for m := range activeMemSet {
				cleanMemList = append(cleanMemList, m)
			}
			sort.Strings(cleanMemList)

			totalCount := r.TotalMembers
			if totalCount < 1+len(cleanMemList) {
				totalCount = 1 + len(cleanMemList)
			}
			ownerNote := fmt.Sprintf("Chủ Fam (%d/6 thành viên)", totalCount)
			if len(cleanMemList) > 0 {
				ownerNote = fmt.Sprintf("Chủ Fam (%d/6 · share: %s)", totalCount, strings.Join(cleanMemList, ", "))
			}
			if _, ok := credByEmail[ownerEm]; ok {
				if chg, sErr := store.SetAccountFamilyInfo(ownerEm, "owner", "", ownerNote, true); sErr == nil && chg {
					updated++
				}
			}

			// Propagate to all active members present in store
			for memEm := range activeMemSet {
				if _, ok := credByEmail[memEm]; ok {
					memNote := "Nhận share từ Chủ Fam: " + ownerEm
					if chg, sErr := store.SetAccountFamilyInfo(memEm, "member", ownerEm, memNote, true); sErr == nil && chg {
						updated++
					}
				}
			}

			// Revoke stale member links for any store account previously claiming ownerEm as its FamilyOwner
			// that is NO LONGER in ownerEm's live family roster (only when all member emails in roster were resolved!)
			allRosterEmailsKnown := len(r.MemberGaiaIDs) == 0 || len(cleanMemList) >= len(r.MemberGaiaIDs)
			if allRosterEmailsKnown {
				for storeEm, existing := range credByEmail {
					if storeEm == ownerEm || activeMemSet[storeEm] {
						continue
					}
					if strings.EqualFold(existing.FamilyOwner, ownerEm) {
						if chg, sErr := store.SetAccountFamilyInfo(storeEm, "", "", "", true); sErr == nil && chg {
							updated++
						}
					}
				}
			}
		}
	}
	return updated
}

func decodeJWTSubEmail(idToken string) (sub string, email string) {
	parts := strings.Split(strings.TrimSpace(idToken), ".")
	if len(parts) < 2 {
		return "", ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ""
	}
	var claims struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
	}
	if json.Unmarshal(raw, &claims) != nil {
		return "", ""
	}
	return strings.TrimSpace(claims.Sub), cleanCandidateEmail(claims.Email)
}

func (sc *Scanner) collectKnownGaiaEmails(browsers []BrowserSpec) map[string]string {
	out := make(map[string]string)
	if sc.cfg.Store != nil {
		for _, dir := range sc.cfg.Store.StoreDirs() {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, ent := range entries {
				if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".json") {
					continue
				}
				raw, rErr := os.ReadFile(filepath.Join(dir, ent.Name()))
				if rErr != nil {
					continue
				}
				var obj struct {
					Email   string `json:"email"`
					IDToken string `json:"id_token"`
				}
				if json.Unmarshal(raw, &obj) == nil && obj.IDToken != "" {
					sub, em := decodeJWTSubEmail(obj.IDToken)
					if em == "" {
						em = cleanCandidateEmail(obj.Email)
					}
					if sub != "" && isLikelyRealAccountEmail(em) {
						out[sub] = em
					}
				}
			}
		}
	}
	for _, b := range browsers {
		if strings.TrimSpace(b.UserDataDir) == "" {
			continue
		}
		var profDirs []string
		if rawLS, err := os.ReadFile(filepath.Join(b.UserDataDir, "Local State")); err == nil {
			var ls struct {
				Profile struct {
					InfoCache map[string]struct {
						GaiaID   string `json:"gaia_id"`
						UserName string `json:"user_name"`
					} `json:"info_cache"`
				} `json:"profile"`
			}
			if json.Unmarshal(rawLS, &ls) == nil {
				for pd, ic := range ls.Profile.InfoCache {
					profDirs = append(profDirs, pd)
					gid := strings.TrimSpace(ic.GaiaID)
					em := cleanCandidateEmail(ic.UserName)
					if gid != "" && isLikelyRealAccountEmail(em) {
						out[gid] = em
					}
				}
			}
		}
		for _, pd := range profDirs {
			rawPref, err := os.ReadFile(filepath.Join(b.UserDataDir, pd, "Preferences"))
			if err != nil {
				continue
			}
			var pref struct {
				AccountInfo []struct {
					Gaia  string `json:"gaia"`
					Email string `json:"email"`
				} `json:"account_info"`
			}
			if json.Unmarshal(rawPref, &pref) == nil {
				for _, ai := range pref.AccountInfo {
					gid := strings.TrimSpace(ai.Gaia)
					em := cleanCandidateEmail(ai.Email)
					if gid != "" && isLikelyRealAccountEmail(em) {
						out[gid] = em
					}
				}
			}
		}
	}
	return out
}

// RunPeriodicFamilySync waits until ctx cancellation without dialing DevToolsActivePort automatically,
// preventing Chrome 136+ "Cho phép gỡ lỗi từ xa?" ("Allow remote debugging?") permission modal popups.
func (sc *Scanner) RunPeriodicFamilySync(ctx context.Context, _ time.Duration) {
	<-ctx.Done()
}

func (sc *Scanner) canDialBrowserDevToolsEndpoint(spec BrowserSpec, hostPort string) bool {
	if isBlockedHostDebugPort(hostPort) {
		return false
	}
	if isHostDefaultBrowserUserDataDir(spec.UserDataDir) {
		return false
	}
	return true
}

func readBrowserDevToolsEndpoint(userDataDir string) (hostPort string, wsPath string, ok bool) {
	if strings.TrimSpace(userDataDir) == "" {
		return "", "", false
	}
	raw, err := os.ReadFile(filepath.Join(userDataDir, "DevToolsActivePort"))
	if err != nil {
		return "", "", false
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	if len(lines) < 2 {
		return "", "", false
	}
	port := strings.TrimSpace(lines[0])
	path := strings.TrimSpace(lines[1])
	if port == "" || !strings.HasPrefix(path, "/") {
		return "", "", false
	}
	return "127.0.0.1:" + port, path, true
}

func launchOffscreenFamilyWindow(spec BrowserSpec, profileDir string, targetURL string) error {
	if strings.TrimSpace(spec.ExePath) == "" {
		return fmt.Errorf("không tìm thấy thực thi trình duyệt %s", spec.Name)
	}
	cleanURL, err := switcher.ValidateMediumIntegrityURL(targetURL)
	if err != nil {
		return err
	}
	args := []string{
		fmt.Sprintf("--profile-directory=%s", profileDir),
		"--no-session-restore",
		"--window-position=-32000,-32000",
		"--window-size=640,480",
	}
	if !spec.IsDefaultUserData && strings.TrimSpace(spec.UserDataDir) != "" {
		args = append(args, fmt.Sprintf("--user-data-dir=%s", spec.UserDataDir))
	}
	args = append(args, "--app="+cleanURL)
	return switcher.StartMediumIntegrityProcess(spec.ExePath, args, "")
}

// FamilySyncStatus returns the latest live Family synchronization telemetry.
func (sc *Scanner) FamilySyncStatus() FamilySyncSummary {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	return sc.lastFamSync
}

// SyncFamilyRoles runs a non-intrusive background Family sync over already-open Chromium BrowserContexts
// WITHOUT launching any new browser windows (safe for Refresh-All). In unit tests with a custom OpenProfileURL
// mock, it delegates to SyncFamilyRolesWithOptions(ctx, true).
func (sc *Scanner) SyncFamilyRoles(ctx context.Context) (FamilySyncSummary, error) {
	return sc.SyncFamilyRolesWithOptions(ctx, sc.customOpener)
}

// SyncFamilyRolesWithOptions synchronizes Google Family roles via CDP.
// When allowLaunch is false (production Refresh-All default), it NEVER spawns chrome.exe processes or windows;
// instead it silently creates background tabs (`Target.createTarget` with `background: true`) ONLY inside
// already-open BrowserContexts and closes each background tab immediately after reading.
func (sc *Scanner) SyncFamilyRolesWithOptions(ctx context.Context, allowLaunch bool) (FamilySyncSummary, error) {
	sc.famSyncMu.Lock()
	defer sc.famSyncMu.Unlock()

	if sc.cfg.Store == nil {
		return FamilySyncSummary{Note: "Kho lưu trữ chưa khởi tạo"}, nil
	}

	sc.mu.Lock()
	sc.lastFamSync.Running = true
	needScan := len(sc.specByEm) == 0
	sc.mu.Unlock()
	defer func() {
		sc.mu.Lock()
		sc.lastFamSync.Running = false
		sc.mu.Unlock()
	}()

	if needScan {
		_, _ = sc.Scan(ctx)
	}

	browsers := sc.resolvedBrowsers()

	var activeSpec BrowserSpec
	var hostPort, wsPath string
	foundCDP := false
	blockedHostCDP := false
	for _, b := range browsers {
		hp, wp, ok := readBrowserDevToolsEndpoint(b.UserDataDir)
		if !ok {
			continue
		}
		if !sc.canDialBrowserDevToolsEndpoint(b, hp) {
			blockedHostCDP = true
			continue
		}
		activeSpec = b
		hostPort = hp
		wsPath = wp
		foundCDP = true
		break
	}
	if !foundCDP {
		note := "Trình duyệt chưa bật cổng gỡ lỗi cục bộ"
		if blockedHostCDP {
			note = "Đã tắt kết nối tự động vào cổng gỡ lỗi Chrome gốc để tránh hộp thoại Cho phép gỡ lỗi từ xa"
		}
		sum := FamilySyncSummary{
			Available:    false,
			LastSyncedAt: time.Now().UTC(),
			Note:         note,
		}
		sc.mu.Lock()
		sc.lastFamSync = sum
		sc.mu.Unlock()
		return sum, nil
	}

	client, err := sc.ensureCDPClient(ctx, hostPort, wsPath)
	if err != nil {
		sum := FamilySyncSummary{
			Available:    false,
			LastSyncedAt: time.Now().UTC(),
			Note:         "Chờ cấp phép kết nối trình duyệt",
		}
		sc.mu.Lock()
		sc.lastFamSync = sum
		sc.mu.Unlock()
		return sum, nil
	}

	creds, err := sc.cfg.Store.ListAccountCredentials()
	if err != nil {
		return FamilySyncSummary{}, err
	}
	credMap := make(map[string]bool, len(creds))
	for _, c := range creds {
		credMap[strings.ToLower(strings.TrimSpace(c.Email))] = true
	}

	gaiaMap := sc.collectKnownGaiaEmails(browsers)
	var pageResults []FamilyPageResult
	checked := 0
	resolved := make(map[string]bool)

	if !allowLaunch {
		// 100% SILENT MODE: Inspect all already-open BrowserContexts (including default "" context + Target.getBrowserContexts)
		// via background CDP tabs (`background: true`) with ZERO new browser windows!
		var cur struct {
			TargetInfos []struct {
				TargetID         string `json:"targetId"`
				Type             string `json:"type"`
				BrowserContextID string `json:"browserContextId"`
			} `json:"targetInfos"`
		}
		_ = client.call(ctx, "Target.getTargets", "", nil, &cur)
		seenCtx := make(map[string]bool)
		var ctxIDs []string
		for _, ti := range cur.TargetInfos {
			if ti.Type == "page" && !seenCtx[ti.BrowserContextID] {
				seenCtx[ti.BrowserContextID] = true
				ctxIDs = append(ctxIDs, ti.BrowserContextID)
			}
		}
		var bcResp struct {
			BrowserContextIDs []string `json:"browserContextIds"`
		}
		if client.call(ctx, "Target.getBrowserContexts", "", nil, &bcResp) == nil {
			for _, bcID := range bcResp.BrowserContextIDs {
				if bcID != "" && !seenCtx[bcID] {
					seenCtx[bcID] = true
					ctxIDs = append(ctxIDs, bcID)
				}
			}
		}

		for idx, bcID := range ctxIDs {
			if ctx.Err() != nil {
				break
			}
			res, ok := sc.inspectBrowserContextFamilySilently(ctx, client, bcID, idx, gaiaMap)
			if !ok || res.Unauthenticated || res.SelfEmail == "" {
				continue
			}
			checked++
			if credMap[res.SelfEmail] || credMap[res.OwnerEmail] || len(res.MemberEmails) > 0 {
				pageResults = append(pageResults, res)
			}
		}
	} else {
		// Explicit deep profile launch mode (or unit test mock)
		sort.SliceStable(creds, func(i, j int) bool {
			ri, rj := creds[i].FamilyRole == "owner", creds[j].FamilyRole == "owner"
			if ri != rj {
				return ri
			}
			return creds[i].Email < creds[j].Email
		})

		for idx, cred := range creds {
			if ctx.Err() != nil {
				break
			}
			em := strings.ToLower(strings.TrimSpace(cred.Email))
			if em == "" || resolved[em] || strings.EqualFold(cred.Tier, "FREE") {
				continue
			}

			sc.mu.RLock()
			spec, hasSpec := sc.specByEm[em]
			profDir := sc.profByEm[em]
			sc.mu.RUnlock()
			if !hasSpec || profDir == "" {
				if found, ok := sc.findFastProfileForEmail(em); ok {
					spec = found.spec
					profDir = found.profileDir
					hasSpec = true
					sc.mu.Lock()
					sc.specByEm[em] = spec
					sc.profByEm[em] = profDir
					sc.mu.Unlock()
				}
			}
			if !hasSpec || profDir == "" || !strings.EqualFold(spec.UserDataDir, activeSpec.UserDataDir) {
				continue
			}

			res, ok := sc.inspectProfileFamilyViaCDP(ctx, client, spec, profDir, em, idx, gaiaMap)
			if !ok {
				continue
			}
			checked++
			pageResults = append(pageResults, res)
			if !res.Unauthenticated && res.Role != "" {
				resolved[em] = true
				if res.OwnerEmail != "" {
					resolved[res.OwnerEmail] = true
				}
				for _, mem := range res.MemberEmails {
					resolved[strings.ToLower(strings.TrimSpace(mem))] = true
				}
			}
		}
	}

	updated := ApplyFamilySyncResults(sc.cfg.Store, pageResults)
	sum := FamilySyncSummary{
		Available:       true,
		ProfilesChecked: checked,
		AccountsUpdated: updated,
		LastSyncedAt:    time.Now().UTC(),
		Note:            fmt.Sprintf("Đã kiểm tra ngầm %d phiên trình duyệt đang mở (cập nhật %d vai trò Family)", checked, updated),
	}
	sc.mu.Lock()
	sc.lastFamSync = sum
	sc.mu.Unlock()
	return sum, nil
}

func (sc *Scanner) inspectBrowserContextFamilySilently(ctx context.Context, client *cdpClient, browserContextID string, seq int, gaiaMap map[string]string) (FamilyPageResult, bool) {
	targetURL := fmt.Sprintf("https://myaccount.google.com/family/details?hl=vi&agy_bg=%d_%d", time.Now().UnixNano(), seq)
	var created struct {
		TargetID string `json:"targetId"`
	}
	params := map[string]any{
		"url":        targetURL,
		"background": true,
	}
	if browserContextID != "" {
		params["browserContextId"] = browserContextID
	}
	err := client.call(ctx, "Target.createTarget", "", params, &created)
	if err != nil || created.TargetID == "" {
		return FamilyPageResult{}, false
	}
	defer func() {
		cCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = client.call(cCtx, "Target.closeTarget", "", map[string]any{"targetId": created.TargetID}, nil)
	}()

	return sc.readFamilyResultFromTarget(ctx, client, created.TargetID, "", gaiaMap)
}

func (sc *Scanner) ensureCDPClient(ctx context.Context, hostPort string, wsPath string) (*cdpClient, error) {
	if sc.cdpConn != nil && sc.cdpConn.isAlive() && sc.cdpConn.addr == hostPort && sc.cdpConn.wsPath == wsPath {
		return sc.cdpConn, nil
	}
	if sc.cdpConn != nil {
		sc.cdpConn.close()
		sc.cdpConn = nil
	}
	dialCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	c, err := dialCDPClient(dialCtx, hostPort, wsPath)
	if err != nil {
		return nil, err
	}
	sc.cdpConn = c
	return c, nil
}

func (sc *Scanner) inspectProfileFamilyViaCDP(
	ctx context.Context,
	client *cdpClient,
	spec BrowserSpec,
	profDir string,
	email string,
	seq int,
	gaiaMap map[string]string,
) (FamilyPageResult, bool) {
	marker := fmt.Sprintf("agy_fs=%d_%d", time.Now().UnixNano(), seq)
	targetURL := "https://myaccount.google.com/family/details?hl=vi&" + marker

	var before struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
		} `json:"targetInfos"`
	}
	_ = client.call(ctx, "Target.getTargets", "", nil, &before)
	knownIDs := make(map[string]bool, len(before.TargetInfos))
	for _, ti := range before.TargetInfos {
		knownIDs[ti.TargetID] = true
	}

	var openErr error
	if sc.customOpener {
		openErr = sc.cfg.OpenProfileURL(spec, profDir, targetURL)
	} else {
		openErr = launchOffscreenFamilyWindow(spec, profDir, targetURL)
	}
	if openErr != nil {
		return FamilyPageResult{}, false
	}

	var targetID string
	deadline := time.Now().Add(7 * time.Second)
	for time.Now().Before(deadline) {
		var cur struct {
			TargetInfos []struct {
				TargetID string `json:"targetId"`
				Type     string `json:"type"`
				URL      string `json:"url"`
			} `json:"targetInfos"`
		}
		if err := client.call(ctx, "Target.getTargets", "", nil, &cur); err != nil {
			return FamilyPageResult{}, false
		}
		for _, ti := range cur.TargetInfos {
			if ti.Type == "page" && (strings.Contains(ti.URL, marker) || !knownIDs[ti.TargetID]) {
				targetID = ti.TargetID
				break
			}
		}
		if targetID != "" {
			break
		}
		select {
		case <-ctx.Done():
			return FamilyPageResult{}, false
		case <-time.After(120 * time.Millisecond):
		}
	}
	if targetID == "" {
		return FamilyPageResult{}, false
	}

	// Close EVERY newly spawned target (including any session-restored windows of that profile!) on exit
	defer func() {
		cCtx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		var after struct {
			TargetInfos []struct {
				TargetID string `json:"targetId"`
				Type     string `json:"type"`
			} `json:"targetInfos"`
		}
		if client.call(cCtx, "Target.getTargets", "", nil, &after) == nil {
			for _, ti := range after.TargetInfos {
				if ti.Type == "page" && !knownIDs[ti.TargetID] {
					_ = client.call(cCtx, "Target.closeTarget", "", map[string]any{"targetId": ti.TargetID}, nil)
				}
			}
		} else if targetID != "" {
			_ = client.call(cCtx, "Target.closeTarget", "", map[string]any{"targetId": targetID}, nil)
		}
	}()

	return sc.readFamilyResultFromTarget(ctx, client, targetID, email, gaiaMap)
}

func (sc *Scanner) readFamilyResultFromTarget(ctx context.Context, client *cdpClient, targetID string, email string, gaiaMap map[string]string) (FamilyPageResult, bool) {
	var attachOut struct {
		SessionID string `json:"sessionId"`
	}
	if err := client.call(ctx, "Target.attachToTarget", "", map[string]any{"targetId": targetID, "flatten": true}, &attachOut); err != nil || attachOut.SessionID == "" {
		return FamilyPageResult{}, false
	}

	const evalExpr = `JSON.stringify({url: location.href || '', title: document.title || '', text: (document.body && document.body.innerText) ? document.body.innerText : '', html: (document.documentElement && document.documentElement.innerHTML) ? document.documentElement.innerHTML : ''})`

	var snap struct {
		URL   string `json:"url"`
		Title string `json:"title"`
		Text  string `json:"text"`
		HTML  string `json:"html"`
	}

	pollDeadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(pollDeadline) {
		var evalOut struct {
			Result struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"result"`
		}
		if err := client.call(ctx, "Runtime.evaluate", attachOut.SessionID, map[string]any{
			"expression":    evalExpr,
			"returnByValue": true,
		}, &evalOut); err == nil && evalOut.Result.Value != "" {
			if json.Unmarshal([]byte(evalOut.Result.Value), &snap) == nil {
				uLow := strings.ToLower(snap.URL)
				tFold := foldVietnameseASCII(snap.Text)
				isSettledFamily := (strings.Contains(uLow, "myaccount.google.com/family") || strings.Contains(uLow, "families.google")) &&
					(strings.Contains(tFold, "nguoi quan ly gia dinh") ||
						strings.Contains(tFold, "family manager") ||
						strings.Contains(tFold, "roi khoi nhom gia dinh") ||
						strings.Contains(tFold, "leave family group") ||
						strings.Contains(tFold, "xoa nhom gia dinh") ||
						strings.Contains(tFold, "delete family group") ||
						strings.Contains(tFold, "gui loi moi") ||
						strings.Contains(tFold, "send invitations") ||
						strings.Contains(tFold, "tao nhom gia dinh") ||
						strings.Contains(tFold, "create a family group") ||
						strings.Contains(uLow, "/family/create"))
				isSettledSignIn := strings.Contains(uLow, "v3/signin/identifier") ||
					strings.Contains(uLow, "v3/signin/rejected") ||
					strings.Contains(uLow, "v3/signin/challenge")
				if isSettledFamily || isSettledSignIn {
					break
				}
			}
		}
		select {
		case <-ctx.Done():
			return FamilyPageResult{}, false
		case <-time.After(220 * time.Millisecond):
		}
	}

	if snap.URL == "" {
		return FamilyPageResult{}, false
	}
	return ParseGoogleFamilyPageWithGaia(email, snap.URL, snap.Text, snap.HTML, gaiaMap), true
}
