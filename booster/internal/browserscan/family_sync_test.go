package browserscan_test

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/vault"
)

func TestParseGoogleFamilyPage_OwnerMemberSoloAndExMemberRevocation(t *testing.T) {
	// 1. Owner page (Vietnamese + AF_initDataCallback member emails)
	ownerText := strings.Join([]string{
		"Gia đình của bạn trên Google",
		"Chủ Nhóm (Bạn)",
		"manager.boss@gmail.com",
		"Người quản lý gia đình",
		"Thành Viên 1",
		"Thành viên",
		"Gửi lời mời",
		"Xóa nhóm gia đình",
	}, "\n")
	ownerHTML := `<script>AF_initDataCallback({key: 'ds:1', data: [["111",["Chủ Nhóm","manager.boss@gmail.com"],1],["222",["Thành Viên 1","active.member@gmail.com"],3]]});</script>`

	resOwner := browserscan.ParseGoogleFamilyPage("manager.boss@gmail.com", "https://myaccount.google.com/family/details?hl=vi", ownerText, ownerHTML)
	if resOwner.Role != "owner" || resOwner.OwnerEmail != "manager.boss@gmail.com" {
		t.Fatalf("expected owner role, got %+v", resOwner)
	}
	if len(resOwner.MemberEmails) != 1 || resOwner.MemberEmails[0] != "active.member@gmail.com" {
		t.Fatalf("expected active.member@gmail.com in MemberEmails, got %+v", resOwner.MemberEmails)
	}

	// 2. Member page (Vietnamese "Rời khỏi nhóm gia đình")
	memText := strings.Join([]string{
		"Gia đình của bạn trên Google",
		"Boss Name",
		"other.boss@gmail.com",
		"Người quản lý gia đình",
		"Me Member (Bạn)",
		"me.shared@gmail.com",
		"Thành viên",
		"Rời khỏi nhóm gia đình",
	}, "\n")
	resMem := browserscan.ParseGoogleFamilyPage("me.shared@gmail.com", "https://myaccount.google.com/family/details?hl=vi", memText, "")
	if resMem.Role != "member" || resMem.OwnerEmail != "other.boss@gmail.com" {
		t.Fatalf("expected member role with OwnerEmail=other.boss@gmail.com, got %+v", resMem)
	}

	// 3. Individual / Not in any family ("/family/create" or "Tạo nhóm gia đình")
	resSolo := browserscan.ParseGoogleFamilyPage("solo.pro@gmail.com", "https://myaccount.google.com/family/create?hl=vi", "Tạo nhóm gia đình\nBắt đầu", "")
	if resSolo.Role != "individual" {
		t.Fatalf("expected individual role, got %+v", resSolo)
	}

	// 4. ApplyFamilySyncResults propagates members AND automatically clears ex-member who left the family!
	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"manager.boss@gmail.com", "active.member@gmail.com", "left.member@gmail.com", "solo.pro@gmail.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		})
	}
	// Seed left.member@gmail.com as a stale member of manager.boss@gmail.com
	_, _ = vStore.SetAccountFamilyInfo("left.member@gmail.com", "member", "manager.boss@gmail.com", "Old share", true)

	updated := browserscan.ApplyFamilySyncResults(vStore, []browserscan.FamilyPageResult{resOwner, resSolo})
	if updated < 3 {
		t.Fatalf("expected at least 3 store updates (owner + active member + revoked ex-member + solo), got %d", updated)
	}

	cBoss, _ := vStore.GetAccountCredential("manager.boss@gmail.com")
	cAct, _ := vStore.GetAccountCredential("active.member@gmail.com")
	cLeft, _ := vStore.GetAccountCredential("left.member@gmail.com")
	cSolo, _ := vStore.GetAccountCredential("solo.pro@gmail.com")

	if cBoss.FamilyRole != "owner" {
		t.Fatalf("expected manager.boss@gmail.com=owner, got %+v", cBoss)
	}
	if cAct.FamilyRole != "member" || cAct.FamilyOwner != "manager.boss@gmail.com" {
		t.Fatalf("expected active.member@gmail.com propagated as member of manager.boss@gmail.com, got %+v", cAct)
	}
	if cLeft.FamilyRole != "" || cLeft.FamilyOwner != "" {
		t.Fatalf("expected left.member@gmail.com stale member tag cleared when absent from live owner roster, got %+v", cLeft)
	}
	if cSolo.FamilyRole != "individual" {
		t.Fatalf("expected solo.pro@gmail.com=individual, got %+v", cSolo)
	}
}

