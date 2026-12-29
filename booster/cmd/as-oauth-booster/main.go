//go:generate go run gen_rsrc.go

package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"as-oauth-booster/internal/autostart"
	"as-oauth-booster/internal/browserscan"
	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/guiwatch"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/lifecycle"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/pecred"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/uisync"
	"as-oauth-booster/internal/vault"
)

const boosterVersion = "2.0.0-purego"

const asyncToggleEvacuationTimeout = 25 * time.Minute

func dispatchAutoSwitchToggleEvacuation(parentCtx context.Context, swEngine *switcher.Engine, updated switcher.Config) {
	if !updated.AutoSwitchEnabled || swEngine == nil {
		return
	}
	anyTierDisabled := !updated.AllowUltra || !updated.AllowPro || !updated.AllowTrial || !updated.AllowFree
	needUltra := updated.PreferUltra && updated.AllowUltra
	if !anyTierDisabled && !needUltra {
		return
	}
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	go func(checkDisabled, checkUltra bool) {
		uCtx, cancel := context.WithTimeout(parentCtx, asyncToggleEvacuationTimeout)
		defer cancel()
		if checkDisabled {
			if evac, _, _ := swEngine.EvacuateIfActiveTierDisabled(uCtx); evac {
				return
			}
		}
		if checkUltra {
			_, _, _ = swEngine.PromoteToUltraIfPreferred(uCtx)
		}
	}(anyTierDisabled, needUltra)
}

func openBrowserURL(targetURL string) error {
	cleanURL, err := switcher.ValidateMediumIntegrityURL(targetURL)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		return switcher.OpenMediumIntegrityURL(cleanURL)
	}
	return nil
}

func resolveDesktopAppWindowCommand(
	targetURL string,
	getenv func(string) string,
	statFn func(string) (os.FileInfo, error),
	tempDir string,
) (exePath string, args []string, profileDir string, ok bool) {
	if getenv == nil {
		getenv = os.Getenv
	}
	if statFn == nil {
		statFn = os.Stat
	}
	if strings.TrimSpace(tempDir) == "" {
		tempDir = os.TempDir()
	}

	type candidate struct {
		exePath     string
		profileSlug string
	}
	var edgeCandidates, chromeCandidates []candidate
	for _, envName := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := strings.TrimSpace(getenv(envName)); base != "" {
			edgeCandidates = append(edgeCandidates, candidate{
				exePath:     filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				profileSlug: "control-center-edge-profile",
			})
			chromeCandidates = append(chromeCandidates, candidate{
				exePath:     filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				profileSlug: "control-center-chrome-profile",
			})
		}
	}

	for _, c := range append(edgeCandidates, chromeCandidates...) {
		if st, err := statFn(c.exePath); err == nil && !st.IsDir() {
			appProfileDir := filepath.Join(tempDir, "agy-"+c.profileSlug)
			if localApp := strings.TrimSpace(getenv("LOCALAPPDATA")); localApp != "" {
				appProfileDir = filepath.Join(localApp, "AGY-OAuth-Booster", c.profileSlug)
			}
			return c.exePath, []string{
				"--app=" + targetURL,
				"--window-size=1120,820",
				"--no-first-run",
				"--no-default-browser-check",
				"--user-data-dir=" + appProfileDir,
			}, appProfileDir, true
		}
	}
	return "", nil, "", false
}

// openDesktopAppWindow opens targetURL in a frameless Edge/Chrome --app window on Windows, falling back to default browser.
// Prefers Microsoft Edge across all install locations and isolates both Edge and Chrome inside dedicated app profile
// directories so it never touches the user's live default browser User Data.
func openDesktopAppWindowLauncher(
	targetURL string,
	resolveFn func(cleanURL string) (exePath string, args []string, profileDir string, ok bool),
) error {
	cleanURL, err := switcher.ValidateMediumIntegrityURL(targetURL)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" && resolveFn != nil {
		if exePath, args, profileDir, ok := resolveFn(cleanURL); ok {
			_ = os.MkdirAll(profileDir, 0o755)
			return switcher.StartMediumIntegrityProcess(exePath, args, "")
		}
	}
	return openBrowserURL(cleanURL)
}

func openDesktopAppWindow(targetURL string) error {
	return openDesktopAppWindowLauncher(targetURL, func(cleanURL string) (string, []string, string, bool) {
		return resolveDesktopAppWindowCommand(cleanURL, os.Getenv, os.Stat, os.TempDir())
	})
}

