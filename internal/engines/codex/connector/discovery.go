// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/connector/discovery.go).
package connector

import (
	"as-auto-switcher/internal/platform/paths"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type TokenRefresher interface {
	RefreshToken() // sig: (context.Context, jsontext.Value) (jsontext.Value, error)
	ShouldPurge()  // sig: (jsontext.Value, time.Time) (bool, error)
}

type OAuthClient interface {
	CancelLogin()           // sig: (context.Context, string) error
	Close()                 // sig: () error
	Initialize()            // sig: (context.Context) error
	ReadAccount()           // sig: (context.Context) (string, string, error)
	StartLogin()            // sig: (context.Context) (*StartLoginResult, error)
	WaitForLoginCompleted() // sig: (context.Context, string) (*LoginCompletedParams, error)
}

// notif size=32 bytes
type notif struct {
	Method string `json:"method"` // +0x0
	Params any    `json:"params"` // +0x10
}

// accountReadResult size=16 bytes
type accountReadResult struct {
	Account *struct {
		Type          string  `json:"type"`
		Email         *string `json:"email"`
		PlanType      *string `json:"planType"`
		WorkspaceName *string `json:"workspaceName"`
	} `json:"account"` // +0x0
	RequiresOpenaiAuth bool `json:"requiresOpenaiAuth"` // +0x8
}

// StartLoginResult size=48 bytes
type StartLoginResult struct {
	Type    string `json:"type"`    // +0x0
	LoginID string `json:"loginId"` // +0x10
	AuthURL string `json:"authUrl"` // +0x20
}

// LoginCompletedParams size=24 bytes
type LoginCompletedParams struct {
	Success bool    `json:"success"` // +0x0
	LoginID *string `json:"loginId"` // +0x8
	Error   *string `json:"error"`   // +0x10
}

// JSONRPCResponse size=40 bytes
type JSONRPCResponse struct {
	ID     int64          `json:"id"`               // +0x0
	Result jsontext.Value `json:"result,omitempty"` // +0x8
	Error  *JSONRPCError  `json:"error,omitempty"`  // +0x20
}

// JSONRPCRequest size=40 bytes
type JSONRPCRequest struct {
	ID     int64  `json:"id"`               // +0x0
	Method string `json:"method"`           // +0x8
	Params any    `json:"params,omitempty"` // +0x18
}

// incomingEnvelope size=80 bytes
type incomingEnvelope struct {
	ID     *int64         `json:"id"`     // +0x0
	Method string         `json:"method"` // +0x8
	Params jsontext.Value `json:"params"` // +0x18
	Result jsontext.Value `json:"result"` // +0x30
	Error  *JSONRPCError  `json:"error"`  // +0x48
}

// openAITokenResponse size=72 bytes
type openAITokenResponse struct {
	AccessToken  string `json:"access_token"`  // +0x0
	RefreshToken string `json:"refresh_token"` // +0x10
	IDToken      string `json:"id_token"`      // +0x20
	TokenType    string `json:"token_type"`    // +0x30
	ExpiresIn    int64  `json:"expires_in"`    // +0x40
}

// OAuthClientConfig size=88 bytes
type OAuthClientConfig struct {
	CodexExePath  string        // +0x0
	CandidateHome string        // +0x10
	RPCTimeout    time.Duration // +0x20
	Reader        io.Reader     // +0x28
	Writer        io.Writer     // +0x38
	Closer        io.Closer     // +0x48
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.FindCodexBinary
// Source: internal/engines/codex/connector/discovery.go:24 (VA: 0x140637480, Size: 608 bytes)
func FindCodexBinary(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 24
	// line 25
	goto L_0038
L_0024:
L_0038:
	// line 26
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 27
	// line 26
	// line 27
	v2 := isRegularExecutable(v1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0024
	}
	// line 56
	v3 := filepath.Clean(v1, arg3, arg4, arg5)
	_ = v3
	// line 28
	return
	// line 32
	v4 := paths.CodexBinaryCandidates(v3, arg4, arg5)
	_ = v4
	goto L_00ad
L_0099:
L_00ad:
	// line 33
	v5 := isRegularExecutable(arg4, arg5)
	_ = v5
	if v5 == nil {
		goto L_0099
	}
	// line 56
	v6 := filepath.Clean(arg4, arg5)
	_ = v6
	// line 34
	return
	// line 29
	v7 := exec.lookPath("codex.exe", 9, arg4, arg5)
	_ = v7
	// line 38
	if 0 != nil {
		goto L_0128
	}
	// line 29
	// line 38
	v8 := isRegularExecutable(v7, arg4, arg5)
	_ = v8
	if v8 != nil {
		goto L_0201
	}
L_0128:
	// line 29
	v9 := exec.lookPath("codex", 5, arg4, arg5)
	_ = v9
	// line 41
	if 0 != nil {
		goto L_0155
	}
	// line 29
	// line 41
	v10 := isRegularExecutable(v9, arg4, arg5)
	_ = v10
	if v10 != nil {
		goto L_01e4
	}
L_0155:
	// line 45
	// line 26
	v11 := fmt.errorf("%w: checked platform candidate paths and PATH", 45, 1)
	_ = v11
	if v11 != nil {
		goto L_01d1
	}
	// line 31
	// line 65
	// line 45
L_01d1:
	return
L_01e4:
	// line 56
	v12 := filepath.Clean(v9, 16, 1)
	_ = v12
	// line 42
	return
L_0201:
	// line 56
	v13 := filepath.Clean(v7, 1)
	_ = v13
	// line 39
	return
	// line 24
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/connector.isRegularExecutable
// Source: internal/engines/codex/connector/discovery.go:48 (VA: 0x1406376e0, Size: 96 bytes)
func isRegularExecutable(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 48
	// line 49
	v1 := os.Stat(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 50
	if arg2 == nil {
		goto L_0025
	}
	// line 51
	return
L_0025:
	// line 53
	return
	// line 48
	goto L_0000
	return
}
