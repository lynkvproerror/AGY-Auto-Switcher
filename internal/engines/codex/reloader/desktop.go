// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/reloader/desktop.go).
package reloader

import (
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/codex/reloader.ResolveDefaultCodexAuthPath
// Source: internal/engines/codex/reloader/desktop.go:23 (VA: 0x140652e20, Size: 608 bytes)
func ResolveDefaultCodexAuthPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	// line 24
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 25
	// line 28
	v2 := os.Getenv("CODEX_HOME", 10, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.TrimSpace(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 31
	v4 := os.UserHomeDir(v3, arg2, arg3, arg4, arg5)
	_ = v4
	if arg2 == nil {
		goto L_0062
	}
	goto L_0081
L_0062:
	v5 := strings.TrimSpace(v4, arg3, arg4, arg5)
	_ = v5
	// line 32
L_0081:
	// line 31
	if 0 != nil {
		goto L_015f
	}
	// line 34
	v6 := os.Getenv("USERPROFILE", 11, arg3, arg4, arg5)
	_ = v6
	v7 := strings.TrimSpace(v6, arg3, arg4, arg5)
	_ = v7
	// line 35
	// line 131
	v8 := filepath.join(v7, 3, arg3, arg4, arg5)
	_ = v8
	// line 56
	v9 := filepath.Clean(v8, 3, arg3, arg4, arg5)
	_ = v9
	// line 35
	return
	// line 37
	v10 := os.Getenv("HOME", 4, 3, arg3, arg4, arg5)
	_ = v10
	// line 131
	v11 := filepath.join(v10, 3, arg3, arg4, arg5)
	_ = v11
	// line 56
	v12 := filepath.Clean(v11, 3, arg3, arg4, arg5)
	_ = v12
	// line 37
	return
L_015f:
	// line 32
	// line 131
	v13 := filepath.join(v12, 3, arg3, arg4, arg5)
	_ = v13
	// line 56
	v14 := filepath.Clean(v13, 3, arg3, arg4, arg5)
	_ = v14
	// line 32
	return
	// line 29
	// line 131
	v15 := filepath.join(v14, 2, arg3, arg4, arg5)
	_ = v15
	// line 56
	v16 := filepath.Clean(v15, 2, arg3, arg4, arg5)
	_ = v16
	// line 29
	return
	// line 56
	v17 := filepath.Clean(v16, 2, arg3, arg4, arg5)
	_ = v17
	// line 26
	return
	// line 23
	goto L_0000
	return
}
