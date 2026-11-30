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
	"syscall"
	"time"

	"as-oauth-booster/internal/guiwatch"
	"as-oauth-booster/internal/idlegate"
	"as-oauth-booster/internal/oauthflow"
	"as-oauth-booster/internal/pecred"
	"as-oauth-booster/internal/server"
	"as-oauth-booster/internal/vault"
)

const boosterVersion = "1.1.0"

func openBrowserURL(targetURL string) error {
	if runtime.GOOS == "windows" {
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
	}
	return nil
}

func resolveDefaultRepoRoot() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		if _, statErr := os.Stat(filepath.Join(dir, "release_pkg", "bin", "AS_Auto_Switcher.exe")); statErr == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if _, statErr := os.Stat(filepath.Join(parent, "release_pkg", "bin", "AS_Auto_Switcher.exe")); statErr == nil {
			return parent
		}
	}
	cwd, _ := os.Getwd()
	return cwd
}

func main() {
	var (
		showVersion   = flag.Bool("version", false, "In phiên bản AGY OAuth Booster")
		repoRoot      = flag.String("repo", resolveDefaultRepoRoot(), "Thư mục gốc AGY-Auto-Switcher")
		port          = flag.Int("port", 18990, "Cổng giao diện Web cục bộ (127.0.0.1)")
		noBrowser     = flag.Bool("no-browser", false, "Không tự mở trang quản lý Web khi khởi động")
		preparePro    = flag.Bool("prepare-pro", false, "Tạo nhị phân AGY_Auto_Switcher_Pro.exe (AGY rebrand + mở khóa nút [Cần OAuth] + Safe Idle-Gate) + đồng bộ kho rồi thoát")
		production    = flag.Bool("production", false, "Chế độ chạy thật 100% (chỉ dùng kho thật release_pkg/accounts_store, bỏ qua sandbox_runtime)")
		cleanupDrafts = flag.Bool("cleanup-drafts", false, "Dọn ngay toàn bộ thẻ nháp [Cần OAuth] rồi thoát")
		importFile    = flag.String("import-file", "", "Đường dẫn tệp chứa refresh_token / JSON cần nạp hàng loạt")
		proxyURL      = flag.String("proxy", "", "Proxy HTTP/HTTPS tùy chọn (VD: http://127.0.0.1:7890)")
		watchPro      = flag.Bool("watch-pro", false, "Tự thoát Booster khi AGY_Auto_Switcher_Pro.exe đóng (tự bật khi chạy --production)")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("AGY OAuth Booster v%s\n", boosterVersion)
		return
	}

	switcherExe := filepath.Join(*repoRoot, "release_pkg", "bin", "AS_Auto_Switcher.exe")
	proExe := filepath.Join(*repoRoot, "release_pkg", "bin", "AGY_Auto_Switcher_Pro.exe")

	creds, err := pecred.ExtractFromFile(switcherExe)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[LỖI] Không thể nạp cấu hình OAuth từ %s: %v\n", switcherExe, err)
		os.Exit(1)
	}

	stores := vault.DiscoverDefaultStores(*repoRoot)
	if *production {
		stores = vault.DiscoverProductionStores(*repoRoot)
	}
	vStore := vault.NewMultiStore(stores)

	if *preparePro {
		patchRes, patchErr := guiwatch.BuildProBinary(switcherExe, proExe)
		if patchErr != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Không thể tạo bản AGY_Auto_Switcher_Pro.exe: %v\n", patchErr)
			os.Exit(1)
		}
		synced, _ := vStore.SyncExistingAccountsAcrossStores()
		fmt.Printf("[OK] Đã sẵn sàng AGY_Auto_Switcher_Pro.exe (logo & rebrand AGY, mở khóa nút [Cần OAuth], đồng bộ %d tệp tài khoản, patched=%d).\n", synced, patchRes.PatchedSites)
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

	flowMgr := oauthflow.NewManager(oauthflow.Config{
		ClientID:     creds.ClientID,
		ClientSecret: creds.ClientSecret,
		OnAuthorized: func(acc oauthflow.AuthorizedAccount) error {
			return vStore.SaveAuthenticatedAccount(vault.AccountInput{
				Email:        acc.Email,
				AccessToken:  acc.AccessToken,
				RefreshToken: acc.RefreshToken,
				IDToken:      acc.IDToken,
				ExpiresIn:    acc.ExpiresIn,
				Expiry:       acc.Expiry,
			})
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

	// Prevent duplicate Booster background servers from contending on localhost/mutexes.
	// Passing --port 0 explicitly allows ephemeral multi-instance CLI smoke tests.
	if *port != 0 {
		singletonLock, alreadyRunning, lockErr := idlegate.AcquireSingletonMutex(idlegate.DefaultBoosterSingletonMutexName())
		if lockErr != nil {
			fmt.Fprintf(os.Stderr, "[CẢNH BÁO] Không thể kiểm tra singleton Booster: %v\n", lockErr)
		} else if alreadyRunning {
			fmt.Printf("[INFO] AGY OAuth Booster đã đang chạy trên cổng %d -> giữ nguyên instance hiện tại.\n", *port)
			if !*noBrowser {
				_ = openBrowserURL(fmt.Sprintf("http://127.0.0.1:%d", *port))
			}
			return
		} else if singletonLock != nil {
			defer singletonLock.Close()
		}
	}

	// Start real-time [Cần OAuth] native GUI button watcher in background!
	watchCtx, cancelWatch := context.WithCancel(context.Background())
	defer cancelWatch()
	timelineDirs := guiwatch.DiscoverTimelineDirs(*repoRoot, stores...)
	historyDirs := guiwatch.DiscoverActiveThreadHistoryDirs(*repoRoot, stores...)
	continuityCoord := guiwatch.NewContinuityCoordinator(guiwatch.ContinuityConfig{
		HistoryDirs: historyDirs,
	})

	watcher := guiwatch.NewTimelineWatcher(timelineDirs, vStore, func(targetEmail string) {
		sess, startErr := flowMgr.StartBrowserSessionWithHint(*proxyURL, targetEmail)
		if startErr != nil {
			fmt.Fprintf(os.Stderr, "[CẢNH BÁO] Không thể mở phiên OAuth cho %s: %v\n", targetEmail, startErr)
			return
		}
		fmt.Printf("[OAUTH-CLICK] Phát hiện bấm [Cần OAuth] trên thẻ %s -> Đang bật trình duyệt...\n", targetEmail)
		_ = openBrowserURL(sess.AuthURL)
	})
	watcher.SetOnSwitchTransition(func(targetEmail string) {
		continuityCoord.HandleSwitchTransition(watchCtx, targetEmail)
	})
	go watcher.Run(watchCtx, 75*time.Millisecond)

	// Sync existing authenticated accounts once at startup before snapshotting cross-store deletions
	_, _ = vStore.SyncExistingAccountsAcrossStores()
	delTracker := vault.NewDeleteSyncTracker(vStore)

	// Start Safe Idle-Gate Switch coordinator so active RAN commands / turns never get interrupted mid-run.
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

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintf(os.Stderr, "[LỖI] Không thể mở cổng Web cục bộ: %v\n", err)
			os.Exit(1)
		}
	}

	uiURL := fmt.Sprintf("http://%s", ln.Addr().String())
	appSrv := server.New(vStore, flowMgr, openBrowserURL)
	appSrv.SetIdleGate(idleGate)
	appSrv.SetDeleteTracker(delTracker)
	appSrv.SetContinuityCoordinator(continuityCoord)
	appSrv.SetCreditsQuerier(idlegate.QueryDefaultUserStatusSummary)

	healthMon := vault.NewHealthMonitor(vStore, func(ctx context.Context, rt string) (oauthflow.AuthorizedAccount, error) {
		return flowMgr.RefreshAccessToken(ctx, rt, *proxyURL)
	})
	appSrv.SetHealthMonitor(healthMon)
	go healthMon.Run(watchCtx, 15*time.Minute)
	httpSrv := &http.Server{
		Handler:           appSrv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Println("======================================================================")
	fmt.Printf("  ⚡ AGY OAuth Booster v%s đang chạy tại: %s\n", boosterVersion, uiURL)
	fmt.Println("  🎯 Đã bật chế độ đón sự kiện bấm nút [Cần OAuth] trực tiếp từ GUI!")
	fmt.Println("  🛡️ Đã bật Safe Idle-Gate Switch (chờ RAN/turn IDLE mới đổi, không gửi Continue)!")
	fmt.Println("======================================================================")
	fmt.Println("  Kho lưu trữ đang đồng bộ tự động:")
	for _, s := range stores {
		fmt.Printf("   - %s\n", s)
	}

	if !*noBrowser {
		_ = openBrowserURL(uiURL)
	}

	shutdownReq := make(chan string, 1)
	requestShutdown := func(reason string) {
		select {
		case shutdownReq <- reason:
		default:
		}
	}

	if *production || *watchPro {
		proWatcher := &guiwatch.ProExitWatcher{
			PollInterval:  500 * time.Millisecond,
			MissThreshold: 2,
			CheckAlive: func() (bool, error) {
				return idlegate.HasProcessRunning("AGY_Auto_Switcher_Pro.exe")
			},
			OnProExited: func() {
				requestShutdown("AGY_Auto_Switcher_Pro.exe đã đóng")
			},
		}
		go proWatcher.Run(watchCtx)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		requestShutdown("nhận tín hiệu dừng")
	}()
	go func() {
		reason := <-shutdownReq
		fmt.Printf("[INFO] AGY OAuth Booster đang dừng (%s)...\n", reason)
		cancelWatch()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		flowMgr.CancelPending()
		_ = httpSrv.Shutdown(ctx)
	}()

	if serveErr := httpSrv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "[LỖI] Máy chủ dừng bất thường: %v\n", serveErr)
		os.Exit(1)
	}
}
