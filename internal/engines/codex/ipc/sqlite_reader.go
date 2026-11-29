// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/sqlite_reader.go).
package ipc

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadSessionCandidates
// Source: internal/engines/codex/ipc/sqlite_reader.go:18 (VA: 0x140646ba0, Size: 4640 bytes)
func ReadSessionCandidates(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 18
	// line 20
	// line 18
	// line 19
	v1 := openSessionDB(arg0, arg1, arg4, arg5)
	_ = v1
	// line 20
	// line 21
	// line 26
	v2 := fmt.errorf("catalog: %w", 11, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_00e8
	}
	// line 31
	// line 65
	// line 21
L_00e8:
	// line 109
	// line 21
	// line 109
	return
	// line 19
	// line 23
	// line 24
	v3 := openSessionDB(arg0, arg1, 16, arg5)
	_ = v3
	// line 25
	// line 26
	v4 := fmt.errorf("history: %w", 11, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_0225
	}
	// line 31
	// line 65
	// line 26
L_0225:
	// line 109
	// line 26
	// line 109
	return
	// line 24
	// line 28
	// line 29
	v5 := arg0.QueryContext(arg1, "SELECT id FROM threads WHERE archived = 0 ORDER BY id", 53)
	_ = v5
	// line 30
	// line 29
	// line 34
	// line 33
	// line 35
	goto L_045f
	// line 31
	// line 109
	// line 31
	// line 109
	return
	// line 23
	// line 109
	return
L_0417:
	// line 42
	// line 35
L_045f:
	v6 := v5.Next()
	_ = v6
	if v6 == nil {
		goto L_067d
	}
	// line 36
	// line 37
	v7 := v5.Scan(1)
	_ = v7
	if v7 != nil {
		goto L_05fb
	}
	// line 41
	// line 42
	goto L_058e
L_058e:
	// line 35
	// line 42
	// line 35
	// line 42
	goto L_0417
L_05fb:
	// line 37
	// line 38
	v8 := v5.Close(1)
	_ = v8
	// line 39
	// line 109
	// line 39
	// line 109
	return
L_067d:
	// line 44
	v9 := v5.Err()
	_ = v9
	// line 45
	v10 := v5.Close()
	_ = v10
	// line 46
	if v9 != nil {
		goto L_0756
	}
	// line 49
	v11 := arg0.QueryContext(arg1, "SELECT thread_id,turn_id,status,COALESCE(error_json,''),COALESCE(started_at,0),COALESCE(completed_at,0),rn FROM (SELECT *,ROW_NUMBER() OVER(PARTITION BY thread_id ORDER BY rollout_ordinal DESC,turn_id DESC) rn FROM thread_turns)", 228)
	_ = v11
	// line 50
	// line 49
	// line 50
	goto L_07c1
	// line 51
	// line 109
	// line 51
	// line 109
	return
L_0756:
	// line 47
	// line 109
	// line 47
	// line 109
	return
L_07b9:
	// line 53
L_07c1:
	v12 := v11.Next()
	_ = v12
	if v12 == nil {
		goto L_0dbe
	}
	// line 54
	// line 55
	// line 56
	v13 := new(int)
	_ = v13
	// line 55
	// line 57
	v14 := v11.Scan(7, 16)
	_ = v14
	if v14 != nil {
		goto L_0d3c
	}
	// line 61
	// line 62
	// line 61
	// line 65
	// line 66
	// line 67
	// line 68
	// line 69
	// line 70
	goto L_0a94
	// line 80
	// line 69
	goto L_0a94
	// line 80
	// line 69
	goto L_0a94
	// line 80
L_0a94:
	// line 72
	// line 65
	// line 72
	// line 73
	// line 24
	v15 := json.checkValid(16)
	_ = v15
	// line 73
	if v15 != nil {
		goto L_0c3f
	}
	// line 77
	// line 108
	// line 80
	// line 146
	// line 77
	goto L_0b3c
	// line 80
	// line 146
L_0b3c:
	// line 80
	// line 140
	// line 141
	// line 140
	// line 80
	// line 146
	// line 140
	// line 146
	if arg2 < nil {
		goto L_0bb6
	}
	// line 147
	// line 148
	goto L_0bb6
	// line 146
L_0bb6:
	// line 81
	// line 140
	// line 141
	// line 140
	// line 81
	// line 146
	// line 140
	// line 146
	if arg2 < nil {
		goto L_07b9
	}
	// line 147
	// line 148
	goto L_07b9
	// line 146
	// line 108
	// line 63
	goto L_07b9
L_0c3f:
	// line 74
	v16 := v11.Close(arg2)
	_ = v16
	// line 75
	// line 26
	v17 := fmt.errorf("invalid turn error JSON for %s", 30, 1)
	_ = v17
	if v17 != nil {
		goto L_0ce1
	}
	// line 31
	// line 65
	// line 75
L_0ce1:
	// line 109
	// line 75
	// line 109
	return
L_0d3c:
	// line 57
	// line 58
	v18 := v11.Close(16)
	_ = v18
	// line 59
	// line 109
	// line 59
	// line 109
	return
L_0dbe:
	// line 83
	v19 := v11.Err()
	_ = v19
	// line 84
	v20 := v11.Close()
	_ = v20
	// line 85
	if v19 != nil {
		goto L_0ec5
	}
	// line 88
	v21 := arg0.QueryContext(arg1, "SELECT thread_id,created_at_ms,COALESCE(started_at_ms,0),COALESCE(completed_at_ms,0) FROM thread_items", 102)
	_ = v21
	// line 89
	// line 88
	// line 92
	goto L_0f28
	// line 90
	// line 109
	// line 90
	// line 109
	return
L_0ec5:
	// line 86
	// line 109
	// line 86
	// line 109
	return
L_0f28:
	// line 93
	v22 := v21.Next()
	_ = v22
	if v22 == nil {
		goto L_110d
	}
	// line 94
	// line 95
	v23 := new(int64)
	_ = v23
	// line 96
	v24 := v21.Scan(4)
	_ = v24
	if v24 != nil {
		goto L_10b2
	}
	// line 99
	// line 100
	// line 99
	// line 103
	// line 104
	// line 103
	// line 104
	goto L_118d
L_10b2:
	// line 97
	// line 109
	// line 97
	// line 109
	return
L_110d:
	// line 108
	v25 := v21.Err()
	_ = v25
	// line 109
	// line 108
	// line 109
	return
L_118a:
	// line 104
L_118d:
	// line 105
	// line 146
	// line 147
	// line 148
	goto L_118a
	// line 103
	// line 65
	// line 18
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadSessionCandidates.deferwrap1
// Source: internal/engines/codex/ipc/sqlite_reader.go:23 (VA: 0x14064b760, Size: 64 bytes)
func _ReadSessionCandidates_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 23
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadSessionCandidates.deferwrap2
// Source: internal/engines/codex/ipc/sqlite_reader.go:28 (VA: 0x14064b720, Size: 64 bytes)
func _ReadSessionCandidates_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 28
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadSessionCandidates.deferwrap3
// Source: internal/engines/codex/ipc/sqlite_reader.go:92 (VA: 0x14064b6e0, Size: 64 bytes)
func _ReadSessionCandidates_deferwrap3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 92
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.openSessionDB
// Source: internal/engines/codex/ipc/sqlite_reader.go:110 (VA: 0x140647dc0, Size: 1248 bytes)
func openSessionDB(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 111
	v1 := os.Stat(arg2, arg3, arg4, arg5)
	_ = v1
	if arg2 != nil {
		goto L_047d
	}
	// line 114
	// line 162
	v2 := filepath.abs(arg2, arg3, arg4, arg5)
	_ = v2
	// line 115
	if arg2 != nil {
		goto L_046c
	}
	// line 162
	// line 118
	// line 93
	// line 180
	v3 := filepath.replaceStringByte(v2, 92, 47, arg4, arg5)
	_ = v3
	// line 479
	v4 := filepath.VolumeName(v2, 92, 47, arg4, arg5)
	_ = v4
	// line 119
	// line 122
	// line 119
	goto L_00d3
	// line 120
	s5 := "/" + 1 + v3 + arg5 + arg6 + arg7
	_ = s5
L_00d3:
	// line 122
	// line 123
	// line 124
	// line 909
	goto L_0229
L_0229:
	// line 915
	// line 125
	// line 915
	// line 126
	// line 915
	// line 127
	var recv6 any
	v6 := recv6.Encode(1)
	_ = v6
	// line 128
	v7 := v6.String(1)
	_ = v7
	v8 := sql.Open("sqlite", 6, v7)
	_ = v8
	// line 129
	// line 128
	// line 132
	v9 := v8.SetMaxOpenConns(1, v7)
	_ = v9
	// line 133
	v10 := v8.PingContext(arg0, arg1)
	_ = v10
	if v10 == nil {
		goto L_044b
	}
	// line 134
	v11 := v8.Close(arg1)
	_ = v11
	// line 135
	return
L_044b:
	// line 137
	return
	// line 130
	return
L_046c:
	// line 116
	return
L_047d:
	// line 112
	return
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.DefaultCodexSqlitePath
// Source: internal/engines/codex/ipc/sqlite_reader.go:163 (VA: 0x1406482a0, Size: 256 bytes)
func DefaultCodexSqlitePath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 163
	// line 164
	v1 := os.UserHomeDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 165
	if arg2 == nil {
		goto L_0097
	}
	// line 166
	if arg2 == nil {
		goto L_0028
	}
L_0028:
	// line 26
	v2 := fmt.errorf("get user home dir: %w", 21, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_0087
	}
	// line 31
	// line 65
	// line 166
L_0087:
	return
L_0097:
	// line 168
	// line 131
	v3 := filepath.join(3, 16, 1, arg5)
	_ = v3
	// line 168
	return
	// line 163
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ScanTelemetryBlockingTurns
// Source: internal/engines/codex/ipc/sqlite_reader.go:188 (VA: 0x1406483a0, Size: 288 bytes)
func ScanTelemetryBlockingTurns(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 188
	// line 182
	// line 1433
	// line 182
	// line 183
	// line 189
	// line 201
	// line 189
	v1 := scanTurns(arg0, arg1, arg2, arg3, "\n\tWITH latest AS (\n\t  SELECT thread_id, turn_id, status, error_json, started_at, completed_at,\n\t         ROW_NUMBER() OVER (PARTITION BY thread_id ORDER BY rollout_ordinal DESC) AS rn\n\t  FROM thread_turns\n\t)\n\tSELECT thread_id, turn_id, status, COALESCE(error_json, ''), started_at, COALESCE(completed_at, 0)\n\tFROM latest\n\tWHERE (rn = 1 AND status = 'inProgress')\n\t   OR (status = 'failed' AND\n\t       CASE WHEN COALESCE(NULLIF(completed_at, 0), started_at) > 100000000000\n\t            THEN COALESCE(NULLIF(completed_at, 0), started_at) / 1000.0\n\t            ELSE COALESCE(NULLIF(completed_at, 0), started_at) END >= ?);", 619)
	_ = v1
	return
	// line 188
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.scanTurns
// Source: internal/engines/codex/ipc/sqlite_reader.go:204 (VA: 0x1406484c0, Size: 2400 bytes)
func scanTurns(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 204
	// line 205
	// line 204
	// line 205
	if arg3 != nil {
		goto L_0099
	}
	// line 207
	v1 := DefaultCodexSqlitePath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 208
	if arg2 != nil {
		goto L_0576
	}
	// line 213
L_0099:
	v2 := os.Stat(v1, arg4, arg5)
	_ = v2
	// line 91
	v3 := os.underlyingErrorIs(v1, arg5)
	_ = v3
	// line 213
	if v3 != nil {
		goto L_0521
	}
	// line 93
	// line 180
	v4 := filepath.replaceStringByte(v1, 92, 47, arg5)
	_ = v4
	// line 217
	v5 := fmt.Sprintf("file:%s?mode=ro&_journal_mode=WAL&_busy_timeout=5000", 52, 92, 1, arg5)
	_ = v5
	// line 218
	v6 := sql.Open("sqlite", 6, v5, 1, arg5)
	_ = v6
	// line 219
	// line 220
	// line 26
	v7 := fmt.errorf("open sqlite ro: %w", 18, v5, 1, arg5)
	_ = v7
	if v7 != nil {
		goto L_01d8
	}
	// line 31
	// line 65
	// line 220
L_01d8:
	// line 246
	// line 220
	// line 246
	return
	// line 218
	// line 222
	// line 224
	v8 := arg0.ExecContext(arg1, "PRAGMA query_only = ON;", 23)
	_ = v8
	if arg1 == nil {
		goto L_0381
	}
	// line 225
	if arg1 == nil {
		goto L_02bd
	}
L_02bd:
	// line 26
	v9 := fmt.errorf("pragma query_only: %w", 21, 1)
	_ = v9
	if v9 != nil {
		goto L_0325
	}
	// line 31
	// line 65
	// line 225
L_0325:
	// line 246
	// line 225
	// line 246
	return
L_0381:
	// line 228
	v10 := arg0.QueryContext(arg1, arg4, arg5, arg6)
	_ = v10
	// line 229
	// line 230
	// line 26
	v11 := fmt.errorf("query latest turns: %w", 22, arg1, 1, arg6)
	_ = v11
	if v11 != nil {
		goto L_0446
	}
	// line 31
	// line 65
	// line 230
L_0446:
	// line 246
	// line 230
	// line 246
	return
	// line 228
	// line 232
	// line 234
	// line 235
	goto L_061a
	// line 246
	// line 222
	// line 246
	return
L_0521:
	// line 214
	// line 246
	// line 214
	// line 246
	return
L_0576:
	// line 209
	// line 246
	// line 209
	// line 246
	return
L_05d6:
	// line 240
	// line 235
L_061a:
	v12 := arg6.Next()
	_ = v12
	if v12 == nil {
		goto L_0816
	}
	// line 236
	// line 237
	var recv13 any
	v13 := recv13.Scan(6, arg6)
	_ = v13
	if v13 != nil {
		goto L_07b6
	}
	// line 240
	goto L_0748
L_0748:
	// line 235
	// line 240
	// line 235
	// line 240
	goto L_05d6
L_07b6:
	// line 238
	// line 246
	// line 238
	// line 246
	return
L_0816:
	// line 242
	v14 := arg6.Err()
	_ = v14
	if v14 == nil {
		goto L_0885
	}
	// line 243
	// line 246
	// line 243
	// line 246
	return
L_0885:
	// line 245
	// line 246
	// line 245
	// line 246
	return
	// line 204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.scanTurns.deferwrap1
// Source: internal/engines/codex/ipc/sqlite_reader.go:222 (VA: 0x14064b7e0, Size: 64 bytes)
func _scanTurns_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 222
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.scanTurns.deferwrap2
// Source: internal/engines/codex/ipc/sqlite_reader.go:232 (VA: 0x14064b7a0, Size: 64 bytes)
func _scanTurns_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}
