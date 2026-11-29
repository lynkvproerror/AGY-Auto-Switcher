// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/shared/themes.go).
package shared

import (
	"as-auto-switcher/internal/core/preferences"
	"fyne.io/fyne/v2/theme"
	"strings"
)

// LightTheme size=0 bytes
type LightTheme struct {
}

// WarmTheme size=0 bytes
type WarmTheme struct {
}

// DarkTheme size=0 bytes
type DarkTheme struct {
}

// Symbol: as-auto-switcher/ui/shared.GetThemePalette
// Source: ui/shared/themes.go:103 (VA: 0x140a1db40, Size: 320 bytes)
func GetThemePalette(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 103
	// line 104
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 107
	// line 108
	return
	// line 105
	// line 106
	return
	// line 110
	return
	// line 103
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*DarkTheme).Color
// Source: ui/shared/themes.go:119 (VA: 0x140a1dc80, Size: 768 bytes)
// Recovered signature: func(v2.ThemeColorName, v2.ThemeVariant) color.Color
func (r *DarkTheme) Color(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 119
	// line 120
	// line 125
	if arg2 > 6 {
		goto L_00ae
	}
	// line 135
	if arg2 != 5 {
		goto L_0069
	}
	// line 136
	return
L_0069:
	// line 120
	// line 125
	if arg2 != 6 {
		goto L_0245
	}
	// line 126
	return
L_00ae:
	// line 129
	if arg2 != 7 {
		goto L_0175
	}
	// line 130
	return
	// line 131
	// line 132
	return
	// line 133
	// line 134
	return
L_0175:
	// line 121
	if arg2 != 10 {
		goto L_01f5
	}
	// line 122
	return
	// line 127
	// line 128
	return
L_01f5:
	// line 123
	if arg2 != 15 {
		goto L_0245
	}
	// line 124
	return
L_0245:
	// line 44
	// line 125
	// line 45
	v1 := theme.setupDefaultTheme(arg2, arg3, arg4, arg5)
	_ = v1
	// line 138
	// line 49
	// line 138
	goto L_02b5
L_02b5:
	return
	// line 119
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*DarkTheme).Font
// Source: ui/shared/themes.go:142 (VA: 0x140a1df80, Size: 320 bytes)
// Recovered signature: func(v2.TextStyle) v2.Resource
func (r *DarkTheme) Font(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 142
	// line 44
	// line 45
	v1 := theme.setupDefaultTheme(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 49
	// line 143
	goto L_0096
L_0096:
	return
	// line 142
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*DarkTheme).Icon
// Source: ui/shared/themes.go:146 (VA: 0x140a1e0c0, Size: 192 bytes)
// Recovered signature: func(v2.ThemeIconName) v2.Resource
func (r *DarkTheme) Icon(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 146
	// line 44
	// line 45
	v1 := theme.setupDefaultTheme(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 147
	// line 49
	// line 147
	goto L_0089
L_0089:
	return
	// line 146
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*DarkTheme).Size
// Source: ui/shared/themes.go:150 (VA: 0x140a1e180, Size: 96 bytes)
// Recovered signature: func(v2.ThemeSizeName) float32
func (r *DarkTheme) Size(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 150
	// line 151
	v1 := compactThemeSize(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 150
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*LightTheme).Color
// Source: ui/shared/themes.go:159 (VA: 0x140a1e1e0, Size: 768 bytes)
// Recovered signature: func(v2.ThemeColorName, v2.ThemeVariant) color.Color
func (r *LightTheme) Color(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 159
	// line 160
	// line 165
	if arg2 > 6 {
		goto L_00ae
	}
	// line 175
	if arg2 != 5 {
		goto L_0069
	}
	// line 176
	return
L_0069:
	// line 160
	// line 165
	if arg2 != 6 {
		goto L_0245
	}
	// line 166
	return
L_00ae:
	// line 169
	if arg2 != 7 {
		goto L_0175
	}
	// line 170
	return
	// line 171
	// line 172
	return
	// line 173
	// line 174
	return
L_0175:
	// line 161
	if arg2 != 10 {
		goto L_01f5
	}
	// line 162
	return
	// line 167
	// line 168
	return
L_01f5:
	// line 163
	if arg2 != 15 {
		goto L_0245
	}
	// line 164
	return
L_0245:
	// line 44
	// line 165
	// line 45
	v1 := theme.setupDefaultTheme(arg2, arg3, arg4, arg5)
	_ = v1
	// line 178
	// line 49
	// line 178
	goto L_02b5
L_02b5:
	return
	// line 159
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*LightTheme).Font
// Source: ui/shared/themes.go:182 (VA: 0x140a1e4e0, Size: 320 bytes)
// Recovered signature: func(v2.TextStyle) v2.Resource
func (r *LightTheme) Font(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 182
	// line 44
	// line 45
	v1 := theme.setupDefaultTheme(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 49
	// line 183
	goto L_0096
L_0096:
	return
	// line 182
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*LightTheme).Icon
// Source: ui/shared/themes.go:186 (VA: 0x140a1e620, Size: 192 bytes)
// Recovered signature: func(v2.ThemeIconName) v2.Resource
func (r *LightTheme) Icon(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 186
	// line 44
	// line 45
	v1 := theme.setupDefaultTheme(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 187
	// line 49
	// line 187
	goto L_0089
L_0089:
	return
	// line 186
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*LightTheme).Size
// Source: ui/shared/themes.go:190 (VA: 0x140a1e6e0, Size: 96 bytes)
// Recovered signature: func(v2.ThemeSizeName) float32
func (r *LightTheme) Size(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 190
	// line 191
	v1 := compactThemeSize(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 190
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*WarmTheme).Color
// Source: ui/shared/themes.go:199 (VA: 0x140a1e740, Size: 768 bytes)
// Recovered signature: func(v2.ThemeColorName, v2.ThemeVariant) color.Color
func (r *WarmTheme) Color(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 199
	// line 200
	// line 205
	if arg2 > 6 {
		goto L_00ae
	}
	// line 215
	if arg2 != 5 {
		goto L_0069
	}
	// line 216
	return
L_0069:
	// line 200
	// line 205
	if arg2 != 6 {
		goto L_0245
	}
	// line 206
	return
L_00ae:
	// line 209
	if arg2 != 7 {
		goto L_0175
	}
	// line 210
	return
	// line 211
	// line 212
	return
	// line 213
	// line 214
	return
L_0175:
	// line 201
	if arg2 != 10 {
		goto L_01f5
	}
	// line 202
	return
	// line 207
	// line 208
	return
L_01f5:
	// line 203
	if arg2 != 15 {
		goto L_0245
	}
	// line 204
	return
L_0245:
	// line 44
	// line 205
	// line 45
	v1 := theme.setupDefaultTheme(arg2, arg3, arg4, arg5)
	_ = v1
	// line 218
	// line 49
	// line 218
	goto L_02b5
L_02b5:
	return
	// line 199
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*WarmTheme).Font
// Source: ui/shared/themes.go:222 (VA: 0x140a1ea40, Size: 320 bytes)
// Recovered signature: func(v2.TextStyle) v2.Resource
func (r *WarmTheme) Font(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 222
	// line 44
	// line 45
	v1 := theme.setupDefaultTheme(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 49
	// line 223
	goto L_0096
L_0096:
	return
	// line 222
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*WarmTheme).Icon
// Source: ui/shared/themes.go:226 (VA: 0x140a1eb80, Size: 192 bytes)
// Recovered signature: func(v2.ThemeIconName) v2.Resource
func (r *WarmTheme) Icon(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 226
	// line 44
	// line 45
	v1 := theme.setupDefaultTheme(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 227
	// line 49
	// line 227
	goto L_0089
L_0089:
	return
	// line 226
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.(*WarmTheme).Size
// Source: ui/shared/themes.go:230 (VA: 0x140a1ec40, Size: 96 bytes)
// Recovered signature: func(v2.ThemeSizeName) float32
func (r *WarmTheme) Size(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 230
	// line 231
	v1 := compactThemeSize(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 230
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.compactThemeSize
// Source: ui/shared/themes.go:234 (VA: 0x140a1eca0, Size: 320 bytes)
func compactThemeSize(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 234
	// line 238
	if arg1 != 4 {
		goto L_0027
	}
	goto L_007e
L_0027:
	if arg1 != 10 {
		goto L_0052
	}
	// line 239
	return
L_0052:
	// line 236
	if arg1 != 12 {
		goto L_007e
	}
	// line 237
	return
L_007e:
	// line 44
	// line 238
	// line 45
	v1 := theme.setupDefaultTheme(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 241
	// line 49
	// line 241
	goto L_00f0
L_00f0:
	return
	// line 234
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.NewThemeInstance
// Source: ui/shared/themes.go:245 (VA: 0x140a1ede0, Size: 160 bytes)
func NewThemeInstance(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 245
	// line 246
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 249
	// line 250
	return
	// line 247
	// line 248
	return
	// line 252
	return
	// line 245
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.LoadUIPreferences
// Source: ui/shared/themes.go:257 (VA: 0x140a1ee80, Size: 64 bytes)
func LoadUIPreferences(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 257
	// line 258
	v1 := preferences.LoadUIPreferences(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 257
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui/shared.SaveUIPreferences
// Source: ui/shared/themes.go:262 (VA: 0x140a1eec0, Size: 96 bytes)
func SaveUIPreferences(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 262
	// line 263
	v1 := preferences.SaveUIPreferences(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 262
	goto L_0000
	return
}
