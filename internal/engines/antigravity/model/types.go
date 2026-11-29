// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/model/types.go).
package model

import (
	json "encoding/json/v2"
	"strings"
	"time"
)

type AccountState string

// taxonomyField size=40 bytes
type taxonomyField struct {
	name   string   // +0x0
	tokens []string // +0x10
}

// nestedTokenPayload size=64 bytes
type nestedTokenPayload struct {
	AccessToken  string `json:"access_token"`  // +0x0
	RefreshToken string `json:"refresh_token"` // +0x10
	TokenType    string `json:"token_type"`    // +0x20
	Expiry       string `json:"expiry"`        // +0x30
}

// TokenData size=184 bytes
type TokenData struct {
	AccessToken  string         `json:"access_token,omitempty"`   // +0x0
	RefreshToken string         `json:"refresh_token,omitempty"`  // +0x10
	IDToken      string         `json:"id_token,omitempty"`       // +0x20
	IDTokenEmail string         `json:"id_token_email,omitempty"` // +0x30
	Email        string         `json:"email,omitempty"`          // +0x40
	TokenType    string         `json:"token_type,omitempty"`     // +0x50
	Expiry       time.Time      `json:"expiry,omitempty"`         // +0x60
	AuthMethod   string         `json:"auth_method,omitempty"`    // +0x78
	ProjectID    string         `json:"project_id,omitempty"`     // +0x88
	IsGcpTos     *bool          `json:"is_gcp_tos,omitempty"`     // +0x98
	RawPayload   jsontext.Value `json:"-"`                        // +0xa0
}

