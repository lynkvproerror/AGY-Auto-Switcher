// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/manager/timeline.go).
package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.LogSwitchEvent
// Source: internal/engines/antigravity/manager/timeline.go:29 (VA: 0x140630f20, Size: 992 bytes)
func LogSwitchEvent(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	// line 29
	// line 30
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 33
	v2 := os.MkdirAll(arg0, arg1, 493, arg3, arg4, arg5)
	_ = v2
	// line 35
	v3 := time.Now(v2, 493, arg3, arg4, arg5)
	_ = v3
	v4 := v3.Format(493, "2006-01-02", 10, arg5)
	_ = v4
	// line 36
	v5 := fmt.Sprintf("%s_switch_timeline.log", 22, 1, arg5)
	_ = v5
	// line 131
	v6 := filepath.join(v5, 2, 1, arg5)
	_ = v6
	// line 38
	v7 := os.OpenFile(v6, 1089, 420, 1, arg5)
	_ = v7
	// line 39
	// line 30
	// line 40
	return
	// line 38
	// line 42
	// line 44
	v8 := time.Now(v7, _LogSwitchEvent_deferwrap1, 420, 1, arg5)
	_ = v8
	v9 := v8.Format(_LogSwitchEvent_deferwrap1, "15:04:05.000", 12, arg5)
	_ = v9
	// line 46
	if arg7 != nil {
		goto L_01ae
	}
	goto L_0236
L_01ae:
	// line 44
	// line 47
	// line 1078
	// line 47
	v10 := fmt.Sprintf("[+ %6dms] ", 10, 1, arg5)
	_ = v10
	// line 50
L_0236:
	v11 := fmt.Sprintf("[%s] %s[%-16s] %s\n", 18, 4, arg5)
	_ = v11
	// line 320
	// line 51
	// line 320
	// line 321
	v12 := v7.Write(v11, 4, arg5)
	_ = v12
	// line 52
	return
	// line 320
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.LogSwitchEvent.deferwrap1
// Source: internal/engines/antigravity/manager/timeline.go:42 (VA: 0x140632560, Size: 64 bytes)
func _LogSwitchEvent_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 42
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 42
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.PruneDailySwitchTimelineLogs
// Source: internal/engines/antigravity/manager/timeline.go:55 (VA: 0x140631300, Size: 928 bytes)
func PruneDailySwitchTimelineLogs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	// line 56
	if arg2 > nil {
		goto L_002c
	}
L_002c:
	// line 59
	// line 60
	v1 := strings.TrimSpace(arg0, arg1, 7, arg3, arg4, arg5)
	_ = v1
	// line 64
	v2 := os.ReadDir(arg0, arg1, 20, arg3, arg4, arg5)
	_ = v2
	// line 65
	// line 60
	if arg3 != nil {
		goto L_008d
	}
	// line 73
	goto L_0104
L_008d:
	// line 64
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg5)
	_ = v3
	// line 66
	if v3 == nil {
		goto L_00c9
	}
	// line 67
	return
L_00c9:
	// line 69
	return
L_00e1:
	// line 73
L_0104:
	// line 74
	goto L_00e1
	// line 21
	if arg3 >= 20 {
		goto L_017b
	}
	goto L_0194
L_017b:
L_0194:
	// line 507
	// line 74
	if 0 == nil {
		goto L_0214
	}
	// line 75
	if 0 < arg3 {
		goto L_01b4
	}
	goto L_01cd
L_01b4:
L_01cd:
	goto L_020a
L_020a:
	goto L_00e1
L_0214:
	// line 74
	goto L_00e1
	// line 80
	v4 := sort.Slice()
	_ = v4
	// line 84
	if arg3 <= 7 {
		goto L_029f
	}
	// line 89
	goto L_0338
L_029f:
	// line 85
	return
L_02ae:
	// line 89
	// line 90
	// line 131
	v5 := filepath.join(2, 7)
	_ = v5
	// line 91
	v6 := os.Remove(v5, 2, 7)
	_ = v6
	// line 89
L_0338:
	if 7 >= arg3 {
		goto L_0348
	}
	// line 90
	if 7 < arg3 {
		goto L_02ae
	}
	goto L_0355
L_0348:
	// line 96
	return
L_0355:
	// line 90
	// line 55
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.PruneDailySwitchTimelineLogs.func1
// Source: internal/engines/antigravity/manager/timeline.go:80 (VA: 0x1406325a0, Size: 192 bytes)
func _PruneDailySwitchTimelineLogs_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 80
	// line 81
	if arg0 >= nil {
		goto L_0099
	}
	// line 80
	// line 81
	if arg1 >= nil {
		goto L_0094
	}
	return
L_0094:
L_0099:
	// line 80
	goto L_0000
	return
}
