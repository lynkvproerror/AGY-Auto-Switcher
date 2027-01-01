package systray

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestParseICOEntries_EmbeddedAndMalformed(t *testing.T) {
	if len(EmbeddedIconICO) < 1024 {
		t.Fatalf("expected non-empty embedded agy-logo.ico, got %d bytes", len(EmbeddedIconICO))
	}

	entries, err := ParseICOEntries(EmbeddedIconICO)
	if err != nil {
		t.Fatalf("ParseICOEntries(EmbeddedIconICO) failed: %v", err)
	}
	if len(entries) < 4 {
		t.Fatalf("expected multi-resolution entries in EmbeddedIconICO, got %d", len(entries))
	}

	for _, tc := range []struct {
		target int
		wantW  int
	}{
		{target: 16, wantW: 16},
		{target: 20, wantW: 24},
		{target: 24, wantW: 24},
		{target: 32, wantW: 32},
		{target: 256, wantW: 256},
	} {
		best, ok := SelectBestICOEntry(entries, tc.target, tc.target)
		if !ok {
			t.Fatalf("SelectBestICOEntry(%d) returned ok=false", tc.target)
		}
		if best.Width != tc.wantW {
			t.Fatalf("SelectBestICOEntry(%d): got width=%d, want %d", tc.target, best.Width, tc.wantW)
		}
		if len(best.Data) == 0 {
			t.Fatalf("SelectBestICOEntry(%d): empty frame data", tc.target)
		}
	}

	// Malformed inputs
	if _, ok := SelectBestICOEntry(nil, 16, 16); ok {
		t.Fatal("expected SelectBestICOEntry(nil) to return false")
	}
	for name, bad := range map[string][]byte{
		"nil":            nil,
		"short_header":   {0, 0, 1, 0},
		"wrong_type_cur": {0, 0, 2, 0, 1, 0},
		"zero_count":     {0, 0, 1, 0, 0, 0},
		"truncated_dir":  {0, 0, 1, 0, 2, 0, 16, 16, 0, 0, 1, 0, 32, 0},
	} {
		if _, err := ParseICOEntries(bad); err == nil {
			t.Fatalf("expected ParseICOEntries(%s) to fail", name)
		}
	}

	// Out-of-bounds frame offset/size
	oob := make([]byte, 6+16)
	binary.LittleEndian.PutUint16(oob[2:4], 1)
	binary.LittleEndian.PutUint16(oob[4:6], 1)
	oob[6] = 16
	oob[7] = 16
	binary.LittleEndian.PutUint32(oob[6+8:6+12], 500)
	binary.LittleEndian.PutUint32(oob[6+12:6+16], 22)
	if _, err := ParseICOEntries(oob); err == nil {
		t.Fatal("expected out-of-bounds ICO frame to fail")
	}
}

func TestEncodeUTF16Tip_UnicodeAndSurrogateBoundary(t *testing.T) {
	if got := EncodeUTF16Tip("abc", 0); len(got) != 0 {
		t.Fatalf("expected empty slice for maxUnits=0, got %v", got)
	}
	if got := EncodeUTF16Tip("abc", 1); len(got) != 1 || got[0] != 0 {
		t.Fatalf("expected [0] for maxUnits=1, got %v", got)
	}

	vi := "AGY Auto Switcher • Đang trực: linh@gmail.com"
	u16 := EncodeUTF16Tip(vi, 128)
	if u16[len(u16)-1] != 0 {
		t.Fatal("expected NUL terminator at end of UTF-16 tooltip")
	}
	decoded := string(utf16.Decode(u16[:len(u16)-1]))
	if decoded != vi {
		t.Fatalf("UTF-16 roundtrip mismatch: got %q, want %q", decoded, vi)
	}

	// Place a surrogate-pair emoji (👑 = 2 UTF-16 code units: 0xD83D, 0xDC51) right across the truncation cut:
	// "ABCD" = 4 BMP units; maxUnits = 6 -> max 5 non-NUL units -> index 4 would hold high surrogate 0xD83D without 0xDC51!
	surrogateInput := "ABCD👑XYZ"
	cut := EncodeUTF16Tip(surrogateInput, 6)
	if len(cut) > 6 {
		t.Fatalf("expected len <= 6, got %d", len(cut))
	}
	if cut[len(cut)-1] != 0 {
		t.Fatal("expected trailing NUL terminator")
	}
	for i, unit := range cut[:len(cut)-1] {
		if unit >= 0xD800 && unit <= 0xDBFF {
			if i+1 >= len(cut)-1 || cut[i+1] < 0xDC00 || cut[i+1] > 0xDFFF {
				t.Fatalf("unpaired high surrogate 0x%04X at index %d in %v", unit, i, cut)
			}
		}
	}
	if gotStr := string(utf16.Decode(cut[:len(cut)-1])); gotStr != "ABCD" {
		t.Fatalf("expected clean surrogate-safe truncation to %q, got %q", "ABCD", gotStr)
	}
}