func requestExistingDaemonShowWindow(uiURL string) bool {
	systray.AllowForegroundActivation()
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Post(strings.TrimRight(uiURL, "/")+"/api/window/show", "application/json", strings.NewReader("{}"))
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func resolveDefaultRepoRoot() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		if _, statErr := os.Stat(filepath.Join(dir, "accounts_store")); statErr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if _, statErr := os.Stat(filepath.Join(parent, "accounts_store")); statErr == nil {
			return parent
		}
	}
	cwd, _ := os.Getwd()
	return cwd
}

func shouldDaemonCheckUIPI(port int, importFile string, shortLivedCLI bool) bool {
	return port != 0 && strings.TrimSpace(importFile) == "" && !shortLivedCLI
}

func resolveClaudeRelayURLs(flagVal string) []string {
	trimmed := strings.TrimSpace(flagVal)
	switch strings.ToLower(trimmed) {
	case "off", "none", "false", "0", "disable", "disabled":
		return []string{"off"}
	}
	if trimmed == "" {
		return ccpaproxy.DefaultClaudeRelayCandidates()
	}
	seen := make(map[string]bool, 4)
	var out []string
	for _, part := range strings.Split(trimmed, ",") {
		u := strings.TrimRight(strings.TrimSpace(part), "/")
		if u == "" {
			continue
		}
		low := strings.ToLower(u)
		if strings.HasSuffix(low, ccpaproxy.DefaultMountPrefix) {
			u = strings.TrimRight(u[:len(u)-len(ccpaproxy.DefaultMountPrefix)], "/")
			low = strings.ToLower(u)
		}
		if !seen[low] {
			seen[low] = true
			out = append(out, u)
		}
	}
	return out
}