// fullCredentialEnvelope size=184 bytes
type fullCredentialEnvelope struct {
	Token        *nestedTokenPayload `json:"token,omitempty"`          // +0x0
	AccessToken  string              `json:"access_token,omitempty"`   // +0x8
	RefreshToken string              `json:"refresh_token,omitempty"`  // +0x18
	TokenType    string              `json:"token_type,omitempty"`     // +0x28
	Expiry       any                 `json:"expiry,omitempty"`         // +0x38
	IDToken      jsontext.Value      `json:"id_token,omitempty"`       // +0x48
	IDTokenEmail jsontext.Value      `json:"id_token_email,omitempty"` // +0x60
	Email        jsontext.Value      `json:"email,omitempty"`          // +0x78
	AuthMethod   string              `json:"auth_method,omitempty"`    // +0x90
	ProjectID    string              `json:"project_id,omitempty"`     // +0xa0
	IsGcpTos     *bool               `json:"is_gcp_tos,omitempty"`     // +0xb0
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.(*TokenData).UnmarshalJSON
// Source: internal/engines/antigravity/model/types.go:63 (VA: 0x14039ba60, Size: 1984 bytes)
// Recovered signature: func([]uint8) error
func (r *TokenData) UnmarshalJSON(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 63
	// line 66
	// line 64
	// line 65
	// line 64
	// line 65
	v1 := strings.TrimSpace(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 66
	// line 67
	return
	// line 70
	v2 := new(struct{})
	_ = v2
	// line 111
	v3 := json.Unmarshal(arg1, arg2, arg3, v2, arg5)
	_ = v3
	// line 71
	if v3 != nil {
		goto L_0777
	}
	// line 76
	// line 77
	// line 79
	// line 111
	v4 := json.Unmarshal(r, arg5)
	_ = v4
	// line 82
	r.IDTokenEmail = 0
	// line 83
	// line 84
	// line 111
	v5 := json.Unmarshal(r.IDTokenEmail, arg5)
	_ = v5
	// line 84
	// line 111
	v6 := json.Unmarshal(v2, arg5)
	_ = v6
	// line 85
	// line 86
	v7 := SanitizeCloudCodeProjectID(r.AuthMethod, v2, arg5)
	_ = v7
	r.ProjectID = v7
	// line 87
	// line 88
	v8 := new(bool)
	_ = v8
	// line 89
	goto L_03e0
L_03e0:
	r.IsGcpTos = v8
	// line 94
	// line 93
	// line 94
	// line 95
	// line 96
	// line 97
	// line 98
	v9 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, r.TokenType)
	_ = v9
	// line 99
	r.Expiry = v9
	goto L_053c
	// line 100
	v10 := time.Parse("2006-01-02T15:04:05Z07:00", 25, r.TokenType)
	_ = v10
	// line 107
	// line 100
	goto L_053c
	// line 101
	r.Expiry = v10
L_053c:
	// line 107
	// line 108
	// line 107
	// line 108
	// line 110
	// line 111
	// line 113
	// line 114
	// line 116
	// line 267
	if r.Expiry != 0 {
		goto L_0739
	}
	// line 116
	// line 117
	// line 116
	// line 117
	// line 124
	// line 125
	// line 1364
	// line 1665
	// line 1364
	// line 125
	r.Expiry = 0
	// line 117
	goto L_0739
	// line 118
	// line 119
	v11 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35)
	_ = v11
	// line 120
	r.Expiry = v11
	goto L_0736
	// line 121
	v12 := time.Parse("2006-01-02T15:04:05Z07:00", 25)
	_ = v12
	// line 129
	// line 121
	goto L_0736
	// line 122
	r.Expiry = v12
L_0736:
	// line 129
L_0739:
	// line 130
	r.TokenType = r.TokenType
	// line 133
	return
L_0777:
	// line 72
	return
	// line 63
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.(*TokenData).MarshalJSON
// Source: internal/engines/antigravity/model/types.go:139 (VA: 0x14039c220, Size: 2016 bytes)
// Recovered signature: func() ([]uint8, error)
func (r *TokenData) MarshalJSON(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 139
	// line 140
	// line 145
	// line 267
	if r.Expiry != nil {
		goto L_004b
	}
	// line 145
	goto L_0070
L_004b:
	// line 146
	v1 := r.Expiry.Format("2006-01-02T15:04:05.999999999Z07:00", 35, arg5)
	_ = v1
	// line 149
L_0070:
	// line 154
	// line 159
	// line 160
	// line 159
	// line 150
	// line 154
	// line 155
	// line 159
	goto L_0171
L_0171:
	// line 161
	// line 159
	goto L_01db
L_01db:
	// line 162
	// line 159
	goto L_023f
L_023f:
	// line 163
	// line 159
	goto L_02a9
L_02a9:
	// line 164
	// line 159
	goto L_0311
L_0311:
	// line 165
	// line 166
	// line 165
	goto L_0387
L_0387:
	// line 167
	// line 165
	goto L_03f7
L_03f7:
	// line 168
	// line 165
	goto L_045b
L_045b:
	// line 169
	// line 165
	goto L_04bf
L_04bf:
	// line 159
	goto L_0514
L_0514:
	// line 172
	// line 150
	if r.Expiry != 0 {
		goto L_052e
	}
	// line 172
L_052e:
	// line 173
	goto L_0591
L_0591:
	// line 175
	// line 176
	goto L_0600
L_0600:
	// line 178
	// line 179
	goto L_0674
L_0674:
	// line 181
	v2 := SanitizeCloudCodeProjectID(r.ProjectID, r, 5, v1, r.AccessToken)
	_ = v2
	// line 182
	goto L_06f1
L_06f1:
	// line 184
	if r.IsGcpTos == nil {
		goto L_0761
	}
	// line 185
L_0761:
	// line 186
	v3 := json.Marshal(r.AuthMethod, "is_gcp_tos", 1)
	_ = v3
	// line 188
	return
	// line 140
	// line 141
	return
	// line 139
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.SanitizeCloudCodeProjectID
// Source: internal/engines/antigravity/model/types.go:198 (VA: 0x14039ca00, Size: 160 bytes)
func SanitizeCloudCodeProjectID(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 198
	// line 199
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 200
	// line 199
	// line 200
	v2 := strings.EqualFold(v1, "null", 4, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_005b
	}
	v3 := strings.EqualFold(v1, "undefined", 9, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_0065
	}
L_005b:
	// line 201
	return
L_0065:
	// line 203
	return
	// line 198
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.(*TokenData).NeedsRefresh
// Source: internal/engines/antigravity/model/types.go:208 (VA: 0x14039caa0, Size: 288 bytes)
// Recovered signature: func(time.Time) bool
func (r *TokenData) NeedsRefresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 208
	// line 209
	if r == nil {
		goto L_00c9
	}
	// line 212
	v1 := strings.TrimSpace(r.AccessToken, arg3, arg4, arg5)
	_ = v1
	// line 215
	// line 267
	if r.Expiry != 0 {
		goto L_006f
	}
	// line 215
	// line 216
	return
L_006f:
	// line 218
	v2 := arg1.Add(arg2, arg3, 900000000000, arg4, arg5)
	_ = v2
	v3 := r.Expiry.After(v2, arg3)
	_ = v3
	return
	// line 213
	return
L_00c9:
	// line 210
	return
	// line 208
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.(*TokenData).UpdateCloudCodeContext
// Source: internal/engines/antigravity/model/types.go:222 (VA: 0x14039cbc0, Size: 448 bytes)
// Recovered signature: func(string, *bool) bool
func (r *TokenData) UpdateCloudCodeContext(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 222
	// line 223
	if r == nil {
		goto L_017d
	}
	// line 227
	v1 := SanitizeCloudCodeProjectID(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 228
	goto L_0092
	// line 227
	// line 228
	// line 229
	// line 228
	// line 229
L_0092:
	// line 228
	if r.ProjectID == nil {
		goto L_00c7
	}
	// line 229
	r.ProjectID = v1
	// line 230
	goto L_00d2
L_00c7:
	// line 228
	goto L_00d2
	// line 233
L_00d2:
	// line 232
	if arg3 == nil {
		goto L_0145
	}
	// line 233
	if r.IsGcpTos == nil {
		goto L_00f4
	}
	// line 240
	// line 233
	goto L_0148
L_00f4:
	// line 234
	v2 := new(bool)
	_ = v2
	// line 235
	goto L_0137
L_0137:
	r.IsGcpTos = v2
	// line 236
	goto L_0148
L_0145:
	// line 240
L_0148:
	// line 239
	if 1 == nil {
		goto L_0177
	}
	// line 240
L_0177:
	// line 242
	return
L_017d:
	// line 224
	return
	// line 222
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.(*TokenData).IsValid
// Source: internal/engines/antigravity/model/types.go:246 (VA: 0x14039cd80, Size: 128 bytes)
// Recovered signature: func() bool
func (r *TokenData) IsValid(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 246
	// line 247
	if r == nil {
		goto L_0051
	}
	// line 250
	v1 := strings.TrimSpace(r.AccessToken, arg3, arg4, arg5)
	_ = v1
	goto L_004b
	v2 := strings.TrimSpace(r.RefreshToken, r, arg3, arg4, arg5)
	_ = v2
L_004b:
	return
L_0051:
	// line 248
	return
	// line 246
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/model.(*TokenData).UpdateTokens
// Source: internal/engines/antigravity/model/types.go:255 (VA: 0x14039ce00, Size: 384 bytes)
// Recovered signature: func(string, string, string, time.Time)
func (r *TokenData) UpdateTokens(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 255
	// line 256
	if r == nil {
		goto L_0115
	}
	// line 259
	if arg2 == nil {
		goto L_004f
	}
	// line 260
	r.AccessToken = arg1
L_004f:
	// line 262
	if arg4 == nil {
		goto L_0076
	}
	// line 263
	r.RefreshToken = arg3
L_0076:
	// line 265
	if arg6 == nil {
		goto L_009c
	}
	// line 266
	r.IDToken = arg5
L_009c:
	// line 267
	// line 268
	goto L_00b7
	// line 269
L_00b7:
	goto L_00e4
L_00e4:
	// line 271
	r.RawPayload = 0
	// line 272
	return
L_0115:
	// line 257
	return
	// line 255
	goto L_0000
	return
}