func TestIsControlCenterAppWindow_StrictAppVsNormalBrowser(t *testing.T) {
	validCases := []struct {
		title string
		class string
	}{
		{"⚡ AGY Auto Switcher — Pure-Go Control Center", "Chrome_WidgetWin_1"},
		{"AGY Auto Switcher — Pure-Go Control Center", "Chrome_WidgetWin_1"},
	}
	for _, tc := range validCases {
		if !IsControlCenterAppWindow(tc.title, tc.class) {
			t.Fatalf("expected IsControlCenterAppWindow(%q, %q) == true", tc.title, tc.class)
		}
	}

	rejectedCases := []struct {
		title string
		class string
	}{
		{"", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center", "Notepad"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center", ""},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Google Chrome", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Personal - Microsoft\u200b Edge", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center and 12 more pages - Personal - Microsoft Edge", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Brave", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Cốc Cốc", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Opera", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Chromium", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Thorium", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Arc", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Antigravity", "Chrome_WidgetWin_1"},
		{"spec.md - AGY Auto Switcher — Pure-Go Control Center - Visual Studio Code", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center - Cursor", "Chrome_WidgetWin_1"},
		{"⚡ AGY Auto Switcher — Pure-Go Control Center — Mozilla Firefox", "MozillaWindowClass"},
		{"Antigravity - workspace", "Chrome_WidgetWin_1"},
	}
	for _, tc := range rejectedCases {
		if IsControlCenterAppWindow(tc.title, tc.class) {
			t.Fatalf("expected IsControlCenterAppWindow(%q, %q) == false (must not hide normal browser/IDE windows)", tc.title, tc.class)
		}
	}
}

func TestMatchesNotifyIconExecutable(t *testing.T) {
	selfExe := `D:\Music\Ruby\Produce for Customer\Tools\AGY Auto Switcher\AGY-OAuth-Booster.exe`
	mustMatch := []string{
		`D:\Music\Ruby\Produce for Customer\Tools\AGY Auto Switcher\AGY-OAuth-Booster.exe`,
		`d:/music/ruby/produce for customer/tools/agy auto switcher/agy-oauth-booster.exe`,
		`{6D809377-6AF0-444B-8957-A3773F02200E}\AGY\AGY-OAuth-Booster.exe`,
		`{F38BF404-1D43-42F2-9305-67DE0B28FC23}\Tools\agy-oauth-booster.exe`,
	}
	for _, regPath := range mustMatch {
		if !MatchesNotifyIconExecutable(regPath, selfExe) {
			t.Fatalf("expected MatchesNotifyIconExecutable(%q, %q) == true", regPath, selfExe)
		}
	}

	mustReject := []string{
		"",
		`C:\Windows\explorer.exe`,
		`D:\OtherFolder\AGY-OAuth-Booster.exe`,
		`{6D809377-6AF0-444B-8957-A3773F02200E}\AGY\Not-AGY-OAuth-Booster.exe`,
		`{6D809377-6AF0-444B-8957-A3773F02200E}\PowerToys\PowerToys.exe`,
	}
	for _, regPath := range mustReject {
		if MatchesNotifyIconExecutable(regPath, selfExe) {
			t.Fatalf("expected MatchesNotifyIconExecutable(%q, %q) == false", regPath, selfExe)
		}
	}
}

func TestFormatTrayTooltip(t *testing.T) {
	tip1 := FormatTrayTooltip(MenuState{
		ActiveEmail:       "ruby.studio@example.com",
		AutoSwitchEnabled: true,
	}, "http://127.0.0.1:18990")
	if !strings.Contains(tip1, "BẬT") || !strings.Contains(tip1, "ruby.studio@example.com") {
		t.Fatalf("unexpected tooltip for active state: %q", tip1)
	}
	if u16 := EncodeUTF16Tip(tip1, 128); len(u16) > 128 {
		t.Fatalf("tooltip overflowed 128 UTF-16 units: %d", len(u16))
	}

	tip2 := FormatTrayTooltip(MenuState{
		ActiveEmail:       "",
		AutoSwitchEnabled: false,
	}, "http://127.0.0.1:18990")
	if !strings.Contains(tip2, "TẮT") || !strings.Contains(tip2, "127.0.0.1:18990") {
		t.Fatalf("unexpected tooltip when no active email: %q", tip2)
	}
}

func TestEmbeddedIcon_AmberOrangeOrbitPalette(t *testing.T) {
	entries, err := ParseICOEntries(EmbeddedIconICO)
	if err != nil {
		t.Fatalf("ParseICOEntries failed: %v", err)
	}
	for _, want := range []int{16, 24, 32, 48, 64, 128, 256} {
		best, ok := SelectBestICOEntry(entries, want, want)
		if !ok || best.Width != want {
			t.Fatalf("missing %dx%d frame in EmbeddedIconICO", want, want)
		}
	}
	big, _ := SelectBestICOEntry(entries, 256, 256)
	img, err := png.Decode(bytes.NewReader(big.Data))
	if err != nil {
		t.Fatalf("expected PNG-compressed 256x256 frame: %v", err)
	}
	b := img.Bounds()
	var warm, cool int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a>>8 < 200 {
				continue
			}
			rv, gv, bv := int(r>>8), int(g>>8), int(bl>>8)
			if rv > 200 && gv > 100 && bv < 95 && rv > bv+110 {
				warm++
			}
			if bv > 180 && bv > rv+60 {
				cool++
			}
		}
	}
	if warm < 2500 || warm <= cool*5 {
		t.Fatalf("expected Amber-Orange Orbit palette (warm=%d, cool=%d)", warm, cool)
	}
}