func main() {
	var (
		showVersion      = flag.Bool("version", false, "In phiên bản AGY Auto Switcher Pure-Go")
		repoRoot         = flag.String("repo", resolveDefaultRepoRoot(), "Thư mục gốc AGY-Auto-Switcher")
		port             = flag.Int("port", 18990, "Cổng Control Center cục bộ (127.0.0.1)")
		noBrowser        = flag.Bool("no-browser", false, "Chạy nền không mở cửa sổ Control Center khi khởi động")
		noTray           = flag.Bool("no-tray", false, "Tắt biểu tượng khay hệ thống Windows (Taskbar System Tray)")
		appWindow        = flag.Bool("app-window", true, "Mở cửa sổ Desktop gọn (--app) thay vì tab trình duyệt")
		preparePro       = flag.Bool("prepare-pro", false, "Cờ tương thích cũ (đồng bộ kho rồi thoát — không cần binary patch)")
		production       = flag.Bool("production", false, "Chế độ chạy thật 100% (chỉ dùng kho thật, bỏ qua sandbox_runtime)")
		cleanupDrafts    = flag.Bool("cleanup-drafts", false, "Dọn ngay toàn bộ thẻ nháp [Cần OAuth] rồi thoát")
		enableAutostart  = flag.Bool("enable-autostart", false, "Đăng ký tự khởi động ngầm cùng Windows rồi thoát")
		disableAutostart = flag.Bool("disable-autostart", false, "Gỡ bỏ tự khởi động cùng Windows rồi thoát")
		elevatedRelaunch = flag.Bool("elevated-relaunch", false, "Cờ nội bộ đánh dấu tiến trình đã tự nâng quyền UIPI")
		importFile       = flag.String("import-file", "", "Đường dẫn tệp chứa refresh_token / JSON cần nạp hàng loạt")
		proxyURL         = flag.String("proxy", "", "Proxy HTTP/HTTPS tùy chọn (VD: http://127.0.0.1:7890)")
		claudeRelayURL   = flag.String("claude-relay-url", "", "URL BypassQuota Relay Co-op (mặc định tự dò 127.0.0.1:18995, 127.0.0.1:18991; truyền 'off' để tắt)")
		watchdogMode     = flag.Bool("watchdog", false, "Chế độ nội bộ: tiến trình giám sát tự hồi sinh daemon khi crash")
		watchdogEnsure   = flag.Bool("watchdog-ensure", false, "Chế độ nội bộ: kiểm tra nhanh <5ms từ Task Scheduler hồi sinh daemon/watchdog")
		restartDaemon    = flag.Bool("restart", false, "Khởi động lại nóng daemon AGY Auto Switcher trên cổng hiện tại mà không ngắt Antigravity")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("AGY Auto Switcher Pure-Go v%s\n", boosterVersion)
		return
	}

	selfExe, _ := os.Executable()
	if *restartDaemon {
		if err := runRestartDaemonCommand(selfExe, *repoRoot, *port, *elevatedRelaunch); err != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Khởi động lại daemon thất bại: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] Đã khởi động lại nóng AGY Auto Switcher trên cổng %d.\n", *port)
		return
	}
	if *watchdogEnsure {
		runWatchdogEnsureOnce(selfExe, *repoRoot, *port)
		return
	}
	if *watchdogMode {
		runWatchdogMode(selfExe, *repoRoot, *port)
		return
	}
	logsDir := lifecycleLogsDir(*repoRoot)
	autostartMgr := autostart.NewManager(autostart.Config{
		ExePath:            selfExe,
		WorkDir:            *repoRoot,
		Args:               []string{"--production", "--no-browser"},
		OptOutPath:         filepath.Join(logsDir, "autostart_optout.flag"),
		SyncScheduledTasks: true,
		TaskStampPath:      filepath.Join(logsDir, "autostart_tasks.sha256"),
		Port:               *port,
	})
	if *enableAutostart {
		st, err := autostartMgr.SetEnabled(true)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Không thể bật tự khởi động cùng Windows: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] Đã bật tự khởi động ngầm cùng Windows (%s).\n", st.LauncherName)
		return
	}
	if *disableAutostart {
		if _, err := autostartMgr.SetEnabled(false); err != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Không thể tắt tự khởi động cùng Windows: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("[OK] Đã gỡ bỏ tự khởi động cùng Windows.")
		return
	}

	stores := vault.DiscoverDefaultStores(*repoRoot)
	if *production {
		stores = vault.DiscoverProductionStores(*repoRoot)
	}
	vStore := vault.NewMultiStore(stores)

	if *preparePro {
		synced, _ := vStore.SyncExistingAccountsAcrossStores()
		fmt.Printf("[OK] AGY Pure-Go Engine v%s sẵn sàng (đã đồng bộ %d tệp tài khoản, 0 binary patch).\n", boosterVersion, synced)
		return
	}

	if *cleanupDrafts {
		res, cleanErr := vStore.CleanupUnauthDrafts()
		if cleanErr != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Dọn thẻ nháp thất bại: %v\n", cleanErr)
			os.Exit(1)
		}
		fmt.Printf("[OK] Đã dọn sạch %d tệp thẻ nháp [Cần OAuth] trên %d kho lưu trữ.\n", res.RemovedCount, len(stores))
		return
	}

	shortLivedCLI := *showVersion || *enableAutostart || *disableAutostart || *preparePro || *cleanupDrafts
	selfRID := switcher.CurrentProcessIntegrityRID()

	var singletonLock *idlegate.SingletonLock
	var singletonMu sync.Mutex
	releaseSingleton := func() {
		singletonMu.Lock()
		defer singletonMu.Unlock()
		if singletonLock != nil {
			_ = singletonLock.Close()
			singletonLock = nil
		}
	}

	if *importFile == "" && *port != 0 {
		maxTries := 1
		if *elevatedRelaunch {
			maxTries = 30
		}
		var alreadyRunning bool
		var lockErr error
		for attempt := 0; attempt < maxTries; attempt++ {
			singletonLock, alreadyRunning, lockErr = idlegate.AcquireSingletonMutex(idlegate.DefaultBoosterSingletonMutexName())
			if !alreadyRunning || attempt == maxTries-1 {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if lockErr != nil {
			fmt.Fprintf(os.Stderr, "[CẢNH BÁO] Không thể kiểm tra singleton: %v\n", lockErr)
		} else if alreadyRunning {
			uiURL := fmt.Sprintf("http://127.0.0.1:%d", *port)
			fmt.Printf("[INFO] AGY Auto Switcher Pure-Go đã đang chạy tại %s -> mở cửa sổ điều khiển.\n", uiURL)
			if *production || *port == 18990 {
				// A manual launch while the daemon runs means the user wants it alive: re-arm supervision.
				_ = lifecycle.ClearUserQuit(logsDir)
				ensureWatchdogRunning(selfExe, *repoRoot, *port, lifecycle.New(logsDir, "launcher"))
			}
			if !*noBrowser {
				if *appWindow {
					if !requestExistingDaemonShowWindow(uiURL) {
						_ = systray.ShowExistingOrLaunch(uiURL, openDesktopAppWindow)
					}
				} else {
					_ = openBrowserURL(uiURL)
				}
			}
			return
		} else if singletonLock != nil {
			defer releaseSingleton()
		}
	}

	if shouldDaemonCheckUIPI(*port, *importFile, shortLivedCLI) && selfExe != "" {
		targetRID := switcher.MaxRunningTargetIntegrityRID()
		silentAdmin := switcher.IsAdminSplitTokenWithSilentElevation()
		if switcher.ShouldRelaunchForUIPI(selfRID, targetRID, silentAdmin, *elevatedRelaunch) {
			releaseSingleton()
			if rErr := switcher.RelaunchSelfElevated(selfExe, switcher.BuildElevatedRelaunchArgs(os.Args[1:]), *repoRoot); rErr == nil {
				lifecycle.New(logsDir, "daemon").Logf("startup UIPI self-elevation handed off (selfRID=0x%x targetRID=0x%x)", selfRID, targetRID)
				return
			} else {
				lifecycle.New(logsDir, "daemon").Logf("startup UIPI self-elevation failed: %v -> continuing at current IL", rErr)
			}
			if *importFile == "" && *port != 0 {
				reLock, reAlready, reErr := idlegate.AcquireSingletonMutex(idlegate.DefaultBoosterSingletonMutexName())
				if reErr == nil && reAlready {
					return
				}
				singletonMu.Lock()
				singletonLock = reLock
				singletonMu.Unlock()
			}
		}
	}

	// ---- SDD 050: lifecycle journal, crash capture, autostart self-heal, watchdog supervision ----
	var lifeLog *lifecycle.Logger
	isDaemon := shouldDaemonCheckUIPI(*port, *importFile, shortLivedCLI)
	isSupervisedDaemon := isDaemon && (*production || *port == 18990)
	if isDaemon {
		lifeLog = lifecycle.New(logsDir, "daemon")
		if crashF, cErr := lifeLog.InstallCrashOutput(); cErr == nil {
			defer crashF.Close()
		}
		lifeLog.Logf("daemon start v%s integrityRID=0x%x elevatedRelaunch=%v production=%v args=%q",
			boosterVersion, switcher.CurrentProcessIntegrityRID(), *elevatedRelaunch, *production, os.Args[1:])
		defer func() {
			if r := recover(); r != nil {
				lifeLog.Logf("daemon PANIC on main goroutine: %v", r)
				panic(r)
			}
			lifeLog.Logf("daemon main returned")
		}()
		if isSupervisedDaemon {
			_ = lifecycle.ClearUserQuit(logsDir)
		}
	}
	fatalExit := func(format string, a ...any) {
		msg := fmt.Sprintf(format, a...)
		fmt.Fprintln(os.Stderr, msg)
		lifeLog.Logf("daemon FATAL exit(1): %s", msg)
		os.Exit(1)
	}

	oauthCachePath := filepath.Join(*repoRoot, "accounts_store", "oauth_client_cache.json")
	creds, err := pecred.DiscoverCredentialsWithCache(*repoRoot, oauthCachePath)
	if err != nil {
		fatalExit("[LỖI] Không thể nạp cấu hình OAuth từ cài đặt Antigravity: %v", err)
	}

	var (
		swEngine  *switcher.Engine
		healthMon *vault.HealthMonitor
	)
	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     creds.ClientID,
		ClientSecret: creds.ClientSecret,
		OnAuthorized: func(acc oauthflow.AuthorizedAccount) error {
			err := vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        acc.Email,
				AccessToken:  acc.AccessToken,
				RefreshToken: acc.RefreshToken,
				IDToken:      acc.IDToken,
				ExpiresIn:    acc.ExpiresIn,
				Expiry:       acc.Expiry,
				Tier:         acc.Tier,
			})
			if err == nil {
				if healthMon != nil {
					healthMon.RecordOutcome(acc.Email, acc.Expiry, true, nil)
				}
				if swEngine != nil {
					go func(em string) {
						rCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
						_, _ = swEngine.RefreshQuotas(rCtx, em)
						cancel()
						swEngine.TriggerAutoPrimeAsync()
					}(acc.Email)
				}
			}
			return err
		},
	})
	defer flowMgr.CancelPending()

	if *importFile != "" {
		raw, readErr := os.ReadFile(*importFile)
		if readErr != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Không đọc được tệp %s: %v\n", *importFile, readErr)
			os.Exit(1)
		}
		report := flowMgr.BatchImportTokens(context.Background(), string(raw), *proxyURL)
		fmt.Printf("[OK] Nạp hoàn tất: %d thành công, %d thất bại.\n", len(report.Imported), len(report.Failed))
		if len(report.Imported) == 0 && len(report.Failed) > 0 {
			os.Exit(1)
		}
		return
	}

	watchCtx, cancelWatch := context.WithCancel(context.Background())
	defer cancelWatch()
	if isSupervisedDaemon {
		go superviseWatchdog(watchCtx, selfExe, *repoRoot, *port, lifeLog, 15*time.Second)
	}

	delTracker := vault.NewDeleteSyncTracker(vStore)

	timelineDirs := guiwatch.DiscoverTimelineDirs(*repoRoot, stores...)
	historyDirs := guiwatch.DiscoverActiveThreadHistoryDirs(*repoRoot, stores...)
	cfgStore := switcher.NewConfigStore(filepath.Join(*repoRoot, "switcher_config.json"))
	_, _ = cfgStore.EnsureRecommendedSplitDefault()
	quotaStore := switcher.NewQuotaStore(filepath.Join(*repoRoot, "logs", "quota_log"), "")
	continuityCoord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		HistoryDirs:         historyDirs,
		OnModelIncompatible: quotaStore.RecordUnsupportedModel,
	})

	idleGate, gateErr := idlegate.NewGate(idlegate.NewDetector(), idlegate.GateConfig{
		PollInterval:    500 * time.Millisecond,
		ReleaseDebounce: 6000 * time.Millisecond,
		Enabled:         true,
	})
	if gateErr != nil {
		fmt.Fprintf(os.Stderr, "[CẢNH BÁO] Không khởi tạo được Safe Idle-Gate: %v\n", gateErr)
	} else {
		go idleGate.Run(watchCtx)
	}
	go delTracker.Run(watchCtx, 750*time.Millisecond)

	healthMon = vault.NewHealthMonitor(vStore, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		return flowMgr.RefreshAccessToken(ctx, rt, *proxyURL)
	})
	go healthMon.Run(watchCtx, 15*time.Minute)

	uiSyncHub := uisync.NewHub()
	var trayMgr *systray.Manager

	swEngine = switcher.NewEngine(switcher.EngineDeps{
		Store:          vStore,
		Config:         cfgStore,
		Quotas:         quotaStore,
		IdleGate:       idleGate,
		Health:         healthMon,
		TimelineDirs:   timelineDirs,
		ProxyStatePath:        filepath.Join(*repoRoot, "logs", "proxy_active_target.json"),
		EnableNativeClaudeCut: true,
		NativeClaudeLogsDir:   logsDir,
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, *proxyURL)
		},
		CapturePreSwitch: func(ctx context.Context) int {
			return len(continuityCoord.CapturePreSwitchSnapshot(ctx))
		},
		CapturePreHotSwap: func(ctx context.Context) {
			continuityCoord.CapturePreHotSwap(ctx)
		},
		OnSwitched: func(targetEmail string) {
			go continuityCoord.HandleSwitchTransition(watchCtx, targetEmail)
		},
		OnHotSwitched: func(targetEmail string) {
			go continuityCoord.HandleHotSwapTransition(watchCtx, targetEmail)
		},
		OnUISync: func(email string) {
			uiSyncHub.Notify(email)
			if trayMgr != nil {
				trayMgr.RefreshTooltip()
			}
		},
		OnUISyncWithOverride: func(email string, override bool) {
			uiSyncHub.NotifyWithOverride(email, override)
			if trayMgr != nil {
				trayMgr.RefreshTooltip()
			}
		},
		OnUIProfile: func(email string, displayName string, avatarURL string) {
			uiSyncHub.SetProfile(email, displayName, avatarURL)
		},
	})
	ccpaProxy := swEngine.AttachNewCloudCodeProxyWithRelay("", resolveClaudeRelayURLs(*claudeRelayURL))
	uiSyncHub.SeedEmailWithOverride(swEngine.InitialActiveEmail(), swEngine.IsDeferredWinCredPending())
	go swEngine.Run(watchCtx)

	ln, err := listenDaemonTCP(*port, 5*time.Second)
	if err != nil {
		fatalExit("[LỖI] Không thể mở cổng cục bộ 127.0.0.1:%d: %v", *port, err)
	}

	browserScanner := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:     vStore,
		Flow:      flowMgr,
		Quotas:    quotaStore,
		Config:    cfgStore,
		CachePath: filepath.Join(*repoRoot, "logs", "browser_scan_verdicts.json"),
		AuxDirs:   browserscan.DefaultAuxTokenDirs(*repoRoot),
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, *proxyURL)
		},
	})
	go func() {
		scanCtx, cancel := context.WithTimeout(watchCtx, 30*time.Second)
		defer cancel()
		_, _ = browserScanner.Scan(scanCtx)
	}()

	uiURL := fmt.Sprintf("http://%s", ln.Addr().String())
	uiBridgeMgr := uisync.NewBridgeManager(uisync.BridgeConfig{
		AsarPath:   uisync.DefaultAntigravityAsarPath(),
		BoosterURL: uiURL,
	})
	go uiBridgeMgr.RunAutoApplyWatcher(watchCtx)

	appSrv := server.New(vStore, flowMgr, openBrowserURL)
	appSrv.SetIdleGate(idleGate)
	appSrv.SetDeleteTracker(delTracker)
	appSrv.SetContinuityCoordinator(continuityCoord)
	appSrv.SetHealthMonitor(healthMon)
	appSrv.SetSwitcherEngine(swEngine, cfgStore)
	appSrv.SetBrowserScanner(browserScanner)
	appSrv.SetUISync(uiSyncHub, uiBridgeMgr)
	appSrv.SetCloudCodeProxy(ccpaProxy)
	appSrv.SetLogsDir(logsDir)
	appSrv.SetAutostartManager(autostartMgr)
	appSrv.SetCreditsQuerier(idlegate.QueryDefaultUserStatusSummary)

	quitCh := make(chan string, 1)
	appSrv.SetRestartHandler(func() {
		select {
		case quitCh <- "api-restart":
		default:
		}
	})
	if !*noTray {
		buildMenuState := func() systray.MenuState {
			var activeEmail string
			if swEngine != nil {
				activeEmail = swEngine.Status().ActiveEmail
			}
			autoEnabled := true
			if cfgStore != nil {
				autoEnabled = cfgStore.Get().AutoSwitchEnabled
			}
			var startSt autostart.Status
			if autostartMgr != nil {
				startSt = autostartMgr.Status()
			}
			return systray.MenuState{
				ActiveEmail:        activeEmail,
				AutoSwitchEnabled:  autoEnabled,
				AutostartSupported: startSt.Supported,
				AutostartEnabled:   startSt.Enabled,
			}
		}

		trayMgr = systray.New(systray.Config{
			Tooltip:                  systray.FormatTrayTooltip(buildMenuState(), uiURL),
			UIURL:                    uiURL,
			AttachInteractiveDesktop: true,
			PromoteOnTaskbar:         true,
			OpenAppWindow:            openDesktopAppWindow,
			OpenBrowserTab: openBrowserURL,
			StateProvider:  buildMenuState,
			OnToggleAutoSwitch: func() (bool, error) {
				updated, uErr := cfgStore.Modify(func(cur switcher.Config) switcher.Config {
					cur.AutoSwitchEnabled = !cur.AutoSwitchEnabled
					return cur
				})
				if uErr == nil {
					dispatchAutoSwitchToggleEvacuation(watchCtx, swEngine, updated)
				}
				return updated.AutoSwitchEnabled, uErr
			},
			OnToggleAutostart: func() (bool, error) {
				cur := autostartMgr.Status()
				next, sErr := autostartMgr.SetEnabled(!cur.Enabled)
				return next.Enabled, sErr
			},
			OnRefreshQuotas: func() {
				go func() {
					rCtx, cancel := context.WithTimeout(watchCtx, 3*time.Minute)
					defer cancel()
					_, _ = swEngine.RefreshQuotas(rCtx, "")
					swEngine.TriggerAutoPrimeAsync()
				}()
			},
			OnQuitReason: func(reason string) {
				select {
				case quitCh <- reason:
				default:
				}
			},
		})
		if trayErr := trayMgr.Start(watchCtx); trayErr != nil {
			fmt.Fprintf(os.Stderr, "[CẢNH BÁO] Không khởi tạo được biểu tượng khay hệ thống: %v\n", trayErr)
		} else {
			defer trayMgr.Close()
			appSrv.SetSystrayController(trayMgr)
			go func() {
				ticker := time.NewTicker(10 * time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-watchCtx.Done():
						return
					case <-ticker.C:
						trayMgr.RefreshTooltip()
					}
				}
			}()
		}
	}

	httpSrv := &http.Server{
		Handler:           appSrv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Println("======================================================================")
	fmt.Printf("  ⚡ AGY Auto Switcher Pure-Go v%s đang chạy tại: %s\n", boosterVersion, uiURL)
	fmt.Println("  🚀 100% Native Go Engine (0 binary patch, cấu hình động switcher_config.json)")
	fmt.Println("  🛡️ Đã bật Safe Idle-Gate & Ưu tiên Quota Tuần cao -> 5h cao!")
	fmt.Println("======================================================================")

	uipiHandoffCh := make(chan struct{}, 1)
	if shouldDaemonCheckUIPI(*port, *importFile, shortLivedCLI) && selfExe != "" && !*elevatedRelaunch && selfRID > 0 && selfRID < switcher.IntegrityRIDHigh {
		go func() {
			ticker := time.NewTicker(3 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-watchCtx.Done():
					return
				case <-ticker.C:
					if switcher.ShouldRelaunchForUIPI(selfRID, switcher.MaxRunningTargetIntegrityRID(), switcher.IsAdminSplitTokenWithSilentElevation(), false) {
						select {
						case uipiHandoffCh <- struct{}{}:
						default:
						}
						return
					}
				}
			}
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		relaunchElevated := false
		keepProxyBoundOnRestart := false
		select {
		case s := <-sigCh:
			lifeLog.Logf("daemon stopping: signal %v (unexpected -> watchdog will recover)", s)
		case reason := <-quitCh:
			if reason == "api-restart" {
				keepProxyBoundOnRestart = true
				lifeLog.Logf("daemon stopping: hot restart requested (%s) -> watchdog will respawn immediately", reason)
			} else if shouldMarkUserQuit(reason) {
				_ = lifecycle.MarkUserQuit(logsDir, reason)
				lifeLog.Logf("daemon stopping: user quit (%s) -> watchdog stands down", reason)
			} else {
				lifeLog.Logf("daemon stopping: external quit (%s) -> watchdog will recover", reason)
			}
		case <-uipiHandoffCh:
			relaunchElevated = true
			keepProxyBoundOnRestart = true
			lifeLog.Logf("daemon stopping: UIPI handoff -> relaunch elevated")
		}
		fmt.Println("[INFO] AGY Auto Switcher Pure-Go đang dừng...")
		if trayMgr != nil {
			_ = trayMgr.Close()
		}
		gracefulDrainProxyAndServer(
			3*time.Second,
			15*time.Second,
			2*time.Second,
			func(dCtx context.Context) {
				if swEngine != nil && !keepProxyBoundOnRestart {
					swEngine.DetachCloudCodeProxy(dCtx)
				}
			},
			func(wCtx context.Context) bool {
				if ccpaProxy != nil {
					return ccpaProxy.WaitInFlight(wCtx)
				}
				return true
			},
			cancelWatch,
			httpSrv.Shutdown,
		)
		if relaunchElevated {
			if releaseSingleton != nil {
				releaseSingleton()
			}
			relaunchArgs := switcher.BuildElevatedRelaunchArgs(os.Args[1:])
			if rErr := switcher.RelaunchSelfElevated(selfExe, relaunchArgs, *repoRoot); rErr != nil {
				lifeLog.Logf("UIPI elevated relaunch failed: %v -> fallback plain relaunch", rErr)
				fallbackCmd := exec.Command(selfExe, relaunchArgs...)
				if strings.TrimSpace(*repoRoot) != "" {
					fallbackCmd.Dir = *repoRoot
				}
				_ = fallbackCmd.Start()
			}
		}
	}()

	serveErrCh := startHTTPServerBeforeUIAndBackgroundTasks(httpSrv, ln, func() {
		if !*noBrowser {
			if *appWindow {
				if trayMgr != nil && trayMgr.Status().Running {
					_, _ = trayMgr.ShowWindow()
				} else {
					_ = systray.ShowExistingOrLaunch(uiURL, openDesktopAppWindow)
				}
			} else {
				_ = openBrowserURL(uiURL)
			}
		}
		go func() {
			// Activate SetCloudCodeURL binding on live language_server hubs strictly after httpSrv begins serving /cloudcode-pa.
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				resp, pErr := http.Get(uiURL + "/api/ui-sync/status")
				if pErr == nil {
					_ = resp.Body.Close()
					break
				}
				time.Sleep(40 * time.Millisecond)
			}
			if watchCtx.Err() == nil && swEngine != nil {
				swEngine.SetProxyEndpointURL(uiURL + ccpaproxy.DefaultMountPrefix)
			}
		}()
		go func() {
			_, _ = switcher.CleanupOrphanOnboardingWatchers()
			_, _ = vStore.SyncExistingAccountsAcrossStores()
			if isSupervisedDaemon {
				if changed, aErr := autostartMgr.EnsureEnabled(); aErr != nil {
					if lifeLog != nil {
						lifeLog.Logf("autostart ensure failed: %v", aErr)
					}
				} else if changed && lifeLog != nil {
					lifeLog.Logf("autostart launcher + scheduled tasks (re)registered")
				}
			}
		}()
	})

	if serveErr := <-serveErrCh; serveErr != nil && serveErr != http.ErrServerClosed {
		fatalExit("[LỖI] Máy chủ HTTP dừng bất ngờ: %v", serveErr)
	}
}

