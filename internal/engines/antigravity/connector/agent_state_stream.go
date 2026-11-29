// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/connector/agent_state_stream.go).
package connector

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type AccountErrorSeverity int

type OAuthRefresher interface {
	RefreshToken() // sig: (context.Context, string) (*TokenRefreshResult, error)
}

// CascadeConfig size=24 bytes
type CascadeConfig struct {
	PlannerConfig PlannerConfig `json:"plannerConfig"` // +0x0
}

// CascadeMessageItem size=16 bytes
type CascadeMessageItem struct {
	Text string `json:"text"` // +0x0
}

// TrajectoryPayload size=16 bytes
type TrajectoryPayload struct {
	CascadeID string `json:"cascadeId"` // +0x0
}

// PlannerConfig size=24 bytes
type PlannerConfig struct {
	PlanModel      string            `json:"planModel"`      // +0x0
	RequestedModel map[string]string `json:"requestedModel"` // +0x10
}

// ModelOrAlias size=32 bytes
type ModelOrAlias struct {
	Model string `json:"model"`           // +0x0
	Alias string `json:"alias,omitempty"` // +0x10
}

// ProcessCandidate size=24 bytes
type ProcessCandidate struct {
	PID         int    `json:"ProcessId"`   // +0x0
	CommandLine string `json:"CommandLine"` // +0x8
}

// CascadeModelConfigData size=32 bytes
type CascadeModelConfigData struct {
	DefaultOverrideModelConfig *ClientModelConfig  `json:"defaultOverrideModelConfig,omitempty"` // +0x0
	ClientModelConfigs         []ClientModelConfig `json:"clientModelConfigs,omitempty"`         // +0x8
}

// ConnectFrame size=32 bytes
type ConnectFrame struct {
	Flags   uint8   // +0x0
	Payload []uint8 // +0x8
}

// SendCascadeMessagePayload size=56 bytes
type SendCascadeMessagePayload struct {
	CascadeID     string               `json:"cascadeId"`               // +0x0
	Items         []CascadeMessageItem `json:"items"`                   // +0x10
	CascadeConfig any                  `json:"cascadeConfig,omitempty"` // +0x28
}

// StreamAgentStateUpdatesRequest size=48 bytes
type StreamAgentStateUpdatesRequest struct {
	ConversationID     string `json:"conversationId"`     // +0x0
	SubscriberID       string `json:"subscriberId"`       // +0x10
	DisableRehydration bool   `json:"disableRehydration"` // +0x20
	PageBounds         int    `json:"-"`                  // +0x28
}

// DaemonHubInfo size=56 bytes
type DaemonHubInfo struct {
	PID       int    `json:"pid"`                 // +0x0
	HTTPSPort int    `json:"httpsPort,omitempty"` // +0x8
	HTTPPort  int    `json:"httpPort"`            // +0x10
	LSVersion string `json:"lsVersion,omitempty"` // +0x18
	CSRFToken string `json:"csrfToken"`           // +0x28
}

// nativeAgentUpdate size=64 bytes
type nativeAgentUpdate struct {
	ConversationID   string  `json:"conversationId"` // +0x0
	Status           *string `json:"status"`         // +0x10
	ExecutorMetadata *struct {
		ExecutionID       string `json:"executionId"`
		TerminationReason string `json:"terminationReason"`
	} `json:"executorMetadata"` // +0x18
	MainTrajectoryUpdate *struct {
		LastStepError jsontext.Value `json:"lastStepError"`
		StepsUpdate   *struct {
			TotalLength int `json:"totalLength"`
		} `json:"stepsUpdate"`
	} `json:"mainTrajectoryUpdate"` // +0x20
	ExecutionStatus jsontext.Value `json:"executionStatus"` // +0x28
}

// TokenRefreshResult size=112 bytes
type TokenRefreshResult struct {
	AccessToken  string    `json:"access_token"`            // +0x0
	ExpiresIn    int       `json:"expires_in"`              // +0x10
	TokenType    string    `json:"token_type"`              // +0x18
	Scope        string    `json:"scope,omitempty"`         // +0x28
	IDToken      string    `json:"id_token,omitempty"`      // +0x38
	RefreshToken string    `json:"refresh_token,omitempty"` // +0x48
	Expiry       time.Time `json:"expiry"`                  // +0x58
}

// UserStatus size=104 bytes
type UserStatus struct {
	Email       string         `json:"email"`                  // +0x0
	Name        string         `json:"name,omitempty"`         // +0x10
	DisplayName string         `json:"display_name,omitempty"` // +0x20
	Status      string         `json:"status,omitempty"`       // +0x30
	PlanName    string         `json:"plan_name,omitempty"`    // +0x40
	TeamsTier   string         `json:"teams_tier,omitempty"`   // +0x50
	Raw         map[string]any `json:"raw,omitempty"`          // +0x60
}

