// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/logger.go).
package updater

import (
	"as-auto-switcher/internal/core/storage"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// updaterLogger size=32 bytes
type updaterLogger struct {
	mu       sync.Mutex // +0x0
	logPath  string     // +0x8
	maxBytes int64      // +0x18
}

// Symbol: as-auto-switcher/updater.resolveLogDirWithTesting
// Source: updater/logger.go:21 (VA: 0x140a5c080, Size: 768 bytes)
func resolveLogDirWithTesting(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	// line 22
	// line 25
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 22
	// line 28
	if arg5 != nil {
		goto L_00a4
	}
	// line 22
	// line 28
L_00a4:
	// line 29
	return
	// line 31
	v2 := os.Getenv("AS_DATA_DIR", 11, arg3, arg4, arg5)
	_ = v2
	v3 := strings.TrimSpace(v2, arg3, arg4, arg5)
	_ = v3
	// line 37
	if arg1 != 3 {
		goto L_0116
	}
	goto L_0118
	v4 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v4
	goto L_0118
	goto L_0118
L_0116:
L_0118:
	if 0 != nil {
		goto L_018f
	}
	// line 40
	// line 41
	v5 := cleanAbsPath(arg3, arg4, arg5)
	_ = v5
	v6 := storage.ResolveRootStoreDir(v5, arg4, arg5)
	_ = v6
	v7 := storage.ResolveDataRootDir(v6, v5, arg4, arg5)
	_ = v7
	// line 45
	return
	// line 42
	// line 131
	v8 := filepath.join(2, arg4, arg5)
	_ = v8
	// line 42
	return
L_018f:
	// line 38
	v9 := cleanAbsPath(arg2, arg3, 2, arg4, arg5)
	_ = v9
	// line 131
	v10 := filepath.join(v9, 2, arg4, arg5)
	_ = v10
	// line 38
	return
	// line 32
	v11 := cleanAbsPath(2, arg4, arg5)
	_ = v11
	v12 := storage.ResolveRootStoreDir(v11, arg4, arg5)
	_ = v12
	v13 := storage.ResolveDataRootDir(v12, v11, arg4, arg5)
	_ = v13
	// line 33
	// line 131
	v14 := filepath.join(v13, 2, arg4, arg5)
	_ = v14
	// line 33
	return
	// line 35
	return
	// line 26
	v15 := cleanAbsPath(2, arg4, arg5)
	_ = v15
	return
	// line 23
	return
	// line 21
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.newUpdaterLogger
// Source: updater/logger.go:54 (VA: 0x140a5c380, Size: 480 bytes)
func newUpdaterLogger(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 54
	// line 55
	// line 771
	goto L_004b
L_004b:
	// line 18
	v1 := resolveLogDirWithTesting(arg0, arg1, arg2, arg3, arg4)
	_ = v1
	// line 56
	// line 60
	// line 131
	v2 := filepath.join(v1, 2, arg3, arg4)
	_ = v2
	// line 59
	// line 60
	goto L_013d
L_013d:
	// line 61
	// line 59
	return
	// line 57
	return
	// line 54
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.sanitizeSingleLineLog
// Source: updater/logger.go:65 (VA: 0x140a5c560, Size: 128 bytes)
func sanitizeSingleLineLog(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 66
	// line 1179
	v1 := strings.Replace(arg0, arg1, "\r", 1, arg4)
	_ = v1
	// line 67
	// line 1179
	v2 := strings.Replace(v1, "\n", 1, arg4)
	_ = v2
	// line 68
	v3 := strings.TrimSpace(v2, "\n", 1, arg4)
	_ = v3
	return
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*updaterLogger).Logf
// Source: updater/logger.go:71 (VA: 0x140a5c5e0, Size: 1216 bytes)
// Recovered signature: func(string, string, ...any)
func (r *updaterLogger) Logf(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 71
	// line 72
	if r == nil {
		goto L_0426
	}
	// line 76
	v1 := fmt.Sprintf(arg3, arg4, arg5, arg6, arg7)
	_ = v1
	v2 := sanitizeSingleLineLog(v1, arg5, arg6, arg7)
	_ = v2
	// line 77
	v3 := strings.TrimSpace(arg1, arg2, arg5, arg6, arg7)
	_ = v3
	v4 := strings.ToUpper(v3, arg5, arg6, arg7)
	_ = v4
	// line 81
	v5 := time.Now(v4, arg5, arg6, arg7)
	_ = v5
	// line 1369
	// line 221
	// line 78
	// line 81
	// line 227
	// line 78
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 81
	v6 := v5.Format("2006-01-02T15:04:05.999999999Z07:00", 35, v4)
	_ = v6
	v7 := fmt.Sprintf("%s [%s] %s\n", 11, 3, v4)
	_ = v7
	// line 83
	// line 46
	// line 63
	if 1 != nil {
		goto L_0239
	}
	// line 70
	// line 84
L_0239:
	// line 86
	// line 471
	v8 := filepath.Dir(r.logPath, _updaterLogger_Logf_deferwrap1, 3, 1)
	_ = v8
	// line 86
	v9 := os.MkdirAll(v8, 493, 3, 1)
	_ = v9
	if v9 != nil {
		goto L_040b
	}
	// line 90
	// line 94
	v10 := os.Stat(r.logPath, r, 3, 1)
	_ = v10
	// line 91
	// line 94
	// line 91
	if r == nil {
		goto L_02c9
	}
	goto L_02f7
L_02c9:
	// line 94
L_02f7:
	if r.maxBytes >= r.maxBytes {
		goto L_036e
	}
	// line 95
	s11 := r.logPath + ".1" + 2 + 1 + v5 + 59453308800
	_ = s11
	// line 96
	v12 := os.Remove(s11, r.logPath, ".1", 2, 1)
	_ = v12
	// line 97
	// line 438
	v13 := os.rename(r.logPath, s11, 2, 1)
	_ = v13
L_036e:
	// line 100
	v14 := os.OpenFile(r.logPath, 1089, 420, 2, 1)
	_ = v14
	// line 101
	// line 320
	// line 104
	// line 320
	// line 100
	// line 321
	v15 := v14.Write(v7, 2, 1)
	_ = v15
	// line 105
	// line 21
	if v14 == nil {
		goto L_03d5
	}
	// line 24
	var recv16 any
	v16 := recv16.close(2, 1)
	_ = v16
L_03d5:
	// line 106
	return
	// line 102
	return
L_040b:
	// line 87
	return
L_0426:
	// line 73
	return
	// line 320
	return
	// line 71
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.(*updaterLogger).Logf.deferwrap1
// Source: updater/logger.go:84 (VA: 0x140a6c060, Size: 64 bytes)
func _updaterLogger_Logf_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 65
	// line 194
	// line 195
	// line 198
	// line 84
	return
	goto L_0000
	return
}
