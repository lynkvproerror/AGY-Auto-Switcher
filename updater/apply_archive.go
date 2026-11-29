// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/apply_archive.go).
package updater

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Symbol: as-auto-switcher/updater.resolveArchiveRelaunchExe
// Source: updater/apply_archive.go:52 (VA: 0x140a51180, Size: 512 bytes)
func resolveArchiveRelaunchExe(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 52
	// line 53
	v1 := cleanAbsPath(arg4, arg5, arg2, arg3)
	_ = v1
	// line 57
	if arg1 != 11 {
		goto L_0115
	}
	// line 58
	// line 131
	v2 := filepath.join(v1, 4, arg3, arg0, arg5)
	_ = v2
	// line 58
	return
L_0115:
	// line 59
	if "AS_A" != 13 {
		goto L_01a3
	}
	// line 60
	// line 131
	v3 := filepath.join(v2, 3, arg3, arg0, arg5)
	_ = v3
	// line 60
	return
L_01a3:
	// line 62
	return
	// line 54
	return
	// line 52
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.isFilesystemRoot
// Source: updater/apply_archive.go:66 (VA: 0x140a51380, Size: 128 bytes)
func isFilesystemRoot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 66
	// line 67
	v1 := cleanAbsPath(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 68
	// line 67
	// line 471
	v2 := filepath.Dir(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 71
	goto L_0047
L_0047:
	return
	// line 69
	return
	// line 66
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.isPathWithinRoot
// Source: updater/apply_archive.go:74 (VA: 0x140a51400, Size: 224 bytes)
func isPathWithinRoot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 74
	// line 75
	v1 := filepath.Rel(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 76
	if arg2 != nil {
		goto L_0087
	}
	// line 79
	// line 80
	return
	// line 82
	// line 17
	goto L_006d
L_006d:
	// line 502
	// line 82
	if 0 == nil {
		goto L_0079
	}
	// line 83
	return
L_0079:
	// line 153
	v2 := filepath.IsAbs(arg3, arg4, arg5)
	_ = v2
	// line 85
	return
L_0087:
	// line 77
	return
	// line 74
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyNoSymlinkAncestorsWithFS
// Source: updater/apply_archive.go:95 (VA: 0x140a514e0, Size: 1824 bytes)
func verifyNoSymlinkAncestorsWithFS(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 95
	// line 97
	// line 95
	// line 96
	// line 97
	// line 96
	// line 98
	// line 97
	// line 98
	// line 26
	v1 := fmt.errorf("%w: inspect root %s: %v", 23, 3, arg5)
	_ = v1
	if v1 != nil {
		goto L_016f
	}
	// line 31
	// line 65
	// line 98
L_016f:
	return
	// line 96
	// line 100
	if v1 >= nil {
		goto L_0198
	}
	goto L_01ab
L_0198:
L_01ab:
	if 16 == nil {
		goto L_0281
	}
	// line 101
	// line 26
	v2 := fmt.errorf("%w: extraction root %s is not a real directory", 46, 2, arg5)
	_ = v2
	if v2 != nil {
		goto L_0278
	}
	// line 31
	// line 65
	// line 101
L_0278:
	return
L_0281:
	// line 104
	v3 := tarPathAncestors(arg2, arg3, 1, 2, arg5)
	_ = v3
	goto L_02ac
L_02ac:
	// line 103
	// line 188
	v4 := filepath.replaceStringByte(47, 92, 2, arg5)
	_ = v4
	// line 105
	// line 131
	v5 := filepath.join(v4, 2, 92, arg5)
	_ = v5
	// line 106
	// line 107
	if 2 != nil {
		goto L_0576
	}
	// line 106
	// line 113
	if 2 < nil {
		goto L_0481
	}
	// line 116
	// line 117
	// line 26
	v6 := fmt.errorf("%w: non-directory ancestor %q rejected for %q", 45, 3, arg5)
	_ = v6
	if v6 != nil {
		goto L_0478
	}
	// line 31
	// line 65
	// line 117
L_0478:
	return
L_0481:
	// line 114
	// line 26
	v7 := fmt.errorf("%w: symlink ancestor %q rejected for %q", 39, 3, arg5)
	_ = v7
	if v7 != nil {
		goto L_056d
	}
	// line 31
	// line 65
	// line 114
L_056d:
	return
L_0576:
	// line 106
	// line 108
	v8 := errors.Is(1, 3, arg5)
	_ = v8
	if v8 != nil {
		goto L_068f
	}
	// line 111
	// line 107
	// line 111
	if 1 == nil {
		goto L_0619
	}
L_0619:
	// line 26
	v9 := fmt.errorf("%w: inspect ancestor %s: %v", 27, 3, arg5)
	_ = v9
	if v9 != nil {
		goto L_0686
	}
	// line 31
	// line 65
	// line 111
L_0686:
	return
L_068f:
	// line 120
	return
	// line 95
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.validateExtractedExecutable
// Source: updater/apply_archive.go:126 (VA: 0x140a51c00, Size: 672 bytes)
func validateExtractedExecutable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 126
	// line 127
	// line 126
	// line 93
	// line 180
	v1 := filepath.replaceStringByte(arg2, arg3, 92, 47, arg4, arg5)
	_ = v1
	// line 127
	v2 := verifyNoSymlinkAncestorsWithFS(arg0, arg1, v1, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_022e
	}
	// line 130
	// line 131
	v3 := filepath.join(v2, 2, arg4, arg5)
	_ = v3
	// line 132
	if 2 != nil {
		goto L_016c
	}
	// line 131
	// line 132
	// line 250
	// line 132
L_016c:
	// line 133
	// line 26
	v4 := fmt.errorf("%w: executable missing, non-regular, or empty at %s", 51, 2, arg5)
	_ = v4
	if v4 != nil {
		goto L_0218
	}
	// line 31
	// line 65
	// line 133
L_0218:
	return
	// line 135
	return
L_022e:
	// line 128
	return
	// line 126
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyExtractedSymlinksWithFS
// Source: updater/apply_archive.go:145 (VA: 0x140a51ea0, Size: 416 bytes)
func verifyExtractedSymlinksWithFS(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 145
	// line 147
	// line 145
	// line 147
	// line 151
	// line 147
	goto L_0062
	if arg1 != nil {
		goto L_0062
	}
	// line 151
L_0062:
	return
	// line 145
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyExtractedSymlinksWithFS.func1
// Source: updater/apply_archive.go:151 (VA: 0x140a6a120, Size: 5184 bytes)
func _verifyExtractedSymlinksWithFS_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 151
	// line 152
	if arg4 == nil {
		goto L_014a
	}
	// line 153
	// line 152
	// line 153
	if arg4 == nil {
		goto L_00c5
	}
	goto L_00c8
L_00c5:
L_00c8:
	// line 26
	v1 := fmt.errorf("%w: walk extracted tree %s: %v", 30, arg4, 3, arg5)
	_ = v1
	if v1 != nil {
		goto L_0141
	}
	// line 31
	// line 65
	// line 153
L_0141:
	return
L_014a:
	// line 151
	// line 152
	// line 151
	// line 152
	// line 151
	// line 155
	if 16 != nil {
		goto L_01c0
	}
	if 16 != nil {
		goto L_04ce
	}
	// line 158
L_01c0:
	// line 159
	// line 158
	// line 160
	// line 159
	// line 160
	// line 26
	v2 := fmt.errorf("%w: lstat extracted entry %s: %v", 32, 3)
	_ = v2
	if v2 != nil {
		goto L_02cd
	}
	// line 31
	// line 65
	// line 160
L_02cd:
	return
	// line 162
	if v2 >= nil {
		goto L_04c1
	}
	// line 166
	v3 := filepath.Rel(16, 3)
	_ = v3
	// line 167
	if 16 != nil {
		goto L_0322
	}
L_0322:
	goto L_0349
	// line 502
	// line 17
	goto L_0349
L_0349:
	// line 167
	if 0 != nil {
		goto L_03f7
	}
	// line 166
	// line 171
	// line 93
	// line 180
	v4 := filepath.replaceStringByte(v3, 92, 47)
	_ = v4
	// line 171
	// line 342
	v5 := strings.genSplit(v4, "/", 1, -1)
	_ = v5
	// line 172
	goto L_03e6
	// line 342
	// line 172
	// line 175
	// line 173
	// line 175
L_03e6:
	goto L_04e4
L_03f7:
	// line 168
	// line 26
	v6 := fmt.errorf("%w: extracted symlink outside root: %s", 38, 2)
	_ = v6
	if v6 != nil {
		goto L_04b8
	}
	// line 31
	// line 65
	// line 168
L_04b8:
	return
L_04c1:
	// line 163
	return
L_04ce:
	// line 156
	return
L_04db:
	// line 175
L_04e4:
	// line 176
	// line 177
	// line 178
	// line 176
	// line 178
	// line 181
	// line 182
	if 0 == nil {
		goto L_0b10
	}
	// line 185
	// line 186
	goto L_04db
	// line 176
	// line 177
	// line 175
	// line 189
	if 0 != nil {
		goto L_05a2
	}
	goto L_05d3
L_05a2:
L_05d3:
	if 0 < nil {
		goto L_0625
	}
	// line 190
	// line 189
	goto L_067c
L_0625:
	// line 175
	// line 189
	if 0 != nil {
		goto L_0658
	}
	if 0 != nil {
		goto L_0658
	}
	goto L_067c
L_0658:
	// line 190
L_067c:
	// line 189
	goto L_06bd
L_06bd:
	// line 190
	// line 189
	// line 190
	v7 := strings.Join(2, "/", 1)
	_ = v7
	// line 103
	// line 188
	v8 := filepath.replaceStringByte(v7, 47, 92, 1)
	_ = v8
	// line 190
	// line 131
	v9 := filepath.join(v8, 2, 92, 1)
	_ = v9
	// line 191
	// line 192
	if 2 == nil {
		goto L_07e5
	}
	// line 191
	// line 193
	v10 := errors.Is(2, 92)
	_ = v10
	if v10 == nil {
		goto L_0bd5
	}
	// line 176
	// line 195
	goto L_04db
L_07e5:
	// line 200
	if v10 < nil {
		goto L_0837
	}
	// line 176
	// line 226
	goto L_04db
L_0837:
	// line 201
	// line 202
	if 0 > 40 {
		goto L_0faa
	}
	// line 201
	// line 205
	// line 206
	// line 205
	// line 209
	v11 := strings.TrimSpace(v9, 2)
	_ = v11
	goto L_08b9
	// line 73
	v12 := strings.IndexRune(v9, 2)
	_ = v12
L_08b9:
	// line 209
	if 1 == nil {
		goto L_08d4
	}
	// line 17
	// line 209
	goto L_0900
L_08d4:
	// line 502
	// line 17
	goto L_0900
L_0900:
	// line 210
	if 0 == nil {
		goto L_090b
	}
	goto L_0940
L_090b:
	// line 17
	goto L_091a
L_091a:
	// line 502
	// line 210
	if 0 == nil {
		goto L_0925
	}
	goto L_0940
L_0925:
	// line 211
	// line 153
	v13 := filepath.IsAbs(v9, 1, 2)
	_ = v13
	// line 1179
	// line 210
	// line 1179
L_0940:
	// line 210
	if v13 != nil {
		goto L_0dc1
	}
	// line 214
	// line 1179
	v14 := strings.Replace(v9, "\\", 1, 2)
	_ = v14
	// line 215
	// line 218
	// line 342
	v15 := strings.genSplit(v14, "/", 1, -1)
	_ = v15
	// line 219
	// line 220
	// line 342
	// line 220
	goto L_09f9
L_09f9:
	// line 221
	if "/" < nil {
		goto L_0a5d
	}
	goto L_0a81
L_0a5d:
L_0a81:
	// line 176
	// line 223
	goto L_04db
L_0b10:
	// line 183
	// line 26
	v16 := fmt.errorf("%w: extracted symlink %q escapes extraction root", 48, 2)
	_ = v16
	if v16 != nil {
		goto L_0bcc
	}
	// line 31
	// line 65
	// line 183
L_0bcc:
	return
L_0bd5:
	// line 197
	// line 192
	// line 197
	if 2 == nil {
		goto L_0c4a
	}
L_0c4a:
	// line 26
	v17 := fmt.errorf("%w: inspect symlink resolution step %s: %v", 42, 3)
	_ = v17
	if v17 != nil {
		goto L_0cc1
	}
	// line 31
	// line 65
	// line 197
L_0cc1:
	return
	// line 216
	// line 26
	v18 := fmt.errorf("%w: drive-qualified symlink target %q at %q", 43, 3)
	_ = v18
	if v18 != nil {
		goto L_0db8
	}
	// line 31
	// line 65
	// line 216
L_0db8:
	return
L_0dc1:
	// line 212
	// line 26
	v19 := fmt.errorf("%w: unsafe symlink target %q at %q", 34, 3)
	_ = v19
	if v19 != nil {
		goto L_0ea1
	}
	// line 31
	// line 65
	// line 212
L_0ea1:
	return
	// line 205
	// line 207
	// line 206
	// line 207
	if 1 == nil {
		goto L_0f31
	}
L_0f31:
	// line 26
	v20 := fmt.errorf("%w: readlink %s: %v", 19, 3)
	_ = v20
	if v20 != nil {
		goto L_0fa1
	}
	// line 31
	// line 65
	// line 207
L_0fa1:
	return
L_0faa:
	// line 203
	// line 26
	v21 := fmt.errorf("%w: symlink loop or excessive chain at %q", 41, 2)
	_ = v21
	if v21 != nil {
		goto L_1066
	}
	// line 31
	// line 65
	// line 203
L_1066:
	return
	// line 230
	if 0 != nil {
		goto L_1086
	}
	// line 233
	// line 230
	goto L_10f9
L_1086:
	// line 231
	v22 := strings.Join(2, "/", 1)
	_ = v22
	// line 103
	// line 188
	v23 := filepath.replaceStringByte(v22, 47, 92, 1)
	_ = v23
	// line 231
	// line 131
	v24 := filepath.join(v23, 2, 92, 1)
	_ = v24
L_10f9:
	// line 233
	v25 := isPathWithinRoot(v24, 1)
	_ = v25
	if v25 != nil {
		goto L_11f2
	}
	// line 234
	// line 26
	v26 := fmt.errorf("%w: resolved symlink %q escapes extraction root", 47, 2)
	_ = v26
	if v26 != nil {
		goto L_11e9
	}
	// line 31
	// line 65
	// line 234
L_11e9:
	return
L_11f2:
	// line 236
	// line 237
	// line 238
	goto L_12ac
	v27 := isPathWithinRoot(3, 16, 2)
	_ = v27
	// line 239
	// line 238
	// line 239
L_12ac:
	// line 238
	if v27 == nil {
		goto L_13d8
	}
	// line 239
	// line 238
	// line 239
	// line 26
	v28 := fmt.errorf("%w: EvalSymlinks verification failed for %q -> %q: %v", 53, 4)
	_ = v28
	if v28 != nil {
		goto L_13cf
	}
	// line 31
	// line 65
	// line 239
L_13cf:
	return
L_13d8:
	// line 242
	return
	// line 151
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.extractTarGzSafeWithFS
// Source: updater/apply_archive.go:250 (VA: 0x140a52040, Size: 8960 bytes)
func extractTarGzSafeWithFS(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 250
	// line 252
	// line 250
	// line 251
	// line 390
	v1 := os.OpenFile(arg0, arg1, arg4, arg5)
	_ = v1
	// line 252
	// line 390
	// line 253
	// line 252
	// line 253
	goto L_00e6
L_00e6:
	// line 26
	v2 := fmt.errorf("open archive %s: %w", 19, 2, arg5)
	_ = v2
	if v2 != nil {
		goto L_0158
	}
	// line 31
	// line 65
	// line 253
L_0158:
	// line 386
	// line 253
	// line 386
	return
	// line 390
	// line 255
	// line 93
	v3 := new(struct{})
	_ = v3
	// line 94
	v4 := v3.Reset(16, 2, arg5)
	_ = v4
	if v4 == nil {
		goto L_01f6
	}
	// line 257
	goto L_0202
L_01f6:
L_0202:
	// line 258
	if 0 == nil {
		goto L_02df
	}
	// line 259
	// line 258
	// line 259
	goto L_0234
	// line 258
L_0234:
	// line 259
	if 0 == nil {
		goto L_0251
	}
L_0251:
	// line 26
	v5 := fmt.errorf("%w: open gzip: %v", 17, v3, 2)
	_ = v5
	if v5 != nil {
		goto L_02b1
	}
	// line 31
	// line 65
	// line 259
L_02b1:
	// line 386
	// line 259
	// line 386
	return
L_02df:
	// line 257
	// line 261
	// line 263
	v6 := os.MkdirAll(arg2, arg3, 493, 2)
	_ = v6
	if v6 == nil {
		goto L_043f
	}
	// line 264
	// line 263
	// line 264
	if v6 == nil {
		goto L_039e
	}
	goto L_03a1
L_039e:
L_03a1:
	// line 26
	v7 := fmt.errorf("create extract dir %s: %w", 25, v6, 2)
	_ = v7
	if v7 != nil {
		goto L_0411
	}
	// line 31
	// line 65
	// line 264
L_0411:
	// line 386
	// line 264
	// line 386
	return
L_043f:
	// line 266
	v8 := cleanAbsPath(arg2, arg3, 1, 2)
	_ = v8
	// line 267
	goto L_04c0
	goto L_04c0
L_04c0:
	// line 268
	// line 26
	v9 := fmt.errorf("%w: extraction root %s is not a real directory", 46, 2)
	_ = v9
	if v9 != nil {
		goto L_0584
	}
	// line 31
	// line 65
	// line 268
L_0584:
	// line 386
	// line 268
	// line 386
	return
	// line 270
	// line 40
	goto L_05f6
L_05f6:
	v10 := new(struct{})
	_ = v10
	goto L_065c
L_065c:
	// line 272
	goto L_069f
	// line 386
	// line 255
	// line 386
	return
L_0697:
	// line 273
L_069f:
	v11 := v10.Next(16, 1, 2)
	_ = v11
	// line 274
	v12 := errors.Is(1, 2)
	_ = v12
	if v12 != nil {
		goto L_21ef
	}
	// line 277
	// line 281
	// line 285
	// line 281
	// line 282
	// line 285
	// line 282
	goto L_1ff4
	goto L_1ff4
	// line 285
	// line 281
	// line 285
	// line 290
	v13 := sanitizeTarEntryPath(v11, 2)
	_ = v13
	// line 291
	if v11 != nil {
		goto L_1fc6
	}
	// line 294
	// line 295
	goto L_0c6e
	// line 290
	// line 103
	// line 188
	v14 := filepath.replaceStringByte(v13, 47, 92, 2)
	_ = v14
	// line 301
	// line 131
	v15 := filepath.join(v14, 2, 92)
	_ = v15
	// line 302
	v16 := isPathWithinRoot(v8, v15, 2)
	_ = v16
	if v16 == nil {
		goto L_1ed4
	}
	// line 306
	v17 := verifyNoSymlinkAncestorsWithFS(v8, v13, arg4, arg5)
	_ = v17
	if v17 != nil {
		goto L_1ea6
	}
	// line 310
	// line 327
	// line 310
	// line 327
	// line 328
	// line 331
	// line 336
	v18 := errors.Is()
	_ = v18
	if v18 == nil {
		goto L_1226
	}
	// line 471
	v19 := filepath.Dir(v15)
	_ = v19
	// line 339
	v20 := os.MkdirAll(v19, 493)
	_ = v20
	if v20 != nil {
		goto L_1126
	}
	// line 342
	// line 343
	// line 346
	v21 := os.OpenFile(v15, 193)
	_ = v21
	// line 347
	// line 343
	// line 346
	// line 350
	// line 461
	goto L_09bf
L_09bf:
	// line 351
	// line 388
	v22 := io.copyBuffer(24, v21, 1)
	_ = v22
	// line 21
	if v21 != nil {
		goto L_0a1f
	}
	// line 352
	goto L_0a47
L_0a1f:
	// line 388
	// line 24
	var recv23 any
	v23 := recv23.close(1, 24)
	_ = v23
	// line 354
	// line 352
	// line 359
	// line 353
L_0a47:
	// line 356
	if v23 != nil {
		goto L_0e3e
	}
	// line 359
	if v22 > 536870912 {
		goto L_0d50
	}
	// line 644
	v24 := os.chmod(v15, 24)
	_ = v24
	// line 362
	goto L_0697
	// line 363
	if 0 == 50 {
		goto L_0b8e
	}
	// line 311
	if 0 != 53 {
		goto L_0697
	}
	// line 312
	// line 313
	goto L_0b00
L_0b00:
	goto L_1672
	// line 312
	// line 317
	v25 := errors.Is(24)
	_ = v25
	if v25 == nil {
		goto L_185e
	}
	// line 320
	// line 321
	// line 324
	v26 := os.MkdirAll(v15)
	_ = v26
	// line 321
	if v26 == nil {
		goto L_0697
	}
	goto L_175e
L_0b8e:
	// line 364
	v27 := isSafeTarLinkTarget(v13)
	_ = v27
	if v27 == nil {
		goto L_1d7e
	}
	// line 367
	// line 369
	v28 := errors.Is()
	_ = v28
	if v28 == nil {
		goto L_1b74
	}
	// line 471
	v29 := filepath.Dir(v15)
	_ = v29
	// line 372
	v30 := os.MkdirAll(v29, 493)
	_ = v30
	if v30 != nil {
		goto L_1a76
	}
	// line 375
	goto L_1978
L_0c6e:
	// line 296
	// line 26
	v31 := fmt.errorf("%w: non-directory root entry %q rejected", 40, 2, v11)
	_ = v31
	if v31 != nil {
		goto L_0d22
	}
	// line 31
	// line 65
	// line 296
L_0d22:
	// line 386
	// line 296
	// line 386
	return
L_0d50:
	// line 360
	// line 26
	v32 := fmt.errorf("%w: tar entry %q exceeded max extracted bytes", 45, 2, v11)
	_ = v32
	if v32 != nil {
		goto L_0e0c
	}
	// line 31
	// line 65
	// line 360
L_0e0c:
	// line 386
	// line 360
	// line 386
	return
L_0e3e:
	// line 352
	// line 357
	// line 356
	// line 357
	goto L_0e98
L_0e98:
	// line 26
	v33 := fmt.errorf("close extracted file %s: %w", 27, 2, v11)
	_ = v33
	if v33 != nil {
		goto L_0f08
	}
	// line 31
	// line 65
	// line 357
L_0f08:
	// line 386
	// line 357
	// line 386
	return
	// line 354
	// line 353
	// line 354
	goto L_0f86
L_0f86:
	// line 26
	v34 := fmt.errorf("write extracted file %s: %w", 27, 2, v11)
	_ = v34
	if v34 != nil {
		goto L_0ff8
	}
	// line 31
	// line 65
	// line 354
L_0ff8:
	// line 386
	// line 354
	// line 386
	return
	// line 346
	// line 348
	// line 347
	// line 348
	if 16 == nil {
		goto L_1083
	}
	goto L_1086
L_1083:
L_1086:
	// line 26
	v35 := fmt.errorf("create extracted file %s: %w", 28, 16, 2, v11)
	_ = v35
	if v35 != nil {
		goto L_10f8
	}
	// line 31
	// line 65
	// line 348
L_10f8:
	// line 386
	// line 348
	// line 386
	return
L_1126:
	// line 339
	// line 340
	// line 339
	// line 340
	if 16 == nil {
		goto L_1183
	}
	goto L_1186
L_1183:
L_1186:
	// line 26
	v36 := fmt.errorf("mkdir parent for %s: %w", 23, 16, 2, v11)
	_ = v36
	if v36 != nil {
		goto L_11f8
	}
	// line 31
	// line 65
	// line 340
L_11f8:
	// line 386
	// line 340
	// line 386
	return
L_1226:
	// line 337
	// line 331
	// line 337
	// line 26
	v37 := fmt.errorf("%w: inspect file target %s: %v", 30, 3, v11)
	_ = v37
	if v37 != nil {
		goto L_130a
	}
	// line 31
	// line 65
	// line 337
L_130a:
	// line 386
	// line 337
	// line 386
	return
	// line 331
	// line 332
	if v37 >= nil {
		goto L_135e
	}
	goto L_1380
L_135e:
L_1380:
	// line 333
	// line 26
	v38 := fmt.errorf("%w: regular file entry %q conflicts with existing symlink or non-regular entry", 78, 2, v11)
	_ = v38
	if v38 != nil {
		goto L_1444
	}
	// line 31
	// line 65
	// line 333
L_1444:
	// line 386
	// line 333
	// line 386
	return
	// line 335
	// line 26
	v39 := fmt.errorf("%w: duplicate regular file entry %q rejected", 44, 2, v11)
	_ = v39
	if v39 != nil {
		goto L_152e
	}
	// line 31
	// line 65
	// line 335
L_152e:
	// line 386
	// line 335
	// line 386
	return
	// line 329
	// line 26
	v40 := fmt.errorf("%w: tar entry %q exceeds size limit (%d bytes)", 46, 3, v11)
	_ = v40
	if v40 != nil {
		goto L_1644
	}
	// line 31
	// line 65
	// line 329
L_1644:
	// line 386
	// line 329
	// line 386
	return
L_1672:
	// line 314
	// line 26
	v41 := fmt.errorf("%w: directory entry %q conflicts with existing symlink or non-directory", 71, 2, v11)
	_ = v41
	if v41 != nil {
		goto L_172e
	}
	// line 31
	// line 65
	// line 314
L_172e:
	// line 386
	// line 314
	// line 386
	return
L_175e:
	// line 324
	// line 325
	// line 324
	// line 325
	if 16 == nil {
		goto L_17bb
	}
	goto L_17be
L_17bb:
L_17be:
	// line 26
	v42 := fmt.errorf("extract dir %s: %w", 18, 16, 2, v11)
	_ = v42
	if v42 != nil {
		goto L_182e
	}
	// line 31
	// line 65
	// line 325
L_182e:
	// line 386
	// line 325
	// line 386
	return
L_185e:
	// line 318
	// line 312
	// line 318
	// line 26
	v43 := fmt.errorf("%w: inspect dir target %s: %v", 29, 3, v11)
	_ = v43
	if v43 != nil {
		goto L_194a
	}
	// line 31
	// line 65
	// line 318
L_194a:
	// line 386
	// line 318
	// line 386
	return
L_1978:
	// line 375
	// line 376
	// line 375
	// line 376
	if 16 == nil {
		goto L_19d5
	}
	goto L_19d8
L_19d5:
L_19d8:
	// line 26
	v44 := fmt.errorf("create symlink %s: %w", 21, 16, 2, v11)
	_ = v44
	if v44 != nil {
		goto L_1a48
	}
	// line 31
	// line 65
	// line 376
L_1a48:
	// line 386
	// line 376
	// line 386
	return
L_1a76:
	// line 372
	// line 373
	// line 372
	// line 373
	if 16 == nil {
		goto L_1ad3
	}
	goto L_1ad6
L_1ad3:
L_1ad6:
	// line 26
	v45 := fmt.errorf("mkdir parent for symlink %s: %w", 31, 16, 2, v11)
	_ = v45
	if v45 != nil {
		goto L_1b46
	}
	// line 31
	// line 65
	// line 373
L_1b46:
	// line 386
	// line 373
	// line 386
	return
L_1b74:
	// line 370
	// line 367
	// line 370
	// line 26
	v46 := fmt.errorf("%w: inspect symlink target %s: %v", 33, 3, v11)
	_ = v46
	if v46 != nil {
		goto L_1c61
	}
	// line 31
	// line 65
	// line 370
L_1c61:
	// line 386
	// line 370
	// line 386
	return
	// line 368
	// line 26
	v47 := fmt.errorf("%w: symlink entry %q cannot overwrite existing path", 51, 2, v11)
	_ = v47
	if v47 != nil {
		goto L_1d4b
	}
	// line 31
	// line 65
	// line 368
L_1d4b:
	// line 386
	// line 368
	// line 386
	return
L_1d7e:
	// line 365
	// line 26
	v48 := fmt.errorf("%w: unsafe symlink %q -> %q", 27, 3, v11)
	_ = v48
	if v48 != nil {
		goto L_1e78
	}
	// line 31
	// line 65
	// line 365
L_1e78:
	// line 386
	// line 365
	// line 386
	return
L_1ea6:
	// line 307
	// line 386
	// line 307
	// line 386
	return
L_1ed4:
	// line 303
	// line 26
	v49 := fmt.errorf("%w: archive entry escapes extraction root: %q", 45, 2, v11)
	_ = v49
	if v49 != nil {
		goto L_1f98
	}
	// line 31
	// line 65
	// line 303
L_1f98:
	// line 386
	// line 303
	// line 386
	return
L_1fc6:
	// line 292
	// line 386
	// line 292
	// line 386
	return
L_1ff4:
	// line 287
	// line 26
	v50 := fmt.errorf("%w: unsupported tar entry type %d for %q", 40, 3, v11)
	_ = v50
	if v50 != nil {
		goto L_20d8
	}
	// line 31
	// line 65
	// line 287
L_20d8:
	// line 386
	// line 287
	// line 386
	return
	// line 278
	// line 277
	// line 278
	goto L_2131
	// line 277
L_2131:
	// line 278
	goto L_2153
L_2153:
	// line 26
	v51 := fmt.errorf("%w: read tar entry: %v", 22, 1, 2)
	_ = v51
	if v51 != nil {
		goto L_21c1
	}
	// line 31
	// line 65
	// line 278
L_21c1:
	// line 386
	// line 278
	// line 386
	return
L_21ef:
	// line 381
	v52 := verifyExtractedSymlinksWithFS(v8, arg4, arg5, arg6, arg7)
	_ = v52
	if v52 == nil {
		goto L_225f
	}
	// line 382
	// line 386
	// line 382
	// line 386
	return
L_225f:
	// line 385
	// line 386
	// line 385
	// line 386
	return
	// line 250
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.extractTarGzSafeWithFS.deferwrap1
// Source: updater/apply_archive.go:255 (VA: 0x140a6b5a0, Size: 64 bytes)
func _extractTarGzSafeWithFS_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 255
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 255
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.extractTarGzSafeWithFS.deferwrap2
// Source: updater/apply_archive.go:261 (VA: 0x140a6b560, Size: 64 bytes)
func _extractTarGzSafeWithFS_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 261
	// line 290
	// line 261
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.copyTree.func1
// Source: updater/apply_archive.go:389 (VA: 0x140a6b5e0, Size: 1312 bytes)
func _copyTree_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 389
	// line 390
	if arg4 != nil {
		goto L_048a
	}
	// line 389
	// line 390
	// line 393
	v1 := filepath.Rel(arg0, arg1, arg4, arg5)
	_ = v1
	// line 394
	if arg0 != nil {
		goto L_0471
	}
	// line 397
	v2 := filepath.Join(v1, 2, arg1, arg4, arg5)
	_ = v2
	// line 398
	v3 := os.Lstat(arg0, arg1, 2, arg4, arg5)
	_ = v3
	// line 399
	if 2 != nil {
		goto L_0458
	}
	// line 398
	// line 403
	if 2 >= nil {
		goto L_01db
	}
	// line 404
	v4 := os.Readlink(arg0, arg1, arg4, arg5)
	_ = v4
	// line 405
	// line 404
	// line 408
	v5 := filepath.Dir(v2, arg1, arg4, arg5)
	_ = v5
	v6 := os.MkdirAll(v5, 493, arg1, arg4, arg5)
	_ = v6
	if v6 == nil {
		goto L_0187
	}
	// line 409
	return
L_0187:
	// line 411
	v7 := os.Remove(v2, 493, arg1, arg4, arg5)
	_ = v7
	// line 412
	v8 := os.Symlink(v4, v2, arg4, arg5)
	_ = v8
	return
	// line 406
	return
L_01db:
	// line 415
	// line 423
	v9 := filepath.Dir(v2, arg4, arg5)
	_ = v9
	v10 := os.MkdirAll(v9, 493, arg4, arg5)
	_ = v10
	if v10 != nil {
		goto L_03fa
	}
	// line 426
	v11 := os.Open(arg0, arg1, 493, arg4, arg5)
	_ = v11
	// line 427
	// line 426
	// line 430
	// line 432
	v12 := arg4.Perm(arg5)
	_ = v12
	// line 433
	// line 436
	v13 := os.OpenFile(v2, 577, v12, arg4, arg5)
	_ = v13
	// line 437
	// line 433
	// line 436
	// line 440
	v14 := io.Copy(v13, 577, v11, arg4, arg5)
	_ = v14
	// line 444
	v15 := v13.Close(577, v11, arg4, arg5)
	_ = v15
	if v15 == nil {
		goto L_031c
	}
	// line 445
	return
L_031c:
	// line 447
	v16 := os.Chmod(v2, v12, v11, arg4, arg5)
	_ = v16
	return
	// line 440
	// line 441
	v17 := v13.Close(v12, v11, arg5)
	_ = v17
	// line 442
	return
	// line 438
	return
	// line 428
	return
L_03fa:
	// line 424
	return
	// line 416
	v18 := v11.Perm(arg5)
	_ = v18
	// line 417
	// line 420
	v19 := os.MkdirAll(v2, v18, v11, arg5)
	_ = v19
	// line 417
	return
L_0458:
	// line 400
	return
L_0471:
	// line 395
	return
L_048a:
	// line 391
	return
	return
	// line 389
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.copyTree.func1.deferwrap1
// Source: updater/apply_archive.go:430 (VA: 0x140a6bb00, Size: 64 bytes)
func _copyTree_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 430
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.moveTreeAcrossFilesystems
// Source: updater/apply_archive.go:451 (VA: 0x140a54340, Size: 288 bytes)
func moveTreeAcrossFilesystems(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 451
	// line 452
	// line 438
	v1 := os.rename(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 452
	if v1 == nil {
		goto L_00c4
	}
	// line 389
	v2 := filepath.WalkDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 455
	if v2 == nil {
		goto L_00aa
	}
	// line 389
	// line 456
	// line 74
	v3 := os.removeAll(arg2, arg3, arg4, arg5)
	_ = v3
	// line 457
	return
L_00aa:
	// line 459
	// line 74
	v4 := os.removeAll(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v4
	// line 460
	return
L_00c4:
	// line 453
	return
	// line 451
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.preserveUserDataIntoNewRoot
// Source: updater/apply_archive.go:463 (VA: 0x140a54460, Size: 2720 bytes)
func preserveUserDataIntoNewRoot(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 463
	// line 468
	if arg1 != 11 {
		goto L_02e5
	}
	// line 470
	// line 131
	v1 := filepath.join(arg0, 3, arg3, arg4, arg5)
	_ = v1
	// line 471
	// line 131
	v2 := filepath.join(v1, 3, arg3, arg4, arg5)
	_ = v2
	// line 472
	// line 131
	v3 := filepath.join(v2, 2, arg3, arg4, arg5)
	_ = v3
	// line 473
	// line 131
	v4 := filepath.join(v3, 2, arg3, arg4, arg5)
	_ = v4
	// line 469
	// line 492
	// line 478
	// line 492
	// line 493
	// line 478
	// line 493
	// line 501
	// line 469
	goto L_03c0
L_02e5:
	// line 466
	if arg1 != 13 {
		goto L_034f
	}
	// line 467
	goto L_03c0
L_034f:
	// line 477
	goto L_03c0
L_0362:
	// line 492
	// line 478
	// line 492
	// line 493
	// line 478
	// line 493
	// line 501
L_03c0:
	// line 477
	// line 478
	// line 131
	v5 := filepath.join(arg0, 2, arg3, arg5)
	_ = v5
	// line 479
	v6 := os.Stat(v5, 2, arg3, arg5)
	_ = v6
	// line 480
	if 2 == nil {
		goto L_043c
	}
	goto L_0448
L_043c:
L_0448:
	// line 483
	// line 131
	v7 := filepath.join(2, arg3, arg5)
	_ = v7
	// line 484
	v8 := os.Lstat(v7, 2, arg3, arg5)
	_ = v8
	if 2 == nil {
		goto L_0362
	}
	// line 389
	v9 := filepath.WalkDir(v5, 2, arg3, arg5)
	_ = v9
	// line 487
	if v9 == nil {
		goto L_0362
	}
	// line 389
	// line 488
	// line 487
	// line 488
	if v9 == nil {
		goto L_0582
	}
	goto L_0585
L_0582:
L_0585:
	// line 26
	v10 := fmt.errorf("preserve user data %s: %w", 25, v9, 2, arg5)
	_ = v10
	if v10 != nil {
		goto L_05f8
	}
	// line 31
	// line 65
	// line 488
L_05f8:
	return
	// line 492
	if 16 != 13 {
		goto L_0a19
	}
	// line 493
	// line 131
	v11 := filepath.join(16, 2, arg5)
	_ = v11
	// line 494
	v12 := os.Lstat(v11, 2, arg5)
	_ = v12
	// line 91
	v13 := os.underlyingErrorIs(2, arg5)
	_ = v13
	// line 494
	if v13 == nil {
		goto L_0a19
	}
	// line 495
	// line 131
	v14 := filepath.join(v13, 2, arg5)
	_ = v14
	// line 496
	v15 := os.ReadFile(v14, 2, arg5)
	_ = v15
	// line 501
	v16 := strings.TrimSpace(arg6, arg7, 2, arg5)
	_ = v16
	// line 505
	v17 := time.Now(v16, 2, arg5)
	_ = v17
	// line 1369
	// line 221
	// line 502
	// line 505
	// line 227
	// line 502
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 505
	v18 := v17.Format("2006-01-02T15:04:05Z07:00", 25)
	_ = v18
	v19 := fmt.Sprintf("version=%s\nupdated_at=%s\n", 25, 2, v17)
	_ = v19
	// line 506
	v20 := os.WriteFile(v11, v19, 384)
	_ = v20
	if v20 == nil {
		goto L_0a19
	}
	// line 507
	if v20 == nil {
		goto L_08e8
	}
L_08e8:
	// line 26
	v21 := fmt.errorf("write %s: %w", 12, 2, 384)
	_ = v21
	if v21 != nil {
		goto L_0948
	}
	// line 31
	// line 65
	// line 507
L_0948:
	return
	// line 497
	v22 := os.WriteFile(v11, 16, 1, 384)
	_ = v22
	if v22 == nil {
		goto L_0a19
	}
	// line 498
	if v22 == nil {
		goto L_09b0
	}
L_09b0:
	// line 26
	v23 := fmt.errorf("preserve %s: %w", 15, 16, 2, 384)
	_ = v23
	if v23 != nil {
		goto L_0a10
	}
	// line 31
	// line 65
	// line 498
L_0a10:
	return
L_0a19:
	// line 513
	return
	// line 463
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ApplyStagedArchive
// Source: updater/apply_archive.go:521 (VA: 0x140a54f00, Size: 6784 bytes)
func ApplyStagedArchive(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 521
	// line 522
	// line 523
	// line 669
	// line 523
	// line 669
	return
	// line 30
	// line 525
	// line 529
	v1 := cleanAbsPath(8241973764035602796, 7521981565176602989, arg5)
	_ = v1
	// line 530
	// line 531
	// line 26
	v2 := fmt.errorf("%w: staged archive path is empty", 32, 8241973764035602796, 1)
	_ = v2
	if v2 != nil {
		goto L_01b1
	}
	// line 31
	// line 65
	// line 531
L_01b1:
	// line 669
	// line 531
	// line 669
	return
	// line 529
	// line 533
	v3 := os.Stat(16, 1)
	_ = v3
	// line 534
	if 16 == nil {
		goto L_0219
	}
	goto L_0260
L_0219:
	// line 533
	// line 534
	goto L_0260
L_0260:
	// line 535
	// line 26
	v4 := fmt.errorf("%w: staged archive unavailable at %s", 36, 2)
	_ = v4
	if v4 != nil {
		goto L_0324
	}
	// line 31
	// line 65
	// line 535
L_0324:
	// line 669
	// line 535
	// line 669
	return
	// line 538
	v5 := cleanAbsPath(16, 2)
	_ = v5
	// line 539
	goto L_03c0
	v6 := isFilesystemRoot(v5, 1, 16, 2)
	_ = v6
	// line 547
	// line 539
	// line 547
L_03c0:
	// line 539
	if v6 == nil {
		goto L_04ce
	}
	// line 540
	// line 26
	v7 := fmt.errorf("%w: invalid install root %q", 27, 2)
	_ = v7
	if v7 != nil {
		goto L_0484
	}
	// line 31
	// line 65
	// line 540
L_0484:
	// line 669
	// line 540
	// line 669
	return
L_04ce:
	// line 543
	v8 := strings.TrimSpace(16, 2)
	_ = v8
	// line 544
	// line 545
	v9 := os.Executable(v8, 16, 2)
	_ = v9
	// line 547
	v10 := isPathTranslocated(v9, 16, 2)
	_ = v10
	if v10 == nil {
		goto L_04ff
	}
	goto L_0514
L_04ff:
	v11 := isPathTranslocated(v5, 16, 2)
	_ = v11
L_0514:
	if v11 == nil {
		goto L_05ee
	}
	// line 548
	// line 26
	v12 := fmt.errorf("%w: macOS App Translocation path detected", 41, 16, 1)
	_ = v12
	if v12 != nil {
		goto L_05a4
	}
	// line 31
	// line 65
	// line 548
L_05a4:
	// line 669
	// line 548
	// line 669
	return
L_05ee:
	// line 551
	v13 := os.Stat(v5, 16, 1)
	_ = v13
	// line 552
	if 16 == nil {
		goto L_0611
	}
	goto L_0620
L_0611:
L_0620:
	// line 553
	// line 26
	v14 := fmt.errorf("%w: install root %s is unavailable", 34, 2)
	_ = v14
	if v14 != nil {
		goto L_06e4
	}
	// line 31
	// line 65
	// line 553
L_06e4:
	// line 669
	// line 553
	// line 669
	return
	// line 556
	// line 471
	v15 := filepath.Dir(v5, 16, 2)
	_ = v15
	// line 557
	// line 558
	// line 471
	// line 561
	if v15 != nil {
		goto L_077e
	}
	goto L_07a0
L_077e:
L_07a0:
	if v5 == nil {
		goto L_08ae
	}
	// line 562
	// line 26
	v16 := fmt.errorf("%w: install location %s is read-only", 36, 2)
	_ = v16
	if v16 != nil {
		goto L_0864
	}
	// line 31
	// line 65
	// line 562
L_0864:
	// line 669
	// line 562
	// line 669
	return
L_08ae:
	// line 566
	v17 := VerifyBinaryHeader()
	_ = v17
	if v17 != nil {
		goto L_191c
	}
	// line 570
	v18 := cleanAbsPath()
	_ = v18
	// line 571
	// line 572
	// line 471
	v19 := filepath.Dir()
	_ = v19
	// line 574
	v20 := strings.TrimSpace()
	_ = v20
	// line 578
	v21 := time.Now(v20)
	_ = v21
	// line 1369
	// line 221
	// line 575
	// line 578
	// line 227
	// line 575
	// line 229
	// line 183
	// line 228
	// line 229
	goto L_09c8
L_09c8:
	// line 222
	// line 578
	// line 182
	// line 183
	// line 189
	goto L_09f8
	// line 578
L_09f8:
	// line 1461
	// line 177
	// line 1461
	// line 579
	v22 := fmt.Sprintf("extract_%s_%d", 13, 2)
	_ = v22
	// line 131
	v23 := filepath.join(v22, 2)
	_ = v23
	// line 580
	// line 247
	v24 := extractTarGzSafeWithFS(v23)
	_ = v24
	// line 584
	if v24 != nil {
		goto L_18a3
	}
	// line 590
	// line 591
	// line 592
	// line 131
	v25 := filepath.join(v24, 2)
	_ = v25
	// line 593
	// line 131
	v26 := filepath.join(v25, 3)
	_ = v26
	// line 599
	// line 593
	goto L_0d1c
	// line 594
	if v25 != 13 {
		goto L_0d14
	}
	// line 596
	// line 131
	v27 := filepath.join(v26, 2)
	_ = v27
	// line 599
	// line 596
	goto L_0d1c
L_0d14:
L_0d1c:
	// line 599
	v28 := validateExtractedExecutable()
	_ = v28
	if v28 != nil {
		goto L_185c
	}
	// line 602
	// line 131
	v29 := filepath.join(v28, 2)
	_ = v29
	// line 603
	// line 644
	v30 := os.chmod(v29, 493)
	_ = v30
	// line 457
	v31 := filepath.Base(v5, 493)
	_ = v31
	// line 607
	v32 := fmt.Sprintf(".%s.new_%d", 10, 493, 2)
	_ = v32
	// line 131
	v33 := filepath.join(v32, 2)
	_ = v33
	// line 608
	// line 74
	v34 := os.removeAll(v33, 2)
	_ = v34
	// line 609
	v35 := moveTreeAcrossFilesystems(v33, 2)
	_ = v35
	if v35 == nil {
		goto L_0f9f
	}
	// line 610
	if v35 == nil {
		goto L_0eeb
	}
L_0eeb:
	// line 26
	v36 := fmt.errorf("prepare same-filesystem staged payload: %w", 42, v33, 1)
	_ = v36
	if v36 != nil {
		goto L_0f58
	}
	// line 31
	// line 65
	// line 610
L_0f58:
	// line 669
	// line 610
	// line 669
	return
L_0f9f:
	// line 612
	// line 613
	// line 619
	v37 := preserveUserDataIntoNewRoot(v5, v33)
	_ = v37
	if v37 != nil {
		goto L_1815
	}
	// line 623
	v38 := validateExtractedExecutable(v33)
	_ = v38
	if v38 != nil {
		goto L_17ce
	}
	// line 626
	// line 131
	v39 := filepath.join(v38, 2)
	_ = v39
	// line 627
	// line 644
	v40 := os.chmod(v39, 493)
	_ = v40
	// line 630
	v41 := fmt.Sprintf("%s.old_%d", 9, 493, 2)
	_ = v41
	// line 438
	v42 := os.rename(v5, v41, 2)
	_ = v42
	// line 631
	if v42 != nil {
		goto L_16b6
	}
	// line 635
	// line 642
	// line 643
	if v33 == nil {
		goto L_1301
	}
	// line 644
	if v33 == nil {
		goto L_1238
	}
L_1238:
	// line 26
	v43 := fmt.errorf("pre-swap check failed: %w", 25, v5, 1)
	_ = v43
	if v43 != nil {
		goto L_12a1
	}
	// line 31
	// line 65
	// line 644
L_12a1:
	// line 669
	// line 644
	// line 669
	return
L_1301:
	// line 438
	v44 := os.rename(v33, v5, 1)
	_ = v44
	// line 648
	if v44 == nil {
		goto L_1461
	}
	// line 438
	// line 649
	// line 648
	// line 649
	if v44 == nil {
		goto L_138c
	}
	goto L_138f
L_138c:
L_138f:
	// line 26
	v45 := fmt.errorf("promote staged payload into %s: %w", 34, v44, 2)
	_ = v45
	if v45 != nil {
		goto L_1401
	}
	// line 31
	// line 65
	// line 649
L_1401:
	// line 669
	// line 649
	// line 669
	return
L_1461:
	// line 651
	// line 654
	v46 := os.Remove(_ApplyStagedArchive_func3, 2)
	_ = v46
	// line 656
	// line 657
	// line 660
	v47 := resolveArchiveRelaunchExe(v5)
	_ = v47
	// line 661
	// line 662
	// line 660
	// line 665
	// line 666
	// line 665
	// line 666
	goto L_158e
L_158e:
	// line 26
	v48 := fmt.errorf("relaunch upgraded app %s: %w", 28, 2)
	_ = v48
	if v48 != nil {
		goto L_1601
	}
	// line 31
	// line 65
	// line 666
L_1601:
	// line 669
	// line 666
	// line 669
	return
	// line 668
	// line 669
	// line 668
	// line 669
	return
L_16b6:
	// line 438
	// line 632
	// line 631
	// line 632
	if v47 == nil {
		goto L_1710
	}
	goto L_1713
L_1710:
L_1713:
	// line 26
	v49 := fmt.errorf("backup existing install root %s: %w", 35, v47, 2)
	_ = v49
	if v49 != nil {
		goto L_1783
	}
	// line 31
	// line 65
	// line 632
L_1783:
	// line 669
	// line 632
	// line 669
	return
L_17ce:
	// line 624
	// line 669
	// line 624
	// line 669
	return
L_1815:
	// line 620
	// line 669
	// line 620
	// line 669
	return
L_185c:
	// line 600
	// line 669
	// line 600
	// line 669
	return
L_18a3:
	// line 585
	// line 669
	// line 585
	// line 669
	return
	// line 580
	// line 669
	return
L_191c:
	// line 567
	// line 669
	// line 567
	// line 669
	return
	// line 526
	// line 26
	v50 := fmt.errorf("%w: archive apply only supports mac_archive and linux_archive (got %q)", 70, 2)
	_ = v50
	if v50 != nil {
		goto L_1a24
	}
	// line 31
	// line 65
	// line 526
L_1a24:
	// line 669
	// line 526
	// line 669
	return
	// line 521
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ApplyStagedArchive.func1
// Source: updater/apply_archive.go:580 (VA: 0x140a6bca0, Size: 64 bytes)
func _ApplyStagedArchive_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 580
	// line 581
	// line 74
	v1 := os.removeAll(arg2, arg3, arg4, arg5)
	_ = v1
	// line 582
	return
	// line 580
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ApplyStagedArchive.func2
// Source: updater/apply_archive.go:613 (VA: 0x140a6bc60, Size: 64 bytes)
func _ApplyStagedArchive_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 613
	// line 614
	// line 613
	// line 615
	// line 74
	v1 := os.removeAll(arg3, arg4, arg5)
	_ = v1
	// line 617
	return
	// line 613
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ApplyStagedArchive.func3
// Source: updater/apply_archive.go:635 (VA: 0x140a6bb40, Size: 288 bytes)
func _ApplyStagedArchive_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 635
	// line 636
	// line 635
	// line 438
	v1 := os.rename(arg4, arg5)
	_ = v1
	// line 636
	if v1 == nil {
		goto L_00dd
	}
	// line 637
	if arg0 == nil {
		goto L_005b
	}
	// line 636
	// line 637
	goto L_005e
L_005b:
	// line 636
L_005e:
	// line 637
	if v1 == nil {
		goto L_0073
	}
L_0073:
	// line 26
	v2 := fmt.errorf("swap failed (%v) and rollback failed (%v)", 41, 2, arg5)
	_ = v2
	if v2 != nil {
		goto L_00cd
	}
	// line 31
	// line 65
	// line 637
L_00cd:
	return
L_00dd:
	// line 639
	return
	// line 635
	goto L_0000
	return
}
