// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/cache.go).
package telemetry

import (
	"strings"
	"sync"
	"time"
)

// QuotaCache size=72 bytes
type QuotaCache struct {
	mu        sync.RWMutex               // +0x0
	matrix    map[string]*CodexQuotaData // +0x18
	diskMu    sync.Mutex                 // +0x20
	dir       string                     // +0x28
	epochs    map[string]uint64          // +0x38
	resetBusy map[string]uint64          // +0x40
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Get
// Source: internal/engines/codex/telemetry/cache.go:28 (VA: 0x1409eb480, Size: 544 bytes)
// Recovered signature: func(string) (*CodexQuotaData, bool)
func (r *QuotaCache) Get(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 28
	// line 29
	if r == nil {
		goto L_01ca
	}
	// line 32
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0076
	}
	// line 29
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 33
	// line 34
L_0076:
	// line 33
	// line 34
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 58
	// line 35
	goto L_01a2
	// line 34
	// line 61
	v4 := new(struct{})
	_ = v4
	// line 62
	var recv5 any
	v5 := recv5.Clone(4, arg5)
	_ = v5
	goto L_019a
L_019a:
	// line 35
L_01a2:
	return
L_01ca:
	// line 30
	return
	return
	// line 28
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Get.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:33 (VA: 0x1409fe7a0, Size: 64 bytes)
func _QuotaCache_Get_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 33
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 33
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Set
// Source: internal/engines/codex/telemetry/cache.go:39 (VA: 0x1409eb6a0, Size: 512 bytes)
// Recovered signature: func(string, *CodexQuotaData)
func (r *QuotaCache) Set(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 40
	if r == nil {
		goto L_01b7
	}
	if arg3 == nil {
		goto L_01b7
	}
	// line 43
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 44
	// line 45
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, arg4, arg5)
	_ = v3
	// line 61
	v4 := new(struct{})
	_ = v4
	// line 62
	v5 := arg3.Clone(4, arg5)
	_ = v5
	goto L_0159
L_0159:
	// line 45
	goto L_019f
L_019f:
	// line 46
	return
L_01b7:
	// line 41
	return
	return
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Set.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:44 (VA: 0x1409fe7e0, Size: 64 bytes)
func _QuotaCache_Set_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 44
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Delete
// Source: internal/engines/codex/telemetry/cache.go:48 (VA: 0x1409eb8a0, Size: 384 bytes)
// Recovered signature: func(string)
func (r *QuotaCache) Delete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 49
	if r == nil {
		goto L_0143
	}
	// line 52
	// line 49
	// line 63
	// line 46
	// line 70
	// line 53
	// line 54
	v1 := r.Lock(arg1, _QuotaCache_Delete_deferwrap1, arg3, 1, arg5)
	_ = v1
	// line 55
	// line 56
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, 1, arg5)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, 1, arg5)
	_ = v3
	// line 57
	// line 58
	// line 59
	return
L_0143:
	// line 50
	return
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Delete.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:53 (VA: 0x1409fe860, Size: 64 bytes)
func _QuotaCache_Delete_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 53
	// line 65
	// line 194
	// line 195
	// line 198
	// line 53
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).Delete.deferwrap2
// Source: internal/engines/codex/telemetry/cache.go:55 (VA: 0x1409fe820, Size: 64 bytes)
func _QuotaCache_Delete_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReadEpoch
// Source: internal/engines/codex/telemetry/cache.go:62 (VA: 0x1409eba20, Size: 384 bytes)
// Recovered signature: func(string) (uint64, bool)
func (r *QuotaCache) ReadEpoch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 62
	// line 72
	// line 62
	// line 63
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0077
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 64
	// line 65
