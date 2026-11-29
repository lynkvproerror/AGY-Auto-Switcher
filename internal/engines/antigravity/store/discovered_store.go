// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/store/discovered_store.go).
package store

import (
	json_encoding "encoding/json"
	json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DiscoveredStore size=40 bytes
type DiscoveredStore struct {
	dir string       // +0x0
	mu  sync.RWMutex // +0x10
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.NewDiscoveredStore
// Source: internal/engines/antigravity/store/discovered_store.go:29 (VA: 0x1405f4b00, Size: 288 bytes)
func NewDiscoveredStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 33
	// line 162
	v2 := filepath.abs(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 34
	if arg2 != nil {
		goto L_00b6
	}
	// line 162
	// line 37
	goto L_008d
L_008d:
	// line 38
	v3 := os.MkdirAll(v2, 493, arg3, arg4, arg5)
	_ = v3
	return
L_00b6:
	// line 35
	return
	// line 65
	// line 31
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).GetDir
// Source: internal/engines/antigravity/store/discovered_store.go:42 (VA: 0x1405f4c20, Size: 224 bytes)
// Recovered signature: func() string
func (r *DiscoveredStore) GetDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 42
	// line 43
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 44
L_004b:
	// line 45
	return
	return
	// line 42
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).GetDir.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:44 (VA: 0x1405f7de0, Size: 64 bytes)
func _DiscoveredStore_GetDir_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 44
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
	// line 44
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SaveDiscovered
// Source: internal/engines/antigravity/store/discovered_store.go:48 (VA: 0x1405f4d00, Size: 1440 bytes)
// Recovered signature: func(string) error
func (r *DiscoveredStore) SaveDiscovered(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 51
	// line 48
	// line 49
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 50
	v3 := SafeAccountPath(r.dir, v2, arg4, arg5)
	_ = v3
	// line 51
	if v2 != nil {
		goto L_053e
	}
	// line 50
	// line 54
	v4 := r.Lock(v2, arg4, arg5)
	_ = v4
	// line 55
	// line 56
	v5 := os.MkdirAll(r.dir, 493, arg4, arg5)
	_ = v5
	if v5 != nil {
		goto L_04ef
	}
	// line 62
	v6 := os.ReadFile(v3, 493, arg4, arg5)
	_ = v6
	goto L_01c6
	// line 63
	// line 111
	v7 := json.Unmarshal(v6, 493, 32, arg5)
	_ = v7
	// line 64
	if v7 == nil {
		goto L_01ba
	}
	goto L_01c6
L_01ba:
	// line 65
L_01c6:
	// line 69
	v8 := os.CreateTemp(r.dir, ".discovered-*.tmp", 17, 32, arg5)
	_ = v8
	// line 70
	// line 69
	// line 63
	// line 73
	// line 74
	// line 78
	v9 := time.Now(v8, _DiscoveredStore_SaveDiscovered_deferwrap2, 17, 32, arg5)
	_ = v9
	// line 189
	// line 182
	// line 183
	// line 1461
	// line 177
	// line 1461
	// line 78
	// line 125
	// line 126
	// line 127
	// line 81
	var recv10 any
	v10 := recv10.Encode(17, 32, arg5)
	_ = v10
	if v10 != nil {
		goto L_0493
	}
	// line 84
	v11 := v8.Sync(17, 32, arg5)
	_ = v11
	if v11 != nil {
		goto L_0465
	}
	// line 24
	v12 := v8.close(17, 32, arg5)
	_ = v12
	// line 87
	if v12 == nil {
		goto L_040c
	}
	// line 88
	// line 92
	// line 88
	// line 92
	return
L_040c:
	// line 63
	// line 438
	v13 := os.rename(v3, 32, arg5)
	_ = v13
	// line 91
	// line 92
	// line 91
	// line 92
	return
L_0465:
	// line 85
	// line 92
	// line 85
	// line 92
	return
L_0493:
	// line 82
	// line 92
	// line 82
	// line 92
	return
	// line 71
	// line 92
	// line 71
	// line 92
	return
L_04ef:
	// line 57
	// line 92
	// line 57
	// line 92
	return
	// line 55
	// line 92
	return
L_053e:
	// line 52
	// line 92
	// line 52
	// line 92
	return
	// line 48
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SaveDiscovered.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:55 (VA: 0x1405f7ea0, Size: 64 bytes)
func _DiscoveredStore_SaveDiscovered_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SaveDiscovered.deferwrap2
// Source: internal/engines/antigravity/store/discovered_store.go:73 (VA: 0x1405f7e60, Size: 64 bytes)
func _DiscoveredStore_SaveDiscovered_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 73
	v1 := os.Remove(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SaveDiscovered.deferwrap3
// Source: internal/engines/antigravity/store/discovered_store.go:74 (VA: 0x1405f7e20, Size: 64 bytes)
func _DiscoveredStore_SaveDiscovered_deferwrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 74
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SetDiscoveredAdded
// Source: internal/engines/antigravity/store/discovered_store.go:95 (VA: 0x1405f52a0, Size: 1568 bytes)
// Recovered signature: func(string, bool) error
func (r *DiscoveredStore) SetDiscoveredAdded(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 95
	// line 97
	// line 95
	// line 96
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 97
	// line 96
	// line 100
	v3 := SafeAccountPath(r.dir, v2, arg5)
	_ = v3
	// line 101
	if v2 != nil {
		goto L_056a
	}
	// line 100
	// line 105
	v4 := r.Lock(v2, r.dir, arg5)
	_ = v4
	// line 106
	// line 108
	v5 := os.MkdirAll(r.dir, 493, arg5)
	_ = v5
	if v5 != nil {
		goto L_051e
	}
	// line 112
	v6 := time.Now(v5, 493, r.dir, arg5)
	_ = v6
	// line 189
	// line 182
	if v5 >= nil {
		goto L_0135
	}
	// line 183
L_0135:
	// line 1461
	// line 177
	// line 1461
	// line 112
	// line 113
	v7 := os.ReadFile(v3, 493, r.dir, arg5)
	_ = v7
	// line 122
	// line 113
	goto L_023e
	// line 114
	// line 111
	v8 := json.Unmarshal(v7, 493, 32, arg5)
	_ = v8
	// line 115
	if v8 == nil {
		goto L_0222
	}
	goto L_023e
L_0222:
	// line 116
	if v8 > nil {
		goto L_023e
	}
L_023e:
	// line 122
	v9 := os.CreateTemp(r.dir, ".discovered-*.tmp", 17, 32, arg5)
	_ = v9
	// line 123
	// line 122
	// line 63
	// line 126
	// line 127
	// line 125
	// line 126
	// line 127
	// line 134
	var recv10 any
	v10 := recv10.Encode(17, 32, arg5)
	_ = v10
	if v10 != nil {
		goto L_04be
	}
	// line 137
	v11 := v9.Sync(17, 32, arg5)
	_ = v11
	if v11 != nil {
		goto L_048c
	}
	// line 24
	v12 := v9.close(17, 32, arg5)
	_ = v12
	// line 140
	if v12 == nil {
		goto L_0433
	}
	// line 141
	// line 144
	// line 141
	// line 144
	return
L_0433:
	// line 63
	// line 438
	v13 := os.rename(v3, 32, arg5)
	_ = v13
	// line 143
	// line 144
	// line 143
	// line 144
	return
L_048c:
	// line 138
	// line 144
	// line 138
	// line 144
	return
L_04be:
	// line 135
	// line 144
	// line 135
	// line 144
	return
	// line 124
	// line 144
	// line 124
	// line 144
	return
L_051e:
	// line 109
	// line 144
	// line 109
	// line 144
	return
	// line 106
	// line 144
	return
L_056a:
	// line 102
	// line 144
	// line 102
	// line 144
	return
	// line 98
	// line 144
	// line 98
	// line 144
	return
	// line 95
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SetDiscoveredAdded.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:106 (VA: 0x1405f7f60, Size: 64 bytes)
func _DiscoveredStore_SetDiscoveredAdded_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 106
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SetDiscoveredAdded.deferwrap2
// Source: internal/engines/antigravity/store/discovered_store.go:126 (VA: 0x1405f7f20, Size: 64 bytes)
func _DiscoveredStore_SetDiscoveredAdded_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	v1 := os.Remove(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).SetDiscoveredAdded.deferwrap3
// Source: internal/engines/antigravity/store/discovered_store.go:127 (VA: 0x1405f7ee0, Size: 64 bytes)
func _DiscoveredStore_SetDiscoveredAdded_deferwrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 127
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 127
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).ListDiscovered
// Source: internal/engines/antigravity/store/discovered_store.go:148 (VA: 0x1405f58c0, Size: 2688 bytes)
// Recovered signature: func() ([]string, error)
func (r *DiscoveredStore) ListDiscovered(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 148
	// line 72
	// line 148
	// line 149
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0079
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 150
L_0079:
	// line 151
	v2 := os.ReadDir(r.dir, arg3, arg4, arg5)
	_ = v2
	// line 152
	if arg3 != nil {
		goto L_016a
	}
	// line 151
	// line 155
L_00fc:
	if arg3 != nil {
		goto L_00fc
	}
	// line 157
	goto L_01f3
L_016a:
	// line 153
	return
L_01d3:
	// line 157
L_01f3:
	// line 158
	goto L_028d
	// line 507
	// line 21
	if arg5 < 5 {
		goto L_0288
	}
	goto L_028a
L_0288:
L_028a:
	// line 158
L_028d:
	if 0 == nil {
		goto L_02ad
	}
	// line 157
	// line 159
	goto L_01d3
L_02ad:
	// line 161
	// line 131
	v3 := filepath.join(2, r.dir, arg5)
	_ = v3
	// line 161
	v4 := os.ReadFile(v3, 2, r.dir, arg5)
	_ = v4
	// line 162
	// line 163
	// line 164
	// line 111
	v5 := json.Unmarshal(v4, 2, 32, arg5)
	_ = v5
	// line 166
	v6 := strings.TrimSpace(32, arg5)
	_ = v6
	v7 := strings.ToLower(v6, 32, arg5)
	_ = v7
	// line 167
	if v5 == nil {
		goto L_03ef
	}
	goto L_0471
L_03ef:
	goto L_0471
	// line 166
	// line 167
	v8 := SanitizeFilename(v7, 1, 32, arg5)
	_ = v8
	goto L_045f
L_045f:
	// line 171
	// line 167
	// line 171
L_0471:
	// line 167
	if v8 != nil {
		goto L_048f
	}
	if v8 < nil {
		goto L_05ed
	}
L_048f:
	// line 168
	// line 26
	v9 := fmt.errorf("không đọc được bản ghi danh bạ %s", 45, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0521
	}
	// line 31
	// line 65
	// line 168
L_0521:
	// line 169
	// line 168
	goto L_05bd
	if arg5 > 2 {
		goto L_0587
	}
	// line 157
	// line 168
	if _DiscoveredStore_ListDiscovered_deferwrap1 != nil {
		goto L_0587
	}
	if _DiscoveredStore_ListDiscovered_deferwrap1 != nil {
		goto L_0587
	}
	goto L_05bd
L_0587:
	// line 169
	// line 168
L_05bd:
	// line 169
	goto L_01d3
L_05ed:
	// line 171
	// line 157
	// line 171
	goto L_01d3
	// line 173
	// line 174
	goto L_06cb
L_069a:
	// line 175
	// line 174
L_06cb:
	// line 175
	// line 174
	// line 175
	// line 174
	// line 175
	// line 174
	// line 175
	goto L_069a
	// line 174
	// line 177
	// line 174
	// line 177
	v10 := sort.Strings()
	_ = v10
	// line 178
	if 0 < nil {
		goto L_07c2
	}
	goto L_07d3
L_07c2:
L_07d3:
	// line 22
	// line 178
	// line 22
	goto L_07f6
L_07dd:
	// line 23
	// line 22
L_07f6:
	if arg5 > nil {
		goto L_07dd
	}
	// line 27
	if 0 == nil {
		goto L_0899
	}
	// line 178
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0879
L_0879:
	// line 30
	// line 31
	// line 33
	goto L_0928
L_0899:
L_089d:
	// line 178
	return
L_0921:
	// line 33
L_0928:
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_0921
	// line 178
	goto L_089d
	return
	// line 148
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).ListDiscovered.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:150 (VA: 0x1405f7fa0, Size: 64 bytes)
func _DiscoveredStore_ListDiscovered_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 150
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
	// line 150
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).ListDiscoveredRecords
// Source: internal/engines/antigravity/store/discovered_store.go:182 (VA: 0x1405f6340, Size: 2976 bytes)
// Recovered signature: func() ([]DiscoveredAccountEnvelope, error)
func (r *DiscoveredStore) ListDiscoveredRecords(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 182
	// line 72
	// line 182
	// line 183
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0079
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 184
L_0079:
	// line 186
	v2 := os.ReadDir(r.dir, arg3, arg4, arg5)
	_ = v2
	// line 187
	if arg3 != nil {
		goto L_0173
	}
	// line 186
	// line 195
L_00fc:
	if arg3 != nil {
		goto L_00fc
	}
	// line 197
	goto L_02af
L_0173:
	// line 186
	// line 91
	v3 := os.underlyingErrorIs()
	_ = v3
	// line 188
	if v3 == nil {
		goto L_0208
	}
	// line 189
	return
L_0208:
	// line 191
	return
L_0281:
	// line 197
L_02af:
	// line 198
	goto L_0360
	// line 507
	// line 21
	if 0 < 5 {
		goto L_0357
	}
	goto L_0359
L_0357:
L_0359:
	// line 198
L_0360:
	if 0 == nil {
		goto L_0392
	}
	// line 197
	// line 199
	goto L_0281
L_0392:
	// line 201
	// line 131
	v4 := filepath.join(2, r.dir)
	_ = v4
	// line 201
	v5 := os.ReadFile(v4, 2, r.dir)
	_ = v5
	// line 202
	// line 203
	if 0 != nil {
		goto L_04a9
	}
	// line 204
	// line 111
	v6 := json.Unmarshal(v5, 2, 32)
	_ = v6
	// line 206
L_04a9:
	v7 := strings.TrimSpace(32)
	_ = v7
	v8 := strings.ToLower(v7, 32)
	_ = v8
	// line 207
	if v6 == nil {
		goto L_04ee
	}
	goto L_0560
L_04ee:
	goto L_0560
	v9 := SanitizeFilename(v8, 1, 32)
	_ = v9
	goto L_054c
L_054c:
	// line 211
	// line 207
	// line 211
L_0560:
	// line 207
	if v9 != nil {
		goto L_057e
	}
	if v9 < nil {
		goto L_06fb
	}
L_057e:
	// line 208
	// line 26
	v10 := fmt.errorf("không đọc được bản ghi danh bạ %s", 45, 1)
	_ = v10
	if v10 != nil {
		goto L_0618
	}
	// line 31
	// line 65
	// line 208
L_0618:
	if _DiscoveredStore_ListDiscoveredRecords_deferwrap1 < 0 {
		goto L_063f
	}
	// line 209
	// line 208
	goto L_06b9
L_063f:
	if 0 > 2 {
		goto L_0682
	}
	// line 197
	// line 208
	if 0 != nil {
		goto L_0682
	}
	if _DiscoveredStore_ListDiscoveredRecords_deferwrap1 != nil {
		goto L_0682
	}
	goto L_06b9
L_0682:
	// line 209
	// line 208
	// line 209
	// line 208
L_06b9:
	// line 197
	// line 209
	goto L_0281
L_06fb:
	// line 211
	// line 197
	// line 212
	goto L_0281
	// line 214
	// line 215
	goto L_07ad
L_07ad:
	// line 216
	if 0 < nil {
		goto L_07cf
	}
	goto L_07f0
L_07cf:
L_07f0:
	// line 197
	// line 216
	goto L_0281
	// line 218
	v11 := sort.Slice()
	_ = v11
	// line 221
	goto L_08ef
L_08ef:
	// line 22
	// line 221
	// line 22
	goto L_0912
L_08f9:
	// line 23
	// line 22
L_0912:
	if 0 > nil {
		goto L_08f9
	}
	// line 27
	if 0 == nil {
		goto L_09b9
	}
	// line 221
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0999
L_0999:
	// line 30
	// line 31
	// line 33
	goto L_0a41
L_09b9:
L_09bd:
	// line 221
	return
L_0a3a:
	// line 33
L_0a41:
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_0a3a
	// line 221
	goto L_09bd
	return
	// line 182
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).ListDiscoveredRecords.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:184 (VA: 0x1405f8060, Size: 64 bytes)
func _DiscoveredStore_ListDiscoveredRecords_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 184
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
	// line 184
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).ListDiscoveredRecords.func1
// Source: internal/engines/antigravity/store/discovered_store.go:218 (VA: 0x1405f7fe0, Size: 128 bytes)
func _DiscoveredStore_ListDiscoveredRecords_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 218
	// line 219
	if arg0 >= nil {
		goto L_0056
	}
	// line 218
	// line 219
	if arg1 >= nil {
		goto L_0051
	}
	return
L_0051:
L_0056:
	// line 218
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).DeleteDiscovered
// Source: internal/engines/antigravity/store/discovered_store.go:226 (VA: 0x1405f6ee0, Size: 480 bytes)
// Recovered signature: func(string) error
func (r *DiscoveredStore) DeleteDiscovered(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 226
	// line 228
	// line 226
	// line 227
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 228
	// line 231
	v3 := SafeAccountPath(r.dir, v2, arg5)
	_ = v3
	// line 232
	if v2 != nil {
		goto L_016e
	}
	// line 231
	// line 236
	v4 := r.Lock(v2, r.dir, arg5)
	_ = v4
	// line 237
	// line 239
	v5 := os.Remove(v3, r, r.dir, arg5)
	_ = v5
	if v5 == nil {
		goto L_0149
	}
	// line 91
	v6 := os.underlyingErrorIs(v5, r.dir, arg5)
	_ = v6
	// line 240
	if v6 == nil {
		goto L_0116
	}
	// line 241
	return
L_0116:
	// line 243
	return
L_0149:
	// line 245
	return
L_016e:
	// line 233
	return
	// line 229
	return
	return
	// line 226
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).DeleteDiscovered.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:237 (VA: 0x1405f80a0, Size: 64 bytes)
func _DiscoveredStore_DeleteDiscovered_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 237
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).HasDiscovered
// Source: internal/engines/antigravity/store/discovered_store.go:249 (VA: 0x1405f70c0, Size: 352 bytes)
// Recovered signature: func(string) bool
func (r *DiscoveredStore) HasDiscovered(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 249
	// line 251
	// line 249
	// line 250
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 251
	// line 254
	v3 := SafeAccountPath(r.dir, v2, arg5)
	_ = v3
	// line 255
	if v2 != nil {
		goto L_0107
	}
	// line 259
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00ab
	}
	// line 254
	// line 74
	v4 := sync.runtime_SemacquireRWMutexR(v3, r, arg5)
	_ = v4
	// line 262
	// line 260
