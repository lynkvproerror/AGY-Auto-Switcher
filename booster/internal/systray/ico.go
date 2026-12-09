package systray

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// EmbeddedIconICO contains the multi-resolution official AGY Auto Switcher .ico asset (16x16..256x256 32bpp).
//
//go:embed agy-logo.ico
var EmbeddedIconICO []byte

// ControlCenterTitleMarker is the unique title substring of the Pure-Go Control Center page.
const ControlCenterTitleMarker = "AGY Auto Switcher — Pure-Go Control Center"

// ICOEntry represents a single icon image frame parsed from a .ico container.
type ICOEntry struct {
	Width    int
	Height   int
	BitCount int
	Data     []byte
}

// ParseICOEntries parses and bounds-checks all image frames inside a Windows .ico byte slice.
func ParseICOEntries(raw []byte) ([]ICOEntry, error) {
	if len(raw) < 6 {
		return nil, errors.New("ico data shorter than 6-byte ICONDIR header")
	}
	reserved := binary.LittleEndian.Uint16(raw[0:2])
	resType := binary.LittleEndian.Uint16(raw[2:4])
	count := int(binary.LittleEndian.Uint16(raw[4:6]))
	if reserved != 0 || resType != 1 {
		return nil, fmt.Errorf("invalid ico header (reserved=%d type=%d)", reserved, resType)
	}
	if count <= 0 {
		return nil, errors.New("ico contains zero icon entries")
	}
	dirEnd := 6 + count*16
	if len(raw) < dirEnd {
		return nil, fmt.Errorf("ico directory truncated: need %d bytes, have %d", dirEnd, len(raw))
	}

	entries := make([]ICOEntry, 0, count)
	for i := 0; i < count; i++ {
		off := 6 + i*16
		w := int(raw[off])
		if w == 0 {
			w = 256
		}
		h := int(raw[off+1])
		if h == 0 {
			h = 256
		}
		bpp := int(binary.LittleEndian.Uint16(raw[off+6 : off+8]))
		size := uint64(binary.LittleEndian.Uint32(raw[off+8 : off+12]))
		imgOff := uint64(binary.LittleEndian.Uint32(raw[off+12 : off+16]))
		if size == 0 || imgOff+size > uint64(len(raw)) {
			return nil, fmt.Errorf("ico entry %d out of bounds (offset=%d size=%d total=%d)", i, imgOff, size, len(raw))
		}
		entries = append(entries, ICOEntry{
			Width:    w,
			Height:   h,
			BitCount: bpp,
			Data:     raw[imgOff : imgOff+size],
		})
	}
	return entries, nil
}

// SelectBestICOEntry chooses the crispest icon frame for targetW x targetH (preferring smallest frame >= targetW with highest bit depth).
func SelectBestICOEntry(entries []ICOEntry, targetW, targetH int) (ICOEntry, bool) {
	if len(entries) == 0 {
		return ICOEntry{}, false
	}
	if targetW <= 0 {
		targetW = 16
	}
	if targetH <= 0 {
		targetH = targetW
	}

	var (
		bestGE    ICOEntry
		hasBestGE bool
		bestAny   = entries[0]
	)

	for _, e := range entries {
		// Track largest/highest-bpp fallback if all frames are smaller than targetW
		if e.Width > bestAny.Width || (e.Width == bestAny.Width && e.BitCount > bestAny.BitCount) {
			bestAny = e
		}
		if e.Width >= targetW && e.Height >= targetH {
			if !hasBestGE ||
				e.Width < bestGE.Width ||
				(e.Width == bestGE.Width && e.BitCount > bestGE.BitCount) {
				bestGE = e
				hasBestGE = true
			}
		}
	}
	if hasBestGE {
		return bestGE, true
	}
	return bestAny, true
}

// EncodeUTF16Tip converts tip into a NUL-terminated UTF-16 slice of at most maxUnits elements,
// guaranteeing that truncation never leaves an unpaired UTF-16 high surrogate (0xD800..0xDBFF).
func EncodeUTF16Tip(tip string, maxUnits int) []uint16 {
	if maxUnits <= 0 {
		return nil
	}
	if maxUnits == 1 {
		return []uint16{0}
	}
	u16 := utf16.Encode([]rune(tip))
	limit := maxUnits - 1
	if len(u16) > limit {
		u16 = u16[:limit]
		if len(u16) > 0 && u16[len(u16)-1] >= 0xD800 && u16[len(u16)-1] <= 0xDBFF {
			u16 = u16[:len(u16)-1]
		}
	}
	out := make([]uint16, len(u16)+1)
	copy(out, u16)
	out[len(u16)] = 0
	return out
}

// IsControlCenterAppWindow matches strictly the frameless Chromium --app Control Center window
// while excluding all multi-tab browser windows (Chrome, Edge, Brave, Cốc Cốc, Opera, Vivaldi, Chromium, Firefox, etc.)
// and Electron IDEs (Antigravity, VS Code, Cursor) whose titles append " - <Application Name>".
func IsControlCenterAppWindow(title, className string) bool {
	if strings.TrimSpace(className) != "Chrome_WidgetWin_1" {
		return false
	}
	clean := strings.NewReplacer(
		"\u200b", "",
		"\u200e", "",
		"\u200f", "",
		"\ufeff", "",
	).Replace(title)
	clean = strings.TrimSpace(clean)
	if clean == ControlCenterTitleMarker || clean == "⚡ "+ControlCenterTitleMarker {
		return true
	}
	// Tolerate any future leading status glyph prefix before ControlCenterTitleMarker,
	// but strictly forbid any trailing suffix after ControlCenterTitleMarker (such as " - Google Chrome" or " - Antigravity").
	if strings.HasSuffix(clean, ControlCenterTitleMarker) {
		prefix := strings.TrimSpace(strings.TrimSuffix(clean, ControlCenterTitleMarker))
		if prefix == "⚡" {
			return true
		}
	}
	return false
}

// MatchesNotifyIconExecutable reports whether a Windows 11 HKCU\Control Panel\NotifyIconSettings
// ExecutablePath entry (either a full drive path or a KnownFolder-GUID-prefixed path like "{...}\...\AGY-OAuth-Booster.exe")
// refers to selfExePath.
func MatchesNotifyIconExecutable(regExePath, selfExePath string) bool {
	regClean := strings.TrimSpace(strings.ReplaceAll(regExePath, "/", `\`))
	selfClean := strings.TrimSpace(strings.ReplaceAll(selfExePath, "/", `\`))
	if regClean == "" || selfClean == "" {
		return false
	}
	if strings.EqualFold(regClean, selfClean) {
		return true
	}
	// Windows 11 substitutes KnownFolder GUIDs (e.g. "{6D809377-...}\Folder\AGY-OAuth-Booster.exe") for paths under system folders.
	if strings.HasPrefix(regClean, "{") && strings.Contains(regClean, `}\`) {
		base := selfClean
		if idx := strings.LastIndexByte(selfClean, '\\'); idx >= 0 {
			base = selfClean[idx+1:]
		}
		if base != "" && base != "." {
			return strings.HasSuffix(strings.ToLower(regClean), `\`+strings.ToLower(base))
		}
	}
	return false
}
