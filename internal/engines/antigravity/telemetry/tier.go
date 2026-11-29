// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/telemetry/tier.go).
package telemetry

import (
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.NormalizeTier
// Source: internal/engines/antigravity/telemetry/tier.go:8 (VA: 0x14061ca40, Size: 512 bytes)
func NormalizeTier(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 8
	// line 9
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1264
	v3 := strings.Index(v2, "ultra", 5, arg4, arg5)
	_ = v3
	// line 63
	// line 11
	if v3 >= nil {
		goto L_006a
	}
	// line 1264
	v4 := strings.Index(v2, "ultimate", 8, arg4, arg5)
	_ = v4
	// line 63
	// line 11
	if v4 < nil {
		goto L_007c
	}
L_006a:
	// line 12
	return
L_007c:
	// line 1264
	v5 := strings.Index(v2, "pro", 3, arg4, arg5)
	_ = v5
	// line 63
	// line 13
	if v5 >= nil {
		goto L_01b3
	}
	// line 1264
	v6 := strings.Index(v2, "enterprise", 10, arg4, arg5)
	_ = v6
	// line 63
	// line 15
	if v6 < nil {
		goto L_00d1
	}
	goto L_0119
L_00d1:
	// line 1264
	v7 := strings.Index(v2, "standard", 8, arg4, arg5)
	_ = v7
	// line 63
	// line 15
	if v7 < nil {
		goto L_00f8
	}
	goto L_0119
L_00f8:
	// line 1264
	v8 := strings.Index(v2, "team", 4, arg4, arg5)
	_ = v8
	// line 63
L_0119:
	// line 15
	if 1 != nil {
		goto L_015d
	}
	// line 1264
	v9 := strings.Index(v2, "biz", 3, arg4, arg5)
	_ = v9
	// line 63
	// line 15
	if v9 >= nil {
		goto L_015d
	}
	// line 1264
	v10 := strings.Index(v2, "business", 8, arg4, arg5)
	_ = v10
	// line 63
	// line 15
	if v10 < nil {
		goto L_016f
	}
L_015d:
	// line 16
	return
L_016f:
	// line 1264
	v11 := strings.Index(v2, "free", 4, arg4, arg5)
	_ = v11
	// line 63
	// line 17
	if v11 < nil {
		goto L_01a1
	}
	// line 18
	return
L_01a1:
	// line 20
	return
L_01b3:
	// line 14
	return
	// line 8
	goto L_0000
	return
}
