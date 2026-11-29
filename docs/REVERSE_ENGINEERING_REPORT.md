# Báo cáo Dịch ngược Chuyên sâu (x86-64 & Go Runtime): AS Auto Switcher `v1.5.10`

> [!IMPORTANT]
> Toàn bộ địa chỉ hàm (`VA`), độ lệch lệnh (`+0x...`), lược đồ JSON (`594` struct tags), truy vấn SQLite và luồng gọi hệ thống dưới đây được khôi phục trực tiếp ở mức hợp ngữ `x86-64` từ `AS_Auto_Switcher.exe` (`go1.27.4`, `CGO_ENABLED=1`, hiệu chuẩn `runtime.text` tại `0x1400014a0`, commit `33027b9dc540`).
> - Bản vết thực thi lệnh chi tiết (`5.703` dòng): [exact_execution_trace.txt](./exact_execution_trace.txt)
> - Toàn bộ `594` thẻ JSON struct Go: [json_tags.txt](./json_tags.txt)

---

## 1. Năm Phát hiện Kỹ thuật Sâu nhất từ Hợp ngữ (`.text` & `.rdata`)

1. **Đọc trực tiếp bộ nhớ tiến trình khác (`OpenProcess` + `NtQueryInformationProcess` + `ReadProcessMemory`):**
   Tại `clireloader/platform_windows.go:97` (`0x1405d6280`) và `proc/proc_windows.go:65`, ứng dụng không chỉ liệt kê PID mà còn mở handle tiến trình của `language_server.exe` và `agy.exe`, truy vấn khối `PEB` (`RTL_USER_PROCESS_PARAMETERS`) và gọi `ReadProcessMemory` 3 bước liên tiếp để hút trực tiếp:
   - Khóa bảo mật nội bộ `--csrf_token` (`x-codeium-csrf-token`) của `language_server.exe`.
   - Thư mục làm việc hiện hành (`CurrentDirectory`) và toàn bộ cờ khởi chạy (`--model`, `--effort`, `--dangerously-skip-permissions`) của từng phiên `agy.exe`.
2. **Lưu trữ hàng loạt `refresh_token` dưới dạng Plaintext JSON (KHÔNG mã hóa DPAPI):**
   Dù binary có liên kết tĩnh hàm `CryptProtectData` từ thư viện chuẩn của Go, đồ thị lời gọi hàm xác nhận **không có bất kỳ hàm nào trong `as-auto-switcher/*` gọi DPAPI để mã hóa file lưu trữ**. Toàn bộ `refresh_token` của mọi tài khoản Google Antigravity và OpenAI Codex đều được ghi **JSON thuần (plaintext)** vào `accounts_store/on/<email>.json` và `off/<email>.json` (`account_store.go:111`, `0x1405ec6a0`), chỉ đặt quyền NTFS ACL (`SetNamedSecurityInfo` SDDL `OICI;FA;;;...`) theo Windows User hiện tại. Bất kỳ tiến trình/script nào chạy dưới cùng user Windows đều đọc thẳng được toàn bộ `refresh_token`.
3. **Nghe lén thời gian thực luồng Agent bằng Connect-RPC (`StreamAgentStateUpdates`):**
   Khi bật AutoSwitch, `RetryCoordinator` (`retry.go:801`) mở kết nối streaming liên tục vào `POST http://127.0.0.1:<port>/exa.language_server_pb.LanguageServerService/StreamAgentStateUpdates` với `subscriberId: "switcher-%d"`. Khi gặp lỗi `429` thoáng qua, nó lén gửi tối đa **3 request rỗng (`SendEmptyItemsRetry`)** để ép Antigravity thử lại trước khi quyết định tráo tài khoản.
4. **Đọc trực tiếp SQLite nội bộ & Giải mã nhị phân Protobuf (`parseProtobufStringsStrict`):**
   Để biết chính xác mỗi cuộc hội thoại đang dùng model nào (ví dụ `Gemini 4 Carbon` hay `Claude 4.6`) và hội thoại nào là `subagent` con của hội thoại nào, `continuation/collector.go` (`0x1405c6d60`) mở thẳng các file `.db` của Antigravity ở chế độ `file:%s?mode=ro&_busy_timeout=500`, truy vấn bảng `conversation_summaries`, `steps`, `gen_metadata` rồi tự bóc tách wire-format Protobuf thô từ cột `data` và `error_details`.
