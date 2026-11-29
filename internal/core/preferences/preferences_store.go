// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/core/preferences/preferences_store.go).
package preferences

import (
	json_encoding "encoding/json"
	json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// UIPreferences size=64 bytes
type UIPreferences struct {
	Theme           string `json:"theme"`                       // +0x0
	MaskAccounts    bool   `json:"mask_accounts"`               // +0x10
	AutoSwitch      *bool  `json:"auto_switch,omitempty"`       // +0x18
	CodexAutoSwitch *bool  `json:"codex_auto_switch,omitempty"` // +0x20
	AlwaysOnTop     *bool  `json:"always_on_top,omitempty"`     // +0x28
	Language        string `json:"language,omitempty"`          // +0x30
}

// Symbol: as-auto-switcher/internal/core/preferences.(*UIPreferences).IsAutoSwitchEnabled
// Source: internal/core/preferences/preferences_store.go:49 (VA: 0x140a01240, Size: 32 bytes)
// Recovered signature: func() bool
func (r *UIPreferences) IsAutoSwitchEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 49
	if r == nil {
		goto L_0012
	}
	if r.AutoSwitch == nil {
		goto L_0012
	}
	// line 52
	return
L_0012:
	// line 50
	return
}

// Symbol: as-auto-switcher/internal/core/preferences.(*UIPreferences).IsCodexAutoSwitchEnabled
// Source: internal/core/preferences/preferences_store.go:57 (VA: 0x140a01260, Size: 32 bytes)
// Recovered signature: func() bool
func (r *UIPreferences) IsCodexAutoSwitchEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 57
	if r == nil {
		goto L_0012
	}
	if r.CodexAutoSwitch == nil {
		goto L_0012
	}
	// line 60
	return
L_0012:
	// line 58
	return
}

