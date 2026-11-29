// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/staging.go).
package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/internal/fips140/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Symbol: as-auto-switcher/updater.ComputeFileSHA256
// Source: updater/staging.go:50 (VA: 0x140a63c40, Size: 768 bytes)
func ComputeFileSHA256(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 50
	// line 51
	// line 390
	v1 := os.OpenFile(arg0, arg1, arg4, arg5)
	_ = v1
	// line 52
	// line 390
	// line 55
	// line 57
	// line 38
	// line 150
	v2 := new(struct{})
	_ = v2
	// line 151
	v3 := v2.Reset(_ComputeFileSHA256_deferwrap1, arg4, arg5)
	_ = v3
	// line 58
	goto L_00e8
	// line 53
	return
	// line 58
L_00e8:
	goto L_0123
L_0123:
	// line 388
	v4 := io.copyBuffer(v2, v1)
	_ = v4
	// line 58
	// line 61
	v5 := v2.Sum()
	_ = v5
	// line 39
	// line 127
	if 0 > 32 {
		goto L_017e
	}
	goto L_01b4
L_017e:
	// line 39
	// line 61
	// line 127
	// line 48
	// line 47
	// line 128
	// line 47
L_01b4:
	goto L_020e
	// line 59
	return
	// line 49
	// line 47
	// line 50
L_020e:
	// line 47
	// line 48
	if 0 >= nil {
		goto L_02a6
	}
	// line 49
	goto L_02a1
	// line 129
	// line 61
	return
L_02a1:
	// line 49
L_02a6:
	// line 48
	return
	// line 50
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.ComputeFileSHA256.deferwrap1
// Source: updater/staging.go:55 (VA: 0x140a6c8c0, Size: 64 bytes)
func _ComputeFileSHA256_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 55
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 55
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.VerifyFileSHA256
// Source: updater/staging.go:65 (VA: 0x140a63f40, Size: 896 bytes)
func VerifyFileSHA256(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 65
	// line 530
	// line 66
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 67
	// line 530
	goto L_0124
L_0058:
	// line 68
	// line 26
	v3 := fmt.errorf("%w: invalid expected SHA-256 %q", 31, 2, arg5)
	_ = v3
	if v3 != nil {
		goto L_0118
	}
	// line 31
	// line 65
	// line 68
L_0118:
	return
L_0121:
	// line 533
L_0124:
	if 1 >= 64 {
		goto L_015d
	}
	// line 534
	// line 535
	goto L_0140
L_0140:
	// line 536
	goto L_014f
L_014f:
	// line 535
	// line 537
	// line 536
	// line 537
	if 0 != nil {
		goto L_0121
	}
	goto L_0058
L_015d:
	// line 66
	// line 70
	v4 := ComputeFileSHA256(arg0, arg1, 1, 2, arg5)
	_ = v4
	// line 71
	if 1 == nil {
		goto L_0237
	}
	// line 72
	// line 71
	// line 72
	goto L_01b1
	// line 71
L_01b1:
	// line 72
	if 1 == nil {
		goto L_01cb
	}
L_01cb:
	// line 26
	v5 := fmt.errorf("%w: %v", 6, 2)
	_ = v5
	if v5 != nil {
		goto L_022e
	}
	// line 31
	// line 65
	// line 72
L_022e:
	return
L_0237:
	// line 74
	if 16 != 64 {
		goto L_0268
	}
	// line 70
	// line 74
	if 16 != nil {
		goto L_0334
	}
	// line 75
L_0268:
	// line 26
	v6 := fmt.errorf("%w: got %s, expected %s", 23, 3)
	_ = v6
	if v6 != nil {
		goto L_032b
	}
	// line 31
	// line 65
	// line 75
L_032b:
	return
L_0334:
	// line 77
	return
	// line 65
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.sanitizeTarEntryPath
// Source: updater/staging.go:84 (VA: 0x140a642c0, Size: 1536 bytes)
func sanitizeTarEntryPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 84
	// line 85
	if arg1 != nil {
		goto L_0036
	}
	goto L_0053
L_0036:
	// line 73
	v1 := strings.IndexRune(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 17
	// line 85
L_0053:
	if 1 != nil {
		goto L_0294
	}
	// line 17
	if arg1 == nil {
		goto L_006d
	}
	goto L_006f
L_006d:
L_006f:
	// line 502
	// line 88
	if 0 == nil {
		goto L_007a
	}
	goto L_008f
L_007a:
	// line 502
	// line 85
	// line 17
	if arg1 == nil {
		goto L_008d
	}
	goto L_008f
L_008d:
L_008f:
	// line 88
	if 0 != nil {
		goto L_01d4
	}
	// line 91
	// line 1179
	v2 := strings.Replace(arg0, arg1, "\\", 1, arg4)
	_ = v2
	// line 92
	// line 93
	// line 26
	v3 := fmt.errorf("%w: drive-qualified tar entry path %q rejected", 46, 2, 1)
	_ = v3
	if v3 != nil {
		goto L_0198
	}
	// line 31
	// line 65
	// line 93
L_0198:
	return
	// line 1179
	// line 342
	v4 := strings.genSplit("/", 1, -1)
	_ = v4
	// line 95
	goto L_032a
L_01d4:
	// line 89
	// line 26
	v5 := fmt.errorf("%w: absolute tar entry path %q rejected", 39, 2, -1)
	_ = v5
	if v5 != nil {
		goto L_0281
	}
	// line 31
	// line 65
	// line 89
L_0281:
	return
L_0294:
	// line 86
	// line 26
	v6 := fmt.errorf("%w: empty or NUL tar entry path", 31, 16, 1)
	_ = v6
	if v6 != nil {
		goto L_0310
	}
	// line 31
	// line 65
	// line 86
L_0310:
	return
	// line 95
L_032a:
	if 0 <= nil {
		goto L_0417
	}
	// line 96
	// line 95
	// line 96
	// line 97
	// line 26
	v7 := fmt.errorf("%w: unsafe traversal tar entry path %q rejected", 47, 2)
	_ = v7
	if v7 != nil {
		goto L_0404
	}
	// line 31
	// line 65
	// line 97
L_0404:
	return
L_0417:
	// line 101
L_0421:
	// line 17
	if 0 < 2 {
		goto L_0431
	}
	goto L_0433
L_0431:
L_0433:
	// line 502
	// line 101
	if 0 == nil {
		goto L_045b
	}
	// line 102
	// line 17
	if 0 < 2 {
		goto L_0421
	}
	// line 102
	// line 103
	// line 1121
	goto L_0421
L_045b:
	// line 104
	v8 := path.Clean(16, 2)
	_ = v8
	// line 105
	// line 106
	return
	// line 108
	if 1 != 2 {
		goto L_04a2
	}
	goto L_04f7
L_04a2:
	// line 17
	if 1 < 3 {
		goto L_04bf
	}
	goto L_04c1
L_04bf:
L_04c1:
	// line 502
	// line 108
	if 0 == nil {
		goto L_04cc
	}
	goto L_04f7
L_04cc:
	// line 104
	// line 1264
	v9 := strings.Index(".", 1, "/../", 4)
	_ = v9
	// line 63
	// line 17
	// line 111
L_04f7:
	// line 108
	if 1 != nil {
		goto L_0506
	}
	// line 502
	// line 17
	// line 108
L_0506:
	// line 109
	// line 26
	v10 := fmt.errorf("%w: unsafe traversal tar entry path %q rejected", 47, 2)
	_ = v10
	if v10 != nil {
		goto L_05c1
	}
	// line 31
	// line 65
	// line 109
L_05c1:
	return
	// line 111
	return
	// line 84
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.tarPathAncestors
// Source: updater/staging.go:116 (VA: 0x140a648c0, Size: 448 bytes)
func tarPathAncestors(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 116
	// line 117
	if arg1 == nil {
		goto L_0032
	}
	if arg1 != 1 {
		goto L_0041
	}
L_0032:
	// line 118
	return
L_0041:
	// line 120
	// line 342
	v1 := strings.genSplit("/", 1, -1)
	_ = v1
	// line 121
	// line 342
	// line 124
	// line 125
	goto L_00c1
	// line 122
	return
L_00a9:
	// line 126
	// line 125
L_00c1:
	// line 126
	v2 := strings.Join(v1, "/", 1)
	_ = v2
	if 0 < "/" {
		goto L_011e
	}
	goto L_0158
L_011e:
L_0158:
	goto L_00a9
	// line 128
	return
	// line 116
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.isSafeTarLinkTarget
// Source: updater/staging.go:131 (VA: 0x140a64a80, Size: 608 bytes)
func isSafeTarLinkTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 131
	// line 132
	if arg1 == nil {
		goto L_003d
	}
	if arg1 != 1 {
		goto L_0045
	}
L_003d:
	// line 133
	return
L_0045:
	// line 132
	// line 135
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 73
	v2 := strings.IndexRune(arg2, arg3, arg4, arg5)
	_ = v2
	// line 135
	if v2 >= nil {
		goto L_0133
	}
	// line 17
	if arg3 == nil {
		goto L_00ab
	}
	goto L_00b5
L_00ab:
L_00b5:
	// line 502
	// line 138
	if 0 != nil {
		goto L_012b
	}
	// line 17
	if arg3 == nil {
		goto L_00c6
	}
	goto L_00c8
L_00c6:
L_00c8:
	// line 502
	// line 138
	if 0 != nil {
		goto L_012b
	}
	// line 141
	// line 1179
	v3 := strings.Replace(arg2, arg3, "\\", 1, arg4)
	_ = v3
	// line 142
	// line 143
	return
	// line 1179
	// line 342
	v4 := strings.genSplit("/", 1, -1)
	_ = v4
	// line 148
	goto L_0142
L_012b:
	// line 139
	return
L_0133:
	// line 136
	return
L_013b:
	// line 148
L_0142:
	// line 149
	// line 152
	// line 148
	// line 152
	// line 148
	// line 153
	if 0 == nil {
		goto L_013b
	}
	goto L_0170
	// line 148
	goto L_013b
L_0170:
	// line 154
	return
	// line 160
	v5 := path.Dir(arg0, arg1, 1, -1)
	_ = v5
	// line 161
	v6 := path.Join(v5, 2, 1, -1)
	_ = v6
	v7 := path.Clean(v6, 2, 1, -1)
	_ = v7
	// line 162
	goto L_01f4
	// line 502
	// line 17
	goto L_01f4
L_01f4:
	// line 162
	if 0 != nil {
		goto L_020b
	}
	// line 17
	goto L_0207
L_0207:
	// line 502
	// line 162
	if 0 == nil {
		goto L_0213
	}
L_020b:
	// line 163
	return
L_0213:
	// line 165
	return
	// line 131
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyTarSymlinkGraph
// Source: updater/staging.go:170 (VA: 0x140a64ce0, Size: 2080 bytes)
func verifyTarSymlinkGraph(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 170
	// line 171
	goto L_006f
L_006f:
	// line 172
	// line 342
	v1 := strings.genSplit("/", 1, -1)
	_ = v1
	// line 173
	goto L_011a
	// line 342
	// line 173
	// line 176
	// line 174
	// line 176
L_011a:
	goto L_0134
L_012b:
L_0134:
	// line 177
	// line 178
	// line 179
	// line 177
	// line 179
	// line 182
	// line 183
	if 0 == nil {
		goto L_0575
	}
	// line 186
	// line 187
	goto L_012b
	// line 178
	// line 176
	// line 178
	// line 177
	// line 176
	// line 177
	// line 191
	if 0 == nil {
		goto L_022b
	}
	// line 192
	v2 := strings.Join("/", 1)
	_ = v2
	s3 := v2 + "/" + 1
	_ = s3
	// line 194
L_022b:
	if arg0 != nil {
		goto L_0352
	}
	// line 210
	goto L_02e0
	// line 176
	// line 210
	// line 191
	// line 210
	goto L_02e0
L_02e0:
	goto L_031d
L_031d:
	// line 177
	// line 210
	goto L_012b
L_0352:
	// line 195
	// line 196
	if 0 > 40 {
		goto L_0736
	}
	// line 195
	// line 194
	// line 199
	// line 1179
	v4 := strings.Replace("\\", 1)
	_ = v4
	// line 200
	goto L_03c0
	// line 502
	// line 17
L_03c0:
	// line 200
	if 1 != nil {
		goto L_0641
	}
	// line 203
	// line 342
	v5 := strings.genSplit(v4, "/", 1, -1)
	_ = v5
	// line 204
	// line 205
	// line 342
	// line 205
	goto L_0454
L_0454:
	// line 206
	if "/" < nil {
		goto L_04b8
	}
	goto L_04dc
L_04b8:
L_04dc:
	// line 177
	// line 208
	goto L_012b
	// line 213
	return
L_0575:
	// line 184
	// line 26
	v6 := fmt.errorf("%w: symlink %q resolves outside archive root", 44, 2)
	_ = v6
	if v6 != nil {
		goto L_0638
	}
	// line 31
	// line 65
	// line 184
L_0638:
	return
L_0641:
	// line 201
	// line 26
	v7 := fmt.errorf("%w: unsafe symlink target %q for %q", 35, 3)
	_ = v7
	if v7 != nil {
		goto L_072d
	}
	// line 31
	// line 65
	// line 201
L_072d:
	return
L_0736:
	// line 197
	// line 26
	v8 := fmt.errorf("%w: symlink loop or excessive chain detected at %q", 50, 2)
	_ = v8
	if v8 != nil {
		goto L_07f8
	}
	// line 31
	// line 65
	// line 197
L_07f8:
	return
	// line 170
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.VerifyBinaryHeader
// Source: updater/staging.go:231 (VA: 0x140a65500, Size: 384 bytes)
func VerifyBinaryHeader(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 231
	// line 233
	if arg3 != 3 {
		goto L_0041
	}
	// line 234
	v1 := verifyMSIHeader(arg0, arg1, arg4, arg3, arg5)
	_ = v1
	return
L_0041:
	// line 235
	if arg3 != 11 {
		goto L_0066
	}
	goto L_0095
L_0066:
	if arg3 != 13 {
		goto L_0095
	}
	// line 236
	v2 := verifyArchiveHeader(v1, arg4, arg3, arg5)
	_ = v2
	return
L_0095:
	// line 238
	// line 26
	v3 := fmt.errorf("%w: binary header verification is only supported for MSI and archive installs (got %q)", 86, 2, arg5)
	_ = v3
	if v3 != nil {
		goto L_0138
	}
	// line 31
	// line 65
	// line 238
L_0138:
	return
	// line 231
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyMSIHeader
// Source: updater/staging.go:242 (VA: 0x140a65680, Size: 1600 bytes)
func verifyMSIHeader(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 242
	// line 244
	// line 242
	// line 243
	// line 390
	v1 := os.OpenFile(arg0, arg1, arg4, arg5)
	_ = v1
	// line 244
	// line 245
	// line 244
	// line 245
	goto L_007e
	// line 244
L_007e:
	// line 245
	// line 26
	v2 := fmt.errorf("%w: %v", 6, 2)
	_ = v2
	if v2 != nil {
		goto L_0101
	}
	// line 31
	// line 65
	// line 245
L_0101:
	return
	// line 390
	// line 247
	// line 249
	var recv3 any
	v3 := recv3.Stat(16, _verifyMSIHeader_deferwrap1, 2)
	_ = v3
	// line 250
	if _verifyMSIHeader_deferwrap1 == nil {
		goto L_0230
	}
	// line 251
	// line 250
	// line 251
	goto L_017c
	// line 250
L_017c:
	// line 251
	if _verifyMSIHeader_deferwrap1 == nil {
		goto L_0199
	}
L_0199:
	// line 26
	v4 := fmt.errorf("%w: %v", 6, 2)
	_ = v4
	if v4 != nil {
		goto L_0201
	}
	// line 31
	// line 65
	// line 251
L_0201:
	return
L_0230:
	// line 249
	// line 257
	// line 254
	// line 257
	// line 254
	if 16 >= arg2 {
		goto L_0387
	}
	// line 257
	// line 258
	// line 26
	v5 := fmt.errorf("%w: MSI size %d < minimum %d bytes", 34, 3)
	_ = v5
	if v5 != nil {
		goto L_0358
	}
	// line 31
	// line 65
	// line 258
L_0358:
	return
L_0387:
	// line 260
	v6 := new(struct{})
	_ = v6
	// line 354
	v7 := io.ReadAtLeast(v6, 16, 8)
	_ = v7
	// line 261
	// line 262
	// line 261
	// line 262
	goto L_03f2
	// line 261
L_03f2:
	// line 262
	// line 26
	v8 := fmt.errorf("%w: read MSI header: %v", 23, _verifyMSIHeader_deferwrap1, 2)
	_ = v8
	if v8 != nil {
		goto L_0472
	}
	// line 31
	// line 65
	// line 262
L_0472:
	return
	// line 264
	// line 22
	goto L_04c8
	// line 264
	// line 22
L_04c8:
	// line 264
	if v6 != nil {
		goto L_05b0
	}
	// line 265
	// line 26
	v9 := fmt.errorf("%w: invalid OLE2 MSI header %x", 30, 8, 2)
	_ = v9
	if v9 != nil {
		goto L_0581
	}
	// line 31
	// line 65
	// line 265
L_0581:
	return
L_05b0:
	// line 267
	return
	return
	// line 242
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyMSIHeader.deferwrap1
// Source: updater/staging.go:247 (VA: 0x140a6c900, Size: 64 bytes)
func _verifyMSIHeader_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 247
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 247
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyArchiveHeader
// Source: updater/staging.go:270 (VA: 0x140a65cc0, Size: 8192 bytes)
func verifyArchiveHeader(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 270
	// line 272
	// line 270
	// line 271
	// line 390
	v1 := os.OpenFile(arg0, arg1, arg4, arg5)
	_ = v1
	// line 272
	// line 273
	// line 272
	// line 273
	goto L_0082
	// line 272
L_0082:
	// line 273
	// line 26
	v2 := fmt.errorf("%w: %v", 6, 2)
	_ = v2
	if v2 != nil {
		goto L_0102
	}
	// line 31
	// line 65
	// line 273
L_0102:
	// line 419
	// line 273
	// line 419
	return
	// line 390
	// line 275
	// line 277
	var recv3 any
	v3 := recv3.Stat(16, _verifyArchiveHeader_deferwrap1, 2)
	_ = v3
	// line 278
	if _verifyArchiveHeader_deferwrap1 == nil {
		goto L_0261
	}
	// line 279
	// line 278
	// line 279
	goto L_01b2
	// line 278
L_01b2:
	// line 279
	if _verifyArchiveHeader_deferwrap1 == nil {
		goto L_01cf
	}
L_01cf:
	// line 26
	v4 := fmt.errorf("%w: %v", 6, 2)
	_ = v4
	if v4 != nil {
		goto L_0232
	}
	// line 31
	// line 65
	// line 279
L_0232:
	// line 419
	// line 279
	// line 419
	return
L_0261:
	// line 277
	// line 285
	// line 282
	// line 285
	// line 282
	if 16 >= arg4 {
		goto L_03b2
	}
	// line 285
	// line 286
	// line 26
	v5 := fmt.errorf("%w: archive size %d < minimum %d bytes", 38, 3)
	_ = v5
	if v5 != nil {
		goto L_0384
	}
	// line 31
	// line 65
	// line 286
L_0384:
	// line 419
	// line 286
	// line 419
	return
L_03b2:
	// line 289
	v6 := new(struct{})
	_ = v6
	// line 354
	v7 := io.ReadAtLeast(v6, 16, 2)
	_ = v7
	// line 290
	// line 291
	// line 290
	// line 291
	goto L_0419
	// line 290
L_0419:
	// line 291
	// line 26
	v8 := fmt.errorf("%w: read gzip header: %v", 24, 2)
	_ = v8
	if v8 != nil {
		goto L_04a1
	}
	// line 31
	// line 65
	// line 291
L_04a1:
	// line 419
	// line 291
	// line 419
	return
	// line 293
	// line 22
	goto L_04f6
	// line 293
	// line 22
L_04f6:
	// line 293
	if v6 != nil {
		goto L_05ef
	}
	// line 294
	// line 26
	v9 := fmt.errorf("%w: invalid gzip magic %x", 25, 2)
	_ = v9
	if v9 != nil {
		goto L_05c1
	}
	// line 31
	// line 65
	// line 294
L_05c1:
	// line 419
	// line 294
	// line 419
	return
L_05ef:
	// line 296
	var recv10 any
	v10 := recv10.Seek(16, 2)
	_ = v10
	// line 297
	// line 296
	// line 297
	goto L_0637
	// line 296
L_0637:
	// line 297
	// line 26
	v11 := fmt.errorf("%w: rewind archive: %v", 22, 2)
	_ = v11
	if v11 != nil {
		goto L_06b8
	}
	// line 31
	// line 65
	// line 297
L_06b8:
	// line 419
	// line 297
	// line 419
	return
	// line 93
	v12 := new(struct{})
	_ = v12
	// line 94
	v13 := v12.Reset(16, 2)
	_ = v13
	if v13 == nil {
		goto L_0717
	}
	// line 300
	goto L_0723
L_0717:
L_0723:
	// line 301
	if 0 == nil {
		goto L_0801
	}
	// line 302
	// line 301
	// line 302
	goto L_0755
	// line 301
L_0755:
	// line 302
	if 0 == nil {
		goto L_0772
	}
L_0772:
	// line 26
	v14 := fmt.errorf("%w: open gzip stream: %v", 24, v12, 2)
	_ = v14
	if v14 != nil {
		goto L_07d2
	}
	// line 31
	// line 65
	// line 302
L_07d2:
	// line 419
	// line 302
	// line 419
	return
L_0801:
	// line 300
	// line 304
	// line 306
	// line 40
	goto L_0881
L_0881:
	v15 := new(struct{})
	_ = v15
	goto L_08e6
L_08e6:
	// line 218
	if arg3 != 11 {
		goto L_0942
	}
	// line 307
	goto L_0980
L_0942:
	// line 220
	if "AS Auto Switcher.app/Contents/MacOS/AS_Auto_Switcher" != 13 {
		goto L_097c
	}
	// line 307
	goto L_0980
L_097c:
L_0980:
	// line 310
	// line 311
	// line 312
	// line 314
	goto L_0b0a
	// line 419
	// line 275
	// line 419
	return
L_0b07:
L_0b0a:
	// line 315
	v16 := v15.Next(16, 2)
	_ = v16
	// line 316
	v17 := errors.Is(2)
	_ = v17
	if v17 != nil {
		goto L_146f
	}
	// line 319
	// line 326
	// line 333
	// line 326
	// line 327
	// line 329
	// line 327
	goto L_1274
	// line 330
	goto L_0bde
	// line 327
	// line 315
	// line 328
	goto L_0b07
	// line 331
	if 0 == nil {
		goto L_0bc9
	}
	if 0 != 48 {
		goto L_0bd0
	}
L_0bc9:
	// line 332
	goto L_0bde
L_0bd0:
	// line 326
	// line 333
	if 0 != 50 {
		goto L_1274
	}
L_0bde:
	// line 338
	// line 340
	v18 := sanitizeTarEntryPath(v16, 2)
	_ = v18
	// line 341
	if v16 != nil {
		goto L_1246
	}
	// line 338
	// line 344
	// line 345
	if 50 != 53 {
		goto L_1034
	}
	// line 315
	// line 348
	goto L_0b07
	// line 340
	// line 338
	// line 351
	if 16 == nil {
		goto L_0c5d
	}
	goto L_0c80
L_0c5d:
	v19 := strings.EqualFold(16, 2)
	_ = v19
L_0c80:
	if v19 != nil {
		goto L_1126
	}
	// line 355
	v20 := tarPathAncestors(16, 2)
	_ = v20
	// line 356
	// line 355
	// line 356
	goto L_0cd0
	// line 403
L_0cd0:
	// line 356
	// line 357
	// line 360
	goto L_169e
	// line 365
	// line 366
	// line 371
	// line 372
	// line 365
	// line 372
	if 50 == 53 {
		goto L_0dca
	}
	goto L_18de
	// line 378
L_0dca:
	if 50 != 48 {
		goto L_0e69
	}
	// line 379
	// line 351
	// line 382
	goto L_0fa8
	if 16 == nil {
		goto L_0e50
	}
	// line 383
	// line 402
	// line 416
	// line 382
	goto L_0fa8
L_0e50:
	// line 402
	// line 416
	// line 382
	goto L_0fa8
L_0e69:
	// line 388
	if 50 != 50 {
		goto L_0f52
	}
	// line 351
	// line 389
	if 16 != nil {
		goto L_1cef
	}
	// line 392
	v21 := isSafeTarLinkTarget(16)
	_ = v21
	if v21 == nil {
		goto L_1bcf
	}
	// line 395
	goto L_0f43
L_0f43:
	// line 402
	// line 395
	goto L_0fa8
L_0f52:
	// line 365
	// line 396
	// line 351
	// line 397
	if 16 != nil {
		goto L_1dd6
	}
	// line 402
	// line 416
	// line 402
	// line 397
	goto L_0fa8
	// line 402
L_0fa8:
	// line 403
	goto L_1020
	// line 404
	// line 403
L_1020:
	// line 315
	// line 403
	goto L_0b07
L_1034:
	// line 346
	// line 26
	v22 := fmt.errorf("%w: non-directory root entry %q rejected", 40, 2)
	_ = v22
	if v22 != nil {
		goto L_10f8
	}
	// line 31
	// line 65
	// line 346
L_10f8:
	// line 419
	// line 346
	// line 419
	return
L_1126:
	// line 352
	// line 26
	v23 := fmt.errorf("%w: case-colliding tar entry %q conflicts with expected executable %q", 69, 3)
	_ = v23
	if v23 != nil {
		goto L_1218
	}
	// line 31
	// line 65
	// line 352
L_1218:
	// line 419
	// line 352
	// line 419
	return
L_1246:
	// line 342
	// line 419
	// line 342
	// line 419
	return
L_1274:
	// line 336
	// line 26
	v24 := fmt.errorf("%w: unsupported tar entry type %d for %q", 40, 3)
	_ = v24
	if v24 != nil {
		goto L_1358
	}
	// line 31
	// line 65
	// line 336
L_1358:
	// line 419
	// line 336
	// line 419
	return
	// line 320
	// line 319
	// line 320
	goto L_13b1
	// line 319
L_13b1:
	// line 320
	goto L_13d3
L_13d3:
	// line 26
	v25 := fmt.errorf("%w: corrupt tar stream: %v", 26, 1, 2)
	_ = v25
	if v25 != nil {
		goto L_1441
	}
	// line 31
	// line 65
	// line 320
L_1441:
	// line 419
	// line 320
	// line 419
	return
L_146f:
	// line 408
	v26 := verifyTarSymlinkGraph(16, 1, 2)
	_ = v26
	if v26 != nil {
		goto L_166d
	}
	// line 412
	if 0 != nil {
		goto L_154f
	}
	// line 413
	// line 26
	v27 := fmt.errorf("%w: tar archive is empty", 24, 1)
	_ = v27
	if v27 != nil {
		goto L_1521
	}
	// line 31
	// line 65
	// line 413
L_1521:
	// line 419
	// line 413
	// line 419
	return
L_154f:
	// line 415
	if 16 != nil {
		goto L_1646
	}
	// line 416
	// line 26
	v28 := fmt.errorf("%w: tar archive missing expected executable %q", 46, 2)
	_ = v28
	if v28 != nil {
		goto L_1618
	}
	// line 31
	// line 65
	// line 416
L_1618:
	// line 419
	// line 416
	// line 419
	return
L_1646:
	// line 418
	// line 419
	// line 418
	// line 419
	return
L_166d:
	// line 409
	// line 419
	// line 409
	// line 419
	return
L_169e:
	// line 361
	// line 26
	v29 := fmt.errorf("%w: tar entry %q traverses non-directory ancestor %q", 52, 3)
	_ = v29
	if v29 != nil {
		goto L_178d
	}
	// line 31
	// line 65
	// line 361
L_178d:
	// line 419
	// line 361
	// line 419
	return
	// line 358
	// line 26
	v30 := fmt.errorf("%w: tar entry %q traverses symlink ancestor %q", 46, 3)
	_ = v30
	if v30 != nil {
		goto L_18ad
	}
	// line 31
	// line 65
	// line 358
L_18ad:
	// line 419
	// line 358
	// line 419
	return
L_18de:
	// line 373
	// line 26
	v31 := fmt.errorf("%w: conflicting or duplicate tar entry %q rejected", 50, 2)
	_ = v31
	if v31 != nil {
		goto L_19a1
	}
	// line 31
	// line 65
	// line 373
L_19a1:
	// line 419
	// line 373
	// line 419
	return
	// line 384
	// line 26
	v32 := fmt.errorf("%w: expected executable %q must be non-empty", 44, 2)
	_ = v32
	if v32 != nil {
		goto L_1a88
	}
	// line 31
	// line 65
	// line 384
L_1a88:
	// line 419
	// line 384
	// line 419
	return
	// line 380
	// line 26
	v33 := fmt.errorf("%w: tar entry %q exceeds size limit (%d bytes)", 46, 3)
	_ = v33
	if v33 != nil {
		goto L_1ba1
	}
	// line 31
	// line 65
	// line 380
L_1ba1:
	// line 419
	// line 380
	// line 419
	return
L_1bcf:
	// line 393
	// line 26
	v34 := fmt.errorf("%w: unsafe link target %q in entry %q", 37, 3)
	_ = v34
	if v34 != nil {
		goto L_1cc1
	}
	// line 31
	// line 65
	// line 393
L_1cc1:
	// line 419
	// line 393
	// line 419
	return
L_1cef:
	// line 390
	// line 26
	v35 := fmt.errorf("%w: expected executable %q cannot be a symlink", 46, 2)
	_ = v35
	if v35 != nil {
		goto L_1da8
	}
	// line 31
	// line 65
	// line 390
L_1da8:
	// line 419
	// line 390
	// line 419
	return
L_1dd6:
	// line 398
	// line 26
	v36 := fmt.errorf("%w: expected executable %q cannot be a directory", 48, 2)
	_ = v36
	if v36 != nil {
		goto L_1e98
	}
	// line 31
	// line 65
	// line 398
L_1e98:
	// line 419
	// line 398
	// line 419
	return
	// line 367
	// line 26
	v37 := fmt.errorf("%w: tar entry %q collides with existing ancestor directory", 58, 2)
	_ = v37
	if v37 != nil {
		goto L_1f84
	}
	// line 31
	// line 65
	// line 367
L_1f84:
	// line 419
	// line 367
	// line 419
	return
	// line 270
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyArchiveHeader.deferwrap1
// Source: updater/staging.go:275 (VA: 0x140a6c980, Size: 64 bytes)
func _verifyArchiveHeader_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 275
	// line 21
	// line 24
	v1 := arg1.close(arg3, arg4, arg5)
	_ = v1
	// line 275
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyArchiveHeader.deferwrap2
// Source: updater/staging.go:304 (VA: 0x140a6c940, Size: 64 bytes)
func _verifyArchiveHeader_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 304
	// line 290
	// line 304
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.verifyStagedCandidate
// Source: updater/staging.go:421 (VA: 0x140a67cc0, Size: 288 bytes)
func verifyStagedCandidate(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 421
	// line 422
	v1 := VerifyFileSHA256(arg0, arg1, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00da
	}
	// line 426
	// line 30
	// line 425
	// line 30
	// line 426
	// line 427
	// line 429
	v2 := VerifyBinaryHeader(arg0, arg1, arg5)
	_ = v2
	if v2 == nil {
		goto L_00d0
	}
	// line 430
	return
L_00d0:
	// line 432
	return
L_00da:
	// line 423
	return
	// line 421
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.CleanupStaleMSIStaging
// Source: updater/staging.go:437 (VA: 0x140a67de0, Size: 704 bytes)
func CleanupStaleMSIStaging(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 437
	// line 439
	// line 438
	v1 := os.ReadDir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 439
	if arg3 != nil {
		goto L_0047
	}
	// line 442
	goto L_0064
L_0047:
	// line 440
	return
L_0050:
	// line 442
L_0064:
	// line 443
	// line 444
	v2 := strings.ToLower(arg3, arg4, arg5)
	_ = v2
	// line 445
	// line 131
	v3 := filepath.join(v2, 2, arg3, arg4, arg5)
	_ = v3
	// line 446
	// line 502
	// line 17
	// line 447
	// line 74
	v4 := os.removeAll(v3, 6878231801084803173, arg3, arg4, arg5)
	_ = v4
	// line 448
	goto L_0050
	// line 21
	goto L_0180
L_0180:
	// line 507
	// line 452
	if 0 != nil {
		goto L_0265
	}
	// line 17
	goto L_01b7
	// line 21
	// line 458
L_01b7:
	// line 502
	// line 456
	// line 21
	goto L_01e5
L_01e5:
	// line 507
	// line 457
	if 0 == nil {
		goto L_01f1
	}
	goto L_0220
L_01f1:
	// line 507
	// line 21
	if 1 < 7 {
		goto L_021a
	}
	goto L_0220
L_021a:
	goto L_0220
L_0220:
	// line 456
	// line 458
	if 0 == nil {
		goto L_0050
	}
	v5 := strings.EqualFold(arg2, arg3, v2)
	_ = v5
	if v5 != nil {
		goto L_0050
	}
	// line 459
	v6 := os.Remove(v3, arg2, arg3, v2)
	_ = v6
	goto L_0050
L_0265:
	// line 453
	v7 := os.Remove(v3, arg2, arg3, v2)
	_ = v7
	// line 454
	goto L_0050
	// line 462
	return
	// line 437
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.parseVersionFromMSIFileName
// Source: updater/staging.go:464 (VA: 0x140a680a0, Size: 576 bytes)
func parseVersionFromMSIFileName(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 464
	// line 502
	// line 17
	if arg1 < 17 {
		goto L_005e
	}
	// line 465
	if arg0 != nil {
		goto L_008d
	}
L_005e:
	// line 466
	return
L_008d:
	// line 468
	v1 := strings.ToLower(arg0, arg1)
	_ = v1
	// line 507
	// line 21
	// line 469
	// line 472
	if 0 < 17 {
		goto L_0206
	}
	// line 473
	v2 := strings.ToLower(v1, arg1)
	_ = v2
	// line 507
	// line 21
	// line 476
	// line 21
	goto L_0164
	// line 473
	if v2 == nil {
		goto L_015f
	}
	// line 474
	if arg1 <= arg1 {
		goto L_0164
	}
	goto L_0201
L_015f:
	// line 476
L_0164:
	v3 := ParseSemVer(v1, arg1)
	_ = v3
	return
	// line 470
	return
L_0201:
	// line 474
L_0206:
	// line 472
	// line 464
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.parseVersionFromArchiveFileName
// Source: updater/staging.go:479 (VA: 0x140a682e0, Size: 608 bytes)
func parseVersionFromArchiveFileName(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 479
	// line 502
	// line 17
	if arg1 < 17 {
		goto L_0063
	}
	// line 480
	if arg0 != nil {
		goto L_0092
	}
L_0063:
	// line 481
	return
L_0092:
	// line 483
	v1 := strings.ToLower(arg0, arg1)
	_ = v1
	// line 507
	// line 21
	// line 484
	if 8820069464308544558 != nil {
		goto L_01ef
	}
	// line 487
	if 0 < 17 {
		goto L_0228
	}
	// line 488
	// line 103
	// line 25
	v2 := bytes.IndexByteString(arg1)
	_ = v2
	// line 489
	// line 492
	v3 := ParseSemVer(arg1)
	_ = v3
	return
	// line 490
	return
L_01ef:
	// line 485
	return
	// line 492
L_0228:
	// line 487
	// line 479
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.cleanupOldInstallBackups
// Source: updater/staging.go:495 (VA: 0x140a68540, Size: 1216 bytes)
func cleanupOldInstallBackups(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 495
	// line 496
	if arg1 == nil {
		goto L_02cb
	}
	// line 499
	// line 471
	v1 := filepath.Dir(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 457
	v2 := filepath.Base(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 503
	v3 := strings.EqualFold(v2, "MacOS", 5, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0068
	}
	goto L_0090
L_0068:
	// line 471
	v4 := filepath.Dir(v1, "MacOS", 5, arg4, arg5)
	_ = v4
	// line 457
	v5 := filepath.Base(v4, "MacOS", 5, arg4, arg5)
	_ = v5
	// line 504
	v6 := strings.EqualFold(v5, "Contents", 8, arg4, arg5)
	_ = v6
L_0090:
	// line 503
	if v6 != nil {
		goto L_009f
	}
	goto L_0141
L_009f:
	// line 505
	// line 471
	v7 := filepath.Dir(v1, 8, arg4, arg5)
	_ = v7
	// line 505
	// line 471
	v8 := filepath.Dir(v7, 8, arg4, arg5)
	_ = v8
	// line 506
	goto L_010a
	// line 471
	v9 := filepath.Dir(v8, 8, arg4, arg5)
	_ = v9
	// line 506
	goto L_00fd
	// line 507
L_00fd:
	// line 506
	// line 507
L_010a:
	// line 506
	if 1 == nil {
		goto L_013b
	}
	// line 507
	goto L_0141
L_013b:
L_0141:
	// line 512
	// line 457
	v10 := filepath.Base(v1, 8, arg4, arg5)
	_ = v10
	// line 512
	v11 := strings.EqualFold(v10, "bin", 3, arg4, arg5)
	_ = v11
	if v11 != nil {
		goto L_0199
	}
	// line 519
	// line 512
	goto L_029e
L_0199:
	// line 513
	// line 471
	v12 := filepath.Dir(v1, "bin", 3, arg4, arg5)
	_ = v12
	// line 514
	goto L_029e
	// line 471
	v13 := filepath.Dir("bin", 3, arg4, arg5)
	_ = v13
	// line 514
	goto L_0204
	// line 515
L_0204:
	// line 514
	if 1 == nil {
		goto L_028e
	}
	// line 515
	if 0 < 0 {
		goto L_022f
	}
	goto L_0250
L_022f:
L_0250:
	goto L_0288
L_0288:
	goto L_029e
L_028e:
L_029e:
	// line 519
	if 0 >= 0 {
		goto L_02eb
	}
	goto L_02eb
L_02cb:
	// line 497
	return
L_02d4:
	// line 519
L_02eb:
	// line 520
	// line 471
	v14 := filepath.Dir(arg5)
	_ = v14
	// line 457
	v15 := filepath.Base(arg5)
	_ = v15
	// line 521
	s16 := v15 + ".old_" + 5 + arg5 + arg6 + arg7
	_ = s16
	// line 522
	v17 := os.ReadDir(v14, ".old_", 5, arg5)
	_ = v17
	// line 523
	if ".old_" != nil {
		goto L_02d4
	}
	// line 526
	goto L_03a9
L_0392:
L_03a9:
	// line 527
	// line 502
	// line 17
	// line 527
	// line 17
	// line 527
	goto L_0392
	// line 528
	// line 131
	v18 := filepath.join(2, ".old_", 5, arg5)
	_ = v18
	// line 74
	v19 := os.removeAll(v18, 2, ".old_", 5, arg5)
	_ = v19
	// line 528
	// line 17
	// line 528
	goto L_0392
	// line 532
	return
	// line 495
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.CleanupStartupArtifacts
// Source: updater/staging.go:537 (VA: 0x140a68a00, Size: 3232 bytes)
func CleanupStartupArtifacts(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 537
	// line 538
	v1 := strings.TrimSpace(arg4, arg5, arg2, arg3)
	_ = v1
	// line 539
	goto L_007d
	// line 541
L_007d:
	v2 := ParseSemVer(arg4, arg5, arg2, arg3)
	_ = v2
	// line 543
	// line 544
	// line 550
	v3 := cleanAbsPath(arg0, arg1, _CleanupStartupArtifacts_func1, arg3, arg4, arg5)
	_ = v3
	// line 551
	// line 471
	v4 := filepath.Dir(v3, _CleanupStartupArtifacts_func1, arg3, arg4, arg5)
	_ = v4
	// line 552
	// line 131
	v5 := filepath.join(v4, 2, arg3, arg4, arg5)
	_ = v5
	// line 552
	v6 := os.Remove(v5, 2, arg3, arg4, arg5)
	_ = v6
	// line 545
	if v6 != nil {
		goto L_019f
	}
	goto L_01da
L_019f:
	// line 552
	// line 91
	v7 := os.underlyingErrorIs(v6, arg4, arg5)
	_ = v7
	// line 545
	// line 546
	// line 545
	// line 546
L_01da:
	// line 545
	if v7 == nil {
		goto L_01f9
	}
	// line 546
L_01f9:
	// line 553
	// line 131
	v8 := filepath.join(v6, 2, arg4, arg5)
	_ = v8
	// line 553
	v9 := os.Remove(v8, 2, arg4, arg5)
	_ = v9
	// line 545
	if v9 != nil {
		goto L_0253
	}
	goto L_028b
L_0253:
	// line 553
	// line 91
	v10 := os.underlyingErrorIs(v9, arg4, arg5)
	_ = v10
	// line 545
	// line 546
	// line 545
	// line 546
L_028b:
	// line 545
	if v10 == nil {
		goto L_02aa
	}
	if v6 != 0 {
		goto L_02aa
	}
	// line 546
L_02aa:
	// line 554
	// line 131
	v11 := filepath.join(v9, 2, arg4, arg5)
	_ = v11
	// line 554
	v12 := os.Remove(v11, 2, arg4, arg5)
	_ = v12
	// line 545
	if v12 != nil {
		goto L_0309
	}
	goto L_0341
L_0309:
	// line 554
	// line 91
	v13 := os.underlyingErrorIs(v12, arg4, arg5)
	_ = v13
	// line 545
	// line 546
	// line 545
	// line 546
L_0341:
	// line 545
	if v13 == nil {
		goto L_0360
	}
	if v9 != 0 {
		goto L_0360
	}
	// line 546
L_0360:
	// line 555
	v14 := cleanupOldInstallBackups(v3, v13, arg4, arg5)
	_ = v14
	// line 558
	v15 := ResolveMSIStagingDir(arg2, arg3, v13, arg4, arg5)
	_ = v15
	// line 559
	v16 := os.ReadDir(v15, v13, arg4, arg5)
	_ = v16
	// line 560
	// line 567
	goto L_0420
	// line 559
	// line 91
	v17 := os.underlyingErrorIs(arg4, arg5)
	_ = v17
	// line 561
	if v17 == nil {
		goto L_03f2
	}
	// line 562
	return
L_03f2:
	// line 564
	return
L_0408:
	// line 567
L_0420:
	// line 568
	// line 569
	v18 := strings.ToLower(arg4, arg5)
	_ = v18
	// line 570
	// line 131
	v19 := filepath.join(v18, 2, arg4, arg5)
	_ = v19
	// line 572
	// line 502
	// line 17
	// line 573
	// line 574
	// line 74
	v20 := os.removeAll(v19, 6878231801084803173, arg4, arg5)
	_ = v20
	// line 574
	// line 545
	if v20 != nil {
		goto L_0542
	}
	goto L_0577
L_0542:
	// line 74
	// line 91
	v21 := os.underlyingErrorIs(v20, arg4, arg5)
	_ = v21
	// line 545
	// line 546
	// line 545
	// line 546
L_0577:
	// line 545
	if v21 == nil {
		goto L_0596
	}
	if v12 != 0 {
		goto L_0596
	}
	// line 546
L_0596:
	// line 586
	// line 576
	goto L_0408
	// line 21
	goto L_05e0
L_05e0:
	// line 507
	// line 579
	if 0 != nil {
		goto L_0bac
	}
	// line 17
	goto L_061a
	// line 21
	// line 17
L_061a:
	// line 502
	// line 584
	// line 507
	// line 21
	goto L_0654
	goto L_0654
L_0654:
	// line 584
	// line 17
	goto L_0697
	// line 21
	// line 17
	// line 21
L_0697:
	// line 502
	// line 592
	// line 507
	// line 21
	goto L_06cf
	goto L_06cf
L_06cf:
	// line 592
	// line 17
	goto L_0708
	// line 21
L_0708:
	// line 502
	// line 600
	// line 507
	// line 21
	goto L_0728
	goto L_0728
L_0728:
	// line 600
	if 0 == nil {
		goto L_07da
	}
	// line 601
	v22 := time.Since("msi_update_helper_", v18, 8820069464308544558)
	_ = v22
	if v22 <= 60000000000 {
		goto L_07da
	}
	// line 602
	v23 := os.Remove(v19, 60000000000, v18, 8820069464308544558)
	_ = v23
	// line 545
	if v23 != nil {
		goto L_0789
	}
	goto L_07bb
L_0789:
	// line 602
	// line 91
	v24 := os.underlyingErrorIs(v23, v18, 8820069464308544558)
	_ = v24
	// line 545
	// line 546
	// line 545
	// line 546
L_07bb:
	// line 545
	if v24 == nil {
		goto L_07da
	}
	if v20 != 0 {
		goto L_07da
	}
	// line 546
L_07da:
	// line 586
	goto L_0408
	// line 593
	v25 := parseVersionFromArchiveFileName(arg5, v18, 8820069464308544558)
	_ = v25
	// line 594
	if 8820069464308544558 == nil {
		goto L_0837
	}
	// line 586
	// line 594
	goto L_0946
L_0837:
	if arg5 == nil {
		goto L_084c
	}
	goto L_0946
L_084c:
	// line 47
	// line 24
	if v25 == nil {
		goto L_08ef
	}
	// line 25
	if v25 <= nil {
		goto L_08e8
	}
	// line 47
	goto L_0940
L_08e8:
	goto L_0940
L_08ef:
	// line 30
	// line 31
	// line 30
	// line 31
	// line 47
	goto L_0940
	goto L_0940
	// line 36
	if arg5 == nil {
		goto L_093e
	}
	// line 37
	if arg5 <= nil {
		goto L_0937
	}
	// line 47
	goto L_0940
L_0937:
	goto L_0940
L_093e:
L_0940:
	// line 594
L_0946:
	// line 595
	v26 := os.Remove(v19, arg5, 8820069464308544558)
	_ = v26
	// line 545
	if v26 != nil {
		goto L_096e
	}
	goto L_09a0
L_096e:
	// line 595
	// line 91
	v27 := os.underlyingErrorIs(v26, arg5, 8820069464308544558)
	_ = v27
	// line 545
	// line 546
	// line 545
	// line 546
L_09a0:
	// line 545
	if v27 == nil {
		goto L_09bf
	}
	if v23 != 0 {
		goto L_09bf
	}
	// line 546
L_09bf:
	// line 586
	// line 597
	goto L_0408
	// line 585
	v28 := parseVersionFromMSIFileName(arg5, 8820069464308544558)
	_ = v28
	// line 586
	if 8820069464308544558 == nil {
		goto L_0a18
	}
	goto L_0b26
L_0a18:
	if arg5 == nil {
		goto L_0a2c
	}
	goto L_0b26
L_0a2c:
	// line 47
	// line 24
	// line 25
	// line 24
	if v28 == nil {
		goto L_0acf
	}
	// line 25
	if v28 <= nil {
		goto L_0ac8
	}
	// line 47
	goto L_0b20
L_0ac8:
	goto L_0b20
L_0acf:
	// line 30
	// line 31
	// line 47
	goto L_0b20
	goto L_0b20
	// line 36
	if arg5 == nil {
		goto L_0b1e
	}
	// line 37
	if arg5 <= nil {
		goto L_0b17
	}
	// line 47
	goto L_0b20
L_0b17:
	goto L_0b20
L_0b1e:
L_0b20:
	// line 586
L_0b26:
	// line 587
	v29 := os.Remove(v19, arg5, 8820069464308544558)
	_ = v29
	// line 545
	if v29 != nil {
		goto L_0b4e
	}
	goto L_0b80
L_0b4e:
	// line 587
	// line 91
	v30 := os.underlyingErrorIs(v29, arg5, 8820069464308544558)
	_ = v30
	// line 545
	// line 546
	// line 545
	// line 546
L_0b80:
	// line 545
	if v30 == nil {
		goto L_0b9f
	}
	if v26 != 0 {
		goto L_0b9f
	}
	// line 546
L_0b9f:
	// line 586
	// line 589
	goto L_0408
L_0bac:
	// line 580
	v31 := os.Remove(v19, arg5, 8820069464308544558)
	_ = v31
	// line 545
	if v31 != nil {
		goto L_0bc9
	}
	goto L_0bfb
L_0bc9:
	// line 580
	// line 91
	v32 := os.underlyingErrorIs(v31, arg5, 8820069464308544558)
	_ = v32
	// line 545
	// line 546
	// line 545
	// line 546
L_0bfb:
	// line 545
	if v32 == nil {
		goto L_0c1a
	}
	if v29 != 0 {
		goto L_0c1a
	}
	// line 546
L_0c1a:
	// line 586
	// line 581
	goto L_0408
	// line 607
	return
	// line 537
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.CleanupStartupArtifacts.func1
// Source: updater/staging.go:544 (VA: 0x140a6c9c0, Size: 192 bytes)
func _CleanupStartupArtifacts_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 544
	// line 545
	if arg0 != nil {
		goto L_0029
	}
	goto L_005f
L_0029:
	// line 544
	// line 545
	// line 91
	v1 := os.underlyingErrorIs(arg0, arg1, arg4, arg5)
	_ = v1
	// line 545
	// line 546
	// line 545
	// line 546
L_005f:
	// line 545
	if v1 == nil {
		goto L_008a
	}
	// line 546
L_008a:
	// line 548
	return
	// line 544
	goto L_0000
	return
}

// Symbol: as-auto-switcher/updater.StageAndVerifyAsset
// Source: updater/staging.go:614 (VA: 0x140a696a0, Size: 2336 bytes)
func StageAndVerifyAsset(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 614
	// line 615
	// line 614
	// line 615
	if arg2 != nil {
		goto L_00a8
	}
	// line 616
	// line 71
	// line 73
	// line 71
	v1 := NewClientWithConfig("1.5.10")
	_ = v1
	// line 619
L_00a8:
	// line 622
	v2 := strings.TrimSpace(v1)
	_ = v2
	v3 := strings.TrimSpace(v1)
	_ = v3
	// line 623
	v4 := ResolveStagingPathsForTarget()
	_ = v4
	goto L_0332
	// line 625
	v5 := ResolveStagingPaths()
	_ = v5
L_0332:
	// line 627
	if v5 != nil {
		goto L_08af
	}
	// line 632
	v6 := os.Stat()
	_ = v6
	// line 633
	v7 := verifyStagedCandidate()
	_ = v7
	if v7 == nil {
		goto L_07f0
	}
	// line 637
	v8 := os.Remove()
	_ = v8
	// line 640
	v9 := os.Remove()
	_ = v9
	// line 641
	v10 := v1.DownloadToFile(arg0, arg1)
	_ = v10
	if v10 != nil {
		goto L_0788
	}
	// line 646
	// line 647
	// line 649
	v11 := verifyStagedCandidate()
	_ = v11
	if v11 != nil {
		goto L_071b
	}
	// line 654
	v12 := os.Remove()
	_ = v12
	// line 655
	// line 438
	v13 := os.rename()
	_ = v13
	// line 655
	if v13 == nil {
		goto L_065c
	}
	// line 438
	// line 656
	v14 := os.Remove()
	_ = v14
	// line 657
	// line 655
	// line 657
	if v13 == nil {
		goto L_05b6
	}
	goto L_05b9
L_05b6:
L_05b9:
	// line 26
	v15 := fmt.errorf("promote staged asset: %w", 24, v13, 1)
	_ = v15
	if v15 != nil {
		goto L_0629
	}
	// line 31
	// line 65
	// line 657
L_0629:
	return
L_065c:
	// line 659
	// line 457
	v16 := filepath.Base(1)
	_ = v16
	// line 659
	v17 := CleanupStaleMSIStaging(v16, 1)
	_ = v17
	// line 661
	return
L_071b:
	// line 649
	// line 650
	v18 := os.Remove(v16, 1)
	_ = v18
	// line 651
	return
L_0788:
	// line 641
	// line 642
	v19 := os.Remove(v16, 1)
	_ = v19
	// line 643
	return
L_07f0:
	// line 634
	// line 457
	v20 := filepath.Base(v16, 1)
	_ = v20
	// line 634
	v21 := CleanupStaleMSIStaging(v20, 1)
	_ = v21
	// line 635
	return
L_08af:
	// line 628
	return
	// line 614
	goto L_0000
	return
}