5. **Giả mạo định danh Cloud Code nội bộ (`v1internal`) & Xử lý cờ `TOS_VIOLATION`:**
   Phân hệ `telemetry/client.go` (`0x140602660` – `0x140604c80`) tự đọc version của `language_server.exe` để làm giả `User-Agent: antigravity/<ver> (aidev_client; os_type=windows; arch=amd64; cl=1003475615)` và gọi thẳng vào 4 API nội bộ `daily-cloudcode-pa.googleapis.com/v1internal:*` (bao gồm cả `:onboardUser`).

---

## 2. Khôi phục Mã giả Go của 5 Phân hệ Lõi

### 2.1. Luồng Chuyển đổi Tài khoản Nóng: `(*AccountManager).SwitchAccountWithOptions`
- **Vị trí gốc:** `G:/AS_auto_switcher/internal/engines/antigravity/manager/account_manager.go:792`
- **Địa chỉ máy:** `0x140624fc0` (`17.312 bytes`)

```go
// Mã giả Go khôi phục chính xác theo thứ tự offset lệnh x86-64 (+0x0060 -> +0x4104)
func (m *AccountManager) SwitchAccountWithOptions(targetEmail string, opts SwitchOptions) error {
    // 1. Khóa phiên cục bộ & Named Mutex liên tiến trình: Local\AntigravitySwitch_CallerBoundary_<USER>
    guard := m.sessionGuard.mutate()
    defer guard.Unlock()

    currentEmail := m.resolveActiveIdentity() // [+0x01d5]
    LogSwitchEvent("SWITCH_START", fmt.Sprintf("Bắt đầu chuyển tài khoản từ %s sang %s", currentEmail, targetEmail))

    desktopRunning := m.isDesktopRunning() // [+0x0887] Quét tiến trình Antigravity.exe (loại trừ cli & auto_switcher)
    if desktopRunning && client != nil {
        // [+0x08e0] Gọi RPC nội bộ đăng xuất phiên cũ trước khi chụp trạng thái
        _ = client.AuthLogout() // POST /exa.language_server_pb.LanguageServerService/AuthLogout
    }

    // 2. Chụp ảnh (Snapshot) toàn bộ hội thoại Desktop & phiên CLI đang mở
    desktopThreads := m.continuationSvc.CaptureSnapshot() // [+0x0a32] Đọc SQLite conversation_summaries + steps + gen_metadata
    cliInstances   := m.cliReloader.CaptureInstances()    // [+0x0a76] Quét agy.exe + ReadProcessMemory lấy WorkingDir & flags
    LogSwitchEvent("SNAPSHOT_DONE", fmt.Sprintf("Đã snapshot desktop=%d thread(s), cli_instances=%d", len(desktopThreads), len(cliInstances)))

    // 3. Sao lưu ngược token hiện hành của tài khoản cũ về lại accounts_store/on/<old>.json
    _ = m.captureSessionInternal() // [+0x0daa] Tránh mất access_token mới vừa được refresh

    // 4. Đọc hồ sơ token của tài khoản đích; nếu sắp hết hạn thì gọi oauth2.googleapis.com/token làm mới trước
    targetToken, err := m.store.GetAccount(targetEmail) // [+0x0dd9]
    if !targetToken.IsValid() {
        return fmt.Errorf("Token của %s không hợp lệ!", targetEmail)
    }
    if targetToken.NeedsRefresh() {
        targetToken, _ = m.oauthRefresher.RefreshToken(targetToken)
        _ = m.store.saveAccount(targetEmail, targetToken) // [+0x10cf]
    }

    // 5. Đóng êm các tiến trình CLI agy.exe (giữ nguyên cửa sổ Windows Terminal cha)
    if len(cliInstances) > 0 {
        _ = m.cliReloader.StopInstances(cliInstances) // [+0x1152] taskkill PID + kiểm tra .lock bằng LockFileEx
        m.cliReloader.Sleep(2000 * time.Millisecond)  // Nghỉ lắng đọng 2.0s ("CLI_STOP_DONE")
    }

    // 6. Ghi đè đồng bộ 3 kho lưu trữ xác thực (Composite Credential Write)
    // 6a. Sửa app_storage JSON của Antigravity 2.0: jetski.onboarding.lastLoginUsername & lastLoginIsGcpTos
    _ = reloader.SyncAppStorageToS(targetEmail, targetToken.IsGcpTos) // [+0x14f9]
    // 6b. Ghi CredWriteW vào cả "gemini:antigravity" & "LegacyGeneric:target=gemini:antigravity"
    //     + ghi đè ~/.gemini/jetski-standalone-oauth-token & ~/.gemini/antigravity-cli/antigravity-oauth-token
    if err := wincred.WriteToken(targetToken); err != nil {
        return fmt.Errorf("Không thể ghi Token vào Windows Credential Manager: %v", err)
    }
    // 6c. Đọc ngược lại để đối chiếu chữ ký SHA-256 của token vừa ghi
    if err := verifyWrittenCredentialInCompositeStore(targetToken); err != nil { // [+0x1544]
        return fmt.Errorf("post-write credential verification read failed: %w", err)
    }
    LogSwitchEvent("WINCRED_WRITE", fmt.Sprintf("Đã ghi token mới của %s vào WinCred", targetEmail))

    // Nếu Desktop đang tắt -> chỉ khôi phục CLI (hoặc kết thúc ở chế độ SWITCH_COLD_SUCCESS)
    if !desktopRunning {
        m.cliReloader.RelaunchAndContinue(cliInstances) // [+0x372d]
        LogSwitchEvent("SWITCH_COLD_SUCCESS", "Chuyển nguội hoàn tất")
        return nil
    }

    // 7. GIẾT TIẾN TRÌNH NỀN language_server.exe ĐỂ ÉP NẠP LẠI RAM ("KILL_LS")
    reloader.EnsureAntigravityForeground()          // [+0x1b00]
    if err := m.reloader.RecycleLanguageServer(); err != nil { // [+0x1b2c] taskkill /IM language_server.exe + xóa hub_<pid>.json
        return fmt.Errorf("failed recycling language server: %w", err)
    }
    LogSwitchEvent("KILL_LS", "Language Server đã được yêu cầu khởi động lại")

    // 8. Chờ Antigravity.exe tự spawn language_server.exe mới, hút --csrf_token mới & kiểm tra RAM
    newClient, err := connector.DiscoverLanguageServerContext(ctx) // [+0x1e86]
    status, err := newClient.GetUserStatus()                       // [+0x1fd6] POST .../GetUserStatus
    if !strings.EqualFold(status.Email, targetEmail) {             // [+0x2268]
        return fmt.Errorf("identity mismatch in RAM: expected %s, got %s", targetEmail, status.Email)
    }
    LogSwitchEvent("RAM_CHECK_DONE", fmt.Sprintf("Xác thực RAM thành công: %s", status.Email))

    // 9. Tự động gửi lệnh tiếp tục ("Continue...") theo thứ tự Subagents con -> Standalone -> Hội thoại cha
    snapshot := continuation.ReadSnapshot()        // [+0x25c7]
    m.continuationSvc.Dispatch(newClient, snapshot) // [+0x272d] SmartFocus -> LoadTrajectory -> SendUserCascadeMessage
    m.cliReloader.RelaunchAndContinue(cliInstances) // [+0x293a] Mở lại tab wt.exe với --prompt-interactive
    LogSwitchEvent("SWITCH_SUCCESS", "Chuyển thành công hoàn tất")
    return nil
}
```

