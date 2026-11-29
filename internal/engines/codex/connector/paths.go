// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/connector/paths.go).
package connector

import (
	"os"
	"path/filepath"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/codex/connector.ResolveDesktopPaths
// Source: internal/engines/codex/connector/paths.go:12 (VA: 0x14063b240, Size: 1152 bytes)
func ResolveDesktopPaths(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 12
	// line 14
	// line 12
	// line 13
	v1 := os.Getenv("CODEX_HOME", 10, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 14
	v3 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 22
	// line 14
	goto L_00d7
	// line 15
	// line 162
	v4 := filepath.abs(arg0, arg1, arg3, arg4, arg5)
	_ = v4
	// line 16
	if arg1 != nil {
		goto L_0405
	}
	// line 162
	// line 20
	// line 471
	v5 := filepath.Dir(v4, arg1, arg3, arg4, arg5)
	_ = v5
	// line 22
L_00d7:
	// line 23
	v6 := os.UserHomeDir(v5, arg3, arg4, arg5)
	_ = v6
	// line 24
	// line 27
	// line 131
	v7 := filepath.join(v6, 2, arg3, arg4, arg5)
	_ = v7
	// line 29
	// line 162
	v8 := filepath.abs(v7, 2, arg3, arg4, arg5)
	_ = v8
	// line 30
	if 2 != nil {
		goto L_0361
	}
	// line 162
	// line 33
	// line 36
	// line 33
	goto L_01c1
	// line 34
	// line 131
	v9 := filepath.join(v8, 2, arg3, arg5)
	_ = v9
	// line 36
L_01c1:
	// line 55
	// line 56
	if _ResolveDesktopPaths_func1 != nil {
		goto L_030f
	}
	// line 55
	// line 59
	// line 60
	if _ResolveDesktopPaths_func1 == nil {
		goto L_028e
	}
	// line 61
	return
L_028e:
	// line 63
	return
L_030f:
	// line 57
	return
L_0361:
	// line 31
	return
	// line 25
	return
L_0405:
	// line 17
	return
	// line 12
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.ResolveDesktopPaths.func1
// Source: internal/engines/codex/connector/paths.go:36 (VA: 0x14063db40, Size: 512 bytes)
func _ResolveDesktopPaths_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 36
	// line 39
	// line 36
	// line 37
	// line 131
	v1 := filepath.join(arg0, 2, arg3, arg5)
	_ = v1
	// line 38
	v2 := os.Stat(v1, 2, arg3, arg5)
	_ = v2
	// line 39
	if 2 == nil {
		goto L_01b3
	}
	// line 38
	// line 91
	v3 := os.underlyingErrorIs(2, arg3, arg5)
	_ = v3
	// line 42
	if v3 == nil {
		goto L_019c
	}
	// line 45
	// line 131
	v4 := filepath.join(v3, 3, arg5)
	_ = v4
	// line 46
	v5 := os.Stat(v4, 3, arg5)
	_ = v5
	// line 47
	if 3 == nil {
		goto L_0185
	}
	// line 46
	// line 91
	v6 := os.underlyingErrorIs(3, arg5)
	_ = v6
	// line 50
	if v6 == nil {
		goto L_016e
	}
	// line 53
	return
L_016e:
	// line 51
	return
L_0185:
	// line 48
	return
L_019c:
	// line 43
	return
L_01b3:
	// line 40
	return
	// line 36
	goto L_0000
	return
}
