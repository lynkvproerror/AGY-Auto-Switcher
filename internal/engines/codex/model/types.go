// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/model/types.go).
package model

import (
	"crypto/sha256"
	"encoding/base64"
	json_encoding "encoding/json"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

type SwitchSource string

type AccountState string

type Switcher interface {
	IsBusy() // sig: () bool
	Run()    // sig: (context.Context, SwitchRequest) (SwitchResult, error)
}

// SessionHint size=32 bytes
type SessionHint struct {
	ThreadID string // +0x0
	TurnID   string // +0x10
}

// RestartInfo size=32 bytes
type RestartInfo struct {
	PID      int       // +0x0
	IssuedAt time.Time // +0x8
}

// SwitchRequest size=64 bytes
type SwitchRequest struct {
	Source          SwitchSource  // +0x0
	CandidateEmails []string      // +0x10
	QuotaHints      []SessionHint // +0x28
}

// CaptureRequest size=40 bytes
type CaptureRequest struct {
	CapturedAtMS   int64         // +0x0
	DesktopRunning bool          // +0x8
	QuotaHints     []SessionHint // +0x10
}

// SessionSnapshot size=40 bytes
type SessionSnapshot struct {
	CapturedAtMS  int64           `json:"captured_at_ms"`  // +0x0
	WindowStartMS int64           `json:"window_start_ms"` // +0x8
	Targets       []SessionTarget `json:"targets"`         // +0x10
}

// CredentialSwitchResult size=40 bytes
type CredentialSwitchResult struct {
	Noop                bool        // +0x0
	CredentialInstalled bool        // +0x1
	Restart             RestartInfo // +0x8
}

// CandidateRejection size=48 bytes
type CandidateRejection struct {
	Email   string // +0x0
	Code    string // +0x10
	Message string // +0x20
}

// CodexTokens size=64 bytes
type CodexTokens struct {
	AccessToken  string `json:"access_token"`  // +0x0
	RefreshToken string `json:"refresh_token"` // +0x10
	IDToken      string `json:"id_token"`      // +0x20
	AccountID    string `json:"account_id"`    // +0x30
}

// CodexAuthJson size=104 bytes
type CodexAuthJson struct {
	OpenAIAPIKey *string     `json:"OPENAI_API_KEY"` // +0x0
	AuthMode     string      `json:"auth_mode"`      // +0x8
	LastRefresh  string      `json:"last_refresh"`   // +0x18
	Tokens       CodexTokens `json:"tokens"`         // +0x28
}

// DesktopPaths size=64 bytes
type DesktopPaths struct {
	CodexHome     string // +0x0
	AuthPath      string // +0x10
	CatalogDBPath string // +0x20
	HistoryDBPath string // +0x30
}

// SendResult size=64 bytes
type SendResult struct {
	ThreadID string // +0x0
	Outcome  string // +0x10
	Stage    string // +0x20
	Error    string // +0x30
}

// SessionTarget size=72 bytes
type SessionTarget struct {
	ThreadID         string `json:"thread_id"`           // +0x0
	TurnID           string `json:"turn_id"`             // +0x10
	LastActivityAtMS int64  `json:"last_activity_at_ms"` // +0x20
	ActivityBasis    string `json:"activity_basis"`      // +0x28
	Reason           string `json:"reason"`              // +0x38
}

// DispatchReport size=56 bytes
type DispatchReport struct {
	Total     int          // +0x0
	Sent      int          // +0x8
	Failed    int          // +0x10
	Cancelled int          // +0x18
	Results   []SendResult // +0x20
}

// SessionCandidate size=96 bytes
type SessionCandidate struct {
	ThreadID         string         // +0x0
	LatestTurnID     string         // +0x10
	LatestTurnStatus string         // +0x20
	LatestError      jsontext.Value // +0x30
	LastEventAtMS    int64          // +0x48
	ActivityBasis    string         // +0x50
}

// SwitchResult size=104 bytes
type SwitchResult struct {
	OperationID         string           // +0x0
	TargetEmail         string           // +0x10
	Noop                bool             // +0x20
	CredentialInstalled bool             // +0x21
	Snapshot            *SessionSnapshot // +0x28
	Dispatch            DispatchReport   // +0x30
}

// CodexJWTClaims size=88 bytes
type CodexJWTClaims struct {
	Email         string `json:"email"`          // +0x0
	Name          string `json:"name"`           // +0x10
	EmailVerified bool   `json:"email_verified"` // +0x20
	Exp           int64  `json:"exp"`            // +0x28
	Iat           int64  `json:"iat"`            // +0x30
	Iss           string `json:"iss"`            // +0x38
	Sub           string `json:"sub"`            // +0x48
}

// PreparedTarget size=80 bytes
type PreparedTarget struct {
	Email          string // +0x0
	AccountID      string // +0x10
	Revision       uint64 // +0x20
	Generation     string // +0x28
	Fingerprint    string // +0x38
	Noop           bool   // +0x48
	DesktopRunning bool   // +0x49
}

// SwitchProgress size=96 bytes
type SwitchProgress struct {
	OperationID string // +0x0
	Stage       string // +0x10
	TargetEmail string // +0x20
	ThreadID    string // +0x30
	Total       int    // +0x40
	Processed   int    // +0x48
	Sent        int    // +0x50
	Failed      int    // +0x58
}

// CodexAccountEnvelope size=144 bytes
type CodexAccountEnvelope struct {
	Email      string         `json:"email"`                 // +0x0
	Status     string         `json:"status"`                // +0x10
	PlanType   string         `json:"plan_type"`             // +0x20
	SavedAt    time.Time      `json:"saved_at"`              // +0x30
	AuthData   jsontext.Value `json:"auth_data"`             // +0x48
	CreatedAt  time.Time      `json:"created_at"`            // +0x60
	Revision   uint64         `json:"revision"`              // +0x78
	Generation string         `json:"credential_generation"` // +0x80
}

// Symbol: as-auto-switcher/internal/engines/codex/model.ValidateAuth
// Source: internal/engines/codex/model/types.go:34 (VA: 0x140636100, Size: 672 bytes)
func ValidateAuth(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 34
	// line 36
	// line 35
	v1 := new(struct{})
	_ = v1
	// line 36
	v2 := strings.TrimSpace(v1, arg0, arg1, arg3, arg4, arg5)
	_ = v2
	v3 := strings.TrimSpace(v2, arg0, arg1, arg3, arg4, arg5)
	_ = v3
	// line 65
	// line 37
	return
	// line 111
	v4 := json.Unmarshal(arg0, arg1, arg2, v1, 16)
	_ = v4
	// line 39
	if v4 != nil {
		goto L_0221
	}
	// line 42
	// line 43
	// line 65
	// line 44
	return
	// line 46
	v5 := ExtractEmailFromJWT(16)
	_ = v5
	// line 47
	if 0 == nil {
		goto L_0203
	}
	// line 48
	return
L_0203:
	// line 50
	return
L_0221:
	// line 65
	// line 40
	return
	// line 36
	// line 34
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.CredentialGeneration
// Source: internal/engines/codex/model/types.go:53 (VA: 0x1406363a0, Size: 352 bytes)
func CredentialGeneration(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 53
	// line 55
	// line 54
	// line 55
	v1 := json_encoding.Compact(arg0, arg1, arg2, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0075
	}
	// line 58
	// line 55
	goto L_00aa
L_0075:
	// line 60
	// line 56
	// line 60
L_00aa:
	// line 58
	v2 := sha256.Sum256(arg0, arg5)
	_ = v2
	v3 := fmt.Sprintf("%x", 2, 1, arg5)
	_ = v3
	return
	// line 60
	// line 53
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.(*CodexTokens).IsValid
// Source: internal/engines/codex/model/types.go:71 (VA: 0x140636500, Size: 128 bytes)
// Recovered signature: func() bool
func (r *CodexTokens) IsValid(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 71
	// line 72
	if r == nil {
		goto L_0051
	}
	// line 75
	v1 := strings.TrimSpace(r.AccessToken, arg3, arg4, arg5)
	_ = v1
	goto L_004b
	v2 := strings.TrimSpace(r.RefreshToken, r, arg3, arg4, arg5)
	_ = v2
L_004b:
	return
L_0051:
	// line 73
	return
	// line 71
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.(*CodexAccountEnvelope).Clone
// Source: internal/engines/codex/model/types.go:100 (VA: 0x140636580, Size: 384 bytes)
// Recovered signature: func() *CodexAccountEnvelope
func (r *CodexAccountEnvelope) Clone(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 100
	// line 101
	if r == nil {
		goto L_014e
	}
	// line 104
	v1 := new(struct{})
	_ = v1
	// line 105
	// line 106
	goto L_0144
L_0144:
	// line 108
	return
L_014e:
	// line 102
	return
	// line 100
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.(*CodexAccountEnvelope).GetTokens
// Source: internal/engines/codex/model/types.go:112 (VA: 0x140636700, Size: 384 bytes)
// Recovered signature: func() (*CodexTokens, error)
func (r *CodexAccountEnvelope) GetTokens(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 112
	// line 113
	if r == nil {
		goto L_0119
	}
	// line 116
	v1 := new(struct{})
	_ = v1
	// line 117
	// line 111
	v2 := json.Unmarshal(r.AuthData, v1, arg5)
	_ = v2
	// line 117
	if v2 == nil {
		goto L_0106
	}
	// line 118
	if v2 == nil {
		goto L_0096
	}
L_0096:
	// line 26
	v3 := fmt.errorf("decode auth data: %w", 20, 1, arg5)
	_ = v3
	if v3 != nil {
		goto L_00f8
	}
	// line 31
	// line 65
	// line 118
L_00f8:
	return
L_0106:
	// line 120
	return
L_0119:
	// line 65
	// line 114
	return
	// line 112
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.ParseJWTClaims
// Source: internal/engines/codex/model/types.go:135 (VA: 0x140636880, Size: 832 bytes)
func ParseJWTClaims(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 135
	// line 136
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 342
	v2 := strings.genSplit(v1, ".", 1, -1)
	_ = v2
	// line 137
	// line 342
	// line 141
	// line 143
	// line 141
	// line 144
	// line 146
	// line 147
	s3 := "=" + 1 + -1 + arg6 + arg7
	_ = s3
	// line 150
	// line 147
	goto L_00ab
	// line 145
	s4 := s3 + "==" + 2 + -1 + arg6 + arg7
	_ = s4
	// line 150
L_00ab:
	v5 := s4.DecodeString(s3, "==", 2, -1)
	_ = v5
	// line 151
	if "==" == nil {
		goto L_01c2
	}
	// line 150
	// line 154
	var recv6 any
	v6 := recv6.DecodeString("==", 2, -1)
	_ = v6
	// line 155
	if "==" == nil {
		goto L_01c2
	}
	// line 156
	// line 151
	// line 156
	goto L_012a
	// line 151
L_012a:
	// line 156
	if "==" == nil {
		goto L_0149
	}
	goto L_014c
L_0149:
L_014c:
	// line 26
	v7 := fmt.errorf("%w: base64 decode failed: %v", 28, 2, "==")
	_ = v7
	if v7 != nil {
		goto L_01b1
	}
	// line 31
	// line 65
	// line 156
L_01b1:
	return
L_01c2:
	// line 160
	v8 := new(struct{})
	_ = v8
	// line 111
	v9 := json.Unmarshal(16, v8, "==")
	_ = v9
	// line 161
	if v9 == nil {
		goto L_02f2
	}
	// line 162
	// line 161
	// line 162
	goto L_0261
	// line 161
L_0261:
	// line 162
	if v9 == nil {
		goto L_0278
	}
L_0278:
	// line 26
	v10 := fmt.errorf("%w: json decode failed: %v", 26, 16, 2)
	_ = v10
	if v10 != nil {
		goto L_02e1
	}
	// line 31
	// line 65
	// line 162
L_02e1:
	return
L_02f2:
	// line 165
	return
	// line 138
	return
	// line 135
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/model.ExtractEmailFromJWT
// Source: internal/engines/codex/model/types.go:169 (VA: 0x140636bc0, Size: 160 bytes)
func ExtractEmailFromJWT(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 169
	// line 170
	v1 := ParseJWTClaims(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 171
	// line 174
	v2 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg3, arg4, arg5)
	_ = v3
	// line 175
	// line 176
	return
	// line 178
	return
	// line 172
	return
	// line 169
	goto L_0000
	return
}