---

### 2.2. Cách Hút `--csrf_token` & Điều khiển 9 Connect-RPC Nội bộ (`connector/*`)
- **Vị trí gốc:** `discovery.go` (`0x1403a62e0`), `api_client.go` (`0x14039e020`), `automation_rpc.go` (`0x1403a4da0`)

Để gọi được API cục bộ của `language_server.exe` vốn bị khóa bởi mã chống giả mạo `CSRF`, Switcher thực hiện chuỗi kỹ thuật sau:
1. **Dò tiến trình & đọc trộm Command-Line (`proc_windows.go:65`):** Dùng `CreateToolhelp32Snapshot` tìm `language_server.exe`, sau đó gọi `NtQueryInformationProcess` đọc tham số dòng lệnh và áp regex:
   ```regex
   --csrf_token(?:=|\s+)(?:["']?)([a-zA-Z0-9_-]+)(?:["']?)
   ```
2. **Dò cổng Loopback (`proc_windows.go:194` & `discovery.go:345`):** Kết hợp bảng TCP hệ thống `GetExtendedTcpTable` (`iphlpapi.dll`) lọc các cổng `127.0.0.1` gắn với `PID` của `language_server.exe` và đối chiếu file `~/.gemini/.../hub_<pid>.json`.
3. **Đóng gói Header giả lập UI chính chủ (`api_client.go:81` & `automation_rpc.go:629`):**
   Mọi request `POST http://127.0.0.1:<port>/exa.language_server_pb.LanguageServerService/<Method>` đều chèn cặp header kép:
   ```http
   Content-Type: application/json
   Connect-Protocol-Version: 1
   X-Csrf-Token: <extracted_token>
   x-codeium-csrf-token: <extracted_token>
   ```
