// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/automation/sorter.go).
package automation

import (
	"sort"
	"strings"
)

// Symbol: as-auto-switcher/internal/engines/codex/automation.FilterEligibleCandidates
// Source: internal/engines/codex/automation/sorter.go:30 (VA: 0x140a066a0, Size: 3136 bytes)
func FilterEligibleCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 35
	goto L_0096
L_004f:
	// line 39
	// line 63
	// line 35
L_0096:
	// line 36
	// line 35
	// line 36
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	// line 39
	if arg4 != nil {
		goto L_0153
	}
	goto L_01a0
L_0153:
	v3 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg4, arg3, arg5)
	_ = v4
	v5 := strings.EqualFold(v2, v4, arg4, arg5)
	_ = v5
	// line 63
	// line 39
	// line 63
L_01a0:
	// line 39
	if v5 == nil {
		goto L_0308
	}
	// line 40
	// line 41
	// line 40
	if arg5 < arg1 {
		goto L_0227
	}
	// line 43
	// line 40
	goto L_0258
L_0227:
	// line 43
	// line 39
L_0258:
	// line 40
	// line 43
	// line 40
	// line 35
	// line 39
	// line 40
	// line 35
	// line 40
	// line 35
	// line 40
	// line 35
	// line 43
	goto L_004f
L_0308:
	// line 47
	v6 := strings.TrimSpace(arg4, arg3, arg5)
	_ = v6
	v7 := strings.EqualFold(v6, "off", 3, arg4, arg5)
	_ = v7
	if v7 == nil {
		goto L_0491
	}
	// line 48
	// line 49
	// line 48
	if arg5 < arg1 {
		goto L_03b8
	}
	// line 51
	// line 48
	goto L_03d4
L_03b8:
L_03d4:
	// line 51
	// line 48
	// line 35
	// line 48
	// line 35
	// line 48
	// line 35
	// line 39
	// line 51
	goto L_004f
L_0491:
	// line 55
	// line 63
	if arg5 == nil {
		goto L_04b1
	}
	goto L_04b3
L_04b1:
L_04b3:
	if 0 > nil {
		goto L_04bc
	}
	goto L_04e0
L_04bc:
L_04e0:
	// line 64
	// line 65
	// line 64
	if arg5 < arg1 {
		goto L_0567
	}
	// line 67
	// line 64
	goto L_059c
L_0567:
	// line 67
	// line 64
	// line 63
L_059c:
	// line 64
	// line 67
	// line 64
	// line 35
	// line 64
	// line 35
	// line 63
	// line 64
	// line 35
	// line 64
	// line 39
	// line 35
	// line 67
	goto L_004f
	// line 71
	v8 := EvaluateCandidateQuotaStrict(arg4, arg3, arg5)
	_ = v8
	// line 72
	// line 73
	// line 74
	// line 73
	if arg5 < arg1 {
		goto L_0735
	}
	// line 76
	// line 73
	goto L_0751
L_0735:
L_0751:
	// line 76
	// line 73
	// line 35
	// line 73
	// line 35
	// line 73
	// line 35
	// line 39
	// line 76
	goto L_004f
	// line 78
	if arg1 != 8 {
		goto L_0973
	}
	// line 79
	// line 80
	// line 79
	if arg5 < arg1 {
		goto L_08ab
	}
	// line 82
	// line 79
	goto L_08c7
L_08ab:
L_08c7:
	// line 82
	// line 79
	// line 35
	// line 79
	// line 35
	// line 79
	// line 35
	// line 39
	// line 82
	goto L_004f
L_0973:
	// line 85
	if arg4 < 0 {
		goto L_0995
	}
	goto L_09ae
L_0995:
L_09ae:
	// line 35
	// line 85
	// line 35
	// line 85
	// line 35
	// line 39
	// line 35
	// line 85
	goto L_004f
	// line 56
	// line 57
	// line 56
	if arg5 < arg1 {
		goto L_0b02
	}
	// line 59
	// line 56
	goto L_0b1e
L_0b02:
L_0b1e:
	// line 59
	// line 56
	// line 35
	// line 56
	// line 35
	// line 56
	// line 35
	// line 39
	// line 59
	goto L_004f
	// line 87
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.SortCandidates
// Source: internal/engines/codex/automation/sorter.go:91 (VA: 0x140a072e0, Size: 160 bytes)
func SortCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 91
	// line 92
	if arg1 > 1 {
		goto L_001f
	}
	// line 93
	return
L_001f:
	// line 92
	// line 98
	v1 := sort.SliceStable(arg0, arg2, arg3, arg4, arg5)
	_ = v1
	// line 121
	return
	// line 91
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/automation.SortCandidates.func1
// Source: internal/engines/codex/automation/sorter.go:98 (VA: 0x140a0a300, Size: 448 bytes)
func _SortCandidates_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 99
	if arg0 >= nil {
		goto L_017f
	}
	// line 98
	// line 99
	if arg1 >= nil {
		goto L_017a
	}
	// line 102
	// line 99
	// line 102
	// line 35
	// line 14
	// line 41
	// line 102
	if arg1 > nil {
		goto L_0164
	}
	// line 107
	// line 108
	// line 107
	// line 108
	// line 109
	// line 107
	// line 114
	// line 35
	// line 14
	// line 41
	// line 114
	// line 115
	return
	// line 119
	return
	// line 110
	return
L_0164:
	// line 103
	return
L_017a:
	// line 99
L_017f:
	// line 98
	goto L_0000
	return
}
