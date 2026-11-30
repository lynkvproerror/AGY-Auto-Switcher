# Plan: Unblock Manual Account Switch & Suppress False Busy Error Banner

## Reused Existing Assets
- `booster/internal/guiwatch/patcher.go`: Existing `BuildProBinary`, `IsFullyPatchedProBinary`, `codePatchSites`, and `ManualSwitchGateRdata` (`0x141E5A9D8`: `"AGYManSw"`).
- `booster/internal/guiwatch/patcher_cont_test.go` & `guiwatch_test.go`: Existing end-to-end PE patcher verification, idempotency checks, and `--version` execution smoke tests.

## Architecture & Exact Binary Patch Design
1. **Force Dedicated Manual Gate (`0x1409E320D` in `ExecuteSwitchWithGate`):**
   - `_App_SwitchAccount_func2` (`0x140A95A94`) passes `rcx = autoCtrl.gate` (`!= nil`), causing `0x1409E320D: 75 66` (`jne +0x66`) to jump past `0x1409E322F`.
   - Patch `0x1409E320D`: `7566` -> `9090` (`nop; nop`). Concurrency between manual and auto switches remains serialized by `autoCtrl.manualSwitch` (`+0xdc`) and `autoCtrl.switchMu` (`+0xec`) inside `BeginManualSwitch` (`0x1409CD580`), plus UI `a.switching` (`ui/app.go:5858`).
2. **Zero-Call `pclntab`-Safe Manual Gate Hook (`0x1409E322F` & `0x1409E3425`):**
   - `0x1409E322F`: `e9f101000090e806f8ffff` — jumps to `0x1409E3425` to load `rax = 0x141E5A9D8, rbx = 1, rcx = 1`, then jumps back (`e9fafdffff`) to **`0x1409E3235`** so `call NewSwitchGate` executes at its exact original compiler `pclntab` safepoint (`return PC = 0x1409E323A`).
3. **Zero-Call Suppress `ErrSwitchGateBusy` Status Banner (`0x1409E7CF6` & `0x1409D2524`):**
   - In `_AutomationController_triggerSwitch_func1`, hook `0x1409E7CF6` (`4c8b024d85c0` -> `e929a8feff90`) after `rdx = [rsp+0x50]` (`&err`).
   - Cave at `0x1409D2524` (`28` bytes, zero `call`s): `mov rax, [rdx+8]; cmp rax, [0x1412D4808]; je 0x1409E7D4F; mov r8, [rdx]; test r8, r8; jmp 0x1409E7CFC`.
   - Total `PatchedSites` becomes `28` (`20` code/rodata + `6` text/branding + `2` icon packs).