4. **Cơ chế `SendEmptyItemsRetry` (`automation_rpc.go:576`, `0x1403a4da0`):**
   Khi luồng `StreamAgentStateUpdates` báo lỗi `429` ngắn hạn, hàm `RetryCoordinator.HandleAgentStateUpdate` (`0x1409de420`) không bấm gửi tin nhắn văn bản ngay (để tránh làm bẩn lịch sử chat), mà gọi `SendUserCascadeMessage` với mảng `items: []` rỗng kèm đúng `model` đang chọn để kích hoạt cơ chế *Native Retry* bên trong `language_server` tối đa **3 lần**. Nếu cả 3 lần đều thất bại (`"3 native retries exhausted on rate limit/quota error"`), nó mới gọi `invokeSwitch`.

---

### 2.3. Đọc Trực tiếp SQLite & Bóc tách Protobuf (`continuation/*` & `reloader/*`)
Antigravity không công khai API liệt kê danh sách các subagent con hay model riêng của từng tab chat cũ. Switcher vượt qua rào cản này bằng cách nhúng driver `modernc.org/sqlite` đọc thẳng ổ cứng:

| Mục đích | Câu truy vấn SQLite chính xác trong mã máy | Hậu xử lý nhị phân |
| :--- | :--- | :--- |
| **Lấy cây cha–con & trạng thái phiên** | `SELECT parent_conversation_id, workspace_uris, killed, last_modified_time, status, not_fully_idle FROM conversation_summaries WHERE conversation_id = ? LIMIT 1` | Dựng cây đệ quy `collectAncestorChain` (`collector.go:932`) để ưu tiên resume các `subagent` con trước khi resume agent cha. |
| **Bắt lỗi Quota ở bước cuối cùng** | `SELECT idx, step_type, status, step_payload, error_details FROM steps ORDER BY idx DESC LIMIT 1` | Hàm `parseProtobufStringsStrict` (`collector.go:766`) giải mã trực tiếp các trường length-delimited của Protobuf từ blob `error_details` để tìm chuỗi `RESOURCE_EXHAUSTED`, `429`, `TOS_VIOLATION` (đặc biệt `step_type == 17` cho CLI). |
| **Khôi phục đúng Model của từng tab** | `SELECT data FROM gen_metadata ORDER BY idx DESC LIMIT 5` | Hàm `extractProtoStringFieldFromMessage` (`model_enum.go:148`) lọc bỏ mã nội bộ `MODEL_GOOGLE_GEMINI_INTERNAL_BYOM` và `MODEL_PLACEHOLDER_M318` để lấy đúng enum model thật của cuộc hội thoại đó. |

Khi chuyển sang tài khoản mới, `(*Service).Dispatch` (`dispatcher.go:90`, `0x1405cf980`) kiểm tra `FindCascadeModelConfig` xem tài khoản mới có quyền dùng model của từng tab hay không:
- Nếu tài khoản mới là `FREE` nhưng tab đang chạy `Gemini 4 Carbon` (`ULTRA`), nó bỏ qua tab đó (`"Thread %s: skipped continuation (model %s unsupported or disabled on new account)"`) thay vì ép hạ xuống model mặc định.
- Nếu tương thích, nó gọi tuần tự: `SmartFocusConversation` → `LoadTrajectory` → `SendUserCascadeMessage` với nội dung cứng:
  ```text
  Continue if you still have unfinished work in progress. If all tasks are already completed, reply with: Currently there is no work to do.
  ```