// startHTTPServerBeforeUIAndBackgroundTasks starts httpSrv.Serve(ln) immediately on a dedicated goroutine and waits
// until the loopback TCP accept loop is responsive before invoking afterServing (such as opening --app-window or
// running background maintenance), eliminating startup UI hangs and ERR_CONNECTION_REFUSED races.
func startHTTPServerBeforeUIAndBackgroundTasks(httpSrv *http.Server, ln net.Listener, afterServing func()) <-chan error {
	serveErrCh := make(chan error, 1)
	go func() {
		serveErrCh <- httpSrv.Serve(ln)
	}()
	if ln != nil {
		addr := ln.Addr().String()
		deadline := time.Now().Add(600 * time.Millisecond)
		for time.Now().Before(deadline) {
			conn, err := net.DialTimeout("tcp", addr, 80*time.Millisecond)
			if err == nil {
				_ = conn.Close()
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if afterServing != nil {
		afterServing()
	}
	return serveErrCh
}

// gracefulDrainProxyAndServer detaches live language_server SetCloudCodeURL routing back to Google upstream first
// so zero new steps arrive on the dying loopback socket, drains any in-flight CCPA SSE stream cleanly, and only then
// cancels background SSE listeners and shuts down http.Server.
func gracefulDrainProxyAndServer(
	detachTimeout time.Duration,
	drainTimeout time.Duration,
	httpShutdownTimeout time.Duration,
	detachProxy func(context.Context),
	waitInFlight func(context.Context) bool,
	cancelBackground func(),
	shutdownHTTP func(context.Context) error,
) {
	if detachProxy != nil {
		dCtx, cancelD := context.WithTimeout(context.Background(), detachTimeout)
		detachProxy(dCtx)
		cancelD()
	}
	if waitInFlight != nil {
		wCtx, cancelW := context.WithTimeout(context.Background(), drainTimeout)
		_ = waitInFlight(wCtx)
		cancelW()
	}
	if cancelBackground != nil {
		cancelBackground()
	}
	if shutdownHTTP != nil {
		sCtx, cancelS := context.WithTimeout(context.Background(), httpShutdownTimeout)
		_ = shutdownHTTP(sCtx)
		cancelS()
	}
}

// shouldMarkUserQuit reports whether a tray quit reason represents a deliberate user exit that the watchdog
// must respect. External WM_CLOSE (unknown sender) is treated as unexpected and auto-recovered.
func shouldMarkUserQuit(reason string) bool {
	switch reason {
	case systray.QuitReasonTrayMenu, systray.QuitReasonEndSession:
		return true
	}
	return false
}
