# Tasks: Instant Autoswitch And Large Context Guard

> Execute **one task at a time** (small diff `<= 5` files). Follow **Test-First (TDD)**: write failing test from `Given/When/Then` first, implement minimal code, verify test passes, then mark `[x]`.

- [x] **T1:** TDD & triển khai bộ đọc nhanh kích thước ngữ cảnh hội thoại đang hoạt động (`QueryMaxActiveContextTokens`) từ 16 KB cuối `transcript.jsonl`
  - **Covers:** AC-3
  - **Files:** `booster/internal/idlegate/context_tokens_test.go`, `booster/internal/idlegate/context_tokens.go`
  - **Verify:** `cd booster && go test -v ./internal/idlegate -run TestQueryMaxActiveContextTokens`
- [x] **T2:** TDD & triển khai đổi nóng tức thì không chờ cổng rảnh trong `TriggerAutoSwitch` (giữ chờ an toàn khi fallback `RecycleLS`) + đệm ngưỡng ngữ cảnh lớn + poll nhanh `8s` khi bận
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `booster/internal/switcher/instant_autoswitch_test.go`, `booster/internal/switcher/engine.go`
  - **Verify:** `cd booster && go test -v ./internal/switcher -run "TestInstantAutoSwitch|TestLargeContextHeadroom"`
- [x] **T3:** Kiểm thử hồi quy toàn bộ các gói Go, kiểm định SDD `030` (`6/6`), đóng gói binary & khởi động lại daemon
  - **Covers:** AC-1, AC-2, AC-3, AC-4
  - **Files:** `specs/030-instant-autoswitch-and-large-context-guard/spec.md`, `specs/030-instant-autoswitch-and-large-context-guard/tasks.md`
  - **Verify:** `cd booster && go test ./... && go vet -unsafeptr=false ./...`
