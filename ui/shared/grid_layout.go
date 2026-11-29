// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/shared/grid_layout.go).
package shared

import (
	"fyne.io/fyne/v2/theme"
	"math"
)

// SymmetricGridWrapLayout size=24 bytes
type SymmetricGridWrapLayout struct {
	CellSize v2.Size // +0x0
	colCount int     // +0x8
	rowCount int     // +0x10
}

// Symbol: as-auto-switcher/ui/shared.NewSymmetricGridWrap
// Source: ui/shared/grid_layout.go:21 (VA: 0x140a1d640, Size: 288 bytes)
func NewSymmetricGridWrap(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	// line 22
	// line 12
	goto L_00bb
L_00bb:
	// line 22
	return
	// line 21
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*SymmetricGridWrapLayout).Layout
// Source: ui/shared/grid_layout.go:25 (VA: 0x140a1d760, Size: 832 bytes)
// Recovered signature: func([]v2.CanvasObject, v2.Size)
func (r *SymmetricGridWrapLayout) Layout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 25
	// line 30
	// line 26
	v1 := theme.Padding(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 27
	r.colCount = 1
	// line 28
	r.rowCount = 0
	// line 30
	// line 31
	goto L_009e
	v2 := math.Floor(r, arg3, arg4, arg5)
	_ = v2
	// line 40
	// line 31
	// line 43
L_009e:
	// line 31
	goto L_00ac
	// line 40
L_00ac:
	// line 33
	if r.colCount > 0 {
		goto L_00bb
	}
	// line 34
	r.colCount = 1
L_00bb:
	// line 37
	// line 40
	if r.colCount <= 0 {
		goto L_0122
	}
	if r.colCount <= nil {
		goto L_0122
	}
	// line 41
	// line 42
	// line 43
	if r.colCount <= nil {
		goto L_0119
	}
	// line 45
	// line 26
	// line 45
	goto L_0128
L_0119:
	// line 70
	// line 47
	goto L_0128
L_0122:
	// line 70
L_0128:
	// line 54
	// line 56
	// line 54
	// line 56
	goto L_0174
L_0148:
	// line 61
	// line 72
	// line 70
	// line 74
	// line 56
L_0174:
	// line 57
	// line 61
	// line 70
	// line 56
	// line 58
	goto L_0148
	// line 61
	if r.colCount == nil {
		goto L_02e0
	}
	if r.colCount != -1 {
		goto L_01fe
	}
	goto L_0203
L_01fe:
L_0203:
	if 0 != nil {
		goto L_020c
	}
	// line 62
L_020c:
	// line 65
	// line 66
	// line 68
	if r.colCount == nil {
		goto L_02d8
	}
	if r.colCount != -1 {
		goto L_0276
	}
	goto L_0280
L_0276:
L_0280:
	if 0 != nil {
		goto L_02a9
	}
	// line 70
	// line 74
	// line 70
	goto L_0148
L_02a9:
	// line 72
	// line 70
	// line 74
	// line 72
	goto L_0148
	// line 76
	return
L_02d8:
	// line 68
L_02e0:
	// line 61
	// line 25
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*SymmetricGridWrapLayout).MinSize
// Source: ui/shared/grid_layout.go:78 (VA: 0x140a1daa0, Size: 160 bytes)
// Recovered signature: func([]v2.CanvasObject) v2.Size
func (r *SymmetricGridWrapLayout) MinSize(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 78
	// line 80
	// line 79
	// line 84
	v1 := theme.Padding(r.rowCount, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 83
	// line 80
	// line 83
	// line 84
	// line 83
	// line 80
	return
	// line 78
	goto L_0000
	return
}
