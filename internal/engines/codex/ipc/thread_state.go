// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/thread_state.go).
package ipc

import (
	json "encoding/json/v2"
	"sort"
	"strings"
)

// ThreadState size=160 bytes
type ThreadState struct {
	Empty            bool            // +0x0
	activity         []activityEvent // +0x8
	ThreadID         string          // +0x20
	LatestTurnID     string          // +0x30
	LatestTurnStatus string          // +0x40
	RuntimeType      string          // +0x50
	ActiveFlags      []string        // +0x60
	ResumeState      string          // +0x78
	Waiting          bool            // +0x88
	LatestError      *RawTurnError   // +0x90
	Known            bool            // +0x98
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ThreadState.ApplyActivity
// Source: internal/engines/codex/ipc/thread_state.go:30 (VA: 0x140648e20, Size: 160 bytes)
// Recovered signature: func(*model.SessionCandidate, int64)
func (r ThreadState) ApplyActivity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 30
	// line 31
	goto L_0020
L_0016:
L_0020:
	// line 32
	// line 146
	if arg1 < nil {
		goto L_0016
	}
	// line 31
	// line 147
	// line 148
	goto L_0016
	// line 34
	return
	// line 30
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.DecodeThreadState
// Source: internal/engines/codex/ipc/thread_state.go:37 (VA: 0x140648ec0, Size: 3648 bytes)
func DecodeThreadState(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 37
	// line 39
	// line 37
	// line 38
	v1 := new(struct{})
	_ = v1
	// line 111
	v2 := json.Unmarshal(arg0, arg1, arg2, v1, arg5)
	_ = v2
	// line 39
	if v2 != nil {
		goto L_056d
	}
	// line 43
	// line 44
	// line 45
	// line 46
	// line 47
	// line 49
	v3 := hasPendingUserRequest(v1, arg5)
	_ = v3
	// line 50
	goto L_0278
	goto L_0278
L_0278:
	// line 52
	v4 := latestTurn(arg3, arg4, arg5)
	_ = v4
	// line 53
	if v4 == nil {
		goto L_04da
	}
	// line 137
	// line 140
	// line 53
	// line 58
	// line 137
	// line 59
	goto L_047f
	// line 140
L_047f:
	// line 59
	// line 60
	// line 89
	// line 61
	goto L_067c
	// line 92
	goto L_05c0
L_04da:
	// line 54
	// line 55
	return
L_056d:
	// line 40
	return
	// line 92
L_05c0:
	// line 93
	// line 92
	// line 93
	// line 94
	// line 95
	// line 96
	// line 61
	goto L_067c
L_067c:
	// line 63
	// line 64
	// line 65
	// line 140
	// line 141
	// line 140
	// line 141
	// line 63
	// line 66
	// line 67
	// line 68
	// line 67
	// line 140
	// line 65
	// line 140
	// line 63
	// line 140
	// line 63
	// line 66
	// line 67
	// line 68
	// line 65
	// line 63
	// line 69
	goto L_0886
L_086c:
	// line 63
	// line 69
L_0886:
	// line 70
	goto L_08a4
L_08a4:
	// line 69
	// line 70
	// line 69
	// line 70
	if 0 > 2 {
		goto L_08e4
	}
	goto L_0900
L_08e4:
	// line 71
L_0900:
	goto L_098e
L_0955:
	// line 72
	// line 71
L_098e:
	// line 72
	// line 71
	// line 72
	// line 71
	// line 72
	// line 71
	// line 72
	goto L_0a30
L_0a30:
	goto L_0955
	// line 71
	// line 74
	v5 := sort.Strings(2, 1)
	_ = v5
	// line 75
	goto L_0ace
L_0aab:
	// line 76
	// line 75
L_0ace:
	if 0 <= nil {
		goto L_086c
	}
	// line 76
	goto L_0aab
	// line 79
	goto L_0bc0
L_0bab:
	// line 80
	// line 79
L_0bc0:
	// line 80
	// line 79
	// line 80
	// line 63
	// line 79
	// line 80
	goto L_0bab
	// line 82
	v6 := hasPendingUserRequest(1)
	_ = v6
	// line 84
	return
	// line 37
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.latestTurn
// Source: internal/engines/codex/ipc/thread_state.go:105 (VA: 0x140649d00, Size: 1504 bytes)
func latestTurn(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 105
	// line 107
	// line 108
	// line 112
	// line 108
	// line 109
	// line 112
	// line 113
	// line 120
	// line 112
	// line 113
	// line 116
	if arg1 == nil {
		goto L_0149
	}
	// line 107
	// line 120
	goto L_0408
L_0149:
	// line 117
	return
	// line 110
	return
	// line 141
	// line 142
	return
	// line 145
	return
L_0261:
	// line 132
	// line 133
	return
	// line 132
	// line 135
	// line 136
	// line 137
	return
L_03ec:
	// line 120
	// line 121
L_0408:
	// line 120
	// line 121
	// line 137
	// line 121
	goto L_0513
	// line 140
L_0513:
	// line 121
	goto L_0546
	goto L_0546
L_0546:
	if 0 == nil {
		goto L_03ec
	}
	// line 132
	goto L_0261
	// line 127
	return
	// line 105
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.hasPendingUserRequest
// Source: internal/engines/codex/ipc/thread_state.go:149 (VA: 0x14064a2e0, Size: 1440 bytes)
func hasPendingUserRequest(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 149
	// line 151
	goto L_0046
L_0046:
	// line 152
	goto L_00ba
	// line 151
	// line 152
	// line 151
	// line 181
	// line 151
	// line 152
	// line 181
L_00ba:
	// line 152
	goto L_0100
	// line 151
	// line 181
	// line 151
	// line 152
	// line 181
L_0100:
	// line 152
	// line 153
	return
	// line 158
	goto L_012f
L_012f:
	// line 159
	goto L_01a3
	// line 158
	// line 159
	// line 158
	// line 181
	// line 158
	// line 159
	// line 181
L_01a3:
	// line 159
	goto L_01e4
	// line 158
	// line 181
	// line 158
	// line 159
	// line 181
L_01e4:
	// line 159
	// line 160
	return
	// line 165
	// line 166
	// line 167
	// line 168
	// line 169
	// line 170
	// line 171
	// line 175
	goto L_0360
L_0351:
L_0360:
	// line 176
	// line 175
	// line 176
	// line 175
	// line 104
	// line 103
	// line 104
	// line 179
	goto L_03cc
	// line 106
L_03cc:
	// line 180
	// line 181
	if arg1 == nil {
		goto L_044d
	}
	if arg1 == nil {
		goto L_040e
	}
	goto L_042d
L_040e:
L_042d:
	goto L_044d
	// line 175
	goto L_0351
L_044d:
	// line 182
	return
	// line 188
	goto L_0474
L_046d:
L_0474:
	// line 189
	// line 188
	// line 189
	// line 188
	// line 80
	// line 192
	goto L_04e0
	// line 83
L_04e0:
	// line 193
	// line 194
	// line 195
	if arg1 == nil {
		goto L_0554
	}
	// line 76
	// line 195
	if arg1 == nil {
		goto L_051a
	}
	goto L_0534
L_051a:
	// line 76
	// line 195
L_0534:
	goto L_0554
	// line 188
	goto L_046d
L_0554:
	// line 196
	return
	// line 201
	return
	// line 149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.IsQuotaError
// Source: internal/engines/codex/ipc/thread_state.go:205 (VA: 0x14064a880, Size: 96 bytes)
func IsQuotaError(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 205
	// line 206
	if arg0 == nil {
		goto L_0038
	}
	// line 209
	v1 := arg0.Code(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := IsQuotaErrorCodeOrMessage(v1, arg4, arg5)
	_ = v2
	return
L_0038:
	// line 207
	return
	// line 205
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.IsQuotaErrorCodeOrMessage
// Source: internal/engines/codex/ipc/thread_state.go:213 (VA: 0x14064a8e0, Size: 960 bytes)
func IsQuotaErrorCodeOrMessage(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 213
	// line 216
	// line 214
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 215
	v3 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 216
	// line 217
	goto L_0267
	// line 1264
	// line 217
	goto L_0267
	// line 1264
	// line 217
	goto L_0267
	// line 218
	if v2 != nil {
		goto L_023e
	}
	// line 217
	// line 221
	if v2 != nil {
		goto L_023e
	}
	// line 1264
	// line 217
	goto L_0267
	if v2 != nil {
		goto L_023e
	}
	// line 1264
	// line 217
	goto L_0267
	// line 218
	if v2 != nil {
		goto L_023e
	}
	// line 217
	// line 220
	if v2 != nil {
		goto L_023e
	}
	// line 1264
	// line 217
	goto L_0267
	if v2 != nil {
		goto L_023e
	}
	// line 1264
	// line 217
	goto L_0267
	// line 220
	if v2 == nil {
		goto L_024c
	}
L_023e:
	// line 222
	return
L_024c:
	// line 1264
	// line 217
	goto L_0267
	// line 1264
L_0267:
	// line 225
	// line 226
	// line 227
	// line 228
	// line 229
	// line 230
	// line 224
	goto L_032b
L_0306:
	// line 1264
L_032b:
	// line 224
	// line 1264
	v5 := strings.Index(v4, arg5)
	_ = v5
	// line 63
	// line 232
	if v5 >= nil {
		goto L_0374
	}
	// line 1264
	v6 := strings.Index(v2, arg5)
	_ = v6
	// line 63
	// line 232
	if v6 < nil {
		goto L_0306
	}
L_0374:
	// line 233
	return
	// line 236
	return
	// line 213
	goto L_0000
	return
}
