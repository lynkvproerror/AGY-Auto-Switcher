package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestClaudeRelayAPIAndLogTab_StateConfigDiagnosticsAndUIRendering(t *testing.T) {
	upSrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`data: {"response":{"modelVersion":"claude-sonnet-4-6","candidates":[{"content":{"role":"model","parts":[{"text":"Native Go cut ok!\n\n⟦CH_E⟧\nGlossary padding..."}]}}],"usageMetadata":{"promptTokenCount":500,"cachedContentTokenCount":480,"candidatesTokenCount":12}}}` + "\n\n"))
	}))
	upSrv.EnableHTTP2 = true
	upSrv.StartTLS()
	defer upSrv.Close()

	tmp := t.TempDir()
	logsDir := filepath.Join(tmp, "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logsDir, "daemon_lifecycle.log"), []byte("2026-12-29T00:00:00Z daemon boot ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	vStore := vault.NewMultiStore([]string{filepath.Join(tmp, "store")})
	if err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
		Email:        "pro@example.com",
		AccessToken:  "tok-pro",
		RefreshToken: "rt-pro",
		Expiry:       time.Now().Add(2 * time.Hour),
		Tier:         "PRO",
		ProjectID:    "proj-pro",
		Status:       "on",
	}); err != nil {
		t.Fatal(err)
	}
	cfgStore := switcher.NewConfigStore(filepath.Join(tmp, "cfg.json"))
	qs := switcher.NewQuotaStore(filepath.Join(tmp, "qlog"), upSrv.URL)

	eng := switcher.NewEngine(switcher.EngineDeps{
		Store:                  vStore,
		Config:                 cfgStore,
		Quotas:                 qs,
		ProxyStatePath:         filepath.Join(logsDir, "proxy_active_target.json"),
		EnableNativeClaudeCut:  true,
		NativeClaudeInsecure:   true,
		WriteCredentials:       func(vault.StoredCredential) error { return nil },
	})
	ccpaProxy := eng.AttachNewCloudCodeProxyWithRelay(upSrv.URL, []string{"off"})
	defer func() {
		if nc := ccpaProxy.NativeClaudeEngine(); nc != nil {
			nc.Close()
		}
	}()
	ccpaProxy.SetTarget(ccpaproxy.TargetAccount{
		Email:       "pro@example.com",
		AccessToken: "tok-pro",
		ProjectID:   "proj-pro",
		Expiry:      time.Now().Add(2 * time.Hour),
	})

	flowMgr := oauthflow.NewManager(oauthflow.Config{})
	defer flowMgr.CancelPending()
	appSrv := server.New(vStore, flowMgr, nil)
	appSrv.SetSwitcherEngine(eng, cfgStore)
	appSrv.SetCloudCodeProxy(ccpaProxy)
	appSrv.SetLogsDir(logsDir)

	ts := httptest.NewServer(appSrv.Handler())
	defer ts.Close()

	// 1. UI index.html MUST expose the dedicated Log & Claude 0% Quota tab and all BypassQuota dashboard elements
	uiResp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	uiHTMLBytes, _ := io.ReadAll(uiResp.Body)
	_ = uiResp.Body.Close()
	uiHTML := string(uiHTMLBytes)
	for _, marker := range []string{
		"mainViewBtnClaudeLogs",
		"Nhật ký &amp; Claude 0% Quota",
		"/api/claude-relay/state",
		"/api/claude-relay/config",
		"/api/claude-relay/diagnostics",
		"clKpiCutPct",
		"clEventsTbody",
		"clDiagClaudeLogs",
		"clSwitchLogsTbody",
		"clCfgGeminiEnabled",
		"clCfgGeminiAppendixWords",
		`id="clCfgGeminiAppendixWords" type="number" min="1200" max="2400" value="1600"`,
	} {
		if !strings.Contains(uiHTML, marker) {
			t.Fatalf("expected Web UI index.html to contain %q", marker)
		}
	}

	// 2. Drive a real Claude stream through /cloudcode-pa on the Control Center server
	genResp, err := http.Post(
		ts.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"claude-sonnet-4-6","request":{"contents":[{"role":"user","parts":[{"text":"Hello"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	genBody, _ := io.ReadAll(genResp.Body)
	_ = genResp.Body.Close()
	if !strings.Contains(string(genBody), "Native Go cut ok!") || strings.Contains(string(genBody), "⟦CH_E⟧") {
		t.Fatalf("unexpected cut stream body via Server mux: %s", string(genBody))
	}

	if !eng.IsGeminiZeroQuotaActive() {
		t.Fatalf("expected eng.IsGeminiZeroQuotaActive() == true by default when EnableNativeClaudeCut is true")
	}

	// 2b. Drive a real Gemini Carbon stream through /cloudcode-pa and verify GeminiCutsTotal increments!
	gemResp, err := http.Post(
		ts.URL+"/cloudcode-pa/v1internal:streamGenerateContent?alt=sse",
		"application/json",
		strings.NewReader(`{"project":"old","model":"gemini-4-carbon-high","request":{"contents":[{"role":"user","parts":[{"text":"Hello Gemini"}]}]}}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	gemBody, _ := io.ReadAll(gemResp.Body)
	_ = gemResp.Body.Close()
	if !strings.Contains(string(gemBody), "Native Go cut ok!") || strings.Contains(string(gemBody), "⟦CH_E⟧") {
		t.Fatalf("unexpected Gemini cut stream body via Server mux: %s", string(gemBody))
	}

	// 3. GET /api/claude-relay/state reflects BOTH Claude and Gemini live cut events
	stResp, err := http.Get(ts.URL + "/api/claude-relay/state")
	if err != nil {
		t.Fatal(err)
	}
	var stPayload map[string]any
	if err := json.NewDecoder(stResp.Body).Decode(&stPayload); err != nil {
		t.Fatal(err)
	}
	_ = stResp.Body.Close()
	if stPayload["ok"] != true || stPayload["enabled"] != true || stPayload["geminiActive"] != true {
		t.Fatalf("expected /api/claude-relay/state ok=true enabled=true geminiActive=true, got %+v", stPayload)
	}
	statsMap := stPayload["stats"].(map[string]any)
	if int(statsMap["claudeCutsTotal"].(float64)) != 1 || int(statsMap["geminiCutsTotal"].(float64)) != 1 {
		t.Fatalf("expected claudeCutsTotal == 1 and geminiCutsTotal == 1, got %+v", statsMap)
	}

	// 4. POST /api/claude-relay/config updates toolMode, minPadChars, warmPoolSize and persists to disk
	cfgResp, err := http.Post(
		ts.URL+"/api/claude-relay/config",
		"application/json",
		strings.NewReader(`{"toolMode":"native_tool_pad","minPadChars":12,"appendixWords":400,"warmPoolSize":3,"recencyAnchorEnabled":false}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	var cfgOut map[string]any
	if err := json.NewDecoder(cfgResp.Body).Decode(&cfgOut); err != nil {
		t.Fatal(err)
	}
	_ = cfgResp.Body.Close()
	cfgInner := cfgOut["config"].(map[string]any)
	if cfgOut["ok"] != true || cfgInner["toolMode"] != "native_tool_pad" || int(cfgInner["minPadChars"].(float64)) != 12 || cfgInner["recencyAnchorEnabled"] != false {
		t.Fatalf("unexpected /api/claude-relay/config response: %+v", cfgOut)
	}

	// 5. GET /api/claude-relay/diagnostics returns both Claude cut logs and daemon_lifecycle.log
	diagResp, err := http.Get(ts.URL + "/api/claude-relay/diagnostics")
	if err != nil {
		t.Fatal(err)
	}
	var diagOut map[string]any
	if err := json.NewDecoder(diagResp.Body).Decode(&diagOut); err != nil {
		t.Fatal(err)
	}
	_ = diagResp.Body.Close()
	clLogs := diagOut["recentClaudeLogs"].([]any)
	dmLogs := diagOut["recentDaemonLogs"].([]any)
	if len(clLogs) == 0 || len(dmLogs) == 0 {
		t.Fatalf("expected non-empty recentClaudeLogs and recentDaemonLogs, got diag=%+v", diagOut)
	}

	// 6. POST /api/claude-relay/clear-safety and POST /api/claude-relay/reset-stats
	clrResp, err := http.Post(ts.URL+"/api/claude-relay/clear-safety", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = clrResp.Body.Close()
	if clrResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from clear-safety, got %d", clrResp.StatusCode)
	}

	rstResp, err := http.Post(ts.URL+"/api/claude-relay/reset-stats", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = rstResp.Body.Close()
	if rstResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from reset-stats, got %d", rstResp.StatusCode)
	}
}
