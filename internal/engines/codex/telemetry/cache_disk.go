// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/cache_disk.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/codex/model"
	"encoding/json"
	json_json "encoding/json/v2"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.NewQuotaCacheWithDir
// Source: internal/engines/codex/telemetry/cache_disk.go:27 (VA: 0x1409ecc80, Size: 352 bytes)
func NewQuotaCacheWithDir(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 27
	// line 28
	if arg1 == nil {
		goto L_00f1
	}
	// line 31
	// line 162
	v1 := filepath.abs(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 32
	if arg2 != nil {
		goto L_00e3
	}
	// line 162
	// line 35
	// line 21
	// line 22
	// line 23
	// line 20
	// line 21
	// line 22
	// line 23
	// line 36
	// line 21
	goto L_00c0
	// line 22
	// line 23
	// line 36
L_00c0:
	// line 21
	// line 22
	// line 23
	// line 36
	// line 37
	return
L_00e3:
	// line 33
	return
L_00f1:
	// line 65
	// line 29
	return
	// line 27
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).SaveToDisk
// Source: internal/engines/codex/telemetry/cache_disk.go:39 (VA: 0x1409ecde0, Size: 2400 bytes)
// Recovered signature: func(time.Time) error
func (r *QuotaCache) SaveToDisk(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 39
	// line 63
	// line 39
	// line 63
	// line 40
	// line 63
	// line 46
	// line 70
	// line 41
	// line 42
	// line 45
	v1 := os.MkdirAll(r.dir, 448, arg3, 1, arg5)
	_ = v1
	if v1 != nil {
		goto L_02d3
	}
	// line 48
	v2 := quotaDirectory(r.dir, r, arg3, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_02a5
	}
	// line 51
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0139
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v3
	// line 52
L_0139:
	// line 1369
	// line 221
	// line 227
	if 1 >= nil {
		goto L_01a2
	}
	// line 229
	// line 183
	// line 228
	// line 229
	goto L_01a5
L_01a2:
	// line 61
L_01a5:
	// line 222
	// line 52
	if r.matrix == nil {
		goto L_01bf
	}
	goto L_01c5
L_01bf:
L_01c5:
	if r.matrix == nil {
		goto L_01d4
	}
	goto L_01d6
L_01d4:
L_01d6:
	// line 53
	goto L_038e
L_02a5:
	// line 49
	// line 82
	// line 49
	// line 82
	return
L_02d3:
	// line 46
	// line 82
	// line 46
	// line 82
	return
	// line 65
	// line 43
	// line 82
	// line 43
	// line 82
	return
	// line 41
	// line 82
	return
L_037e:
	// line 54
	r.mu = r
	// line 53
L_038e:
	// line 58
	// line 54
	goto L_04ae
	// line 53
	// line 61
	v4 := new(struct{})
	_ = v4
	// line 62
	var recv5 any
	v5 := recv5.Clone(4, arg1)
	_ = v5
	goto L_049e
L_049e:
	// line 54
L_04ae:
	goto L_037e
	goto L_037e
	// line 56
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0525
	}
	// line 122
	v6 := r.rUnlockSlow(-1, arg1)
	_ = v6
L_0525:
	// line 57
	v7 := json.MarshalIndent("  ", 2)
	_ = v7
	// line 58
	if 0 != nil {
		goto L_08fe
	}
	// line 57
	// line 61
	// line 1375
	// line 218
	// line 221
	// line 227
	// line 218
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 61
	v8 := arg1.Format("2006-01-02", 10)
	_ = v8
	s9 := v8 + "_codex_quota_log.json" + 21 + r.dir + arg1 + 59453308800
	_ = s9
	// line 131
	v10 := filepath.join(s9, 2, "_codex_quota_log.json", 21, r.dir)
	_ = v10
	// line 62
	v11 := os.Lstat(v10, 2, "_codex_quota_log.json", 21, r.dir)
	_ = v11
	if 2 != nil {
		goto L_06c8
	}
	var recv12 any
	v12 := recv12.IsRegular("_codex_quota_log.json", 21, r.dir)
	_ = v12
	if v12 == nil {
		goto L_089e
	}
L_06c8:
	// line 65
	v13 := os.CreateTemp(r.dir, ".quota-*.tmp", 12, 21)
	_ = v13
	// line 66
	// line 65
	// line 63
	// line 69
	// line 70
	// line 71
	v14 := v13.Write(v7, 21, r.dir)
	_ = v14
	// line 72
	v15 := v13.Sync(21, r.dir)
	_ = v15
	// line 74
	// line 24
	v16 := v15.close(v13, 21, r.dir)
	_ = v16
	// line 75
	if v15 != nil {
		goto L_0837
	}
	// line 78
	if v16 == nil {
		goto L_07ea
	}
	// line 79
	// line 82
	// line 79
	// line 82
	return
L_07ea:
	// line 81
	v17 := replaceQuotaFile(v10, 21, r.dir)
	_ = v17
	// line 82
	// line 81
	// line 82
	return
L_0837:
	// line 76
	// line 82
	// line 76
	// line 82
	return
	// line 67
	// line 82
	// line 67
	// line 82
	return
L_089e:
	// line 65
	// line 63
	// line 82
	// line 63
	// line 82
	return
L_08fe:
	// line 59
	// line 82
	// line 59
	// line 82
	return
	// line 39
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).SaveToDisk.deferwrap1
// Source: internal/engines/codex/telemetry/cache_disk.go:41 (VA: 0x1409feb20, Size: 64 bytes)
func _QuotaCache_SaveToDisk_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 41
	// line 65
	// line 194
	// line 195
	// line 198
	// line 41
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).SaveToDisk.deferwrap2
// Source: internal/engines/codex/telemetry/cache_disk.go:70 (VA: 0x1409feae0, Size: 64 bytes)
func _QuotaCache_SaveToDisk_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 70
	v1 := os.Remove(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.quotaDirectory
// Source: internal/engines/codex/telemetry/cache_disk.go:83 (VA: 0x1409ed740, Size: 192 bytes)
func quotaDirectory(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	// line 84
	v1 := os.Lstat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 85
	if arg2 != nil {
		goto L_0094
	}
	// line 84
	// line 88
	// line 65
	// line 89
	return
	// line 91
	return
L_0094:
	// line 86
	return
	// line 83
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.quotaDay
// Source: internal/engines/codex/telemetry/cache_disk.go:93 (VA: 0x1409ed800, Size: 160 bytes)
func quotaDay(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 93
	// line 94
	if arg1 != 31 {
		goto L_0038
	}
	// line 21
	// line 507
	// line 21
	// line 94
	if arg0 != nil {
		goto L_0046
	}
L_0038:
	// line 95
	return
L_0046:
	// line 97
	v1 := time.ParseInLocation("2006-01-02", 10, arg0, arg5)
	_ = v1
	// line 98
	return
	// line 93
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.quotaToday
// Source: internal/engines/codex/telemetry/cache_disk.go:100 (VA: 0x1409ed8a0, Size: 288 bytes)
func quotaToday(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 101
	// line 1375
	// line 218
	// line 221
	// line 227
	// line 218
	// line 229
	// line 183
	// line 228
	// line 229
	// line 221
	// line 222
	// line 101
	// line 102
	v1 := arg0.Year(arg3, 59453308800, arg5)
	_ = v1
	v2 := arg0.Month(arg3, 59453308800, arg5)
	_ = v2
	v3 := arg0.Day(arg3, 59453308800, arg5)
	_ = v3
	v4 := time.Date(v1, v2, v3)
	_ = v4
	return
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).PruneDailyLogs
// Source: internal/engines/codex/telemetry/cache_disk.go:104 (VA: 0x1409ed9c0, Size: 2400 bytes)
// Recovered signature: func(time.Time) (int, error)
func (r *QuotaCache) PruneDailyLogs(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 104
	// line 63
	// line 104
	// line 63
	// line 105
	// line 63
	// line 46
	// line 70
	// line 120
	// line 106
	// line 120
	// line 106
	// line 107
	// line 110
	v1 := os.Stat(r.dir, arg2, arg3, arg5)
	_ = v1
	// line 91
	v2 := os.underlyingErrorIs(arg2, arg3, arg5)
	_ = v2
	// line 110
	if v2 != nil {
		goto L_0257
	}
	// line 113
	v3 := quotaDirectory(r.dir, r, arg5)
	_ = v3
	if v3 != nil {
		goto L_020e
	}
	// line 116
	v4 := os.ReadDir(r.dir, r, arg5)
	_ = v4
	// line 117
	// line 116
	// line 120
	v5 := quotaToday(arg1, arg2, arg3, arg5)
	_ = v5
	v6 := v5.AddDate(arg3, -6)
	_ = v6
	// line 123
	goto L_0346
	// line 118
	return
L_020e:
	// line 114
	return
L_0257:
	// line 111
	return
	// line 65
	// line 108
	return
L_0311:
	// line 123
	// line 125
	// line 123
	// line 125
L_0346:
	// line 123
	// line 124
	v7 := quotaDay()
	_ = v7
	// line 125
	goto L_03c0
	var recv8 any
	v8 := recv8.Before(1, v6, arg3)
	_ = v8
L_03c0:
	if v8 == nil {
		goto L_03db
	}
	// line 123
	// line 126
	goto L_0311
L_03db:
	// line 128
	// line 129
	// line 130
	// line 22
	goto L_0760
	// line 133
	var recv9 any
	v9 := recv9.IsRegular(16)
	_ = v9
	if v9 != nil {
		goto L_0450
	}
	goto L_046a
L_0450:
L_046a:
	// line 123
	// line 134
	goto L_0311
	// line 136
	// line 131
	v10 := filepath.join(2, r.dir)
	_ = v10
	// line 136
	v11 := os.Remove(v10, 2, r.dir)
	_ = v11
	if v11 == nil {
		goto L_052e
	}
	// line 137
	// line 22
	goto L_05a4
L_052e:
	// line 139
	goto L_0311
	// line 142
	return
L_058d:
	// line 22
	// line 23
	// line 22
L_05a4:
	if 0 < 2 {
		goto L_058d
	}
	// line 27
	if 0 != nil {
		goto L_05b8
	}
	// line 137
	goto L_073e
L_05b8:
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0618
L_0618:
	// line 30
	// line 31
	// line 33
	goto L_0640
L_0630:
L_0640:
	if 0 >= 2 {
		goto L_072f
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_0630
L_072f:
	// line 137
L_073e:
	goto L_0311
	// line 22
	// line 23
	// line 22
L_0760:
	// line 27
	if 0 != nil {
		goto L_0774
	}
	// line 130
	goto L_08f4
L_0774:
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_07d4
L_07d4:
	// line 30
	// line 31
	// line 33
	goto L_07f3
L_07ec:
L_07f3:
	if 0 >= 2 {
		goto L_08e5
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_07ec
L_08e5:
	// line 130
L_08f4:
	// line 123
	// line 131
	goto L_0311
	return
	// line 104
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).PruneDailyLogs.deferwrap1
// Source: internal/engines/codex/telemetry/cache_disk.go:106 (VA: 0x1409feb60, Size: 64 bytes)
func _QuotaCache_PruneDailyLogs_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	// line 65
	// line 194
	// line 195
	// line 198
	// line 106
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).LoadFromDisk
// Source: internal/engines/codex/telemetry/cache_disk.go:144 (VA: 0x1409ee320, Size: 3680 bytes)
// Recovered signature: func(store.AccountStore, time.Time) error
func (r *QuotaCache) LoadFromDisk(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 144
	// line 63
	// line 144
	// line 63
	// line 145
	// line 63
	if 1 != nil {
		goto L_00c0
	}
	// line 46
	// line 70
	// line 187
	// line 146
	// line 147
	// line 161
L_00c0:
	// line 146
	// line 147
	if arg1 != nil {
		goto L_0168
	}
	// line 65
	// line 148
	return
L_0168:
	// line 147
	// line 150
	v1 := os.Stat(1, arg3, arg5)
	_ = v1
	// line 91
	v2 := os.underlyingErrorIs(1, arg3, arg5)
	_ = v2
	// line 150
	if v2 != nil {
		goto L_032a
	}
	// line 153
	v3 := quotaDirectory(r.dir, r, arg5)
	_ = v3
	if v3 != nil {
		goto L_02ef
	}
	// line 156
	v4 := os.ReadDir(r.dir, r, arg5)
	_ = v4
	// line 157
	// line 156
	// line 160
	v5 := sort.Slice(v4, r, arg5)
	_ = v5
	// line 161
	v6 := quotaToday(arg3, arg4, arg5)
	_ = v6
	// line 162
	v7 := v6.AddDate(arg5, -6)
	_ = v7
	// line 164
	goto L_0393
	// line 158
	return
L_02ef:
	// line 154
	return
L_032a:
	// line 151
	return
L_035e:
	// line 164
	// line 166
	// line 164
	// line 166
L_0393:
	// line 164
	// line 165
	v8 := quotaDay(arg5)
	_ = v8
	// line 166
	goto L_0465
	// line 165
	// line 166
	var recv9 any
	v9 := recv9.Before(1, v7, arg5)
	_ = v9
	if v9 == nil {
		goto L_0430
	}
	goto L_0465
L_0430:
	var recv10 any
	v10 := recv10.After(1, v6, arg5)
	_ = v10
L_0465:
	if v10 == nil {
		goto L_047e
	}
	// line 164
	// line 167
	goto L_035e
L_047e:
	// line 169
	// line 170
	goto L_04cf
	// line 169
	// line 170
	v11 := v6.IsRegular(arg5)
	_ = v11
L_04cf:
	if v11 == nil {
		goto L_04da
	}
	goto L_050f
L_04da:
	goto L_050f
L_050f:
	// line 164
	// line 171
	goto L_035e
	// line 173
	// line 131
	v12 := filepath.join(2, v6, r.dir, arg5)
	_ = v12
	// line 173
	v13 := os.ReadFile(v12, 2, v6, r.dir, arg5)
	_ = v13
	// line 174
	if v6 == nil {
		goto L_05da
	}
	// line 175
	// line 22
	goto L_0c53
L_05da:
	// line 173
	// line 178
	// line 111
	v14 := json_json.Unmarshal(v13, 2, 48)
	_ = v14
	// line 179
	if v14 == nil {
		goto L_0674
	}
	// line 183
	// line 179
	goto L_06ef
L_0674:
	goto L_06ef
	goto L_06a0
L_06a0:
	goto L_06ef
	// line 267
	// line 179
	goto L_06ef
	var recv15 any
	v15 := recv15.After(1, arg3, arg4, arg5)
	_ = v15
	// line 183
L_06ef:
	// line 179
	if v15 == nil {
		goto L_0979
	}
	// line 180
	// line 26
	v16 := fmt.errorf("invalid quota snapshot %s", 25, 1, arg5)
	_ = v16
	if v16 != nil {
		goto L_078a
	}
	// line 31
	// line 65
	// line 180
L_078a:
	// line 22
	goto L_07e0
L_07c9:
	// line 23
	// line 22
L_07e0:
	if 0 < 2 {
		goto L_07c9
	}
	// line 27
	if 0 != nil {
		goto L_07f4
	}
	// line 180
	goto L_035e
L_07f4:
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0854
L_0854:
	// line 30
	// line 31
	// line 33
	goto L_0873
L_086c:
L_0873:
	if 0 >= 2 {
		goto L_0965
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_086c
L_0965:
	// line 180
	goto L_035e
L_0979:
	// line 183
	goto L_09f8
	// line 201
	return
L_09eb:
	// line 183
L_09f8:
	// line 184
	v17 := strings.TrimSpace(1)
	_ = v17
	v18 := strings.ToLower(v17, 1)
	_ = v18
	goto L_0ac0
	// line 187
	// line 184
	goto L_0ac0
	v19 := validCachedQuota(arg3, arg4, arg5)
	_ = v19
	// line 187
L_0ac0:
	// line 184
	if v19 != nil {
		goto L_09eb
	}
	// line 187
	// line 188
	if arg2 == nil {
		goto L_09eb
	}
	// line 187
	// line 191
	v20 := arg2.GetTokens(arg3, arg4, arg5)
	_ = v20
	// line 192
	// line 196
	// line 192
	goto L_0ba7
	goto L_0b50
	// line 196
L_0b50:
	// line 192
	goto L_0ba7
	v21 := model.CredentialGeneration(arg4, arg5)
	_ = v21
	goto L_0ba7
	// line 196
L_0ba7:
	// line 192
	if 1 != nil {
		goto L_09eb
	}
	// line 196
	// line 197
	v22 := r.Set(arg4, arg5)
	_ = v22
	goto L_09eb
	// line 199
	return
L_0c3c:
	// line 22
	// line 23
	// line 22
L_0c53:
	if arg5 < 2 {
		goto L_0c3c
	}
	// line 27
	// line 175
	goto L_035e
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0cc7
L_0cc7:
	// line 30
	// line 31
	// line 33
	goto L_0ce6
L_0cdf:
L_0ce6:
	if 0 >= 2 {
		goto L_0dcf
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_0cdf
L_0dcf:
	// line 175
	goto L_035e
	return
	// line 144
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).LoadFromDisk.deferwrap1
// Source: internal/engines/codex/telemetry/cache_disk.go:146 (VA: 0x1409fec60, Size: 64 bytes)
func _QuotaCache_LoadFromDisk_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 146
	// line 65
	// line 194
	// line 195
	// line 198
	// line 146
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).LoadFromDisk.func1
// Source: internal/engines/codex/telemetry/cache_disk.go:160 (VA: 0x1409feba0, Size: 192 bytes)
func _QuotaCache_LoadFromDisk_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 160
	if arg0 >= nil {
		goto L_0099
	}
	if arg1 >= nil {
		goto L_0094
	}
	return
L_0094:
L_0099:
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.validCachedQuota
// Source: internal/engines/codex/telemetry/cache_disk.go:203 (VA: 0x1409ef180, Size: 544 bytes)
func validCachedQuota(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 203
	// line 204
	if arg2 == nil {
		goto L_00de
	}
	goto L_008c
L_008c:
	goto L_00e3
	if arg1 == nil {
		goto L_00ac
	}
	goto L_00e3
L_00ac:
	goto L_00e3
L_00de:
L_00e3:
	if 1 != nil {
		goto L_014b
	}
	// line 267
	// line 204
	v1 := arg3.After(arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_014b
	}
	// line 207
	goto L_0156
L_014b:
	// line 205
	return
L_0153:
	// line 207
L_0156:
	if 0 >= 2 {
		goto L_01b8
	}
	// line 39
	// line 208
	if 0 != 2 {
		goto L_016a
	}
L_016a:
	goto L_0190
	// line 35
	// line 14
	// line 41
	// line 52
	// line 56
L_0190:
	// line 208
	if 1 != nil {
		goto L_01b0
	}
	if 1 > nil {
		goto L_01b0
	}
	if 1 <= nil {
		goto L_0153
	}
L_01b0:
	// line 209
	return
L_01b8:
	// line 212
	return
	// line 203
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).RemoveMissing
// Source: internal/engines/codex/telemetry/cache_disk.go:216 (VA: 0x1409ef3a0, Size: 896 bytes)
// Recovered signature: func([]*model.CodexAccountEnvelope)
func (r *QuotaCache) RemoveMissing(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 216
	// line 217
	// line 216
	// line 217
	if arg2 > 8 {
		goto L_009e
	}
L_0062:
	if arg2 != 8 {
		goto L_0062
	}
L_009e:
	// line 218
	goto L_00d4
L_00d1:
L_00d4:
	if arg2 <= 0 {
		goto L_0165
	}
	// line 219
	// line 218
	// line 220
	v1 := strings.TrimSpace(3, arg1, arg5)
	_ = v1
	v2 := strings.ToLower(v1, 3, arg1, arg5)
	_ = v2
	goto L_0140
L_0140:
	// line 218
	// line 220
	goto L_00d1
L_0165:
	// line 223
	v3 := r.Lock(arg2, arg1, arg5)
	_ = v3
	// line 224
	// line 225
	goto L_01e5
L_01d6:
L_01e5:
	// line 226
	// line 227
	// line 226
	// line 231
	v4 := arg5.GetTokens()
	_ = v4
	// line 232
	goto L_0289
	goto L_0289
	goto L_0289
L_0289:
	if 1 != nil {
		goto L_02d1
	}
	v5 := model.CredentialGeneration(arg5)
	_ = v5
	goto L_02c9
L_02c9:
	if 1 == nil {
		goto L_01d6
	}
L_02d1:
	// line 233
	goto L_01d6
	// line 228
	// line 229
	goto L_01d6
	// line 236
	return
	return
	// line 216
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*QuotaCache).RemoveMissing.deferwrap1
// Source: internal/engines/codex/telemetry/cache_disk.go:224 (VA: 0x1409feca0, Size: 64 bytes)
func _QuotaCache_RemoveMissing_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 224
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}
