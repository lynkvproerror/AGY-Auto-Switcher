// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/continuation/snapshot.go).
package continuation

import (
	"encoding/json"
	json_json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.GetDefaultHistoryDir
// Source: internal/engines/antigravity/continuation/snapshot.go:15 (VA: 0x1405d1d20, Size: 128 bytes)
func GetDefaultHistoryDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 15
	// line 16
	// line 131
	v1 := filepath.join(arg0, 2, arg3, arg4, arg5)
	_ = v1
	// line 17
	v2 := os.MkdirAll(v1, 493, arg3, arg4, arg5)
	_ = v2
	// line 18
	return
	// line 15
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.CaptureSnapshot
// Source: internal/engines/antigravity/continuation/snapshot.go:23 (VA: 0x1405d1da0, Size: 1472 bytes)
func CaptureSnapshot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	// line 24
	// line 267
	// line 25
	// line 26
	v1 := time.Now(arg1, arg3, arg4, arg5)
	_ = v1
	// line 27
	// line 30
	v2 := ScanContinuationTargets(arg3, arg4, arg5)
	_ = v2
	// line 31
	if arg3 != nil {
		goto L_058e
	}
	// line 30
	// line 35
	v3 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v3
	// line 36
	// line 37
	v4 := GetDefaultHistoryDir(v3, arg3, arg4, arg5)
	_ = v4
	// line 39
	v5 := os.MkdirAll(v4, 493, arg3, arg4, arg5)
	_ = v5
	if v5 == nil {
		goto L_01db
	}
	// line 40
	if v5 == nil {
		goto L_0158
	}
L_0158:
	// line 26
	v6 := fmt.errorf("failed creating snapshot dir: %w", 32, 493, 1, arg5)
	_ = v6
	if v6 != nil {
		goto L_01c1
	}
	// line 31
	// line 65
	// line 40
L_01c1:
	return
L_01db:
	// line 43
	v7 := v1.Format("2006-01-02 15:04:05", 19, 16)
	_ = v7
	// line 44
	v8 := v1.Format("2006-01-02-15-04-05", 19, 16)
	_ = v8
	// line 45
	v9 := fmt.Sprintf("%s_active_threads.json", 22, 1, 16)
	_ = v9
	// line 46
	// line 131
	v10 := filepath.join(v9, 2, 1, 16)
	_ = v10
	// line 50
	// line 53
	v11 := json.MarshalIndent("  ", 2)
	_ = v11
	// line 54
	if 0 != nil {
		goto L_0575
	}
	// line 53
	// line 58
	s12 := v10 + ".tmp" + 4 + 2 + 16 + arg7
	_ = s12
	// line 59
	v13 := os.WriteFile(s12, v10, v11, 420)
	_ = v13
	if v13 != nil {
		goto L_055b
	}
	// line 438
	v14 := os.rename(s12, v10, 420)
	_ = v14
	// line 62
	if v14 == nil {
		goto L_0452
	}
	// line 63
	v15 := os.Remove(v10, 420)
	_ = v15
	// line 438
	v16 := os.rename(s12, v10, 420)
	_ = v16
	// line 64
	if v16 != nil {
		goto L_0489
	}
L_0452:
	// line 70
	return
L_0489:
	// line 438
	// line 65
	v17 := os.Remove(s12, v10, v2)
	_ = v17
	// line 66
	// line 64
	// line 66
	if v10 == nil {
		goto L_04cb
	}
	goto L_04ce
L_04cb:
L_04ce:
	// line 26
	v18 := fmt.errorf("failed renaming snapshot: %w", 28, v10, 1)
	_ = v18
	if v18 != nil {
		goto L_0541
	}
	// line 31
	// line 65
	// line 66
L_0541:
	return
L_055b:
	// line 60
	return
L_0575:
	// line 55
	return
L_058e:
	// line 32
	return
	// line 23
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.ReadSnapshot
// Source: internal/engines/antigravity/continuation/snapshot.go:74 (VA: 0x1405d2360, Size: 608 bytes)
func ReadSnapshot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	// line 75
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 78
	v2 := os.ReadFile(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 79
	if arg3 == nil {
		goto L_00d6
	}
	// line 80
	if arg3 == nil {
		goto L_0062
	}
L_0062:
	// line 26
	v3 := fmt.errorf("failed reading snapshot file: %w", 32, arg2, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_00c1
	}
	// line 31
	// line 65
	// line 80
L_00c1:
	return
L_00d6:
	// line 78
	// line 83
	// line 111
	v4 := json_json.Unmarshal(40, arg5)
	_ = v4
	// line 84
	if v4 == nil {
		goto L_01d6
	}
	// line 85
	if v4 == nil {
		goto L_015f
	}
L_015f:
	// line 26
	v5 := fmt.errorf("failed unmarshaling snapshot JSON: %w", 37, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_01c1
	}
	// line 31
	// line 65
	// line 85
L_01c1:
	return
L_01d6:
	// line 88
	return
	// line 65
	// line 76
	return
	// line 74
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.PruneHistory
// Source: internal/engines/antigravity/continuation/snapshot.go:96 (VA: 0x1405d25c0, Size: 1120 bytes)
func PruneHistory(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 96
	// line 97
	if arg2 > nil {
		goto L_002f
	}
L_002f:
	// line 100
	v1 := strings.TrimSpace(arg0, arg1, 2, arg3, arg4, arg5)
	_ = v1
	// line 104
	// line 100
	goto L_0067
	// line 101
	v2 := GetDefaultHistoryDir(arg0, arg1, 2, arg3, arg4, arg5)
	_ = v2
L_0067:
	// line 104
	v3 := os.ReadDir(v2, 2, arg3, arg4, arg5)
	_ = v3
	// line 105
	if arg3 != nil {
		goto L_0089
	}
	// line 113
	goto L_01bb
L_0089:
	// line 104
	// line 91
	v4 := os.underlyingErrorIs(arg3, arg5)
	_ = v4
	// line 106
	if v4 != nil {
		goto L_0189
	}
	// line 109
	// line 105
	// line 109
	if arg3 == nil {
		goto L_0104
	}
	goto L_0107
L_0104:
L_0107:
	// line 26
	v5 := fmt.errorf("failed reading history dir %s: %w", 33, arg3, 2, arg5)
	_ = v5
	if v5 != nil {
		goto L_0178
	}
	// line 31
	// line 65
	// line 109
L_0178:
	return
L_0189:
	// line 107
	return
L_0198:
	// line 113
L_01bb:
	// line 114
	// line 113
	// line 115
	goto L_0198
	// line 117
	// line 507
	// line 21
	if 0 >= 20 {
		goto L_0249
	}
	goto L_0198
L_0249:
	// line 117
	if 0 == nil {
		goto L_02e5
	}
	// line 118
	if 0 < 0 {
		goto L_0285
	}
	goto L_029e
L_0285:
L_029e:
	goto L_02db
L_02db:
	goto L_0198
L_02e5:
	// line 117
	goto L_0198
	// line 122
	if 0 <= 2 {
		goto L_0371
	}
	// line 128
	v6 := sort.Slice(2)
	_ = v6
	// line 133
	goto L_0405
L_0371:
	// line 123
	return
L_0381:
	// line 133
	// line 134
	// line 131
	v7 := filepath.join(2)
	_ = v7
	// line 135
	v8 := os.Remove(v7, 2)
	_ = v8
	// line 133
L_0405:
	if 0 >= 0 {
		goto L_0417
	}
	// line 134
	if 0 < 0 {
		goto L_0381
	}
	goto L_0427
L_0417:
	// line 140
	return
L_0427:
	// line 134
	// line 96
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/continuation.PruneHistory.func1
// Source: internal/engines/antigravity/continuation/snapshot.go:128 (VA: 0x1405d3540, Size: 192 bytes)
func _PruneHistory_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 128
	// line 129
	if arg0 >= nil {
		goto L_0099
	}
	// line 128
	// line 129
	if arg1 >= nil {
		goto L_0094
	}
	return
L_0094:
L_0099:
	// line 128
	goto L_0000
	return
}