L_00ab:
	// line 262
	v5 := os.Stat(v3, _DiscoveredStore_HasDiscovered_deferwrap1, r, arg5)
	_ = v5
	// line 263
	if _DiscoveredStore_HasDiscovered_deferwrap1 == nil {
		goto L_00dd
	}
	goto L_00e9
L_00dd:
L_00e9:
	return
L_0107:
	// line 256
	return
	// line 252
	return
	return
	// line 249
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).HasDiscovered.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:260 (VA: 0x1405f80e0, Size: 64 bytes)
func _DiscoveredStore_HasDiscovered_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 260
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
	// line 260
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).RecordMissing
// Source: internal/engines/antigravity/store/discovered_store.go:267 (VA: 0x1405f7220, Size: 320 bytes)
// Recovered signature: func(string) bool
func (r *DiscoveredStore) RecordMissing(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 267
	// line 269
	// line 267
	// line 268
	v1 := SafeAccountPath(r.dir, arg1, arg2, arg5)
	_ = v1
	// line 269
	if arg1 != nil {
		goto L_00f0
	}
	// line 272
	// line 94
	// line 72
	if 1 >= nil {
		goto L_008a
	}
	// line 268
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(v1, arg2, r, arg5)
	_ = v2
	// line 274
	// line 273
L_008a:
	// line 274
	v3 := os.Stat(v1, _DiscoveredStore_RecordMissing_deferwrap1, arg2, r, arg5)
	_ = v3
	// line 91
	v4 := os.underlyingErrorIs(_DiscoveredStore_RecordMissing_deferwrap1, arg2, arg5)
	_ = v4
	// line 275
	return
L_00f0:
	// line 270
	return
	return
	// line 267
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/store.(*DiscoveredStore).RecordMissing.deferwrap1
// Source: internal/engines/antigravity/store/discovered_store.go:273 (VA: 0x1405f8120, Size: 64 bytes)
func _DiscoveredStore_RecordMissing_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 273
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
	// line 273
	return
	goto L_0000
	return
}