// Symbol: as-auto-switcher/internal/core/preferences.LoadUIPreferences
// Source: internal/core/preferences/preferences_store.go:64 (VA: 0x140a01280, Size: 1632 bytes)
func LoadUIPreferences(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 65
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 69
	v2 := os.ReadFile(arg0, arg1, 24, arg3, arg4, arg5)
	_ = v2
	// line 70
	// line 65
	if arg3 == nil {
		goto L_0216
	}
	// line 69
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v3
	// line 71
	if v3 != nil {
		goto L_0132
	}
	// line 74
	// line 70
	// line 74
	if arg3 == nil {
		goto L_00b0
	}
	goto L_00b3
L_00b0:
L_00b3:
	// line 26
	v4 := fmt.errorf("failed reading ui preferences: %w", 33, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_0121
	}
	// line 31
	// line 65
	// line 74
L_0121:
	return
L_0132:
	// line 40
	v5 := new(bool)
	_ = v5
	// line 41
	v6 := new(bool)
	_ = v6
	// line 42
	v7 := new(bool)
	_ = v7
	// line 38
	// line 39
	// line 40
	// line 41
	// line 42
	// line 40
	goto L_01ea
	// line 41
	// line 42
L_01ea:
	// line 40
	// line 41
	// line 42
	// line 43
	// line 72
	return
L_0216:
	// line 69
	// line 77
	v8 := strings.TrimSpace(64, v7, v6, arg5)
	_ = v8
	// line 40
	v9 := new(bool)
	_ = v9
	// line 41
	v10 := new(bool)
	_ = v10
	// line 42
	v11 := new(bool)
	_ = v11
	// line 38
	// line 39
	// line 40
	// line 41
	// line 42
	// line 40
	goto L_0308
	// line 41
	// line 42
L_0308:
	// line 40
	// line 41
	// line 42
	// line 43
	// line 78
	return
	// line 81
	// line 111
	v12 := json.Unmarshal(64, arg5)
	_ = v12
	// line 82
	if v12 != nil {
		goto L_054a
	}
	// line 86
	// line 87
	// line 90
	// line 91
	v13 := new(bool)
	_ = v13
	goto L_045a
L_045a:
	// line 94
	// line 95
	v14 := new(bool)
	_ = v14
	goto L_04a4
L_04a4:
	// line 98
	// line 99
	v15 := new(bool)
	_ = v15
	goto L_04ec
L_04ec:
	// line 102
	// line 103
	// line 106
	return
L_054a:
	// line 40
	v16 := new(bool)
	_ = v16
	// line 41
	v17 := new(bool)
	_ = v17
	// line 42
	v18 := new(bool)
	_ = v18
	// line 38
	// line 39
	// line 40
	// line 41
	// line 42
	// line 40
	goto L_0608
	// line 41
	// line 42
L_0608:
	// line 40
	// line 41
	// line 42
	// line 43
	// line 83
	return
	// line 64
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/preferences.SaveUIPreferences
// Source: internal/core/preferences/preferences_store.go:110 (VA: 0x140a018e0, Size: 2112 bytes)
func SaveUIPreferences(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 110
	// line 111
	// line 110
	// line 111
	if arg2 != nil {
		goto L_013a
	}
	// line 112
	// line 40
	v1 := new(bool)
	_ = v1
	// line 41
	v2 := new(bool)
	_ = v2
	// line 42
	v3 := new(bool)
	_ = v3
	// line 38
	// line 39
	// line 40
	// line 41
	// line 42
	// line 40
	goto L_0108
	// line 41
	// line 42
L_0108:
	// line 40
	// line 41
	// line 42
	// line 43
	// line 114
L_013a:
	v4 := strings.TrimSpace(arg0, arg1, 64, arg3, v3, arg5)
	_ = v4
	// line 118
	// line 471
	v5 := filepath.Dir(arg0, arg1, 24, arg3, v3, arg5)
	_ = v5
	// line 119
	v6 := os.MkdirAll(v5, 493, arg3, v3, arg5)
	_ = v6
	// line 114
	if v6 == nil {
		goto L_0283
	}
	// line 119
	// line 120
	// line 119
	// line 120
	if v6 == nil {
		goto L_01fd
	}
	goto L_0200
L_01fd:
L_0200:
	// line 26
	v7 := fmt.errorf("failed creating directory for ui preferences %s: %w", 51, v6, 2, arg5)
	_ = v7
	if v7 != nil {
		goto L_0270
	}
	// line 31
	// line 65
	// line 120
L_0270:
	return
L_0283:
	// line 123
	v8 := os.CreateTemp(v5, ".ui_preferences_tmp_*.json", 26, 2, arg5)
	_ = v8
	// line 124
	// line 125
	// line 26
	v9 := fmt.errorf("failed creating temporary preferences file: %w", 46, ".ui_preferences_tmp_*.json", 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_0321
	}
	// line 31
	// line 65
	// line 125
L_0321:
	return
	// line 123
	// line 63
	// line 127
	// line 129
	// line 130
	// line 137
	// line 125
	// line 126
	// line 127
	// line 138
	// line 170
	// line 171
	// line 139
	var recv10 any
	v10 := recv10.Encode(64, _SaveUIPreferences_func1, arg5)
	_ = v10
	if v10 == nil {
		goto L_04f6
	}
	// line 140
	if v10 == nil {
		goto L_045f
	}
L_045f:
	// line 26
	v11 := fmt.errorf("failed encoding ui preferences: %w", 34, 64, 1, arg5)
	_ = v11
	if v11 != nil {
		goto L_04c7
	}
	// line 31
	// line 65
	// line 140
L_04c7:
	return
L_04f6:
	// line 143
	var recv12 any
	v12 := recv12.Sync(16, 1, arg5)
	_ = v12
	if v12 == nil {
		goto L_05b5
	}
	// line 144
	if v12 == nil {
		goto L_051d
	}
L_051d:
	// line 26
	v13 := fmt.errorf("failed flushing temporary preferences file: %w", 46, 1, arg5)
	_ = v13
	if v13 != nil {
		goto L_0585
	}
	// line 31
	// line 65
	// line 144
L_0585:
	return
L_05b5:
	// line 24
	var recv14 any
	v14 := recv14.close(16, 1, arg5)
	_ = v14
	// line 147
	if v14 == nil {
		goto L_0675
	}
	// line 148
	if v14 == nil {
		goto L_05dd
	}
L_05dd:
	// line 26
	v15 := fmt.errorf("failed closing temporary preferences file: %w", 45, 16, 1, arg5)
	_ = v15
	if v15 != nil {
		goto L_0645
	}
	// line 31
	// line 65
	// line 148
L_0645:
	return
L_0675:
	// line 438
	v16 := os.rename(arg0, arg1, 1, arg5)
	_ = v16
	// line 151
	if v16 == nil {
		goto L_06ca
	}
	// line 152
	v17 := os.Remove(arg0, arg1, 1, arg5)
	_ = v17
	// line 438
	v18 := os.rename(arg0, arg1, 1, arg5)
	_ = v18
	// line 153
	if v18 != nil {
		goto L_06fa
	}
L_06ca:
	// line 158
	// line 159
	return
L_06fa:
	// line 438
	// line 154
	// line 153
	// line 154
	if 16 == nil {
		goto L_074e
	}
	goto L_0751
L_074e:
L_0751:
	// line 26
	v19 := fmt.errorf("failed replacing preferences file %s: %w", 40, 16, 2, arg5)
	_ = v19
	if v19 != nil {
		goto L_07c1
	}
	// line 31
	// line 65
	// line 154
L_07c1:
	return
	return
	// line 110
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/core/preferences.SaveUIPreferences.func1
// Source: internal/core/preferences/preferences_store.go:130 (VA: 0x140a02120, Size: 96 bytes)
func _SaveUIPreferences_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 130
	// line 131
	// line 130
	// line 132
	// line 21
	// line 130
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 133
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 135
	return
	// line 130
	goto L_0000
	return
}
