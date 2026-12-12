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
	"as-oauth-booster/internal/guiwatch"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/pecred"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/systray"
	"as-oauth-booster/internal/uisync"
	"as-oauth-booster/internal/vault"
)

const boosterVersion = "2.0.0-purego"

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
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("AGY Auto Switcher Pure-Go v%s\n", boosterVersion)
		return
	}

	selfExe, _ := os.Executable()
	autostartMgr := autostart.NewManager(autostart.Config{
		ExePath: selfExe,
		WorkDir: *repoRoot,
		Args:    []string{"--production", "--no-browser"},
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
	if *production {
		_, _ = autostartMgr.RepairIfOutdated()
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
				return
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

	creds, err := pecred.DiscoverCredentials(*repoRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[LỖI] Không thể nạp cấu hình OAuth từ cài đặt Antigravity: %v\n", err)
		os.Exit(1)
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

	// Sweep any orphaned legacy onboarding PowerShell watchers immediately on daemon startup (~3.9 GB RAM leak guard).
	_, _ = switcher.CleanupOrphanOnboardingWatchers()

	_, _ = vStore.SyncExistingAccountsAcrossStores()
	delTracker := vault.NewDeleteSyncTracker(vStore)

	timelineDirs := guiwatch.DiscoverTimelineDirs(*repoRoot, stores...)
	historyDirs := guiwatch.DiscoverActiveThreadHistoryDirs(*repoRoot, stores...)
	cfgStore := switcher.NewConfigStore(filepath.Join(*repoRoot, "switcher_config.json"))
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
		Store:        vStore,
		Config:       cfgStore,
		Quotas:       quotaStore,
		IdleGate:     idleGate,
		Health:       healthMon,
		TimelineDirs: timelineDirs,
		Refresher: func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
			return flowMgr.RefreshAccessToken(ctx, rt, *proxyURL)
		},
		CapturePreSwitch: func(ctx context.Context) int {
			return len(continuityCoord.CapturePreSwitchSnapshot(ctx))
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
	})
	uiSyncHub.SeedEmail(swEngine.InitialActiveEmail())
	go swEngine.Run(watchCtx)

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Không thể mở cổng cục bộ: %v\n", err)
			os.Exit(1)
		}
	}

	browserScanner := browserscan.NewScanner(browserscan.ScannerConfig{
		Store:     vStore,
		Flow:      flowMgr,
		Quotas:    quotaStore,
		Config:    cfgStore,
		CachePath: filepath.Join(*repoRoot, "logs", "browser_scan_verdicts.json"),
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
	appSrv.SetAutostartManager(autostartMgr)
	appSrv.SetCreditsQuerier(idlegate.QueryDefaultUserStatusSummary)

	quitCh := make(chan struct{}, 1)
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
				if uErr == nil && updated.AutoSwitchEnabled && swEngine != nil {
					anyTierDisabled := !updated.AllowUltra || !updated.AllowPro || !updated.AllowTrial || !updated.AllowFree
					needUltra := updated.PreferUltra && updated.AllowUltra
					if anyTierDisabled || needUltra {
						go func(checkDisabled, checkUltra bool) {
							uCtx, cancel := context.WithTimeout(watchCtx, 90*time.Second)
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
			OnQuit: func() {
				select {
				case quitCh <- struct{}{}:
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
		select {
		case <-sigCh:
		case <-quitCh:
		case <-uipiHandoffCh:
			relaunchElevated = true
		}
		fmt.Println("[INFO] AGY Auto Switcher Pure-Go đang dừng...")
		cancelWatch()
		if trayMgr != nil {
			_ = trayMgr.Close()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		if relaunchElevated {
			if releaseSingleton != nil {
				releaseSingleton()
			}
			relaunchArgs := switcher.BuildElevatedRelaunchArgs(os.Args[1:])
			if rErr := switcher.RelaunchSelfElevated(selfExe, relaunchArgs, *repoRoot); rErr != nil {
				fallbackCmd := exec.Command(selfExe, relaunchArgs...)
				if strings.TrimSpace(*repoRoot) != "" {
					fallbackCmd.Dir = *repoRoot
				}
				_ = fallbackCmd.Start()
			}
		}
	}()

	if serveErr := httpSrv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "[LỖI] Máy chủ HTTP dừng bất ngờ: %v\n", serveErr)
		os.Exit(1)
	}
}
