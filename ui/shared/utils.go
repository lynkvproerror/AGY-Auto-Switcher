// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/shared/utils.go).
package shared

import (
	"regexp"
	"strings"
)

// Symbol: as-auto-switcher/ui/shared.MaskEmail
// Source: ui/shared/utils.go:32 (VA: 0x140a20d00, Size: 352 bytes)
func MaskEmail(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 32
	// line 33
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 34
	// line 1264
	v2 := strings.Index(v1, "@", 1, arg4, arg5)
	_ = v2
	// line 35
	if v2 <= nil {
		goto L_010e
	}
	// line 38
	if v2 > nil {
		goto L_0127
	}
	// line 39
	// line 40
	// line 39
	// line 41
	if v1 != nil {
		goto L_00c7
	}
	// line 42
	return
L_00c7:
	// line 39
	// line 44
	s3 := v1 + "***" + 3 + arg7
	_ = s3
	return
L_010e:
	// line 36
	return
L_0127:
	// line 38
	// line 32
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.MaskMessageEmails
// Source: ui/shared/utils.go:48 (VA: 0x140a20e60, Size: 128 bytes)
func MaskMessageEmails(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 49
	// line 1264
	v1 := strings.Index(arg0, arg1, "@", 1, arg4, arg5)
	_ = v1
	// line 63
	// line 49
	if v1 < nil {
		goto L_0051
	}
	// line 52
	v2 := arg0.ReplaceAllStringFunc(arg1, 1, arg4, arg5)
	_ = v2
	return
L_0051:
	// line 50
	return
	// line 48
	goto L_0000
	return
}
