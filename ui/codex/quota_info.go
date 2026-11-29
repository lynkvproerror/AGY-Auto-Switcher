// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/codex/quota_info.go).
package codex

import (
	"as-auto-switcher/ui/shared"
)

// quotaInfoRegion size=88 bytes
type quotaInfoRegion struct {
	widget.BaseWidget                 // +0x0
	content           v2.CanvasObject // +0x38
	text              string          // +0x48
}

// Symbol: as-auto-switcher/ui/codex.(*quotaInfoRegion).CreateRenderer
// Source: ui/codex/quota_info.go:25 (VA: 0x140a428c0, Size: 224 bytes)
// Recovered signature: func() v2.WidgetRenderer
func (r *quotaInfoRegion) CreateRenderer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 25
	// line 26
	// line 204
	// line 20
	goto L_0095
L_0095:
	// line 26
	return
	// line 25
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*quotaInfoRegion).MouseIn
// Source: ui/codex/quota_info.go:29 (VA: 0x140a429a0, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *quotaInfoRegion) MouseIn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	// line 31
	return
	// line 30
	// line 33
	v1 := shared.ShowTooltip(r, r.text, arg4, arg5)
	_ = v1
	// line 34
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*quotaInfoRegion).MouseMoved
// Source: ui/codex/quota_info.go:36 (VA: 0x140a42a00, Size: 96 bytes)
// Recovered signature: func(*desktop.MouseEvent)
func (r *quotaInfoRegion) MouseMoved(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 36
	// line 37
	v1 := shared.MoveTooltip(r, arg2, arg3, arg4, arg5)
	_ = v1
	// line 38
	return
	// line 36
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/codex.(*quotaInfoRegion).MouseOut
// Source: ui/codex/quota_info.go:40 (VA: 0x140a42a60, Size: 64 bytes)
// Recovered signature: func()
func (r *quotaInfoRegion) MouseOut(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 40
	// line 41
	// line 45
	v1 := shared.HideTooltip(r, arg2, arg3, arg4, arg5)
	_ = v1
	// line 42
	return
	// line 40
	goto L_0000
	return
}