---

### 2.4. Giả mạo Client Nội bộ Gọi API `v1internal` của Google (`telemetry/client.go`)
- **Địa chỉ máy:** `0x1406021a0` – `0x140604c80`

Đây là phân hệ tạo ra **rủi ro vi phạm chính sách Google lớn nhất**. Ngay khi mở ứng dụng (`t = 0`) và theo vòng lặp nền (`telemetry/loop.go`), đối với **tất cả** tài khoản đang lưu trong `accounts_store/on/`, ứng dụng thực hiện:

1. Đọc phiên bản thực tế của `language_server.exe` trên máy (fallback về `"2.25.0"` nếu thấp hơn hoặc đang tắt).
2. Dựng 2 chuỗi `User-Agent` giả mạo y hệt Antigravity thật (`client.go:208–213`):
   - `antigravity/<ver> windows/amd64 google-api-nodejs-client/10.3.0`
   - `antigravity/<ver> (aidev_client; os_type=windows; arch=amd64; cl=1003475615)`
3. Gửi `POST` kèm `Authorization: Bearer <access_token>` tới `https://daily-cloudcode-pa.googleapis.com` (hoặc `https://cloudcode-pa.googleapis.com` nếu project là `projects/aicode-consumers`):
   ```json
   {
     "cloudaicompanionProject": "<project_id>",
     "mode": "FULL_ELIGIBILITY_CHECK",
     "metadata": {
       "ideName": "antigravity",
       "ideType": "ANTIGRAVITY",
       "ideVersion": "<resolved_ls_version>",
       "pluginVersion": "1.0.3.5",
       "platform": "WINDOWS_AMD64",
       "updateChannel": "stable",
       "pluginType": "GEMINI",
       "duetProject": "<project_id>"
     }
   }
   ```
4. Gọi liên hoàn `/v1internal:loadCodeAssist`, `/v1internal:retrieveUserQuotaSummary`, `/v1internal:fetchAvailableModels`, và nếu tài khoản mới chưa khởi tạo Cloud Code project thì tự động gọi luôn `/v1internal:onboardUser` (`tryOnboardUser`, `0x140605...`)!
5. **Hệ quả phía máy chủ Google:** Từ cùng 1 địa chỉ IP dân dụng, trong cùng 1 giây (`Initial Sync t = 0`), máy chủ `daily-cloudcode-pa.googleapis.com` nhận đồng thời hàng loạt cuộc gọi `FULL_ELIGIBILITY_CHECK` và `retrieveUserQuotaSummary` từ 5–10 tài khoản Google khác nhau với cùng `cl=1003475615`. Đây là mẫu hành vi (traffic signature) rất đặc trưng khiến Google trả về `TOS_VIOLATION` hoặc `VALIDATION_REQUIRED` (`verify your account`) — các mã lỗi mà hàm `ParseGoogleAPIErrorWithEmail` (`0x140603760`) phải bóc tách riêng để tạo link xác minh `accounts.google.com?...&login_hint=<email>`.

---

## 3. Kiểm toán An toàn Bảo mật: Lưu trữ, Chrome Scanner & Auto-Updater

### 3.1. Lưu trữ Plaintext Token (`credentialio/files_windows.go` & `account_store.go`)
- Trong `credentialio.Protect` (`0x1405eaba0`), ứng dụng lấy `SID` của user hiện tại qua `windows.Token.getInfo`, tạo chuỗi SDDL DACL (`OICI;FA;;;<UserSID>`) và áp vào file bằng `SetNamedSecurityInfo`.
- Tuy nhiên, hàm `AccountStore.saveAccount` (`0x1405ec6a0`) dùng trực tiếp `encoding/json.(*Encoder).Encode` ghi thẳng cấu trúc `AccountEnvelope` chứa `access_token`, `refresh_token`, `id_token` xuống ổ cứng mà **không bọc qua `CryptProtectData` (Windows DPAPI)**.
- So với việc Antigravity gốc lưu trong `Windows Credential Manager` (được hệ điều hành mã hóa DPAPI trong vùng nhớ của tiến trình `lsass.exe`), việc nhân bản hàng chục `refresh_token` ra các file `.json` thuần trong `accounts_store/` làm tăng đáng kể bề mặt lộ lọt nếu máy tính nhiễm mã độc đọc file thông thường (infostealer).

