// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/core/i18n/dictionary.go).
package i18n

import (
	json "encoding/json/v2"
	"strings"
)

// Symbol: as-auto-switcher/internal/core/i18n.init.0
// Source: internal/core/i18n/dictionary.go:201 (VA: 0x1401b2a20, Size: 2016 bytes)
func init() {
L_0000:
	// line 201
	// line 202
	// line 111
	v1 := json.Unmarshal(arg4, arg5)
	_ = v1
	// line 202
	if v1 != nil {
		goto L_079b
	}
	// line 205
	// line 206
	// line 207
	// line 208
	// line 209
	// line 210
	// line 211
	// line 212
	// line 206
	// line 205
	// line 206
	// line 207
	// line 208
	// line 209
	// line 210
	// line 211
	// line 212
	// line 213
	// line 205
	// line 213
	// line 205
	// line 206
	// line 207
	// line 208
	// line 209
	// line 210
	// line 211
	// line 212
	// line 213
	// line 214
	// line 215
	// line 216
	// line 217
	// line 218
	// line 219
	// line 220
	// line 214
	// line 215
	// line 216
	// line 217
	// line 218
	// line 219
	// line 220
	// line 221
	// line 222
	// line 223
	// line 224
	// line 225
	// line 226
	// line 222
	// line 214
	// line 221
	// line 222
	// line 223
	// line 224
	// line 225
	// line 226
	// line 214
	// line 215
	// line 216
	// line 217
	// line 218
	// line 219
	// line 220
	// line 221
	// line 222
	// line 223
	// line 224
	// line 225
	// line 226
	// line 228
	// line 111
	v2 := json.Unmarshal(arg5)
	_ = v2
	// line 228
	if v2 != nil {
		goto L_0765
	}
	// line 231
	// line 232
	// line 233
	// line 234
	// line 235
	// line 236
	// line 237
	// line 238
	// line 231
	// line 232
	// line 233
	// line 234
	// line 235
	// line 236
	// line 237
	// line 238
	// line 239
	// line 231
	// line 239
	// line 231
	// line 232
	// line 233
	// line 234
	// line 235
	// line 236
	// line 237
	// line 238
	// line 239
	// line 240
	// line 241
	// line 242
	// line 243
	// line 244
	// line 245
	// line 246
	// line 240
	// line 241
	// line 242
	// line 243
	// line 244
	// line 245
	// line 246
	// line 247
	// line 248
	// line 249
	// line 250
	// line 251
	// line 252
	// line 240
	// line 247
	// line 248
	// line 249
	// line 250
	// line 251
	// line 252
	// line 240
	// line 241
	// line 242
	// line 243
	// line 244
	// line 245
	// line 246
	// line 247
	// line 248
	// line 249
	// line 250
	// line 251
	// line 252
	// line 253
	return
L_0765:
	// line 229
	s3 := 35 + 1
	_ = s3
L_079b:
	// line 203
	s4 := s3 + 35 + s3 + s3 + 1
	_ = s4
	// line 201
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/i18n.Current
// Source: internal/core/i18n/dictionary.go:266 (VA: 0x1401b3200, Size: 320 bytes)
func Current(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 266
	// line 267
	v1 := GetCurrentLocale(arg1, 306, arg3, arg4, arg5)
	_ = v1
	// line 258
	// line 267
	goto L_0085
L_0085:
	// line 268
	goto L_00aa
L_00a2:
L_00aa:
	// line 269
	// line 1264
	v2 := strings.Index(306, "ui_test.go", 10, arg4, arg5)
	_ = v2
	// line 63
	// line 270
	if v2 < nil {
		goto L_00a2
	}
	// line 271
	// line 276
	return
	// line 266
	goto L_0000
	return
}
