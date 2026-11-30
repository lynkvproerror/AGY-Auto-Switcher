package guiwatch

import (
	"bytes"
	"debug/pe"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed agy_logo.ico
var agyLogoICO []byte

const (
	// Site 1: ui/antigravity.(*AccountCardWidget).applyActionAndStatusState (+0x340):
	// Original: 3c 02 0f 85 95 05 00 00  (cmp al, 2; jne +0x8dd)
	// Patched : e9 98 05 00 00 90 90 90  (jmp +0x8dd; nop; nop; nop)
	applyActionMode2BranchVA = uint64(0x140A248A0)

	// Site 2: ui/antigravity.(*AccountCardWidget).applyActionAndStatusState.func1 (+0x12):
	// The OnTapped closure had a second guard swallowing clicks when !HasToken or needsOAuth:
	// Original: 80 79 21 00 74 42 80 b9 80 01 00 00 00 90 75 38  (je/jne +0x5a return)
	// Patched : 80 79 21 00 74 2a 80 b9 80 01 00 00 00 90 75 20  (je/jne +0x42 -> call r.onSwitch(r.Email)!)
	applyActionOnTappedGuardVA = uint64(0x140A353B2)

	// Site 6: SwitchAccountWithOptions (+0x2620 / 0x1406275E0):
	// Always skip continuation.(*Service).Dispatch ("Continue if you still have unfinished work...")
	// and fall through to xor edx, edx; jmp 0x1406277FE (RecordSwitchCompleted).
	// Original: 48 85 db 75 07 31 d2 e9 12 02 00 00  (test rbx, rbx; jne +7; xor edx, edx; jmp 0x1406277FE)
	// Patched : 48 85 db 90 90 31 d2 e9 12 02 00 00  (test rbx, rbx; nop; nop; xor edx, edx; jmp 0x1406277FE)
	skipDesktopContinuationVA = uint64(0x1406275E0)

	// Site 7: clireloader.(*Reloader).RelaunchAndContinue (+0x152 / 0x1405DEA52):
	// Right after initializing zero *RelaunchResult at [rsp+1F8h], jump directly to its
	// compiler-generated empty-thread return epilogue (0x1405DFE25) so all callers get err=nil
	// without dispatching the CLI continuation prompt.
	// Original: 48 8d bc 24 b0 07 00 00  (lea rdi, [rsp+7B0h])
	// Patched : e9 ce 13 00 00 90 90 90  (jmp 0x1405DFE25; nop; nop; nop)
	skipCliRelaunchVA = uint64(0x1405DEA52)

	// Site 8: manager.(*AccountManager).RemoveAccount (+0x409 / 0x140622BE9):
	// Replace call to SetDiscoveredAdded(email, false) with direct DeleteDiscovered(email)
	// (0x1405F6EE0) so removing an account also removes discovered_accounts/<email>.json on disk.
	// Original: 488b442468 488b5c2450 488b4c2430 31ff e8a126fdff
	// Patched : 488b442468 488b5c2450 488b4c2430 31ff e8e142fdff
	removeAccountDeleteDiscoveredVA = uint64(0x140622BE9)

	// Sites 9-12: Unbounded sync.(*WaitGroup).Wait() (0x14009FC60) calls inside shutdown paths.
	// NOPing these 5-byte calls lets Close()/Stop() keep context cancellation, Automation/Telemetry Stop,
	// bounded 500ms switch grace, modal close, and account flush while preventing UI-thread quit deadlocks.
	codexSwitchCloseWaitVA = uint64(0x140A15FCA)
	codexTelemStopWaitVA   = uint64(0x1409F44F8)
	appCloseCodexWgWaitVA  = uint64(0x140A71420)
	appCloseMainWgWaitVA   = uint64(0x140A716AA)

	// Sites 13-14: _AutomationController_OnTelemetryUpdate_func1 (0x1409E4919, 0x1409E4963):
	// Expand ErrSwitchGateBusy retry limit from 3 iterations (6s) to 120 iterations (240s @ 2s/tick)
	// so AutoSwitch waits through active RAN/chat turns instead of aborting after 6 seconds.
	autoSwitchBusyRetryMaxEnterVA = uint64(0x1409E4919)
	autoSwitchBusyRetryMaxExitVA  = uint64(0x1409E4963)

	// Site 15: .rdata float64 constant 0.02 (0x1413A93E0, file offset 0x13A79E0), referenced
	// across Antigravity model_quota/sorter/telemetry-cache & Codex evaluator depletion checks.
	// Raise from 0.02 (2%) -> 0.20 (20%) = 9a9999999999c93f.
	quotaDepleteThresholdVA = uint64(0x1413A93E0)

	// Site 16: .rdata endpoint slice slots [1..2] at 0x1412F2770..0x1412F278F (legacy "/GetUserStatus"
	// and "/user_status" return HTML on Antigravity 2.35.1). Point both slots to the live JSON Connect-RPC
	// endpoint "/exa.language_server_pb.LanguageServerService/GetUserStatus" (0x14137C53C, len 59).
	userStatusEndpointTableVA = uint64(0x1412F2770)

	// Site 17: ExecuteSwitchWithGate (0x1409E320D, 0x1409E322F, 0x1409E3425, 0x141E5A9D8) handles explicit UI manual switch clicks.
	// NOP 0x1409E320D (jne +0x66) so non-nil autoCtrl.gate from _App_SwitchAccount_func2 never bypasses manual gate init,
	// load "AGYManSw" in zero-call cave (0x1409E3425), and return to 0x1409E3235 so call NewSwitchGate stays at its pclntab safepoint.
	manualSwitchGateForceInitVA = uint64(0x1409E320D)
	manualSwitchGateHookVA      = uint64(0x1409E322F)
	manualSwitchGateCaveVA      = uint64(0x1409E3425)
	manualSwitchGateRdataVA     = uint64(0x141E5A9D8)

	// Site 18: SortCandidatesBurnDownWithTier.func1 (0x1409EA26F) compared WeeklyFraction ascending (ucomisd xmm1, xmm2).
	// Flip to ucomisd xmm2, xmm1 so highest WeeklyFraction sorts first, breaking ties by highest FiveHourFraction (0x1409EA23D).
	preferHighWeeklyQuotaDescVA = uint64(0x1409EA26F)

	// Site 19: _AutomationController_triggerSwitch_func1 (0x1409E7CF6 -> zero-call cave 0x1409D2524):
	// Skip emitting the red "Tự động chuyển chưa hoàn tất: ..." status banner when err == ErrSwitchGateBusy (0x1412D4808)
	// while Auto-Switch safely waits for Booster's IDLE_GATE to release.
	suppressAutoSwitchBusyStatusHookVA = uint64(0x1409E7CF6)
	suppressAutoSwitchBusyStatusCaveVA = uint64(0x1409D2524)
)

type codePatchSite struct {
	name    string
	va      uint64
	orig    []byte
	patched []byte
}

type textPatchSite struct {
	errLabel string
	orig     []byte
	patched  []byte
}

var (
	codePatchSites = []codePatchSite{
		{
			name:    "Mode2Branch",
			va:      applyActionMode2BranchVA,
			orig:    mustHex("3c020f8595050000"),
			patched: mustHex("e998050000909090"),
		},
		{
			name:    "OnTapped",
			va:      applyActionOnTappedGuardVA,
			orig:    mustHex("80792100744280b98001000000907538"),
			patched: mustHex("80792100742a80b98001000000907520"),
		},
		{
			name:    "SkipDesktopContinuation",
			va:      skipDesktopContinuationVA,
			orig:    mustHex("4885db750731d2e912020000"),
			patched: mustHex("4885db909031d2e912020000"),
		},
		{
			name:    "SkipCliRelaunch",
			va:      skipCliRelaunchVA,
			orig:    mustHex("488dbc24b0070000"),
			patched: mustHex("e9ce130000909090"),
		},
		{
			name:    "RemoveAccountDeleteDiscovered",
			va:      removeAccountDeleteDiscoveredVA,
			orig:    mustHex("488b442468488b5c2450488b4c243031ffe8a126fdff"),
			patched: mustHex("488b442468488b5c2450488b4c243031ffe8e142fdff"),
		},
		{
			name:    "CodexSwitchCloseWait",
			va:      codexSwitchCloseWaitVA,
			orig:    mustHex("e8919c68ff"),
			patched: mustHex("9090909090"),
		},
		{
			name:    "CodexTelemStopWait",
			va:      codexTelemStopWaitVA,
			orig:    mustHex("e863b76aff"),
			patched: mustHex("9090909090"),
		},
		{
			name:    "AppCloseCodexWgWait",
			va:      appCloseCodexWgWaitVA,
			orig:    mustHex("e83be862ff"),
			patched: mustHex("9090909090"),
		},
		{
			name:    "AppCloseMainWgWait",
			va:      appCloseMainWgWaitVA,
			orig:    mustHex("e8b1e562ff"),
			patched: mustHex("9090909090"),
		},
		{
			name:    "AutoSwitchBusyRetryMaxEnter",
			va:      autoSwitchBusyRetryMaxEnterVA,
			orig:    mustHex("4883f9037fc648894c2460"),
			patched: mustHex("4883f9787fc648894c2460"),
		},
		{
			name:    "AutoSwitchBusyRetryMaxExit",
			va:      autoSwitchBusyRetryMaxExitVA,
			orig:    mustHex("4883f9030f8478ffffff"),
			patched: mustHex("4883f9780f8478ffffff"),
		},
		{
			name:    "QuotaDepleteThreshold20Pct",
			va:      quotaDepleteThresholdVA,
			orig:    mustHex("7b14ae47e17a943f"),
			patched: mustHex("9a9999999999c93f"),
		},
		{
			name:    "UserStatusEndpointConnectRPC",
			va:      userStatusEndpointTableVA,
			orig:    mustHex("f2f03341010000000e00000000000000c5be3341010000000c00000000000000"),
			patched: mustHex("3cc53741010000003b000000000000003cc53741010000003b00000000000000"),
		},
		{
			name:    "ManualSwitchGateForceInit",
			va:      manualSwitchGateForceInitVA,
			orig:    mustHex("7566"),
			patched: mustHex("9090"),
		},
		{
			name:    "ManualSwitchGateHook",
			va:      manualSwitchGateHookVA,
			orig:    mustHex("31c031db89d9e806f8ffff"),
			patched: mustHex("e9f101000090e806f8ffff"),
		},
		{
			name:    "ManualSwitchGateCave",
			va:      manualSwitchGateCaveVA,
			orig:    mustHex("cccccccccccccccccccccccccccccccccccccccccccccccccccccc"),
			patched: mustHex("488d05ac754701bb01000000b901000000e9fafdffffcccccccccc"),
		},
		{
			name:    "ManualSwitchGateRdata",
			va:      manualSwitchGateRdataVA,
			orig:    mustHex("000000000000000000000000000000000000000000000000"),
			patched: mustHex("e8a9e5410100000008000000000000004147594d616e5377"),
		},
		{
			name:    "PreferHighWeeklyQuotaDesc",
			va:      preferHighWeeklyQuotaDescVA,
			orig:    mustHex("660f2eca0f97c0"),
			patched: mustHex("660f2ed10f97c0"),
		},
		{
			name:    "SuppressAutoSwitchBusyStatusHook",
			va:      suppressAutoSwitchBusyStatusHookVA,
			orig:    mustHex("4c8b024d85c0"),
			patched: mustHex("e929a8feff90"),
		},
		{
			name:    "SuppressAutoSwitchBusyStatusCave",
			va:      suppressAutoSwitchBusyStatusCaveVA,
			orig:    mustHex("cccccccccccccccccccccccccccccccccccccccccccccccccccccccc"),
			patched: mustHex("488b4208483b05d92290000f841a5801004c8b024d85c0e9bc570100"),
		},
	}

	textPatchSites = []textPatchSite{
		{
			errLabel: "chuỗi thông báo JSON thiếu",
			orig:     []byte("Chưa có file JSON của %s trong accounts_store/!"),
			patched:  []byte("Đang mở trình duyệt OAuth cho %s - chờ web!"),
		},
		{
			errLabel: "chuỗi thông báo token lỗi",
			orig:     []byte("Token của %s không hợp lệ!"),
			patched:  []byte("Đang mở lại OAuth cho: %s..."),
		},
		{
			errLabel: "chuỗi thông báo thiếu tài khoản",
			orig:     []byte("target account not found in account store"),
			patched:  []byte("Đang mở trình duyệt Google OAuth..."),
		},
		{
			errLabel: "chuỗi tiêu đề i18n AS Auto Switcher",
			orig:     []byte(`": "AS Auto Switcher"`),
			patched:  []byte(`":"AGY Auto Switcher"`),
		},
		{
			errLabel: "chuỗi tiêu đề cửa sổ chính ⚡ AS Auto Switcher",
			orig:     []byte("\xe2\x9a\xa1 AS Auto Switcher"),
			patched:  []byte("\xe2\x9a\xa1AGY Auto Switcher"),
		},
		{
			errLabel: "ngưỡng thông báo quota <=20%",
			orig:     []byte("<= 2%"),
			patched:  []byte("<=20%"),
		},
	}

	icoDirHeader = mustHex("0000010007001010000001002000")
)

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// PatchResult summarizes the binary unlock operation.
type PatchResult struct {
	OutputPath     string
	PatchedSites   int
	AlreadyPatched bool
}

func vaToFileOffset(raw []byte, targetVA uint64) (uint32, error) {
	f, err := pe.NewFile(bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("không thể phân tích PE64 header: %w", err)
	}
	defer f.Close()

	opt, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok {
		return 0, errors.New("tệp thực thi không phải định dạng PE32+ (AMD64)")
	}
	if targetVA < opt.ImageBase {
		return 0, errors.New("địa chỉ VA nhỏ hơn ImageBase")
	}
	rva := uint32(targetVA - opt.ImageBase)
	for _, sec := range f.Sections {
		if rva >= sec.VirtualAddress && rva < sec.VirtualAddress+sec.VirtualSize {
			return sec.Offset + (rva - sec.VirtualAddress), nil
		}
	}
	return 0, fmt.Errorf("không tìm thấy PE section chứa RVA 0x%x", rva)
}

// IsFullyPatchedProBinary returns true if the binary on disk already has all UI unlock, safe-switch, branding, and icon patches applied.
func IsFullyPatchedProBinary(exePath string) bool {
	raw, err := os.ReadFile(exePath)
	if err != nil {
		return false
	}
	for _, site := range codePatchSites {
		off, err := vaToFileOffset(raw, site.va)
		if err != nil || int(off)+len(site.patched) > len(raw) {
			return false
		}
		if !bytes.Equal(raw[off:int(off)+len(site.patched)], site.patched) {
			return false
		}
	}
	for _, tp := range textPatchSites {
		if !bytes.Contains(raw, tp.patched) {
			return false
		}
	}
	icoPos := bytes.Index(raw, icoDirHeader)
	if icoPos < 0 || icoPos+len(agyLogoICO) > len(raw) {
		return false
	}
	return bytes.Equal(raw[icoPos:icoPos+len(agyLogoICO)], agyLogoICO)
}

type icoSlice struct {
	size uint32
	data []byte
}

func parseICOPayloads(ico []byte) ([]icoSlice, error) {
	if len(ico) < 6 {
		return nil, errors.New("agy_logo.ico không hợp lệ")
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if count != 7 || len(ico) < 6+count*16 {
		return nil, fmt.Errorf("agy_logo.ico phải có đúng 7 kích thước icon (gặp %d)", count)
	}
	out := make([]icoSlice, 0, count)
	for i := 0; i < count; i++ {
		ent := ico[6+i*16 : 6+(i+1)*16]
		sz := binary.LittleEndian.Uint32(ent[8:12])
		off := binary.LittleEndian.Uint32(ent[12:16])
		if int(off)+int(sz) > len(ico) {
			return nil, errors.New("offset dữ liệu icon vượt quá agy_logo.ico")
		}
		out = append(out, icoSlice{size: sz, data: ico[off : off+sz]})
	}
	return out, nil
}

func patchIconPack(raw []byte) (int, error) {
	slices, err := parseICOPayloads(agyLogoICO)
	if err != nil {
		return 0, err
	}
	patchedBlocks := 0

	// 1. Replace embedded .ico inside .data (used by runtime window & tray icon)
	icoPos := bytes.Index(raw, icoDirHeader)
	if icoPos < 0 || icoPos+len(agyLogoICO) > len(raw) {
		return 0, errors.New("không tìm thấy khối icon .ico nhúng trong .data")
	}
	if !bytes.Equal(raw[icoPos:icoPos+len(agyLogoICO)], agyLogoICO) {
		copy(raw[icoPos:icoPos+len(agyLogoICO)], agyLogoICO)
		patchedBlocks++
	}

	// 2. Replace 7 matching RT_ICON payloads inside Windows PE .rsrc (Explorer / Taskbar / Shortcut icon)
	f, err := pe.NewFile(bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("không đọc được PE .rsrc: %w", err)
	}
	rsrc := f.Section(".rsrc")
	_ = f.Close()
	if rsrc == nil || int(rsrc.Offset)+int(rsrc.Size) > len(raw) {
		return 0, errors.New("không tìm thấy PE section .rsrc")
	}

	sizeToPayload := make(map[uint32][]byte, len(slices))
	for _, sl := range slices {
		sizeToPayload[sl.size] = sl.data
	}

	rsrcStart := int(rsrc.Offset)
	rsrcEnd := rsrcStart + int(rsrc.Size)
	scanLimit := rsrcStart + 0x2000
	if scanLimit > rsrcEnd {
		scanLimit = rsrcEnd
	}
	seenSizes := make(map[uint32]bool, len(slices))
	rsrcModified := false
	for pos := rsrcStart; pos+16 <= scanLimit; pos += 4 {
		dataRVA := binary.LittleEndian.Uint32(raw[pos : pos+4])
		sz := binary.LittleEndian.Uint32(raw[pos+4 : pos+8])
		cp := binary.LittleEndian.Uint32(raw[pos+8 : pos+12])
		res := binary.LittleEndian.Uint32(raw[pos+12 : pos+16])
		payload, ok := sizeToPayload[sz]
		if !ok || cp != 0 || res != 0 {
			continue
		}
		if dataRVA < rsrc.VirtualAddress || dataRVA >= rsrc.VirtualAddress+rsrc.VirtualSize {
			continue
		}
		foff := rsrcStart + int(dataRVA-rsrc.VirtualAddress)
		if foff+int(sz) > rsrcEnd {
			continue
		}
		if len(payload) >= 4 && !bytes.Equal(raw[foff:foff+len(payload)], payload) {
			copy(raw[foff:foff+len(payload)], payload)
			rsrcModified = true
		}
		seenSizes[sz] = true
	}
	if len(seenSizes) != len(slices) {
		return 0, fmt.Errorf("chỉ tìm thấy %d/%d RT_ICON entries trong .rsrc", len(seenSizes), len(slices))
	}
	if rsrcModified {
		patchedBlocks++
	}
	return patchedBlocks, nil
}

// BuildProBinary creates AGY_Auto_Switcher_Pro.exe with clickable [Cần OAuth] card buttons,
// safe continuation/delete patches, AGY Auto Switcher branding, and the new AGY logo pack.
func BuildProBinary(srcExePath, dstExePath string) (PatchResult, error) {
	for _, tp := range textPatchSites {
		if len(tp.orig) != len(tp.patched) {
			return PatchResult{}, errors.New("lỗi nội bộ: độ dài chuỗi thay thế UTF-8 không khớp tuyệt đối")
		}
	}

	raw, err := os.ReadFile(srcExePath)
	if err != nil {
		return PatchResult{}, fmt.Errorf("không đọc được tệp gốc %s: %w", srcExePath, err)
	}

	var res PatchResult
	res.OutputPath = dstExePath
	allAlready := true

	for _, site := range codePatchSites {
		off, err := vaToFileOffset(raw, site.va)
		if err != nil {
			return PatchResult{}, err
		}
		if int(off)+len(site.orig) > len(raw) || len(site.orig) != len(site.patched) {
			return PatchResult{}, errors.New("offset mã máy vượt quá kích thước tệp")
		}
		cur := raw[off : int(off)+len(site.orig)]
		switch {
		case bytes.Equal(cur, site.orig):
			copy(raw[off:], site.patched)
			res.PatchedSites++
			allAlready = false
		case bytes.Equal(cur, site.patched):
			// already patched
		default:
			return PatchResult{}, fmt.Errorf("byte mã máy %s tại 0x%x không khớp phiên bản v1.5.10 (%x)", site.name, site.va, cur)
		}
	}

	for _, tp := range textPatchSites {
		replacedThisSite := false
		for {
			idx := bytes.Index(raw, tp.orig)
			if idx < 0 {
				break
			}
			copy(raw[idx:], tp.patched)
			replacedThisSite = true
		}
		if replacedThisSite {
			res.PatchedSites++
			allAlready = false
		} else if !bytes.Contains(raw, tp.patched) {
			return PatchResult{}, fmt.Errorf("không tìm thấy %s trong .rdata", tp.errLabel)
		}
	}

	iconBlocks, iconErr := patchIconPack(raw)
	if iconErr != nil {
		return PatchResult{}, iconErr
	}
	if iconBlocks > 0 {
		res.PatchedSites += iconBlocks
		allAlready = false
	}

	res.AlreadyPatched = allAlready

	if err := os.MkdirAll(filepath.Dir(dstExePath), 0o755); err != nil {
		return PatchResult{}, err
	}
	tmpPath := fmt.Sprintf("%s.tmp.%d", dstExePath, os.Getpid())
	if err := os.WriteFile(tmpPath, raw, 0o755); err != nil {
		return PatchResult{}, fmt.Errorf("không thể ghi tệp nhị phân Pro: %w", err)
	}

	_ = os.Remove(dstExePath + ".old")
	if err := os.Rename(tmpPath, dstExePath); err != nil {
		// On Windows NTFS, rename running executable to .old first, then place new executable
		_ = os.Rename(dstExePath, dstExePath+".old")
		if err2 := os.Rename(tmpPath, dstExePath); err2 != nil {
			_ = os.Remove(tmpPath)
			return PatchResult{}, fmt.Errorf("không thể cập nhật tệp nhị phân Pro: %w", err2)
		}
	}

	return res, nil
}
