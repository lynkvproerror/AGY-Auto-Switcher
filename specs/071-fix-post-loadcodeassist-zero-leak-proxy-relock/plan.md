# Plan: Fix Post LoadCodeAssist Zero-Leak Proxy Relock

- **Profile:** `refactor`

## Existing Assets to Reuse (Verified via Repo Inspection)
- **Stack & Libraries:** Go 1.24+ standard library (`net/http`, `sync/atomic`, `time`, `context`) + Node.js VM harness trong `uisync_test.go` (0 thư viện ngoài mới).
- **Existing Modules / Helpers:**
  - `booster/internal/ccpaproxy/proxy.go`: Tái sử dụng `Proxy.ServeHTTP`, `isLoadCA`, `beginCatalogFetch` / `endCatalogFetch` và mẫu callback nguyên tử `atomic.Pointer[func(...)]` (giống `onStepIdle`, `onGenerationStep`, `onActivity`).
  - `booster/internal/switcher/engine.go`: Tái sử dụng `Engine.AttachNewCloudCodeProxy`, `Engine.ForceRebindCloudCodeProxy`, `Engine.RebindCloudCodeProxyWhenStepIdle` (đã có sẵn `WaitCatalogIdle` để không bao giờ cắt ngang `:fetchAvailableModels` đang bay) và `Engine.bindCloudCodeProxyInternal`.
  - `booster/internal/uisync/observer.go`: Tái sử dụng bảng hook động `window.__agyObsHooks` (`hk.rawSetInt`, `hk.rawClrInt`, `hk.relockProxy`, `hk.onFetch`, `hk.onWsSend`, `hk.onWsFrame`).

## Current vs Target Architecture & Behavioral Invariants
- **Must Preserve (Invariants):**
  - Toàn bộ chữ ký hàm công khai hiện có của `ccpaproxy.Proxy`, `switcher.Engine`, `uisync.RenderMainWorldObserverJS` giữ tương thích ngược 100%.
  - Tuyệt đối không gọi `SetCloudCodeURLRPC` khi một yêu cầu `:loadCodeAssist` hoặc `:fetchAvailableModels` đang bay (`InFlightCatalogFetches() > 0`).
  - Ở trạng thái nghỉ hoặc đang stream `streamGenerateContent` thông thường không có `:loadCodeAssist`, số lệnh `SetCloudCodeURLRPC` phát sinh thêm = `0`.
