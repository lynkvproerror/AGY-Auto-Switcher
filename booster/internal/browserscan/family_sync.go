package browserscan

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"as-oauth-booster/internal/vault"
)

var (
	reEmailInPage   = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@(?:gmail\.com|googlemail\.com|[a-z0-9.\-]+\.[a-z]{2,10})`)
	reWizMember     = regexp.MustCompile(`(?i)"([a-z0-9._%+\-]+@(?:gmail\.com|googlemail\.com|[a-z0-9.\-]+\.[a-z]{2,10}))"\s*\]\s*,\s*([0-9]+)`)
	reSignedInLabel = regexp.MustCompile(`(?i)(?:Tài khoản Google|Google Account)[^"<>]{0,80}\(([a-z0-9._%+\-]+@(?:gmail\.com|googlemail\.com|[a-z0-9.\-]+\.[a-z]{2,10}))\)`)
)

// FamilyPageResult captures the parsed live Google Family state for a specific signed-in account.
type FamilyPageResult struct {
	SelfEmail       string   `json:"self_email"`
	Role            string   `json:"role"` // "owner", "member", "individual", or ""
	OwnerEmail      string   `json:"owner_email,omitempty"`
	MemberEmails    []string `json:"member_emails,omitempty"`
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

func isLikelyRealAccountEmail(em string) bool {
	e := strings.ToLower(strings.TrimSpace(em))
	if e == "" || !strings.Contains(e, "@") {
		return false
	}
	for _, badSuffix := range []string{".png", ".jpg", ".jpeg", ".svg", ".webp", ".js", ".css", "@google.com", "@gstatic.com"} {
		if strings.HasSuffix(e, badSuffix) {
			return false
		}
	}
	return true
}

// ParseGoogleFamilyPage classifies a Google Family page DOM/HTML snapshot into "owner", "member", "individual", or unauthenticated.
func ParseGoogleFamilyPage(selfEmail string, finalURL string, innerText string, rawHTML string) FamilyPageResult {
	self := strings.ToLower(strings.TrimSpace(selfEmail))
	if self == "" {
		if m := reSignedInLabel.FindStringSubmatch(rawHTML); len(m) >= 2 {
			self = strings.ToLower(strings.TrimSpace(m[1]))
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

	txtLow := strings.ToLower(innerText)
	hasDeleteGroup := strings.Contains(txtLow, "xóa nhóm gia đình") ||
		strings.Contains(txtLow, "delete family group") ||
		strings.Contains(txtLow, "gửi lời mời") ||
		strings.Contains(txtLow, "send invitations")
	hasLeaveGroup := strings.Contains(txtLow, "rời khỏi nhóm gia đình") ||
		strings.Contains(txtLow, "leave family group")
	hasManagerLabel := strings.Contains(txtLow, "người quản lý gia đình") ||
		strings.Contains(txtLow, "family manager")
	hasCreatePrompt := strings.Contains(uLow, "/family/create") ||
		strings.Contains(uLow, "families.google") ||
		strings.Contains(txtLow, "tạo nhóm gia đình") ||
		strings.Contains(txtLow, "create a family group") ||
		strings.Contains(txtLow, "bắt đầu sử dụng nhóm gia đình")

	if !hasDeleteGroup && !hasLeaveGroup && !hasManagerLabel && hasCreatePrompt {
		res.Role = "individual"
		return res
	}

	// Extract emails & manager markers from both visible lines and Wiz AF_initDataCallback HTML
	allEmailsSet := map[string]bool{}
	var wizardOwner string

	for _, m := range reWizMember.FindAllStringSubmatch(rawHTML, -1) {
		em := strings.ToLower(strings.TrimSpace(m[1]))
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
		em := strings.ToLower(strings.TrimSpace(rawEm))
		if isLikelyRealAccountEmail(em) {
			allEmailsSet[em] = true
		}
	}

	// Line-proximity scan on visible innerText to pair "Người quản lý gia đình" / "Family manager" with the preceding email
	lines := strings.Split(innerText, "\n")
	textOwner := ""
	for idx, line := range lines {
		ll := strings.ToLower(strings.TrimSpace(line))
		if strings.Contains(ll, "người quản lý gia đình") || strings.Contains(ll, "family manager") {
			for back := idx; back >= 0 && back >= idx-3; back-- {
				if found := reEmailInPage.FindString(lines[back]); found != "" {
					em := strings.ToLower(strings.TrimSpace(found))
					if isLikelyRealAccountEmail(em) {
						textOwner = em
						break
					}
				}
			}
			if textOwner == "" && idx >= 1 {
				prevLine := strings.ToLower(lines[idx-1])
				if strings.Contains(prevLine, "(bạn)") || strings.Contains(prevLine, "(you)") {
					textOwner = self
				}
			}
			break
		}
	}

	ownerEm := wizardOwner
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
		// Has family page with manager label: check if "(Bạn)" / "(You)" precedes manager label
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
				activeMemSet[strings.ToLower(strings.TrimSpace(m))] = true
			}

			ownerNote := fmt.Sprintf("Chủ Fam (%d/6 thành viên)", 1+len(r.MemberEmails))
			if len(r.MemberEmails) > 0 {
				ownerNote = fmt.Sprintf("Chủ Fam (%d/6 · share: %s)", 1+len(r.MemberEmails), strings.Join(r.MemberEmails, ", "))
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
			// that is NO LONGER in ownerEm's live family roster!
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
	return updated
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
	args := []string{
		fmt.Sprintf("--profile-directory=%s", profileDir),
		"--no-session-restore",
		"--window-position=-32000,-32000",
		"--window-size=640,480",
	}
	if !spec.IsDefaultUserData && strings.TrimSpace(spec.UserDataDir) != "" {
		args = append(args, fmt.Sprintf("--user-data-dir=%s", spec.UserDataDir))
	}
	args = append(args, "--app="+targetURL)
	return exec.Command(spec.ExePath, args...).Start()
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

	browsers := sc.cfg.CustomBrowsers
	if len(browsers) == 0 {
		browsers = discoverInstalledBrowsers()
	}

	var activeSpec BrowserSpec
	var hostPort, wsPath string
	foundCDP := false
	for _, b := range browsers {
		if hp, wp, ok := readBrowserDevToolsEndpoint(b.UserDataDir); ok {
			activeSpec = b
			hostPort = hp
			wsPath = wp
			foundCDP = true
			break
		}
	}
	if !foundCDP {
		sum := FamilySyncSummary{
			Available:    false,
			LastSyncedAt: time.Now().UTC(),
			Note:         "Trình duyệt chưa bật cổng gỡ lỗi cục bộ",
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

	var pageResults []FamilyPageResult
	checked := 0
	resolved := make(map[string]bool)

	if !allowLaunch {
		// 100% SILENT MODE: Only inspect already-open BrowserContexts via background CDP tabs (ZERO new windows!)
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
			if ti.Type == "page" && ti.BrowserContextID != "" && !seenCtx[ti.BrowserContextID] {
				seenCtx[ti.BrowserContextID] = true
				ctxIDs = append(ctxIDs, ti.BrowserContextID)
			}
		}

		for idx, bcID := range ctxIDs {
			if ctx.Err() != nil {
				break
			}
			res, ok := sc.inspectBrowserContextFamilySilently(ctx, client, bcID, idx)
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

			res, ok := sc.inspectProfileFamilyViaCDP(ctx, client, spec, profDir, em, idx)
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

func (sc *Scanner) inspectBrowserContextFamilySilently(ctx context.Context, client *cdpClient, browserContextID string, seq int) (FamilyPageResult, bool) {
	targetURL := fmt.Sprintf("https://myaccount.google.com/family/details?hl=vi&agy_bg=%d_%d", time.Now().UnixNano(), seq)
	var created struct {
		TargetID string `json:"targetId"`
	}
	err := client.call(ctx, "Target.createTarget", "", map[string]any{
		"url":              targetURL,
		"browserContextId": browserContextID,
		"background":       true,
	}, &created)
	if err != nil || created.TargetID == "" {
		return FamilyPageResult{}, false
	}
	defer func() {
		cCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = client.call(cCtx, "Target.closeTarget", "", map[string]any{"targetId": created.TargetID}, nil)
	}()

	return sc.readFamilyResultFromTarget(ctx, client, created.TargetID, "")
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

	return sc.readFamilyResultFromTarget(ctx, client, targetID, email)
}

func (sc *Scanner) readFamilyResultFromTarget(ctx context.Context, client *cdpClient, targetID string, email string) (FamilyPageResult, bool) {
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
				tLow := strings.ToLower(snap.Text)
				isSettledFamily := (strings.Contains(uLow, "myaccount.google.com/family") || strings.Contains(uLow, "families.google")) &&
					(strings.Contains(tLow, "người quản lý gia đình") ||
						strings.Contains(tLow, "family manager") ||
						strings.Contains(tLow, "rời khỏi nhóm gia đình") ||
						strings.Contains(tLow, "leave family group") ||
						strings.Contains(tLow, "xóa nhóm gia đình") ||
						strings.Contains(tLow, "delete family group") ||
						strings.Contains(tLow, "tạo nhóm gia đình") ||
						strings.Contains(tLow, "create a family group") ||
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
	return ParseGoogleFamilyPage(email, snap.URL, snap.Text, snap.HTML), true
}