L_0077:
	// line 64
	// line 65
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 66
	return
	return
	// line 62
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReadEpoch.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:64 (VA: 0x1409fe8a0, Size: 64 bytes)
func _QuotaCache_ReadEpoch_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 64
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).CurrentEpoch
// Source: internal/engines/codex/telemetry/cache.go:68 (VA: 0x1409ebba0, Size: 320 bytes)
// Recovered signature: func(string, uint64) bool
func (r *QuotaCache) CurrentEpoch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 72
	// line 68
	// line 69
	// line 94
	// line 72
	if 1 >= nil {
		goto L_006a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 70
	// line 71
L_006a:
	// line 70
	// line 71
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	return
	return
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).CurrentEpoch.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:70 (VA: 0x1409fe8e0, Size: 64 bytes)
func _QuotaCache_CurrentEpoch_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 70
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 70
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReserveReset
// Source: internal/engines/codex/telemetry/cache.go:73 (VA: 0x1409ebce0, Size: 608 bytes)
// Recovered signature: func(string) (uint64, bool)
func (r *QuotaCache) ReserveReset(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 73
	// line 63
	// line 73
	// line 63
	// line 74
	// line 63
	// line 46
	// line 70
	// line 75
	// line 76
	v1 := r.Lock(arg1, _QuotaCache_ReserveReset_deferwrap1, arg3, 1, arg5)
	_ = v1
	// line 77
	// line 78
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, 1, arg5)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, 1, arg5)
	_ = v3
	// line 79
	// line 80
	return
	// line 82
	// line 83
	// line 84
	return
	return
	// line 73
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReserveReset.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:75 (VA: 0x1409fe960, Size: 64 bytes)
func _QuotaCache_ReserveReset_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	// line 65
	// line 194
	// line 195
	// line 198
	// line 75
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReserveReset.deferwrap2
// Source: internal/engines/codex/telemetry/cache.go:77 (VA: 0x1409fe920, Size: 64 bytes)
func _QuotaCache_ReserveReset_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReleaseReset
// Source: internal/engines/codex/telemetry/cache.go:86 (VA: 0x1409ebf40, Size: 288 bytes)
// Recovered signature: func(string, uint64)
func (r *QuotaCache) ReleaseReset(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 86
	// line 91
	// line 86
	// line 87
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 88
	// line 90
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, arg4, arg5)
	_ = v3
	// line 91
	// line 92
	// line 94
	return
	return
	// line 86
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).ReleaseReset.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:88 (VA: 0x1409fe9a0, Size: 64 bytes)
func _QuotaCache_ReleaseReset_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 88
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).CommitRead
// Source: internal/engines/codex/telemetry/cache.go:95 (VA: 0x1409ec060, Size: 1472 bytes)
// Recovered signature: func(string, uint64, *CodexQuotaData, bool) bool
func (r *QuotaCache) CommitRead(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 95
	// line 63
	// line 95
	// line 63
	// line 97
	// line 63
	if 1 != nil {
		goto L_008d
	}
	// line 46
	// line 70
	// line 98
L_008d:
	// line 99
	v1 := r.Lock(arg1, _QuotaCache_CommitRead_deferwrap1, arg3, arg4, arg5)
	_ = v1
	// line 100
	// line 101
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, arg4, arg5)
	_ = v3
	// line 102
	goto L_01e0
	// line 63
	// line 102
	goto L_01d8
	// line 63
	// line 102
	goto L_01d8
	// line 63
L_01d8:
	// line 112
L_01e0:
	// line 102
	if 0 != nil {
		goto L_0527
	}
	// line 105
	if arg4 == nil {
		goto L_04ce
	}
	// line 108
	goto L_0258
L_0258:
	goto L_0294
	goto L_0294
	goto L_0294
L_0294:
	if 0 == nil {
		goto L_02e2
	}
	goto L_02e4
	var recv4 any
	v4 := recv4.After()
	_ = v4
	// line 110
	// line 112
	// line 108
	goto L_02e4
	goto L_02e4
L_02e2:
L_02e4:
	if 0 == nil {
		goto L_039e
	}
	// line 63
	// line 108
	// line 109
	// line 61
	// line 62
	v5 := arg5.Clone()
	_ = v5
	// line 110
	v6 := arg5.Clone()
	_ = v6
	// line 61
