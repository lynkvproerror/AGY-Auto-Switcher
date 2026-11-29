// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/automation/timeline.go).
package automation

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Symbol: as-auto-switcher/internal/engines/codex/automation.(*AutomationController).reportReactiveSwitchError
// Source: internal/engines/codex/automation/timeline.go:15 (VA: 0x140a09400, Size: 2592 bytes)
func (r *AutomationController) reportReactiveSwitchError(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 15
	// line 16
	if arg4 > 2 {
		goto L_0082
	}
	goto L_00d6
L_0082:
	// line 20
	// line 17
	// line 44
	// line 20
	// line 17
	// line 21
L_00d6:
	// line 17
	// line 16
	// line 17
	goto L_0160
L_00ee:
	// line 18
	// line 17
	// line 44
	// line 20
	// line 44
	// line 17
	// line 21
	// line 20
	// line 17
	// line 20
L_0160:
	// line 17
	// line 18
	s1 := "/" + 1 + arg7
	_ = s1
	if arg4 < nil {
		goto L_01f4
	}
	goto L_0276
L_01f4:
	// line 17
	// line 18
	if arg3 != nil {
		goto L_023c
	}
	goto L_0276
L_023c:
L_0276:
	goto L_00ee
	// line 20
	v2 := strings.Join(arg4, ", ", 2)
	_ = v2
	if arg6 == nil {
		goto L_032f
	}
	goto L_0332
L_032f:
L_0332:
	v3 := fmt.Sprintf("%s: %v (thread/turn: %s)", 24, 3)
	_ = v3
	// line 21
	// line 22
	v4 := strings.TrimSpace(r.timelineDir, r, 3)
	_ = v4
	// line 25
	// line 22
	goto L_0432
	// line 23
	// line 131
	v5 := filepath.join(r.timelineDir, 2, 3)
	_ = v5
L_0432:
	// line 25
	v6 := time.Now(v5, 2, 3)
	_ = v6
	// line 26
	v7 := os.MkdirAll(v5, 493, 3)
	_ = v7
	// line 27
	if v7 != nil {
		goto L_06b1
	}
	// line 29
	v8 := v6.Format(2, "2006-01-02", 10)
	_ = v8
	s9 := v8 + "_switch_timeline.log" + 20 + arg6 + arg3
	_ = s9
	// line 131
	v10 := filepath.join(s9, 2, "_switch_timeline.log", 20)
	_ = v10
	// line 29
	v11 := os.OpenFile(v10, 1089, 420, 20)
	_ = v11
	// line 30
	// line 29
	// line 31
	v12 := v6.Format(2, "15:04:05.000", 12)
	_ = v12
	// line 1179
	v13 := strings.Replace(v3, "\n", 1, 12)
	_ = v13
	// line 31
	v14 := fmt.Fprintf(v13, v11, "[%s] [CODEX_WATCH_ERROR] %s\n", 28, 12, 2)
	_ = v14
	// line 21
	if v11 != nil {
		goto L_0675
	}
	// line 32
	goto L_06a0
L_0675:
	// line 31
	// line 24
	var recv15 any
	v15 := recv15.close("[%s] [CODEX_WATCH_ERROR] %s\n", 28, 2)
	_ = v15
	// line 32
L_06a0:
	// line 37
L_06b1:
	if v15 == nil {
		goto L_079c
	}
	// line 38
	// line 37
	// line 38
	if v15 == nil {
		goto L_0714
	}
	goto L_0717
L_0714:
L_0717:
	// line 408
	var recv16 any
	v16 := recv16.output(2, 28)
	_ = v16
L_079c:
	// line 41
	v17 := errors.Is(arg6, arg7, 2)
	_ = v17
	if v17 != nil {
		goto L_09a2
	}
	// line 44
	goto L_0847
L_0847:
	goto L_08c4
L_08c4:
	goto L_0944
L_0944:
	s18 := "Không thể chuyển từ sự kiện quota: " + 46 + v3 + arg3 + 2 + arg3
	_ = s18
	v19 := r.emitStatus("Không thể chuyển từ sự kiện quota: ", 7, s18)
	_ = v19
	// line 45
	return
L_09a2:
	// line 42
	return
	// line 15
	goto L_0000
	return
}