func TestParseGoogleFamilyPage_GaiaIDsCalendarFilterAndNFDVietnamese(t *testing.T) {
	// Real Google Family DOM structure:
	// - Uses Unicode NFD "Gửi lời mời (4)" (u+\u031b+\u0309)
	// - Member emails hidden behind /family/member/g/<gaia_id> links
	// - Page HTML contains family01996389022526844304@group.calendar.google.com and \u003dfamily...@group.calendar.google.com
	nfdInvite := "G\u01b0\u0309i l\u01a1\u0300i m\u01a1\u0300i (4)"
	realText := strings.Join([]string{
		"Gia đình của bạn trên Google",
		"Chủ Nhóm Người quản lý gia đình",
		"Young Forever Thành viên",
		nfdInvite,
		"Google AI Pro",
		"Gói này đang được chia sẻ với gia đình của bạn",
	}, "\n")
	realHTML := `
		<button aria-label="Tài khoản Google: Chủ Nhóm (owner.gaia.mock@gmail.com)"></button>
		<a href="family/member/g/111111111111111111111">Chủ Nhóm Người quản lý gia đình</a>
		<a href="family/member/g/222222222222222222222">Young Forever Thành viên</a>
		<script>var cal = "\u003dfamily01996389022526844304@group.calendar.google.com"; var cal2 = "family01996389022526844304@group.calendar.google.com";</script>
	`
	gaiaMap := map[string]string{
		"111111111111111111111": "owner.gaia.mock@gmail.com",
		"222222222222222222222": "young.forever@gmail.com",
	}

	res := browserscan.ParseGoogleFamilyPageWithGaia("", "https://myaccount.google.com/family/details?hl=vi", realText, realHTML, gaiaMap)
	if res.SelfEmail != "owner.gaia.mock@gmail.com" || res.Role != "owner" || res.OwnerEmail != "owner.gaia.mock@gmail.com" {
		t.Fatalf("expected owner.gaia.mock@gmail.com detected as owner, got %+v", res)
	}
	for _, em := range res.MemberEmails {
		if strings.Contains(em, "calendar.google.com") || strings.HasPrefix(em, "u003d") {
			t.Fatalf("calendar pseudo-email leaked into MemberEmails: %+v", res.MemberEmails)
		}
	}
	if len(res.MemberEmails) != 1 || res.MemberEmails[0] != "young.forever@gmail.com" {
		t.Fatalf("expected gaia_id 222222222222222222222 resolved to young.forever@gmail.com, got %+v", res)
	}
	if res.TotalMembers != 2 {
		t.Fatalf("expected TotalMembers=2 (1 manager + 1 member), got %d", res.TotalMembers)
	}
}

