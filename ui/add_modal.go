// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/add_modal.go).
package ui

import (
	"as-auto-switcher/ui/antigravity"
	"sync"
)

type NavTab int

type QuotePauseReason uint32

type updaterServiceRunner interface {
	Apply() // sig: (func()) error
	Start() // sig: (context.Context)
	State() // sig: () updater.State
	Stop()  // sig: ()
}

// codexQuotaRunState size=16 bytes
type codexQuotaRunState struct {
	statusTicket uint64            // +0x0
	versions     map[string]uint64 // +0x8
}

// marqueeSegment size=32 bytes
type marqueeSegment struct {
	quoteIdx int          // +0x0
	colorIdx int          // +0x8
	x        float32      // +0x10
	width    float32      // +0x14
	textObj  *canvas.Text // +0x18
}

// updaterUIState size=104 bytes
type updaterUIState struct {
	mu             sync.Mutex                                     // +0x0
	serviceFactory func(func(updater.State)) updaterServiceRunner // +0x8
	runner         updaterServiceRunner                           // +0x10
	started        bool                                           // +0x20
	applying       atomic.Bool                                    // +0x24
	pending        atomic.Bool                                    // +0x28
	mutexBusyProbe func([]string) bool                            // +0x30
	btn            *widget.Button                                 // +0x38
	btnWrap        *v2.Container                                  // +0x40
	div            *canvas.Rectangle                              // +0x48
	divWrap        *v2.Container                                  // +0x50
	windowControls *v2.Container                                  // +0x58
	row1Header     *v2.Container                                  // +0x60
}

// Symbol: as-auto-switcher/ui.(*App).ShowAddAccountModal
// Source: ui/add_modal.go:34 (VA: 0x140a6d240, Size: 672 bytes)
func (r *App) ShowAddAccountModal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 35
	if r == nil {
		goto L_026f
	}
	// line 38
	// line 94
	// line 72
	if 1 >= nil {
		goto L_006d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 39
L_006d:
	v2 := arg3.SetOverview(arg4, arg5)
	_ = v2
	// line 40
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00ad
	}
	// line 122
	v3 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v3
	// line 42
L_00ad:
	v4 := r.IsMaskAccounts(arg3, arg4, arg5)
	_ = v4
	// line 43
	goto L_00f9
L_00f9:
	// line 44
	goto L_0145
L_0145:
	// line 41
	// line 42
	// line 41
	var recv5 any
	v5 := recv5.ShowAddAccountModalWithReload()
	_ = v5
	// line 49
	if v5 == nil {
		goto L_0253
	}
	// line 41
	// line 50
	v6 := r.Lock()
	_ = v6
	// line 51
	goto L_01eb
L_01eb:
	// line 52
	v7 := r.Unlock()
	_ = v7
	// line 53
	goto L_023c
L_023c:
L_0253:
	// line 59
	v8 := r.requestSessionSyncWithCapture(1)
	_ = v8
	// line 60
	return
L_026f:
	// line 36
	return
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowAddAccountModal.func1
// Source: ui/add_modal.go:44 (VA: 0x140a91a00, Size: 96 bytes)
func _App_ShowAddAccountModal_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 44
	// line 45
	v1 := arg0.showStatusBar(arg1, arg3, arg4, arg5)
	_ = v1
	// line 46
	var recv2 any
	v2 := recv2.autoHideStatusBar(-1294967296, arg1, arg3, arg4, arg5)
	_ = v2
	// line 47
	return
	// line 44
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowAddAccountModal.func2
// Source: ui/add_modal.go:53 (VA: 0x140a919a0, Size: 96 bytes)
func _App_ShowAddAccountModal_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 53
	// line 54
	v1 := arg1.Lock(arg2, arg3, arg4, arg5)
	_ = v1
	// line 55
	goto L_0042
L_0042:
	// line 56
	v2 := arg3.Unlock(arg4, arg5)
	_ = v2
	// line 57
	return
	// line 53
	goto L_0000
	return
}
