# Spec: Fix Split Pool Deadlocks And Quota Bucket Accuracy
- **Status:** `completed`
- **Profile:** `refactor`
- **Created:** `2026-12-25`

## Objective (What & Why)
- **What:** Triệt tiêu hoàn toàn các trường hợp kẹt luồng tách riêng 2 chiều (Gemini `0%` còn Claude dương và ngược lại), bổ sung fallback vùng vét cho nhánh Claude·GPT, tự học danh mục model động + nhận diện đầy đủ các họ model bên thứ ba (`haiku`, `o1-`, `o3-`, `o4-`, `3p`, `anthropic`, `openai`), loại bỏ mọi cơ chế sinh số ảo / lệch bình Giờ (5h) và Tuần, đồng thời nâng cấp Observer v13 tự mở khóa ô chat IDE ngay trên phiên đang mở mà không cần khởi động lại IDE.
- **Why:** Ngăn chặn deadlock khóa nút Gửi ở phía giao diện IDE khi nghỉ >10 phút trên tài khoản `0%` Gemini, ngăn nhánh Claude nổ lỗi 429 khi các tài khoản còn lại nằm trong vùng vét (`0% < Claude <= ngưỡng`), và đảm bảo các chỉ số % Giờ (5h) / Tuần cùng `Σ Tổng quota` phản ánh 100% hạn mức thật từ Cloud Code.
- **Target Users:** Người dùng chạy chế độ Tách riêng 2 luồng (`split`) và Gộp chung (`auto`) trên Antigravity IDE với kho lớn đa gói (`ULTRA`, `PRO`, `PLUS`, `PRO_TRIAL`, `FREE`).

## Boundaries
- **Always do:** Run automated tests before marking tasks done; preserve UTF-8 encoding (`encoding="utf-8"`, `ensure_ascii=False`)
- **Ask first:** Database/contract breaking changes, adding new external dependencies, destructive file operations
- **Never do:** Commit secrets, bypass failing tests, invent duplicate tables/utilities, kill or restart live `Antigravity.exe` or `language_server_windows_x64.exe`

## Acceptance Criteria (Given / When / Then)
- **AC-1 (Chống kẹt 2 chiều chế độ Tách riêng & nhận diện model động):** Given chế độ `split` khi tài khoản chính có Gemini `0%` (nhưng kho còn tài khoản Gemini dương) trong lúc rảnh/chọn model Gemini, hoặc khi nhánh Claude·GPT chỉ còn các tài khoản trong vùng vét (`0% < Claude <= ngưỡng`), hoặc khi gửi request bằng model mới/bên thứ ba (`claude-haiku-*`, `o3-*`, `o4-*` hoặc `MODEL_PLACEHOLDER_M*` học động từ `GetUserStatus`), When `WatchLoop` hoặc `ccpaproxy` định tuyến request, Then tài khoản chính tự thoát khỏi `0%` Gemini (đồng thời neo tài khoản cũ cho nhánh Claude), nhánh Claude·GPT dùng mượt tài khoản vùng vét `> 0%` thay vì nổ lỗi 429 trên tài khoản `0%`, và mọi model mới đều được định tuyến đúng nhánh.
- **AC-2 (Khử số ảo & chống kéo tụt ảo bình 5h trong `5h15p` cuối tuần):** Given tài khoản `PRO`/`ULTRA` còn dưới `5h15m` trước mốc Reset Tuần (Tuần `6%`, Giờ 5h `95%`), hoặc Google trả HTTP 200 khuyết 1 trong 2 bình, hoặc bình 5h đã qua giờ Reset khi khởi động lại, hoặc tài khoản mới chưa quét xong Cloud Code, When cập nhật `UpdateFromLiveSummary`, `FetchAccountQuotaNoSave`, `HydrateFromDisk`, và `ComputePoolTotals`, Then bình 5h không bao giờ bị kéo tụt ảo theo bình Tuần, bình bị khuyết giữ nguyên giá trị thật `prev` thay vì copy chéo, bình đã qua giờ Reset được phục hồi khỏi `0%`, và `Σ Tổng quota` không cộng số giả định `50%`/`100%` của tài khoản chưa quét.
- **AC-3 (Observer v13 tự đồng bộ hạn mức 2 luồng trên phiên IDE đang mở):** Given cửa sổ Antigravity đang mở với `preload.js` cũ (`__agyPreloadHandlesProxy=true` nhưng chưa có `__agySetLiveQuota`) và `language_server.exe` RAM đang giữ email cũ khác với `quotaSnap.email`, When Daemon phát hành `ObserverVersion = 13`, Then script main-world tự hot-upgrade, gọi ngay `/api/ui-sync/status` để nạp `quotaSnap` và ghi đè hạn mức 2 luồng vào `GetUserStatus` bất chấp độ trễ `curEm !== qs.email`, mở khóa ngay ô nhập chat.
- **AC-4 (Tương thích ngược toàn bộ kiểm thử hiện hữu):** Given toàn bộ bài kiểm thử hiện có trong `idlegate`, `switcher`, `uisync`, và `server`, When chạy kiểm thử hồi quy, Then 100% bài kiểm thử cũ và mới đều đạt.

## Clarifications & Open Questions
- Toàn bộ yêu cầu đã rõ ràng và khớp 100% với 2 nhóm phân tích người dùng vừa xác nhận `triển khai`.