### 3.2. Quét Hồ sơ Trình duyệt Chrome (`scanner/chrome_scanner.go`)
- Hàm `ScanChromeAccountDetails` (`0x1405e9380`) mở đọc trực tiếp:
  - `%LOCALAPPDATA%\Google\Chrome\User Data\Local State` → đọc `profile.info_cache` và `profiles_attributes`.
  - `%LOCALAPPDATA%\Google\Chrome\User Data\<Profile>\Preferences` → đọc `account_info` và quét regex `[a-zA-Z0-9_.+-]+@gmail\.com|...` trên toàn bộ nội dung file.
- **Giới hạn hành vi:** Chỉ thu thập `email`, `full_name`, `given_name`, `gaia_name` và `picture_url` để dựng danh sách thẻ gợi ý `[Cần OAuth]` trong `discovered_store`. **Không** mở SQLite `Cookies` hay `Login Data`, **không** gọi DPAPI giải mã mật khẩu trình duyệt.

### 3.3. Cơ chế Tự động Cập nhật Ngầm bằng PowerShell (`updater/apply_windows.go`)
Khi phát hiện bản mới trên GitHub Releases (kiểm tra mỗi giờ), ứng dụng tải gói `.msi`, kiểm tra mã băm `SHA-256` khớp với `checksums.txt`, rồi sinh file `.ps1` tạm và chạy ngầm bằng `powershell.exe` (xem phân tích tại `updater/apply_windows.go`):
```powershell
$msiArgs = @('/i', ('"' + $StagedMsi + '"'), '/qn', '/norestart', '/l*v', ('"' + $TempLog + '"'))
$msiProc = Start-Process -FilePath $MsiExecExe -ArgumentList $msiArgs -Wait -PassThru -WindowStyle Hidden
...
if (Test-Path -LiteralPath $ExePath) {
    Start-Process -FilePath $ExePath -WorkingDirectory $InstallRoot
}
```
- **Điểm yếu bảo mật:** Vì `AS_Auto_Switcher.exe` và gói `.msi` đều **không được ký số (`NotSigned`)** và không ghim khóa công khai (public-key signature pinning như Ed25519/Minisign) độc lập với GitHub, việc chỉ kiểm tra `SHA-256` từ file `checksums.txt` nằm trên cùng một GitHub Release **chỉ chống lỗi rớt mạng chứ không chống được tấn công chuỗi cung ứng** nếu tài khoản GitHub `tamnguyendinh` bị lộ token phát hành.

---

## 4. Bảng Tổng kết Đánh giá Cuối cùng ở Mức Mã máy

| Khía cạnh | Sự thật từ Hợp ngữ (`v1.5.10`) | Kết luận |
| :--- | :--- | :--- |
| **Mã độc / Backdoor / Keylogger** | Không tồn tại ở bản `v1.5.10`. Mọi socket mạng đều minh bạch. | **An toàn tại thời điểm `v1.5.10`** |
| **Khóa bản quyền thương mại** | Không có bất kỳ hàm check license/HWID/server nào trong `2.670` hàm. | Chạy mở hoàn toàn dù `LICENSE` ghi độc quyền |
| **Độ hoàn thiện kỹ thuật AutoSwitch** | Cực kỳ tinh vi: đọc PEB `ReadProcessMemory`, bóc Protobuf từ SQLite, giữ nguyên model từng tab, resume theo thứ tự Subagent con → cha. | **Đỉnh cao về mặt tự động hóa cục bộ** |
| **An toàn lưu trữ Token cục bộ** | Lưu **Plaintext JSON** trong `accounts_store/` (chỉ chắn NTFS ACL, không mã hóa DPAPI); binary không ký số + tự chạy `msiexec /qn` ngầm. | **Rủi ro trung bình–cao về Infosec** |
| **Tuân thủ Chính sách Google (ToS)** | Giả mạo `User-Agent` gọi thẳng `v1internal` cho đa tài khoản từ 1 IP, đọc trộm CSRF, kill `language_server.exe`, tự động lách hạn mức. | **Vi phạm trực tiếp & có nguy cơ dính `TOS_VIOLATION` / `VALIDATION_REQUIRED`** |