// Symbol: as-auto-switcher/internal/engines/antigravity/connector.decodeAgentStateStream
// Source: internal/engines/antigravity/connector/agent_state_stream.go:31 (VA: 0x14039d1c0, Size: 3488 bytes)
func decodeAgentStateStream(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 31
	// line 33
	// line 32
	// line 33
	goto L_0093
L_0083:
	// line 34
L_0093:
	v1 := ReadConnectFrame(arg2, arg3, arg4, arg5)
	_ = v1
	// line 35
	v2 := errors.Is(arg2, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_0d12
	}
	// line 38
	// line 41
	// line 56
	// line 59
	// line 62
	// line 111
	// line 59
	// line 111
	v3 := json.Unmarshal(8)
	_ = v3
	// line 62
	if v3 != nil {
		goto L_0a0c
	}
	// line 65
	// line 88
	// line 89
	goto L_01e4
	// line 88
	// line 89
	// line 92
L_01e4:
	// line 89
	// line 90
	goto L_0232
	// line 32
	// line 89
	goto L_0232
	// line 32
L_0232:
	// line 92
	goto L_024a
	// line 32
L_024a:
	// line 94
	// line 95
	goto L_0296
	// line 101
	// line 32
L_0296:
	// line 95
	// line 96
	// line 97
	// line 98
	// line 99
	// line 101
	// line 102
	// line 17
	// line 102
	// line 17
	// line 102
	// line 103
	// line 104
	// line 32
	// line 1121
	goto L_035c
	// line 102
	// line 104
	// line 32
	// line 102
L_035c:
	// line 104
	// line 105
	// line 17
	// line 105
	// line 17
	// line 102
	// line 103
	// line 111
	// line 32
	// line 1121
	goto L_03f4
	// line 105
	// line 111
	// line 32
	// line 105
L_03f4:
	// line 106
	// line 107
	// line 111
	// line 112
	// line 113
	// line 215
	// line 53
	v4 := strconv.FormatInt(10, 19)
	_ = v4
	// line 113
	// line 126
	// line 32
	// line 115
	// line 116
	// line 117
	// line 111
	// line 116
	// line 111
	v5 := json.Unmarshal(72)
	_ = v5
	// line 117
	if v5 != nil {
		goto L_08ed
	}
	// line 120
	// line 121
	// line 122
	// line 126
	// line 32
	// line 126
	// line 127
	// line 134
	// line 111
	// line 127
	// line 111
	v6 := json.Unmarshal(8)
	_ = v6
	// line 134
	if v6 != nil {
		goto L_098c
	}
	// line 137
	// line 138
	// line 139
	// line 140
	// line 32
	// line 143
	// line 144
	// line 147
	// line 148
	// line 146
	// line 147
	// line 148
	// line 146
	// line 147
	if arg1 == nil {
		goto L_0083
	}
	goto L_096d
	// line 68
	// line 69
	// line 111
	// line 68
	// line 111
	v7 := json.Unmarshal(8, 1)
	_ = v7
	// line 69
	if v7 != nil {
		goto L_0d1f
	}
	// line 70
	goto L_07ec
L_07ec:
	// line 71
	if 0 != nil {
		goto L_07fb
	}
	goto L_08e0
L_07fb:
	// line 73
	goto L_083b
L_083b:
	// line 74
	v8 := strings.TrimSpace(8, 1)
	_ = v8
	v9 := strings.ToLower(v8, 8, 1)
	_ = v9
	// line 75
	goto L_088f
L_088f:
	// line 73
	// line 75
	goto L_08d5
	// line 73
L_08d5:
L_08e0:
	// line 81
	goto L_0d1f
L_08ed:
	// line 118
	// line 26
	v10 := fmt.errorf("invalid last step error: %w", 27, 1)
	_ = v10
	if v10 != nil {
		goto L_0964
	}
	// line 31
	// line 65
	// line 118
L_0964:
	return
L_096d:
	// line 149
	return
L_098c:
	// line 135
	if v10 == nil {
		goto L_099b
	}
L_099b:
	// line 26
	v11 := fmt.errorf("invalid execution status: %w", 28, 1)
	_ = v11
	if v11 != nil {
		goto L_0a03
	}
	// line 31
	// line 65
	// line 135
L_0a03:
	return
L_0a0c:
	// line 63
	if v11 == nil {
		goto L_0a1b
	}
L_0a1b:
	// line 26
	v12 := fmt.errorf("invalid agent state: %w", 23, 1)
	_ = v12
	if v12 != nil {
		goto L_0a83
	}
	// line 31
	// line 65
	// line 63
L_0a83:
	return
	// line 57
	// line 26
	v13 := fmt.errorf("unsupported Connect frame flags %d", 34, 1)
	_ = v13
	if v13 != nil {
		goto L_0b12
	}
	// line 31
	// line 65
	// line 57
L_0b12:
	return
	// line 42
	// line 48
	// line 111
	// line 42
	// line 111
	v14 := json.Unmarshal(8)
	_ = v14
	// line 48
	if v14 == nil {
		goto L_0c1a
	}
	// line 49
	if v14 == nil {
		goto L_0ba9
	}
L_0ba9:
	// line 26
	v15 := fmt.errorf("invalid Connect trailer: %w", 27, 1)
	_ = v15
	if v15 != nil {
		goto L_0c11
	}
	// line 31
	// line 65
	// line 49
L_0c11:
	return
L_0c1a:
	// line 51
	// line 52
	// line 26
	v16 := fmt.errorf("agent stream: %s: %s", 20, 2)
	_ = v16
	if v16 != nil {
		goto L_0cea
	}
	// line 31
	// line 65
	// line 52
L_0cea:
	return
	// line 54
	return
	// line 39
	return
L_0d12:
	// line 36
	return
L_0d1f:
	// line 65
	// line 85
	return
	// line 31
	goto L_0000
	return
}