L_039e:
	// line 112
	// line 58
	if arg4 != nil {
		goto L_03b6
	}
	// line 113
	goto L_0479
L_03b6:
	// line 112
	// line 61
	v7 := new(struct{})
	_ = v7
	// line 62
	v8 := arg4.Clone(4)
	_ = v8
	goto L_0476
L_0476:
L_0479:
	// line 113
	goto L_04c9
L_04c9:
	goto L_04f0
L_04ce:
	// line 106
L_04f0:
	// line 115
	return
L_0527:
	// line 103
	return
	return
	// line 95
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).CommitRead.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:98 (VA: 0x1409fea20, Size: 64 bytes)
func _QuotaCache_CommitRead_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 98
	// line 65
	// line 194
	// line 195
	// line 198
	// line 98
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).CommitRead.deferwrap2
// Source: internal/engines/codex/telemetry/cache.go:100 (VA: 0x1409fe9e0, Size: 64 bytes)
func _QuotaCache_CommitRead_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).MergeResetCredits
// Source: internal/engines/codex/telemetry/cache.go:119 (VA: 0x1409ec620, Size: 1632 bytes)
// Recovered signature: func(string, uint64, *ResetCreditsData) bool
func (r *QuotaCache) MergeResetCredits(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 119
	// line 120
	if arg4 == nil {
		goto L_05f2
	}
	// line 123
	// line 63
	if 1 != nil {
		goto L_0096
	}
	// line 46
	// line 70
	// line 124
L_0096:
	// line 125
	v1 := r.Lock(arg1, _QuotaCache_MergeResetCredits_deferwrap1, arg3, arg4, 1)
	_ = v1
	// line 126
	// line 127
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, arg4, 1)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, arg4, 1)
	_ = v3
	// line 128
	goto L_018a
	// line 143
L_018a:
	// line 128
	if r != nil {
		goto L_05bb
	}
	// line 131
	// line 132
	goto L_0200
L_0200:
	goto L_024f
	goto L_024f
	// line 137
	// line 132
	// line 142
	// line 132
	goto L_024f
	// line 142
L_024f:
	// line 132
	if 1 != nil {
		goto L_03bc
	}
	// line 137
	goto L_0294
	var recv4 any
	v4 := recv4.After()
	_ = v4
	// line 132
	// line 137
	// line 142
L_0294:
	// line 137
	if v4 != nil {
		goto L_0385
	}
	// line 132
	// line 58
	// line 140
	goto L_0377
	// line 61
	v5 := new(struct{})
	_ = v5
	// line 62
	var recv6 any
	v6 := recv6.Clone(4)
	_ = v6
	goto L_036c
L_036c:
	// line 142
L_0377:
	// line 140
	goto L_04fe
L_0385:
	// line 138
	return
L_03bc:
	// line 133
	// line 69
	v7 := new(struct{})
	_ = v7
	goto L_040f
L_040f:
	// line 70
	goto L_04ad
L_04ad:
	// line 134
	// line 135
L_04fe:
	// line 142
	v8 := arg4.Clone()
	_ = v8
	// line 143
	// line 144
	goto L_0581
L_0581:
	// line 145
	return
L_05bb:
	// line 129
	return
L_05f2:
	// line 121
	return
	return
	// line 119
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).MergeResetCredits.deferwrap1
// Source: internal/engines/codex/telemetry/cache.go:124 (VA: 0x1409feaa0, Size: 64 bytes)
func _QuotaCache_MergeResetCredits_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 124
	// line 65
	// line 194
	// line 195
	// line 198
	// line 124
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).MergeResetCredits.deferwrap2
// Source: internal/engines/codex/telemetry/cache.go:126 (VA: 0x1409fea60, Size: 64 bytes)
func _QuotaCache_MergeResetCredits_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}