- **Structural Changes:**
  1. **`booster/internal/ccpaproxy/proxy.go`:**
     - Bổ sung `OnLoadCodeAssistDone func(statusCode int)` vào `Config`, trường `onLoadCodeAssistDone atomic.Pointer[func(statusCode int)]` trên `Proxy`, và phương thức `SetOnLoadCodeAssistDone(fn func(statusCode int))`.
     - Trong `ServeHTTP`, đăng ký `defer` cho `isLoadCA` **trước** `defer p.endCatalogFetch()` để theo thứ tự LIFO của Go: thân phản hồi được ghi & flush xong -> `endCatalogFetch()` đưa `catalogInFlight` về `0` -> mới gọi `emitLoadCodeAssistDone(resp.StatusCode)`.
  2. **`booster/internal/switcher/engine.go`:**
     - Bổ sung bộ trạng thái nguyên tử trên `Engine`:
       - `lastForceRebindUnixNano atomic.Int64`: cập nhật mỗi khi `bindCloudCodeProxyInternal(ctx, true)` gọi `ForceBindCloudCodeURL` thành công.
       - `rebindLoadCAPermits atomic.Int32` + `rebindLoadCAPermitUntilNano atomic.Int64`: mỗi lần `ForceBindCloudCodeURL` thành công cấp đúng `1` giấy phép hấp thụ `:loadCodeAssist` dựng lại cache trong cửa sổ `5s`.
       - `postLoadCARelockPending atomic.Bool` + `lastPostLoadCARelockNano atomic.Int64`: gộp xung và áp sàn chống dao động `2.5s` giữa hai lần khóa tự động do `:loadCodeAssist` kích hoạt.
     - Hàm `handleProxyLoadCodeAssistDone(statusCode int)`:
       - Bỏ qua nếu `statusCode <= 0`, `hotSwapInFlight`, hoặc `StateSwitching`.
       - Nếu còn trong hạn `rebindLoadCAPermitUntilNano` và `rebindLoadCAPermits.Swap(0) > 0`: tiêu thụ giấy phép 1 lần và thoát ngay (`0` rebind dây chuyền).
       - Nếu `now - lastPostLoadCARelockNano < 2.5s`: thoát ngay (chặn đứng mọi dao động kép).
       - Dùng `postLoadCARelockPending.CompareAndSwap(false, true)` hẹn sau `75ms` (đủ để `ValidateAndOnboardAccount` hoàn tất `UpdateEndpointURL()` vốn chỉ mất `< 2ms`): kiểm tra lại nếu chưa có lệnh `ForceBindCloudCodeURL` nào mới hơn `doneNano` (`lastForceRebindUnixNano.Load() < doneNano`) thì ghi nhận `lastPostLoadCARelockNano` và gọi `RebindCloudCodeProxyWhenStepIdle` (tự chờ `:fetchAvailableModels` nếu có rồi khóa lại proxy).
  3. **`booster/internal/uisync/observer.go`:**
     - Tăng `ObserverVersion = 12`.
     - Đưa logic bọc `setInterval` vào `hk.onSetInterval = (s, fn, d, a) => ...` (gọi `hk.relockProxy()` sau callback của cả chu kỳ `360000ms` và `600000ms`), và dùng cờ `window.__agyTimerWrappedV2` để nối lại `window.setInterval` dựa trên `hk.rawSetInt` ngay cả khi cửa sổ đã chạy Observer v10 cũ (`window.__agyTimerWrapped === true`) mà không bọc chồng `rawSetInt`.
     - Đưa logic xử lý `focus` vào `hk.onWinFocus` (kèm cờ `window.__agyFocusRelockV2` khi nâng cấp từ v10/v11) để khi người dùng chuyển tiêu điểm về cửa sổ Antigravity cũng kích hoạt `hk.relockProxy()` (debounce `4s`).

## Baseline Metrics & Rollback Strategy
- **Baseline vs Target:**
  - Trước khi sửa: Sau mỗi mốc `:16` (~5–6 phút), `endpointURL` bị trôi về `https://daily-cloudcode-pa.googleapis.com` cho tới khi có ít nhất 1 yêu cầu đầu tiên bị lọt thẳng ra ngoài (gây `Error 2008` nếu tài khoản cũ trong RAM đã hết quota).
  - Sau khi sửa: Khoảng thời gian `endpointURL` bị trôi giảm xuống `~75ms` ngay tại mốc `:16`, số yêu cầu `streamGenerateContent` bị lọt ra ngoài = `0`, số vòng lặp làm mới cache = `0`.
- **Rollback Plan:** Khôi phục 3 tệp `proxy.go`, `engine.go`, `observer.go` qua Git và gọi `/api/restart` trên `AGY-OAuth-Booster.exe`.

## Commands & Verification Strategy
- **Build / Typecheck:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`
- **Test:** `go test -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" -count=1 ./...`
- **Lint:** `go vet -C "D:\Music\Ruby\Produce for Customer\Tools\AS-Auto-Switcher-Decompiled\booster" ./...`

## Risks & Mitigations
- **Rủi ro vòng lặp `:loadCodeAssist` -> `SetCloudCodeURL` -> `ClearCaches` -> `:loadCodeAssist`:** Khóa kép bằng giấy phép 1 lần (`rebindLoadCAPermits = 1`, TTL `5s`) + sàn chống dao động `2.5s` (`lastPostLoadCARelockNano`) + khử trùng lặp `lastForceRebindUnixNano >= triggerNano`, kiểm chứng bằng bài test giả lập server thực sự gửi lại `:loadCodeAssist` sau mỗi lần `ForceBindCloudCodeURL`.
- **Rủi ro cắt ngang `:fetchAvailableModels` đi kèm ngay sau `:loadCodeAssist`:** `RebindCloudCodeProxyWhenStepIdle` gọi `ForceRebindCloudCodeProxy` vốn đã chờ `p.WaitCatalogIdle` trước khi phát `SetCloudCodeURLRPC`.