// minimal RFC 6455 test WebSocket server for mocking Chrome's DevToolsActivePort CDP endpoint
func startMockCDPServer(t *testing.T, pagesByProfile map[string]struct {
	finalURL string
	text     string
	html     string
}) (port string, wsPath string, closedTargets *[]string, handshakes *int, cleanup func()) {
	t.Helper()
	var mu sync.Mutex
	var targets []map[string]any
	var closed []string
	hsCount := 0

	wsPath = "/devtools/browser/mock-browser-uuid"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != wsPath {
			http.NotFound(w, r)
			return
		}
		key := r.Header.Get("Sec-WebSocket-Key")
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("Hijacker unsupported")
			return
		}
		conn, brw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()

		mu.Lock()
		hsCount++
		mu.Unlock()

		sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(sum[:])
		_, _ = brw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
		_ = brw.Flush()

		for {
			msg, rErr := readClientWSFrame(brw.Reader)
			if rErr != nil {
				return
			}
			var req struct {
				ID        int64          `json:"id"`
				Method    string         `json:"method"`
				SessionID string         `json:"sessionId,omitempty"`
				Params    map[string]any `json:"params"`
			}
			if json.Unmarshal(msg, &req) != nil {
				continue
			}

			var result any
			switch req.Method {
			case "Target.getTargets":
				mu.Lock()
				cp := make([]map[string]any, len(targets))
				copy(cp, targets)
				mu.Unlock()
				result = map[string]any{"targetInfos": cp}
			case "Target.createTarget":
				bcID, _ := req.Params["browserContextId"].(string)
				uStr, _ := req.Params["url"].(string)
				tid := "bg-" + bcID
				mu.Lock()
				targets = append(targets, map[string]any{
					"targetId":         tid,
					"type":             "page",
					"url":              uStr,
					"browserContextId": bcID,
					"profileDir":       bcID,
				})
				mu.Unlock()
				result = map[string]any{"targetId": tid}
			case "Target.attachToTarget":
				tid, _ := req.Params["targetId"].(string)
				result = map[string]any{"sessionId": "sess-" + tid}
			case "Runtime.evaluate":
				tid := strings.TrimPrefix(req.SessionID, "sess-")
				mu.Lock()
				var pdir string
				for _, ti := range targets {
					if ti["targetId"] == tid {
						pdir, _ = ti["profileDir"].(string)
					}
				}
				mu.Unlock()
				pg := pagesByProfile[pdir]
				payloadBytes, _ := json.Marshal(map[string]any{
					"url":   pg.finalURL,
					"title": "Gia đình của bạn trên Google",
					"text":  pg.text,
					"html":  pg.html,
				})
				result = map[string]any{
					"result": map[string]any{
						"type":  "string",
						"value": string(payloadBytes),
					},
				}
			case "Target.closeTarget":
				tid, _ := req.Params["targetId"].(string)
				mu.Lock()
				closed = append(closed, tid)
				var kept []map[string]any
				for _, ti := range targets {
					if ti["targetId"] != tid {
						kept = append(kept, ti)
					}
				}
				targets = kept
				mu.Unlock()
				result = map[string]any{"success": true}
			default:
				result = map[string]any{}
			}

			respObj := map[string]any{
				"id":     req.ID,
				"result": result,
			}
			if req.SessionID != "" {
				respObj["sessionId"] = req.SessionID
			}
			rawResp, _ := json.Marshal(respObj)
			_ = writeServerWSFrame(conn, rawResp)
		}
	}))

	u, _ := url.Parse(srv.URL)
	_, port, _ = net.SplitHostPort(u.Host)

	// Expose helper via package-level closure by registering targets when OpenProfileURL is called
	registerTarget = func(profileDir string, targetURL string) {
		mu.Lock()
		defer mu.Unlock()
		tid := "tid-" + strings.ReplaceAll(profileDir, " ", "_")
		targets = append(targets, map[string]any{
			"targetId":   tid,
			"type":       "page",
			"url":        targetURL,
			"profileDir": profileDir,
		})
	}

	return port, wsPath, &closed, &hsCount, srv.Close
}

var registerTarget func(profileDir string, targetURL string)

func readClientWSFrame(r *bufio.Reader) ([]byte, error) {
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return nil, err
	}
	masked := (hdr[1] & 0x80) != 0
	length := int64(hdr[1] & 0x7F)
	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err := io.ReadFull(r, ext); err != nil {
			return nil, err
		}
		length = int64(binary.BigEndian.Uint16(ext))
	case 127:
		ext := make([]byte, 8)
		if _, err := io.ReadFull(r, ext); err != nil {
			return nil, err
		}
		length = int64(binary.BigEndian.Uint64(ext))
	}
	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(r, maskKey[:]); err != nil {
			return nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return payload, nil
}

