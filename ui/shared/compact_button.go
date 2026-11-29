// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/shared/compact_button.go).
package shared

// compactButtonLayout size=0 bytes
type compactButtonLayout struct {
}

// ThemePalette size=64 bytes
type ThemePalette struct {
	Name         string      // +0x0
	Background   color.NRGBA // +0x10
	Card         color.NRGBA // +0x14
	CardActive   color.NRGBA // +0x18
	BorderSubtle color.NRGBA // +0x1c
	BorderActive color.NRGBA // +0x20
	Text         color.NRGBA // +0x24
	TextMuted    color.NRGBA // +0x28
	Primary      color.NRGBA // +0x2c
	Success      color.NRGBA // +0x30
	Warning      color.NRGBA // +0x34
	Danger       color.NRGBA // +0x38
	Button       color.NRGBA // +0x3c
}

// Symbol: as-auto-switcher/ui/shared.CompactButton
// Source: ui/shared/compact_button.go:11 (VA: 0x140a1d400, Size: 224 bytes)
func CompactButton(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 11
	// line 12
	goto L_0056
L_0056:
	goto L_00b8
L_00b8:
	return
	// line 11
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.compactButtonLayout.MinSize
// Source: ui/shared/compact_button.go:17 (VA: 0x140a1d4e0, Size: 128 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r compactButtonLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 17
	// line 18
	if arg1 == nil {
		goto L_004c
	}
	// line 21
	// line 22
	// line 23
	if arg1 <= nil {
		goto L_0046
	}
L_0046:
	// line 26
	return
L_004c:
	// line 19
	return
	// line 17
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.compactButtonLayout.Layout
// Source: ui/shared/compact_button.go:29 (VA: 0x140a1d560, Size: 224 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r compactButtonLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	if arg1 != nil {
		goto L_0022
	}
	// line 31
	return
L_0022:
	// line 30
	// line 33
	v1 := r.MinSize(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 34
	// line 35
	// line 36
	return
	// line 29
	goto L_0000
	return
}
