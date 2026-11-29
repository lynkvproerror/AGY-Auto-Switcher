// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/automation/safety_stop.go).
package automation

import (
	"as-auto-switcher/internal/core/preferences"
)

// SafetyStopManager size=32 bytes
type SafetyStopManager struct {
	mu        sync.Mutex           // +0x0
	persister PreferencesPersister // +0x8
	notifier  StatusNotifier       // +0x10
	onStop    func()               // +0x18
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SafetyStopManager).ExecuteSafetyStop
// Source: internal/engines/codex/automation/safety_stop.go:41 (VA: 0x140a06500, Size: 416 bytes)
// Recovered signature: func(context.Context, string, bool) (bool, error)
func (r *SafetyStopManager) ExecuteSafetyStop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 41
	// line 46
	// line 63
	// line 42
	// line 63
	// line 70
	// line 43
	// line 63
	// line 43
	// line 63
	// line 46
	if arg5 == nil {
		goto L_00d7
	}
	// line 47
	if r.notifier == nil {
		goto L_00a7
	}
	// line 48
L_00a7:
	// line 50
	return
L_00d7:
	// line 53
	// line 54
	// line 57
	return
	return
	// line 41
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*SafetyStopManager).ExecuteSafetyStop.deferwrap1
// Source: internal/engines/codex/automation/safety_stop.go:43 (VA: 0x140a0a2c0, Size: 64 bytes)
func _SafetyStopManager_ExecuteSafetyStop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 43
	// line 65
	// line 194
	// line 195
	// line 198
	// line 43
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.DefaultPreferencesPersister.func1
// Source: internal/engines/codex/automation/safety_stop.go:62 (VA: 0x140a09f60, Size: 256 bytes)
func _DefaultPreferencesPersister_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 62
	v1 := new(bool)
	_ = v1
	// line 63
	v2 := preferences.LoadUIPreferences(arg0, arg3, arg4, arg5)
	_ = v2
	// line 64
	if v2 == nil {
		goto L_0084
	}
	// line 67
	goto L_007e
L_007e:
	goto L_00d1
L_0084:
	// line 65
	goto L_00cd
L_00cd:
L_00d1:
	// line 69
	v3 := preferences.SaveUIPreferences(64, arg3, v1, arg5)
	_ = v3
	return
	// line 62
	goto L_0000
	return
}