func writeServerWSFrame(w io.Writer, payload []byte) error {
	var hdr []byte
	hdr = append(hdr, 0x81) // FIN + text frame
	n := len(payload)
	switch {
	case n < 126:
		hdr = append(hdr, byte(n))
	case n <= 65535:
		hdr = append(hdr, 126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 127, 0, 0, 0, 0, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

func TestScanner_SyncFamilyRoles_LiveCDPReuseAndTargetCleanup(t *testing.T) {
	pages := map[string]struct {
		finalURL string
		text     string
		html     string
	}{
		"Profile 96": {
			finalURL: "https://myaccount.google.com/family/details?hl=vi",
			text:     "Gia đình của bạn trên Google\nOwner (Bạn)\nowner.live@gmail.com\nNgười quản lý gia đình\nXóa nhóm gia đình",
			html:     `<script>AF_initDataCallback({data:[["1",["Owner","owner.live@gmail.com"],1],["2",["Member","member.live@gmail.com"],3]]});</script>`,
		},
		"Profile 55": {
			finalURL: "https://myaccount.google.com/family/details?hl=vi",
			text:     "Gia đình của bạn trên Google\nOwner\nowner.live@gmail.com\nNgười quản lý gia đình\nMember (Bạn)\nmember.live@gmail.com\nThành viên\nRời khỏi nhóm gia đình",
			html:     `<script>AF_initDataCallback({data:[["1",["Owner","owner.live@gmail.com"],1],["2",["Member","member.live@gmail.com"],3]]});</script>`,
		},
		"Profile 40": {
			finalURL: "https://myaccount.google.com/family/create?hl=vi",
			text:     "Tạo nhóm gia đình\nBắt đầu",
			html:     "",
		},
	}
	port, wsPath, closedTargets, handshakes, closeSrv := startMockCDPServer(t, pages)
	defer closeSrv()

	tmp := t.TempDir()
	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	for _, em := range []string{"owner.live@gmail.com", "member.live@gmail.com", "solo.live@gmail.com"} {
		_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
			Email:        em,
			AccessToken:  "ya29." + em,
			RefreshToken: "1//rt_" + em,
			ExpiresIn:    3600,
			Expiry:       time.Now().Add(time.Hour),
			Tier:         "PRO",
		})
	}

	chromeUD := filepath.Join(tmp, "ChromeUD")
	writeJSONFile(t, filepath.Join(chromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Profile 96": map[string]any{"name": "P96", "user_name": "owner.live@gmail.com"},
				"Profile 55": map[string]any{"name": "P55", "user_name": "member.live@gmail.com"},
				"Profile 40": map[string]any{"name": "P40", "user_name": "solo.live@gmail.com"},
			},
		},
	})
	for _, p := range []string{"Profile 96", "Profile 55", "Profile 40"} {
		_ = os.MkdirAll(filepath.Join(chromeUD, p), 0o755)
	}
	_ = os.WriteFile(filepath.Join(chromeUD, "DevToolsActivePort"), []byte(port+"\n"+wsPath+"\n"), 0o644)

	sc := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, profileDir string, targetURL string) error {
			registerTarget(profileDir, targetURL)
			return nil
		},
	})

	// Run SyncFamilyRoles twice to prove:
	// 1) Profile 96 resolves BOTH owner.live@gmail.com AND member.live@gmail.com (skipping Profile 55 launch!)
	// 2) Every temporary target opened is closed cleanly via Target.closeTarget
	// 3) Persistent CDP WebSocket connection is reused across both runs (only 1 handshake!)
	rep1, err := sc.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("SyncFamilyRoles #1 failed: %v", err)
	}
	if !rep1.Available || rep1.ProfilesChecked != 2 || rep1.AccountsUpdated < 3 {
		t.Fatalf("unexpected SyncFamilyRoles #1 summary: %+v", rep1)
	}
	if len(*closedTargets) != 2 {
		t.Fatalf("expected both temporary CDP targets closed immediately, got %v", *closedTargets)
	}

	_, err = sc.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("SyncFamilyRoles #2 failed: %v", err)
	}
	if *handshakes != 1 {
		t.Fatalf("expected persistent CDP WebSocket to reuse single approved connection (1 handshake), got %d", *handshakes)
	}

	cOwner, _ := vStore.GetAccountCredential("owner.live@gmail.com")
	cMem, _ := vStore.GetAccountCredential("member.live@gmail.com")
	cSolo, _ := vStore.GetAccountCredential("solo.live@gmail.com")
	if cOwner.FamilyRole != "owner" || cMem.FamilyRole != "member" || cMem.FamilyOwner != "owner.live@gmail.com" || cSolo.FamilyRole != "individual" {
		t.Fatalf("unexpected credentials after live CDP sync: owner=%+v mem=%+v solo=%+v", cOwner, cMem, cSolo)
	}

	// Verify SyncFamilyRolesWithOptions(ctx, false) NEVER calls OpenProfileURL (zero browser window launches!)
	openedWindows := 0
	scSilent := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: chromeUD, IsDefaultUserData: true},
		},
		OpenProfileURL: func(_ browserscan.BrowserSpec, _ string, _ string) error {
			openedWindows++
			return nil
		},
	})
	if _, err := scSilent.SyncFamilyRolesWithOptions(context.Background(), false); err != nil {
		t.Fatalf("SyncFamilyRolesWithOptions(false) failed: %v", err)
	}
	if openedWindows != 0 {
		t.Fatalf("expected 0 browser window launches when allowLaunch=false, got %d", openedWindows)
	}
}

