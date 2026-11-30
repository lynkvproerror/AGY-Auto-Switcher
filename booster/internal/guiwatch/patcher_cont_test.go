package guiwatch

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBuildProBinary_PatchesContinuationDispatchAndCliRelaunch(t *testing.T) {
	stockExe := filepath.Join("..", "..", "..", "release_pkg", "bin", "AS_Auto_Switcher.exe")
	if _, err := os.Stat(stockExe); err != nil {
		t.Skipf("stock exe not present at %s: %v", stockExe, err)
	}

	tmpDir := t.TempDir()
	dstExe := filepath.Join(tmpDir, "AS_Auto_Switcher_Pro.exe")

	res, err := BuildProBinary(stockExe, dstExe)
	if err != nil {
		t.Fatalf("BuildProBinary failed: %v", err)
	}
	if res.PatchedSites != 28 {
		t.Fatalf("expected 28 patched sites (20 code/rodata + 6 text/branding + 2 icon packs), got %d", res.PatchedSites)
	}
	if !IsFullyPatchedProBinary(dstExe) {
		t.Fatalf("expected IsFullyPatchedProBinary(%s) == true", dstExe)
	}

	raw, err := os.ReadFile(dstExe)
	if err != nil {
		t.Fatalf("read patched binary: %v", err)
	}
	if !bytes.Contains(raw, []byte(`":"AGY Auto Switcher"`)) || !bytes.Contains(raw, []byte("\xe2\x9a\xa1AGY Auto Switcher")) {
		t.Fatalf("expected AGY Auto Switcher branding strings in patched binary")
	}
	if !bytes.Contains(raw, agyLogoICO) {
		t.Fatalf("expected embedded AGY .ico pack in patched binary")
	}

	// Verify Site 6: SwitchAccountWithOptions skips continuation.(*Service).Dispatch
	off6, err := vaToFileOffset(raw, 0x1406275E0)
	if err != nil {
		t.Fatalf("vaToFileOffset(Site 6): %v", err)
	}
	wantSite6, _ := hex.DecodeString("4885db909031d2e912020000")
	if !bytes.Equal(raw[off6:off6+uint32(len(wantSite6))], wantSite6) {
		t.Fatalf("Site 6 bytes mismatch: got %x want %x", raw[off6:off6+uint32(len(wantSite6))], wantSite6)
	}

	// Verify Site 7: clireloader.RelaunchAndContinue returns empty result instead of sending prompt
	off7, err := vaToFileOffset(raw, 0x1405DEA52)
	if err != nil {
		t.Fatalf("vaToFileOffset(Site 7): %v", err)
	}
	wantSite7, _ := hex.DecodeString("e9ce130000909090")
	if !bytes.Equal(raw[off7:off7+uint32(len(wantSite7))], wantSite7) {
		t.Fatalf("Site 7 bytes mismatch: got %x want %x", raw[off7:off7+uint32(len(wantSite7))], wantSite7)
	}

	// Verify Site 8: RemoveAccount calls DeleteDiscovered instead of SetDiscoveredAdded
	off8, err := vaToFileOffset(raw, 0x140622BE9)
	if err != nil {
		t.Fatalf("vaToFileOffset(Site 8): %v", err)
	}
	wantSite8, _ := hex.DecodeString("488b442468488b5c2450488b4c243031ffe8e142fdff")
	if !bytes.Equal(raw[off8:off8+uint32(len(wantSite8))], wantSite8) {
		t.Fatalf("Site 8 bytes mismatch: got %x want %x", raw[off8:off8+uint32(len(wantSite8))], wantSite8)
	}

	// Verify Sites 9-12: unbounded WaitGroup.Wait() calls during Close/Stop are NOPed cleanly
	nop5 := []byte{0x90, 0x90, 0x90, 0x90, 0x90}
	for _, tc := range []struct {
		name string
		va   uint64
	}{
		{"CodexSwitchCloseWait", 0x140A15FCA},
		{"CodexTelemStopWait", 0x1409F44F8},
		{"AppCloseCodexWgWait", 0x140A71420},
		{"AppCloseMainWgWait", 0x140A716AA},
	} {
		off, err := vaToFileOffset(raw, tc.va)
		if err != nil {
			t.Fatalf("vaToFileOffset(%s): %v", tc.name, err)
		}
		if !bytes.Equal(raw[off:off+5], nop5) {
			t.Fatalf("%s bytes mismatch: got %x want %x", tc.name, raw[off:off+5], nop5)
		}
	}

	// Verify Sites 13-14: OnTelemetryUpdate busy-gate retry cap expanded from 3 to 120 iterations (240s)
	off13, err := vaToFileOffset(raw, 0x1409E4919)
	if err != nil {
		t.Fatalf("vaToFileOffset(AutoSwitchBusyRetryMaxEnter): %v", err)
	}
	want13, _ := hex.DecodeString("4883f9787fc648894c2460")
	if !bytes.Equal(raw[off13:off13+uint32(len(want13))], want13) {
		t.Fatalf("Site 13 bytes mismatch: got %x want %x", raw[off13:off13+uint32(len(want13))], want13)
	}

	off14, err := vaToFileOffset(raw, 0x1409E4963)
	if err != nil {
		t.Fatalf("vaToFileOffset(AutoSwitchBusyRetryMaxExit): %v", err)
	}
	want14, _ := hex.DecodeString("4883f9780f8478ffffff")
	if !bytes.Equal(raw[off14:off14+uint32(len(want14))], want14) {
		t.Fatalf("Site 14 bytes mismatch: got %x want %x", raw[off14:off14+uint32(len(want14))], want14)
	}

	// Verify 20% (0.20) quota threshold float64 at 0x1413A93E0 and "<=20%" diagnostic strings
	offThresh, err := vaToFileOffset(raw, 0x1413A93E0)
	if err != nil {
		t.Fatalf("vaToFileOffset(QuotaDepleteThreshold20Pct): %v", err)
	}
	want20Pct, _ := hex.DecodeString("9a9999999999c93f")
	if !bytes.Equal(raw[offThresh:offThresh+8], want20Pct) {
		t.Fatalf("0x1413A93E0 threshold bytes mismatch: got %x want %x", raw[offThresh:offThresh+8], want20Pct)
	}
	if !bytes.Contains(raw, []byte("<=20%")) || bytes.Contains(raw, []byte("<= 2%")) {
		t.Fatalf("expected <=20%% strings and zero <= 2%% strings in patched binary")
	}

	// Verify Site 18: PreferHighWeeklyQuotaDesc flips WeeklyFraction comparator (0x1409EA26F) from ASC to DESC
	// and preserves FiveHourFraction DESC comparator (0x1409EA23D).
	offWk, err := vaToFileOffset(raw, 0x1409EA26F)
	if err != nil {
		t.Fatalf("vaToFileOffset(PreferHighWeeklyQuotaDesc): %v", err)
	}
	wantDescCmp, _ := hex.DecodeString("660f2ed10f97c0")
	if !bytes.Equal(raw[offWk:offWk+uint32(len(wantDescCmp))], wantDescCmp) {
		t.Fatalf("0x1409EA26F Weekly DESC comparator mismatch: got %x want %x", raw[offWk:offWk+uint32(len(wantDescCmp))], wantDescCmp)
	}
	off5h, err := vaToFileOffset(raw, 0x1409EA23D)
	if err != nil {
		t.Fatalf("vaToFileOffset(FiveHourDescCmp): %v", err)
	}
	if !bytes.Equal(raw[off5h:off5h+uint32(len(wantDescCmp))], wantDescCmp) {
		t.Fatalf("0x1409EA23D 5h DESC comparator mismatch: got %x want %x", raw[off5h:off5h+uint32(len(wantDescCmp))], wantDescCmp)
	}

	// Verify Site 16: GetUserStatus endpoint slots [1..2] (0x1412f2770..0x1412f278f) point to Connect-RPC GetUserStatus
	offEP, err := vaToFileOffset(raw, 0x1412F2770)
	if err != nil {
		t.Fatalf("vaToFileOffset(UserStatusEndpointConnectRPC): %v", err)
	}
	wantEP, _ := hex.DecodeString("3cc53741010000003b000000000000003cc53741010000003b00000000000000")
	if !bytes.Equal(raw[offEP:offEP+32], wantEP) {
		t.Fatalf("0x1412F2770 endpoint table mismatch: got %x want %x", raw[offEP:offEP+32], wantEP)
	}

	// Verify Site 17: ExecuteSwitchWithGate forces dedicated manual mutex ("AGYManSw") even when caller passes non-nil gate,
	// keeping call NewSwitchGate at its original pclntab safepoint (0x1409E3235) with zero CALLs in cave (0x1409E3425).
	offForce, err := vaToFileOffset(raw, 0x1409E320D)
	if err != nil {
		t.Fatalf("vaToFileOffset(ManualSwitchGateForceInit): %v", err)
	}
	if !bytes.Equal(raw[offForce:offForce+2], []byte{0x90, 0x90}) {
		t.Fatalf("0x1409E320D non-nil gate bypass not NOPed: got %x want 9090", raw[offForce:offForce+2])
	}
	offHook, err := vaToFileOffset(raw, 0x1409E322F)
	if err != nil {
		t.Fatalf("vaToFileOffset(ManualSwitchGateHook): %v", err)
	}
	wantHook, _ := hex.DecodeString("e9f101000090e806f8ffff")
	if !bytes.Equal(raw[offHook:offHook+uint32(len(wantHook))], wantHook) {
		t.Fatalf("0x1409E322F manual hook mismatch: got %x want %x", raw[offHook:offHook+uint32(len(wantHook))], wantHook)
	}
	offCave17, err := vaToFileOffset(raw, 0x1409E3425)
	if err != nil {
		t.Fatalf("vaToFileOffset(ManualSwitchGateCave): %v", err)
	}
	wantCave17, _ := hex.DecodeString("488d05ac754701bb01000000b901000000e9fafdffffcccccccccc")
	if !bytes.Equal(raw[offCave17:offCave17+uint32(len(wantCave17))], wantCave17) {
		t.Fatalf("0x1409E3425 manual cave mismatch: got %x want %x", raw[offCave17:offCave17+uint32(len(wantCave17))], wantCave17)
	}
	offRd, err := vaToFileOffset(raw, 0x141E5A9D8)
	if err != nil {
		t.Fatalf("vaToFileOffset(ManualSwitchGateRdata): %v", err)
	}
	wantRd, _ := hex.DecodeString("e8a9e5410100000008000000000000004147594d616e5377")
	if !bytes.Equal(raw[offRd:offRd+uint32(len(wantRd))], wantRd) {
		t.Fatalf("0x141E5A9D8 manual rdata mismatch: got %x want %x", raw[offRd:offRd+uint32(len(wantRd))], wantRd)
	}

	// Verify Site 19: triggerSwitch.func1 skips emitting red incomplete-switch banner on ErrSwitchGateBusy (zero-call cave)
	offHook19, err := vaToFileOffset(raw, 0x1409E7CF6)
	if err != nil {
		t.Fatalf("vaToFileOffset(SuppressAutoSwitchBusyStatusHook): %v", err)
	}
	wantHook19, _ := hex.DecodeString("e929a8feff90")
	if !bytes.Equal(raw[offHook19:offHook19+uint32(len(wantHook19))], wantHook19) {
		t.Fatalf("0x1409E7CF6 busy-status hook mismatch: got %x want %x", raw[offHook19:offHook19+uint32(len(wantHook19))], wantHook19)
	}
	offCave19, err := vaToFileOffset(raw, 0x1409D2524)
	if err != nil {
		t.Fatalf("vaToFileOffset(SuppressAutoSwitchBusyStatusCave): %v", err)
	}
	wantCave19, _ := hex.DecodeString("488b4208483b05d92290000f841a5801004c8b024d85c0e9bc570100")
	if !bytes.Equal(raw[offCave19:offCave19+uint32(len(wantCave19))], wantCave19) {
		t.Fatalf("0x1409D2524 busy-status cave mismatch: got %x want %x", raw[offCave19:offCave19+uint32(len(wantCave19))], wantCave19)
	}

	// Verify idempotency on second pass
	res2, err := BuildProBinary(dstExe, dstExe)
	if err != nil {
		t.Fatalf("second BuildProBinary pass failed: %v", err)
	}
	if !res2.AlreadyPatched || res2.PatchedSites != 0 {
		t.Fatalf("expected AlreadyPatched=true PatchedSites=0 on second run, got %+v", res2)
	}

	// Verify patched binary launches --version cleanly
	out, err := exec.Command(dstExe, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("patched binary --version failed: %v\noutput: %s", err, string(out))
	}
}