func TestScanner_NeverDialsHostDefaultDevToolsActivePort_OrIgnoresEmptyCustomBrowsers(t *testing.T) {
	tmp := t.TempDir()
	fakeLocalApp := filepath.Join(tmp, "FakeLocalAppData")
	t.Setenv("LOCALAPPDATA", fakeLocalApp)
	t.Setenv("AGY_ALLOW_HOST_CDP", "")

	var hostDialAttempts atomic.Int32
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock host cdp: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, aErr := ln.Accept()
			if aErr != nil {
				return
			}
			hostDialAttempts.Add(1)
			_ = conn.Close()
		}
	}()
	_, mockPort, _ := net.SplitHostPort(ln.Addr().String())

	hostChromeUD := filepath.Join(fakeLocalApp, "Google", "Chrome", "User Data")
	writeJSONFile(t, filepath.Join(hostChromeUD, "Local State"), map[string]any{
		"profile": map[string]any{
			"info_cache": map[string]any{
				"Default": map[string]any{"name": "LiveHostUser", "user_name": "live.host@gmail.com"},
			},
		},
	})
	_ = os.MkdirAll(filepath.Join(hostChromeUD, "Default"), 0o755)
	_ = os.WriteFile(filepath.Join(hostChromeUD, "Default", "Preferences"), []byte(`{}`), 0o644)
	_ = os.WriteFile(
		filepath.Join(hostChromeUD, "DevToolsActivePort"),
		[]byte(mockPort+"\n/devtools/browser/fake-host-guid\n"),
		0o644,
	)

	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	_ = vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "live.host@gmail.com",
		AccessToken:  "ya29.live",
		RefreshToken: "1//rt_live",
		ExpiresIn:    3600,
		Expiry:       time.Now().Add(time.Hour),
		Tier:         "PRO",
	})

	// Case 1: Explicit empty CustomBrowsers ([]BrowserSpec{}) MUST mean 0 browsers (never fall back to discoverInstalledBrowsers!)
	scEmpty := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:          vStore,
		AuxDirs:        []string{},
		CustomBrowsers: []browserscan.BrowserSpec{},
	})
	scanSnap, err := scEmpty.Scan(context.Background())
	if err != nil {
		t.Fatalf("scEmpty.Scan failed: %v", err)
	}
	if scanSnap.BrowsersFound != 0 || scanSnap.ProfilesScanned != 0 {
		t.Fatalf("expected 0 browsers scanned when CustomBrowsers is empty slice, got %+v", scanSnap)
	}
	if _, _, matched, _ := scEmpty.OpenURLForEmail(context.Background(), "live.host@gmail.com", "https://example.com"); matched {
		t.Fatal("expected OpenURLForEmail NOT to fall back to installed host browsers when CustomBrowsers is empty slice")
	}
	sumEmpty, err := scEmpty.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scEmpty.SyncFamilyRoles failed: %v", err)
	}
	if sumEmpty.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected 0 DevToolsActivePort dial attempts for empty CustomBrowsers, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumEmpty)
	}

	// Case 2: Nil CustomBrowsers during go test MUST also never discover or dial live host browsers
	scNilInTest := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
	})
	sumNil, err := scNilInTest.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scNilInTest.SyncFamilyRoles failed: %v", err)
	}
	if sumNil.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected 0 DevToolsActivePort dial attempts for nil CustomBrowsers in test binary, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumNil)
	}

	// Case 3: Even if a caller points directly at the host default %LOCALAPPDATA%\Google\Chrome\User Data without opt-in,
	// SyncFamilyRoles MUST refuse to dial DevToolsActivePort so Chrome never pops up "Cho phép gỡ lỗi từ xa?" dialogs!
	scHostDefault := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: hostChromeUD, IsDefaultUserData: true},
		},
	})
	sumHost, err := scHostDefault.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scHostDefault.SyncFamilyRoles failed: %v", err)
	}
	if sumHost.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected 0 DevToolsActivePort dial attempts against live host default User Data dir without explicit opt-in, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumHost)
	}

	// Case 4: RunPeriodicFamilySync MUST NOT automatically dial DevToolsActivePort in background
	pCtx, pCancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer pCancel()
	scHostDefault.RunPeriodicFamilySync(pCtx, 10*time.Millisecond)
	if hostDialAttempts.Load() != 0 {
		t.Fatalf("expected RunPeriodicFamilySync never to dial host DevToolsActivePort, got attempts=%d", hostDialAttempts.Load())
	}

	// Case 5: Win32 extended-length path prefix (\\?\) pointing at host default User Data MUST NOT bypass block
	scExtendedPath := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: `\\?\` + hostChromeUD, IsDefaultUserData: true},
		},
	})
	sumExt, err := scExtendedPath.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scExtendedPath.SyncFamilyRoles failed: %v", err)
	}
	if sumExt.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected 0 DevToolsActivePort dial attempts for \\\\?\\ extended host path, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumExt)
	}

	// Case 6: Other Chromium channels under %LOCALAPPDATA% (e.g. Chrome Canary / Beta / Chromium / Vivaldi) MUST NOT dial
	canaryUD := filepath.Join(fakeLocalApp, "Google", "Chrome SxS", "User Data")
	_ = os.MkdirAll(filepath.Join(canaryUD, "Default"), 0o755)
	_ = os.WriteFile(filepath.Join(canaryUD, "Default", "Preferences"), []byte(`{}`), 0o644)
	_ = os.WriteFile(filepath.Join(canaryUD, "DevToolsActivePort"), []byte(mockPort+"\n/devtools/browser/fake-canary-guid\n"), 0o644)
	scCanary := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome Canary", ExePath: "chrome.exe", UserDataDir: canaryUD, IsDefaultUserData: true},
		},
	})
	sumCanary, err := scCanary.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scCanary.SyncFamilyRoles failed: %v", err)
	}
	if sumCanary.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected 0 DevToolsActivePort dial attempts for Chrome SxS host default User Data, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumCanary)
	}

	// Case 7: Unset LOCALAPPDATA while USERPROFILE points to host user home (%USERPROFILE%\AppData\Local\Google\Chrome\User Data)
	fakeHome := filepath.Join(tmp, "FakeUserHome")
	homeChromeUD := filepath.Join(fakeHome, "AppData", "Local", "Google", "Chrome", "User Data")
	_ = os.MkdirAll(filepath.Join(homeChromeUD, "Default"), 0o755)
	_ = os.WriteFile(filepath.Join(homeChromeUD, "Default", "Preferences"), []byte(`{}`), 0o644)
	_ = os.WriteFile(filepath.Join(homeChromeUD, "DevToolsActivePort"), []byte(mockPort+"\n/devtools/browser/fake-home-guid\n"), 0o644)
	t.Setenv("LOCALAPPDATA", "")
	t.Setenv("USERPROFILE", fakeHome)
	scNoLocalAppEnv := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: homeChromeUD, IsDefaultUserData: true},
		},
	})
	sumNoEnv, err := scNoLocalAppEnv.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scNoLocalAppEnv.SyncFamilyRoles failed: %v", err)
	}
	if sumNoEnv.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected 0 DevToolsActivePort dial attempts when LOCALAPPDATA is unset, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumNoEnv)
	}

	// Case 8: NTFS directory junction / symlink alias pointing to host default User Data MUST NOT bypass block
	t.Setenv("LOCALAPPDATA", fakeLocalApp)
	if runtime.GOOS == "windows" {
		junctionUD := filepath.Join(tmp, "ChromeJunctionAlias")
		if err := exec.Command("cmd", "/c", "mklink", "/J", junctionUD, hostChromeUD).Run(); err == nil {
			defer os.Remove(junctionUD)
			scJunction := browserscan.NewScanner(browserscan.ScannerConfig{
				Store: vStore,
				CustomBrowsers: []browserscan.BrowserSpec{
					{Name: "Google Chrome", ExePath: "chrome.exe", UserDataDir: junctionUD, IsDefaultUserData: false},
				},
			})
			sumJunction, jErr := scJunction.SyncFamilyRoles(context.Background())
			if jErr != nil {
				t.Fatalf("scJunction.SyncFamilyRoles failed: %v", jErr)
			}
			if sumJunction.Available || hostDialAttempts.Load() != 0 {
				t.Fatalf("expected 0 DevToolsActivePort dial attempts via NTFS junction alias, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumJunction)
			}
		}
	}

	// Case 9: Any custom/portable directory whose DevToolsActivePort points to port 9222 MUST NEVER dial 127.0.0.1:9222
	portable9222UD := filepath.Join(tmp, "PortableChrome9222")
	_ = os.MkdirAll(filepath.Join(portable9222UD, "Default"), 0o755)
	_ = os.WriteFile(filepath.Join(portable9222UD, "Default", "Preferences"), []byte(`{}`), 0o644)
	_ = os.WriteFile(filepath.Join(portable9222UD, "DevToolsActivePort"), []byte("9222\n/devtools/browser/fake-9222-guid\n"), 0o644)
	scPort9222 := browserscan.NewScanner(browserscan.ScannerConfig{
		Store: vStore,
		CustomBrowsers: []browserscan.BrowserSpec{
			{Name: "Portable Chrome", ExePath: "chrome.exe", UserDataDir: portable9222UD, IsDefaultUserData: false},
		},
	})
	t09222 := time.Now()
	sum9222, err := scPort9222.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scPort9222.SyncFamilyRoles failed: %v", err)
	}
	if elapsed9222 := time.Since(t09222); elapsed9222 > 500*time.Millisecond {
		t.Fatalf("expected port 9222 block to reject immediately before TCP dial, took %v", elapsed9222)
	}
	if sum9222.Available || !strings.Contains(sum9222.Note, "Đã tắt kết nối tự động") {
		t.Fatalf("expected port 9222 DevToolsActivePort to be blocked with safety note, got %+v", sum9222)
	}

	// Case 10: Setting AGY_ALLOW_HOST_CDP=1 in environment MUST NOT re-enable dialing host default User Data
	t.Setenv("AGY_ALLOW_HOST_CDP", "1")
	sumEnvBypass, err := scHostDefault.SyncFamilyRoles(context.Background())
	if err != nil {
		t.Fatalf("scHostDefault with AGY_ALLOW_HOST_CDP=1 failed: %v", err)
	}
	if sumEnvBypass.Available || hostDialAttempts.Load() != 0 {
		t.Fatalf("expected AGY_ALLOW_HOST_CDP=1 NOT to dial host default User Data, got attempts=%d sum=%+v", hostDialAttempts.Load(), sumEnvBypass)
	}
}
