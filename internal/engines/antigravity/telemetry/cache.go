// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/telemetry/cache.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/model"
	"encoding/json"
	json_json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type QuotaClientInterface interface {
	RetrieveUserQuota() // sig: (context.Context, string) (*AccountQuotaData, error)
}

type QuotaClientWithTokenInterface interface {
	RetrieveUserQuotaWithToken() // sig: (context.Context, string, *model.TokenData) (*AccountQuotaData, *model.TokenData, bool, error)
}

type AccountSource interface {
	GetRefreshToken() // sig: (string) (string, error)
	ListAccounts()    // sig: () ([]AccountTokenInfo, error)
}

type TokenMetadataUpdater interface {
	GetTokenData()                   // sig: (string) (*model.TokenData, error)
	UpdateAccountTelemetryMetadata() // sig: (string, string, string, *bool, *model.TokenData) error
}

type AccountTosStateStore interface {
	ClearAccountTosState() // sig: (string) error
	GetAccountTosState()   // sig: (string) (bool, string, string, error)
	SetAccountTosState()   // sig: (string, string, string) error
}

// rawAvailableModelsResponse size=8 bytes
type rawAvailableModelsResponse struct {
	Models map[string]rawAvailableModelEntry `json:"models"` // +0x0
}

// rawQuotaSummaryBody size=24 bytes
type rawQuotaSummaryBody struct {
	Groups []rawQuotaGroup `json:"groups"` // +0x0
}

// rawQuotaSummaryResponse size=48 bytes
type rawQuotaSummaryResponse struct {
	Response rawQuotaSummaryBody `json:"response"` // +0x0
	Groups   []rawQuotaGroup     `json:"groups"`   // +0x18
}

// CloudCodeContext size=24 bytes
type CloudCodeContext struct {
	ProjectID string // +0x0
	IsGcpTos  bool   // +0x10
}

// CreditInfo size=48 bytes
type CreditInfo struct {
	CreditType                string `json:"credit_type"`                             // +0x0
	CreditAmount              string `json:"credit_amount,omitempty"`                 // +0x10
	MinimumCreditAmountForUse string `json:"minimum_credit_amount_for_use,omitempty"` // +0x20
}

// QuotaCacheSnapshot size=40 bytes
type QuotaCacheSnapshot struct {
	SavedAt      time.Time                    `json:"saved_at"`      // +0x0
	AccountCount int                          `json:"account_count"` // +0x18
	Matrix       map[string]*AccountQuotaData `json:"matrix"`        // +0x20
}

// rawQuotaGroup size=56 bytes
type rawQuotaGroup struct {
	DisplayName string           `json:"displayName"` // +0x0
	Description string           `json:"description"` // +0x10
	Buckets     []rawQuotaBucket `json:"buckets"`     // +0x20
}

// onboardOperationResponse size=48 bytes
type onboardOperationResponse struct {
	Name     string `json:"name"` // +0x0
	Done     bool   `json:"done"` // +0x10
	Response struct {
		CloudaicompanionProject jsontext.Value `json:"cloudaicompanionProject"`
	} `json:"response"` // +0x18
}

// rawQuotaResponse size=72 bytes
type rawQuotaResponse struct {
	Buckets      []rawBucketInfo `json:"buckets"`       // +0x0
	QuotaBuckets []rawBucketInfo `json:"quota_buckets"` // +0x18
	QuotaCamel   []rawBucketInfo `json:"quotaBuckets"`  // +0x30
}

// QuotaCache size=48 bytes
type QuotaCache struct {
	filePath string                       // +0x0
	mu       sync.RWMutex                 // +0x10
	matrix   map[string]*AccountQuotaData // +0x28
}

// AccountTokenInfo size=56 bytes
type AccountTokenInfo struct {
	Email        string           // +0x0
	RefreshToken string           // +0x10
	Status       string           // +0x20
	TokenData    *model.TokenData // +0x30
}

// rawIneligibleTier size=64 bytes
type rawIneligibleTier struct {
	ReasonCode    string `json:"reasonCode"`    // +0x0
	ReasonMessage string `json:"reasonMessage"` // +0x10
	TierID        string `json:"tierId"`        // +0x20
	TierName      string `json:"tierName"`      // +0x30
}

// rawCodeAssistResponse size=176 bytes
type rawCodeAssistResponse struct {
	CurrentTier struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		UsesGcpTos *bool  `json:"usesGcpTos"`
	} `json:"currentTier"` // +0x0
	PaidTier struct {
		ID               string `json:"id"`
		Name             string `json:"name"`
		UsesGcpTos       *bool  `json:"usesGcpTos"`
		AvailableCredits []struct {
			CreditType                  string `json:"creditType"`
			CreditAmount                string `json:"creditAmount"`
			MinimumCreditAmountForUsage string `json:"minimumCreditAmountForUsage"`
			MinimumCreditAmountForUse   string `json:"minimumCreditAmountForUse"`
		} `json:"availableCredits"`
	} `json:"paidTier"` // +0x28
	AllowedTiers []struct {
		ID         string `json:"id"`
		IsDefault  bool   `json:"isDefault"`
		UsesGcpTos *bool  `json:"usesGcpTos"`
	} `json:"allowedTiers"` // +0x68
	IneligibleTiers         []rawIneligibleTier `json:"ineligibleTiers"`         // +0x80
	CloudaicompanionProject jsontext.Value      `json:"cloudaicompanionProject"` // +0x98
}

// ProjectMetadataResult size=72 bytes
type ProjectMetadataResult struct {
	Tier      string           // +0x0
	ProjectID string           // +0x10
	IsGcpTos  bool             // +0x20
	Credits   []CreditInfo     // +0x28
	FetchErr  *QuotaFetchError // +0x40
}

// rawQuotaBucket size=80 bytes
type rawQuotaBucket struct {
	BucketID          string   `json:"bucketId"`           // +0x0
	DisplayName       string   `json:"displayName"`        // +0x10
	Window            string   `json:"window"`             // +0x20
	RemainingFraction *float64 `json:"remainingFraction"`  // +0x30
	ResetTime         string   `json:"resetTime"`          // +0x38
	Disabled          *bool    `json:"disabled,omitempty"` // +0x48
}

// rawAvailableModelEntry size=64 bytes
type rawAvailableModelEntry struct {
	DisplayName     string `json:"displayName"`     // +0x0
	SupportsImages  bool   `json:"supportsImages"`  // +0x10
	ThinkingBudget  int    `json:"thinkingBudget"`  // +0x18
	Recommended     bool   `json:"recommended"`     // +0x20
	MaxTokens       int    `json:"maxTokens"`       // +0x28
	MaxOutputTokens int    `json:"maxOutputTokens"` // +0x30
	QuotaInfo       *struct {
		RemainingFraction *float64       `json:"remainingFraction"`
		ResetTime         jsontext.Value `json:"resetTime"`
		IsExhausted       *bool          `json:"isExhausted"`
	} `json:"quotaInfo"` // +0x38
}

// Alias size=144 bytes
type Alias struct {
	ModelID            string    `json:"model_id"`                       // +0x0
	RemainingFraction  float64   `json:"remaining_fraction"`             // +0x10
	RemainingAmount    int64     `json:"remaining_amount,omitempty"`     // +0x18
	ResetTime          time.Time `json:"reset_time"`                     // +0x20
	TokenType          string    `json:"token_type,omitempty"`           // +0x38
	FiveHourFraction   float64   `json:"five_hour_fraction"`             // +0x48
	WeeklyFraction     float64   `json:"weekly_fraction"`                // +0x50
	FiveHourReset      time.Time `json:"five_hour_reset,omitempty"`      // +0x58
	WeeklyReset        time.Time `json:"weekly_reset,omitempty"`         // +0x70
	Disabled           bool      `json:"disabled,omitempty"`             // +0x88
	FiveHourDisabled   bool      `json:"five_hour_disabled,omitempty"`   // +0x89
	WeeklyDisabled     bool      `json:"weekly_disabled,omitempty"`      // +0x8a
	Proto3ZeroInferred bool      `json:"proto3_zero_inferred,omitempty"` // +0x8b
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.IsSummaryBucketName
// Source: internal/engines/antigravity/telemetry/cache.go:28 (VA: 0x1405fb560, Size: 576 bytes)
func IsSummaryBucketName(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 28
	// line 29
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 31
	// line 32
	return
	// line 29
	// line 34
	goto L_0124
L_011a:
	// line 21
L_0124:
	// line 34
	if 0 >= 6 {
		goto L_020f
	}
	// line 21
	if arg7 < nil {
		goto L_018a
	}
	goto L_018f
	// line 34
	// line 21
	// line 34
	// line 21
	// line 34
	// line 21
	goto L_018f
L_018a:
L_018f:
	// line 507
	// line 35
	if 0 == nil {
		goto L_011a
	}
	// line 36
	v3 := model.ResolveQuotaPool(1)
	_ = v3
	goto L_0206
L_0206:
	return
L_020f:
	// line 39
	return
	// line 28
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.sanitizeExtensionBuckets
// Source: internal/engines/antigravity/telemetry/cache.go:46 (VA: 0x1405fb7a0, Size: 896 bytes)
func sanitizeExtensionBuckets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 46
	// line 47
	if arg0 == nil {
		goto L_002a
	}
	goto L_002c
L_002a:
L_002c:
	if 0 == nil {
		goto L_00d5
	}
	// line 50
	if arg0 == nil {
		goto L_003f
	}
	goto L_0041
L_003f:
L_0041:
	// line 47
	// line 50
	if 0 > 2 {
		goto L_006f
	}
	goto L_0088
L_006f:
	// line 51
L_0088:
	goto L_0108
L_00d5:
	// line 48
	return
L_00de:
	// line 52
	// line 51
L_0108:
	// line 52
	// line 51
	// line 52
	// line 51
	// line 52
	if arg6 > 2 {
		goto L_016c
	}
	// line 51
	// line 52
	goto L_01a1
L_016c:
L_01a1:
	goto L_00de
	// line 51
	// line 54
	v1 := sort.Strings(2, 1)
	_ = v1
	// line 56
	goto L_0220
L_0208:
L_0220:
	if 0 <= nil {
		goto L_0351
	}
	// line 57
	// line 58
	v2 := model.ResolveQuotaPool()
	_ = v2
	// line 59
	// line 60
	// line 59
	// line 60
	// line 61
	goto L_0208
L_0351:
	// line 64
	return
	// line 46
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.cloneAccountQuotaData
// Source: internal/engines/antigravity/telemetry/cache.go:75 (VA: 0x1405fbb20, Size: 1440 bytes)
func cloneAccountQuotaData(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 75
	// line 76
	if arg0 == nil {
		goto L_01ff
	}
	// line 79
	v1 := new(struct{})
	_ = v1
	// line 80
	// line 81
	// line 82
	// line 85
	// line 84
	// line 85
	goto L_01b3
L_01b3:
	// line 86
	goto L_0486
L_01ff:
	// line 77
	return
L_020a:
	// line 90
	// line 91
	// line 92
	// line 102
	// line 94
	// line 95
	// line 96
	// line 102
	// line 98
	// line 99
	// line 100
	// line 99
	// line 100
	// line 99
	// line 100
	// line 102
	return
L_0416:
	// line 87
	// line 86
L_0486:
	// line 87
	goto L_0416
	// line 102
	// line 90
	// line 86
	goto L_020a
	// line 75
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.isPermanentAuthFailureForCache
// Source: internal/engines/antigravity/telemetry/cache.go:105 (VA: 0x1405fc0c0, Size: 832 bytes)
func isPermanentAuthFailureForCache(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 105
	// line 106
	if arg0 == nil {
		goto L_0312
	}
	// line 109
	// line 110
	return
	// line 106
	// line 112
	// line 113
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToUpper(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 114
	goto L_00c0
	// line 113
	// line 114
L_00c0:
	if v2 != nil {
		goto L_0134
	}
L_0134:
	// line 115
	return
	// line 117
	// line 121
	s3 := " " + 1
	_ = s3
	v4 := connector.IsTOSViolationError(s3)
	_ = v4
	if v4 != nil {
		goto L_02f6
	}
	// line 124
	s5 := " " + 1
	_ = s5
	v6 := strings.ToLower(s5, " ", 1)
	_ = v6
	// line 1264
	v7 := strings.Index(v6, "invalid_grant", 13, 1)
	_ = v7
	// line 63
	// line 125
	if v7 < nil {
		goto L_0239
	}
	goto L_028d
L_0239:
	// line 1264
	v8 := strings.Index(v6, "validation_required", 19, 1)
	_ = v8
	// line 63
	// line 126
	if v8 < nil {
		goto L_0266
	}
	goto L_028d
L_0266:
	// line 1264
	v9 := strings.Index(v6, "unauthenticated", 15, 1)
	_ = v9
	// line 63
L_028d:
	// line 127
	if 1 == nil {
		goto L_0298
	}
	goto L_02ed
L_0298:
	// line 1264
	v10 := strings.Index(v6, "status 401", 10, 1)
	_ = v10
	// line 63
	// line 128
	if v10 < nil {
		goto L_02c5
	}
	goto L_02ed
L_02c5:
	// line 129
	// line 1264
	v11 := strings.Index(v6, "http 401", 8, 1)
	_ = v11
	// line 63
L_02ed:
	// line 125
	return
L_02f6:
	// line 122
	return
	// line 118
	return
L_0312:
	// line 107
	return
	// line 105
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.PreserveFailedQuotaSummary
// Source: internal/engines/antigravity/telemetry/cache.go:136 (VA: 0x1405fc400, Size: 9376 bytes)
func PreserveFailedQuotaSummary(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 136
	// line 137
	if arg0 == nil {
		goto L_0c91
	}
	if arg1 == nil {
		goto L_0c91
	}
	// line 140
	v1 := isPermanentAuthFailureForCache(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0c88
	}
	// line 145
	// line 67
	// line 145
	goto L_0163
	v2 := isOAuthRequiredQuota(arg0, arg1, arg3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_00d2
	}
	// line 67
	// line 155
	// line 145
	goto L_0163
L_00d2:
	// line 146
	// line 147
	// line 148
	goto L_0163
	// line 67
L_0163:
	// line 70
	// line 71
	// line 72
	goto L_0200
L_0200:
	// line 150
	if 0 <= nil {
		goto L_0c7f
	}
	// line 155
	// line 156
	// line 157
	// line 158
	goto L_0266
	// line 157
	goto L_0266
	// line 158
L_0266:
	// line 160
	// line 161
	// line 160
	// line 161
	// line 160
	// line 161
	// line 162
	// line 160
	// line 162
	// line 192
	// line 160
	// line 161
	// line 160
	// line 161
	// line 162
	// line 163
	// line 164
	// line 165
	// line 167
	// line 168
	// line 170
	// line 171
	// line 173
	// line 174
	// line 175
	// line 177
	// line 191
	// line 192
	// line 177
	// line 178
	// line 179
	// line 181
	// line 191
	// line 192
	// line 181
	// line 182
	// line 183
	// line 185
	// line 191
	// line 192
	// line 185
	goto L_072d
L_072d:
	if 0 <= nil {
		goto L_22aa
	}
	// line 186
	goto L_0744
L_0744:
	goto L_0783
L_0783:
	// line 187
	goto L_2368
	// line 198
	// line 199
	goto L_0820
L_0820:
	v3 := NormalizeTier(arg1)
	_ = v3
	v4 := NormalizeTier(arg0)
	_ = v4
	goto L_0894
L_0894:
	if v3 != nil {
		goto L_0c76
	}
	// line 218
	// line 206
	// line 207
	// line 206
	// line 207
	goto L_0a48
	goto L_0a48
	goto L_0a48
	goto L_0a48
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 211
	// line 218
	goto L_0a89
	// line 207
	// line 211
	goto L_0a48
	// line 207
	// line 267
	goto L_0a48
	// line 207
	// line 208
	goto L_0a48
	// line 207
	// line 267
	goto L_0a48
	// line 207
	// line 208
	goto L_0a48
	// line 207
	// line 267
	goto L_0a48
	// line 207
	// line 206
	goto L_0a48
	// line 207
	// line 206
	goto L_0a48
	// line 207
	// line 206
	goto L_0a48
	// line 207
L_0a48:
	// line 214
	// line 207
	// line 214
	// line 207
	// line 214
	// line 215
	goto L_0a89
	// line 216
	goto L_0a89
L_0a89:
	// line 219
	// line 206
	// line 207
	// line 206
	// line 207
	goto L_0c25
	goto L_0c25
	goto L_0c25
	goto L_0c25
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 211
	// line 219
	goto L_0c66
	// line 207
	// line 211
	goto L_0c25
	// line 207
	// line 267
	goto L_0c25
	// line 207
	// line 208
	goto L_0c25
	// line 207
	// line 267
	goto L_0c25
	// line 207
	// line 208
	goto L_0c25
	// line 207
	// line 267
	goto L_0c25
	// line 207
	// line 206
	goto L_0c25
	// line 207
	// line 206
	goto L_0c25
	// line 207
	// line 206
	goto L_0c25
	// line 207
L_0c25:
	// line 214
	// line 207
	// line 214
	// line 207
	// line 214
	// line 215
	goto L_0c66
	// line 216
	goto L_0c66
L_0c66:
	// line 220
	goto L_0cc3
L_0c76:
	// line 200
	return
L_0c7f:
	// line 151
	return
L_0c88:
	// line 141
	return
L_0c91:
	// line 138
	return
L_0c9a:
	// line 320
	return
L_0ca3:
	// line 220
	// line 239
	// line 220
L_0cc3:
	// line 221
	// line 220
	// line 221
	v5 := IsSummaryBucketName(v3)
	_ = v5
	if v5 == nil {
		goto L_0d4e
	}
	// line 222
	goto L_0ca3
L_0d4e:
	// line 593
	// line 596
	// line 593
	// line 609
	// line 593
	// line 224
	goto L_0e02
	// line 593
	// line 596
	// line 597
	// line 598
	// line 224
	goto L_0e02
	// line 601
	// line 224
	goto L_0e02
	// line 606
	// line 593
	// line 606
	// line 224
	goto L_0e02
	// line 609
	// line 610
	// line 224
	goto L_0e02
	// line 613
L_0e02:
	// line 225
	// line 226
	goto L_0ca3
	// line 228
	v6 := strings.ToLower(v3)
	_ = v6
	// line 1264
	v7 := strings.Index(v6, "disabled", 8)
	_ = v7
	// line 63
	// line 228
	if v7 >= nil {
		goto L_0e69
	}
	goto L_0e94
L_0e69:
	v8 := strings.TrimSpace(8)
	_ = v8
L_0e94:
	if 0 == nil {
		goto L_0ea7
	}
	// line 229
	goto L_0ca3
L_0ea7:
	// line 231
	v9 := model.ResolveQuotaPool()
	_ = v9
	// line 232
	goto L_0f67
	goto L_0ca3
	goto L_0f67
L_0f67:
	// line 234
	goto L_0f87
	// line 235
L_0f87:
	// line 233
	// line 234
	goto L_0ca3
	// line 239
	// line 240
	goto L_1080
	// line 241
	// line 240
	// line 241
	// line 254
L_1080:
	// line 240
	// line 243
	goto L_10c9
L_109d:
	// line 244
	// line 254
L_10c9:
	// line 243
	// line 244
	// line 243
	// line 244
	v10 := IsSummaryBucketName(arg1)
	_ = v10
	if v10 != nil {
		goto L_113f
	}
	goto L_116b
L_113f:
L_116b:
	// line 245
	v11 := model.ResolveQuotaPool()
	_ = v11
	// line 246
	// line 220
	// line 246
	// line 220
	// line 246
	goto L_109d
	goto L_1242
	// line 220
	// line 246
	goto L_1242
	// line 220
L_1242:
	// line 246
	// line 220
	// line 246
	goto L_128a
	// line 220
	// line 246
	goto L_128a
	// line 220
	// line 246
	goto L_128a
	// line 220
	// line 246
	goto L_128a
	// line 220
L_128a:
	// line 249
	// line 220
	// line 249
	// line 220
	// line 249
	// line 250
	// line 220
	goto L_109d
	// line 253
	goto L_14f3
	// line 254
	// line 255
	// line 256
	// line 257
	// line 259
	// line 260
	// line 261
	// line 262
L_14f3:
	// line 220
	// line 265
	// line 266
	// line 267
	// line 268
	// line 269
	// line 271
	// line 272
	// line 273
	// line 274
	// line 277
	// line 278
	goto L_1644
L_1644:
	// line 280
	goto L_169a
L_168d:
L_169a:
	// line 281
	// line 282
	// line 286
	// line 206
	// line 207
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 211
	goto L_199f
L_199f:
	// line 214
	// line 215
	goto L_19f4
L_19f4:
	// line 216
	// line 286
	// line 289
	// line 290
	// line 291
	// line 293
	// line 294
	// line 296
	// line 297
	// line 299
	goto L_168d
	// line 283
	// line 284
	goto L_168d
	// line 301
	goto L_1c80
L_1c64:
L_1c80:
	// line 302
	// line 301
	// line 302
	v12 := IsSummaryBucketName()
	_ = v12
	if v12 != nil {
		goto L_1d37
	}
	if v12 >= nil {
		goto L_1d37
	}
	// line 318
	// line 220
	// line 302
	goto L_1c64
L_1d37:
	// line 303
	v13 := model.ResolveQuotaPool()
	_ = v13
	// line 307
	// line 304
	// line 220
	// line 304
	// line 220
	// line 304
	goto L_1e1f
	goto L_1e00
	// line 220
	// line 304
	goto L_1e00
	// line 220
L_1e00:
	// line 304
	// line 220
	// line 304
L_1e1f:
	// line 318
	// line 305
	goto L_1c64
	// line 220
	// line 304
	goto L_1e50
	// line 220
	// line 304
	goto L_1e50
	// line 220
	// line 304
	goto L_1e50
	// line 220
L_1e50:
	// line 307
	// line 308
	v14 := strings.TrimSpace()
	_ = v14
	v15 := strings.ToLower(v14)
	_ = v15
	// line 309
	// line 310
	// line 206
	// line 207
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 267
	// line 208
	// line 211
	// line 310
	goto L_2120
	// line 214
	// line 215
	goto L_2120
	// line 216
	goto L_2120
	goto L_2120
L_2120:
	// line 310
	if 0 == nil {
		goto L_213d
	}
	// line 318
	// line 220
	// line 311
	goto L_1c64
L_213d:
	// line 220
	// line 315
	// line 220
	// line 315
	// line 318
	// line 315
	// line 220
	// line 315
	goto L_1c64
	// line 318
	v16 := ResolveCanonicalBuckets(arg0, 1)
	_ = v16
	goto L_0c9a
L_22aa:
	// line 191
	// line 192
	// line 193
	// line 192
	// line 193
	// line 192
	// line 193
	// line 194
	return
L_22f8:
	// line 188
	// line 187
L_2368:
	// line 188
	goto L_22f8
	// line 191
	// line 192
	// line 187
	goto L_22aa
	// line 136
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.GetTodayQuotaLogPath
// Source: internal/engines/antigravity/telemetry/cache.go:323 (VA: 0x1405fe8a0, Size: 288 bytes)
func GetTodayQuotaLogPath(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 323
	// line 325
	if arg1 != nil {
		goto L_002a
	}
	goto L_005f
L_002a:
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 326
	goto L_005f
L_005f:
	// line 328
	v2 := time.Now(14, arg3, arg4, arg5)
	_ = v2
	v3 := v2.Format(14, "2006-01-02", 10, arg5)
	_ = v3
	// line 329
	v4 := fmt.Sprintf("%s_quota_log.json", 17, 1, arg5)
	_ = v4
	// line 131
	v5 := filepath.join(v4, 2, 1, arg5)
	_ = v5
	// line 329
	return
	// line 323
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.PruneDailyQuotaLogs
// Source: internal/engines/antigravity/telemetry/cache.go:333 (VA: 0x1405fe9c0, Size: 928 bytes)
func PruneDailyQuotaLogs(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 333
	// line 334
	if arg2 > nil {
		goto L_002c
	}
L_002c:
	// line 337
	// line 338
	v1 := strings.TrimSpace(arg0, arg1, 7, arg3, arg4, arg5)
	_ = v1
	// line 342
	v2 := os.ReadDir(arg0, arg1, 14, arg3, arg4, arg5)
	_ = v2
	// line 343
	// line 338
	if arg3 != nil {
		goto L_008d
	}
	// line 351
	goto L_0104
L_008d:
	// line 342
	// line 91
	v3 := os.underlyingErrorIs(arg3, arg5)
	_ = v3
	// line 344
	if v3 == nil {
		goto L_00c9
	}
	// line 345
	return
L_00c9:
	// line 347
	return
L_00e1:
	// line 351
L_0104:
	// line 352
	goto L_00e1
	// line 21
	if arg3 >= 15 {
		goto L_017b
	}
	goto L_0194
L_017b:
L_0194:
	// line 507
	// line 352
	if 0 == nil {
		goto L_0214
	}
	// line 353
	if 0 < arg3 {
		goto L_01b4
	}
	goto L_01cd
L_01b4:
L_01cd:
	goto L_020a
L_020a:
	goto L_00e1
L_0214:
	// line 352
	goto L_00e1
	// line 358
	v4 := sort.Slice()
	_ = v4
	// line 362
	if arg3 <= 7 {
		goto L_029f
	}
	// line 367
	goto L_0338
L_029f:
	// line 363
	return
L_02ae:
	// line 367
	// line 368
	// line 131
	v5 := filepath.join(2, 7)
	_ = v5
	// line 369
	v6 := os.Remove(v5, 2, 7)
	_ = v6
	// line 367
L_0338:
	if 7 >= arg3 {
		goto L_0348
	}
	// line 368
	if 7 < arg3 {
		goto L_02ae
	}
	goto L_0355
L_0348:
	// line 374
	return
L_0355:
	// line 368
	// line 333
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.PruneDailyQuotaLogs.func1
// Source: internal/engines/antigravity/telemetry/cache.go:358 (VA: 0x14061cc40, Size: 192 bytes)
func _PruneDailyQuotaLogs_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 358
	// line 359
	if arg0 >= nil {
		goto L_0099
	}
	// line 358
	// line 359
	if arg1 >= nil {
		goto L_0094
	}
	return
L_0094:
L_0099:
	// line 358
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).FilePath
// Source: internal/engines/antigravity/telemetry/cache.go:409 (VA: 0x1405fed60, Size: 224 bytes)
// Recovered signature: func() string
func (r *QuotaCache) FilePath(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 409
	// line 410
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 411
L_004b:
	// line 412
	return
	return
	// line 409
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).FilePath.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:411 (VA: 0x14061cd00, Size: 64 bytes)
func _QuotaCache_FilePath_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 411
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 411
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).SetFilePath
// Source: internal/engines/antigravity/telemetry/cache.go:416 (VA: 0x1405fee40, Size: 256 bytes)
// Recovered signature: func(string)
func (r *QuotaCache) SetFilePath(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 416
	// line 419
	// line 416
	// line 417
	// line 418
	// line 417
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 418
	// line 419
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, arg4, arg5)
	_ = v2
	// line 420
	goto L_00a8
L_00a8:
	r.filePath = arg1
	// line 422
	return
	return
	// line 416
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).SetFilePath.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:418 (VA: 0x14061cd40, Size: 64 bytes)
func _QuotaCache_SetFilePath_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 418
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).Get
// Source: internal/engines/antigravity/telemetry/cache.go:426 (VA: 0x1405fef40, Size: 384 bytes)
// Recovered signature: func(string) (*AccountQuotaData, bool)
func (r *QuotaCache) Get(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 426
	// line 72
	// line 426
	// line 427
	// line 94
	// line 72
	if 1 >= nil {
		goto L_006c
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 428
	// line 430
L_006c:
	// line 428
	// line 430
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 431
	if r.matrix == nil {
		goto L_00ff
	}
	// line 430
	// line 431
	// line 435
	v4 := cloneAccountQuotaData(r.matrix, v3, arg4, arg5)
	_ = v4
	return
L_00ff:
	// line 432
	return
	return
	// line 426
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).Get.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:428 (VA: 0x14061cd80, Size: 64 bytes)
func _QuotaCache_Get_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 428
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 428
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).GetAll
// Source: internal/engines/antigravity/telemetry/cache.go:439 (VA: 0x1405ff0c0, Size: 448 bytes)
// Recovered signature: func() map[string]*AccountQuotaData
func (r *QuotaCache) GetAll(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 439
	// line 72
	// line 439
	// line 440
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005f
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 441
L_005f:
	// line 443
	if r.matrix == nil {
		goto L_0094
	}
	goto L_0096
L_0094:
L_0096:
	// line 444
	goto L_00f1
L_00e7:
L_00f1:
	// line 445
	// line 444
	// line 446
	v2 := cloneAccountQuotaData(r.matrix, arg3, arg4, arg5)
	_ = v2
	goto L_0162
L_0162:
	goto L_00e7
	// line 449
	return
	return
	// line 439
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).GetAll.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:441 (VA: 0x14061cdc0, Size: 64 bytes)
func _QuotaCache_GetAll_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 441
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 441
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).Update
// Source: internal/engines/antigravity/telemetry/cache.go:453 (VA: 0x1405ff280, Size: 384 bytes)
// Recovered signature: func(*AccountQuotaData)
func (r *QuotaCache) Update(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 453
	// line 454
	if arg1 == nil {
		goto L_0045
	}
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
L_0045:
	// line 455
	return
	// line 458
	// line 459
	// line 458
	v2 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v2
	// line 459
	// line 461
	v3 := strings.TrimSpace(arg1, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg1, arg3, arg4, arg5)
	_ = v4
	// line 462
	v5 := cloneAccountQuotaData(arg1, arg3, arg4, arg5)
	_ = v5
	// line 463
	if r.matrix == nil {
		goto L_00f6
	}
	// line 464
	v6 := PreserveFailedQuotaSummary(v5, v4, arg4, arg5)
	_ = v6
L_00f6:
	// line 466
	goto L_0139
L_0139:
	// line 467
	return
	return
	// line 453
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).Update.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:459 (VA: 0x14061ce00, Size: 64 bytes)
func _QuotaCache_Update_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 459
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).UpdateBatch
// Source: internal/engines/antigravity/telemetry/cache.go:470 (VA: 0x1405ff400, Size: 512 bytes)
// Recovered signature: func([]*AccountQuotaData)
func (r *QuotaCache) UpdateBatch(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 470
	// line 471
	if arg2 == nil {
		goto L_008c
	}
	// line 475
	// line 476
	// line 475
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 476
	// line 478
	goto L_0095
L_008c:
	// line 472
	return
L_0092:
	// line 478
L_0095:
	if arg2 <= 0 {
		goto L_01a8
	}
	// line 479
	// line 478
	// line 479
	v2 := strings.TrimSpace(arg3, arg5)
	_ = v2
	// line 478
	// line 479
	goto L_0092
	// line 480
	v3 := strings.TrimSpace(arg3, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg5)
	_ = v4
	// line 481
	v5 := cloneAccountQuotaData(arg3, arg5)
	_ = v5
	// line 482
	if r.matrix == nil {
		goto L_0145
	}
	// line 483
	v6 := PreserveFailedQuotaSummary(v5, v4, arg5)
	_ = v6
L_0145:
	// line 485
	goto L_018b
L_018b:
	// line 478
	// line 485
	goto L_0092
L_01a8:
	// line 488
	return
	return
	// line 470
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).UpdateBatch.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:476 (VA: 0x14061ce40, Size: 64 bytes)
func _QuotaCache_UpdateBatch_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 476
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).Delete
// Source: internal/engines/antigravity/telemetry/cache.go:491 (VA: 0x1405ff600, Size: 256 bytes)
// Recovered signature: func(string)
func (r *QuotaCache) Delete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 491
	// line 492
	if r == nil {
		goto L_00ba
	}
	// line 495
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 496
	// line 497
	v2 := strings.TrimSpace(arg1, arg2, r, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, r, arg3, arg4, arg5)
	_ = v3
	// line 498
	return
L_00ba:
	// line 493
	return
	return
	// line 491
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).Delete.deferwrap1
// Source: internal/engines/antigravity/telemetry/cache.go:496 (VA: 0x14061ce80, Size: 64 bytes)
func _QuotaCache_Delete_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 496
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).SaveToDisk
// Source: internal/engines/antigravity/telemetry/cache.go:504 (VA: 0x1405ff700, Size: 3104 bytes)
// Recovered signature: func(...string) error
func (r *QuotaCache) SaveToDisk(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 504
	// line 506
	// line 504
	// line 506
	if arg2 == nil {
		goto L_0084
	}
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 507
	goto L_0089
	// line 509
L_0084:
	v2 := r.FilePath(arg2, arg3, arg4, arg5)
	_ = v2
L_0089:
	// line 513
	goto L_00c2
L_00c2:
	if v2 != nil {
		goto L_00ec
	}
L_00ec:
	// line 514
	v3 := GetTodayQuotaLogPath(arg3, arg4, arg5)
	_ = v3
	// line 506
	// line 514
	goto L_0214
	// line 515
	v4 := os.Stat(v3, arg3, arg4, arg5)
	_ = v4
	if 0 == nil {
		goto L_0115
	}
	goto L_0120
L_0115:
L_0120:
	// line 516
	v5 := GetTodayQuotaLogPath(1, arg3, arg4, arg5)
	_ = v5
	// line 506
	// line 516
	goto L_0214
	// line 457
	v6 := filepath.Base(v2, 1, arg3, arg4, arg5)
	_ = v6
	// line 507
	// line 21
	// line 506
	// line 21
	goto L_0214
	// line 517
	if v2 != nil {
		goto L_01cf
	}
	// line 506
	// line 517
	goto L_0214
L_01cf:
	// line 471
	v7 := filepath.Dir(v2, 15, arg3, arg4, arg5)
	_ = v7
	// line 518
	v8 := GetTodayQuotaLogPath(v7, 1, arg3, arg4, arg5)
	_ = v8
	// line 506
L_0214:
	// line 521
	if arg2 != nil {
		goto L_0296
	}
	// line 522
	// line 524
	// line 522
	v9 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v9
	// line 523
	goto L_0279
L_0279:
	r.filePath = v8
	// line 524
	v10 := r.Unlock(r.filePath, arg3, v8, arg5)
	_ = v10
	// line 471
L_0296:
	// line 528
	// line 94
	// line 72
	if 1 >= nil {
		goto L_02c0
	}
	// line 74
	v11 := sync.runtime_SemacquireRWMutexR(v8, arg3, r, arg5)
	_ = v11
L_02c0:
	// line 530
	v12 := time.Now(v11, arg3, r, arg5)
	_ = v12
	// line 1369
	// line 221
	// line 227
	if 1 >= nil {
		goto L_0312
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0312:
	// line 222
	// line 531
	if r.matrix == nil {
		goto L_0334
	}
	goto L_0339
L_0334:
L_0339:
	// line 532
	if r.matrix == nil {
		goto L_0347
	}
	goto L_0349
L_0347:
L_0349:
	// line 530
	// line 532
	// line 529
	// line 530
	// line 531
	// line 532
	// line 534
	goto L_0405
L_03f5:
L_0405:
	// line 535
	// line 534
	// line 536
	v13 := cloneAccountQuotaData(r.matrix, arg5)
	_ = v13
	goto L_0494
L_0494:
	goto L_03f5
	// line 94
	// line 120
	if -1 >= nil {
		goto L_04bd
	}
	// line 539
	// line 122
	v14 := r.rUnlockSlow(-1, r.matrix, arg5)
	_ = v14
L_04bd:
	// line 541
	// line 471
	v15 := filepath.Dir(v8, r.matrix, arg5)
	_ = v15
	// line 542
	v16 := os.MkdirAll(v15, 493, r.matrix, arg5)
	_ = v16
	if v16 == nil {
		goto L_05da
	}
	// line 543
	// line 542
	// line 543
	if v16 == nil {
		goto L_054c
	}
	goto L_054f
L_054c:
L_054f:
	// line 26
	v17 := fmt.errorf("failed to create cache directory %s: %w", 39, v16, 2, arg5)
	_ = v17
	if v17 != nil {
		goto L_05c1
	}
	// line 31
	// line 65
	// line 543
L_05c1:
	return
L_05da:
	// line 547
	v18 := os.CreateTemp(v15, ".quota_cache_tmp_*.json", 23, 2, arg5)
	_ = v18
	// line 548
	// line 549
	// line 26
	v19 := fmt.errorf("failed to create temporary cache file: %w", 41, ".quota_cache_tmp_*.json", 1, arg5)
	_ = v19
	if v19 != nil {
		goto L_0681
	}
	// line 31
	// line 65
	// line 549
L_0681:
	return
	// line 547
	// line 63
	// line 551
	// line 553
	// line 554
	// line 561
	// line 125
	// line 126
	// line 127
	// line 562
	// line 170
	// line 171
	// line 563
	var recv20 any
	v20 := recv20.Encode(1, _QuotaCache_SaveToDisk_func1, arg5)
	_ = v20
	if v20 == nil {
		goto L_0881
	}
	// line 564
	if v20 == nil {
		goto L_07dd
	}
L_07dd:
	// line 26
	v21 := fmt.errorf("failed to encode quota snapshot: %w", 35, 1, arg5)
	_ = v21
	if v21 != nil {
		goto L_0845
	}
	// line 31
	// line 65
	// line 564
L_0845:
	return
L_0881:
	// line 567
	var recv22 any
	v22 := recv22.Sync(16, 1, arg5)
	_ = v22
	if v22 == nil {
		goto L_0949
	}
	// line 568
	if v22 == nil {
		goto L_08a6
	}
L_08a6:
	// line 26
	v23 := fmt.errorf("failed to flush temp cache file: %w", 35, 1, arg5)
	_ = v23
	if v23 != nil {
		goto L_090e
	}
	// line 31
	// line 65
	// line 568
L_090e:
	return
L_0949:
	// line 24
	var recv24 any
	v24 := recv24.close(16, 1, arg5)
	_ = v24
	// line 571
	if v24 == nil {
		goto L_0a1c
	}
	// line 572
	if v24 == nil {
		goto L_0978
	}
L_0978:
	// line 26
	v25 := fmt.errorf("failed to close temp cache file: %w", 35, 16, 1, arg5)
	_ = v25
	if v25 != nil {
		goto L_09e1
	}
	// line 31
	// line 65
	// line 572
L_09e1:
	return
L_0a1c:
	// line 438
	v26 := os.rename(v8, 1, arg5)
	_ = v26
	// line 576
	if v26 == nil {
		goto L_0a70
	}
	// line 577
	v27 := os.Remove(v8, 1, arg5)
	_ = v27
	// line 438
	v28 := os.rename(v8, 1, arg5)
	_ = v28
	// line 578
	if v28 != nil {
		goto L_0aa9
	}
L_0a70:
	// line 583
	// line 584
	return
L_0aa9:
	// line 438
	// line 579
	// line 578
	// line 579
	if 16 == nil {
		goto L_0b02
	}
	goto L_0b05
L_0b02:
L_0b05:
	// line 26
	v29 := fmt.errorf("failed to replace quota cache file %s: %w", 41, 16, 2, arg5)
	_ = v29
	if v29 != nil {
		goto L_0b78
	}
	// line 31
	// line 65
	// line 579
L_0b78:
	return
	return
	// line 504
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).SaveToDisk.func1
// Source: internal/engines/antigravity/telemetry/cache.go:554 (VA: 0x14061cec0, Size: 96 bytes)
func _QuotaCache_SaveToDisk_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 554
	// line 555
	// line 554
	// line 556
	// line 21
	// line 554
	// line 24
	v1 := arg3.close(arg4, arg5)
	_ = v1
	// line 557
	v2 := os.Remove(arg3, arg4, arg5)
	_ = v2
	// line 559
	return
	// line 554
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).LoadFromDisk
// Source: internal/engines/antigravity/telemetry/cache.go:591 (VA: 0x140600320, Size: 608 bytes)
// Recovered signature: func(...string) error
func (r *QuotaCache) LoadFromDisk(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 591
	// line 593
	if arg2 == nil {
		goto L_004e
	}
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	// line 594
	goto L_0053
	// line 596
L_004e:
	v2 := r.FilePath(arg1, arg3, arg4, arg5)
	_ = v2
L_0053:
	// line 600
	v3 := os.Stat(v2, arg1, arg3, arg4, arg5)
	_ = v3
	// line 601
	if arg1 != nil {
		goto L_009c
	}
	// line 600
	// line 601
	// line 606
L_009c:
	if arg1 != nil {
		goto L_00af
	}
L_00af:
	// line 611
	if v2 != nil {
		goto L_018b
	}
	// line 617
	// line 618
	v4 := r.loadFromDir("logs/quota_log", 14, arg3, arg4, arg5)
	_ = v4
	return
	// line 457
	v5 := filepath.Base(v2, 14, arg3, arg4, arg5)
	_ = v5
	// line 507
	// line 21
	// line 622
	if v5 != nil {
		goto L_0163
	}
	// line 628
	return
L_0163:
	// line 623
	// line 471
	v6 := filepath.Dir(v2, 15, arg3, arg4, arg5)
	_ = v6
	// line 624
	v7 := r.loadFromDir(v6, arg3, arg4, arg5)
	_ = v7
	return
L_018b:
	// line 612
	v8 := os.Stat("logs/quota_log.json", 19, arg3, arg4, arg5)
	_ = v8
	// line 615
	v9 := r.loadFromDir("logs/quota_log", 14, arg3, arg4, arg5)
	_ = v9
	return
	// line 613
	v10 := r.loadFile("logs/quota_log.json", 19, arg3, arg4, arg5)
	_ = v10
	return
	// line 607
	v11 := r.loadFromDir(v2, arg3, arg4, arg5)
	_ = v11
	return
	// line 602
	v12 := r.loadFile(v2, arg3, arg4, arg5)
	_ = v12
	return
	// line 591
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).loadFromDir
// Source: internal/engines/antigravity/telemetry/cache.go:631 (VA: 0x140600580, Size: 1120 bytes)
// Recovered signature: func(string) error
func (r *QuotaCache) loadFromDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 631
	// line 633
	// line 632
	v1 := GetTodayQuotaLogPath(r, 1, arg3, arg4, arg5)
	_ = v1
	// line 633
	v2 := os.Stat(v1, 1, arg3, arg4, arg5)
	_ = v2
	if 1 != nil {
		goto L_007e
	}
L_007e:
	// line 637
	v3 := os.ReadDir(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	// line 638
	if arg3 != nil {
		goto L_00a5
	}
	// line 646
	goto L_01eb
L_00a5:
	// line 637
	// line 91
	v4 := os.underlyingErrorIs(arg3, arg5)
	_ = v4
	// line 639
	if v4 != nil {
		goto L_01a1
	}
	// line 642
	// line 638
	// line 642
	if arg3 == nil {
		goto L_0123
	}
	goto L_0126
L_0123:
L_0126:
	// line 26
	v5 := fmt.errorf("failed to read quota directory %s: %w", 37, arg3, 2, arg5)
	_ = v5
	if v5 != nil {
		goto L_0198
	}
	// line 31
	// line 65
	// line 642
L_0198:
	return
L_01a1:
	// line 640
	return
	// line 634
	v6 := r.loadFile(v1, 2, arg5)
	_ = v6
	return
L_01ce:
	// line 646
L_01eb:
	// line 647
	goto L_01ce
	// line 21
	goto L_0285
L_0285:
	// line 507
	// line 647
	if 0 != nil {
		goto L_02a5
	}
	goto L_01ce
L_02a5:
	// line 648
	goto L_031a
L_031a:
	goto L_01ce
	// line 652
	if 0 != nil {
		goto L_035b
	}
	// line 653
	return
L_035b:
	// line 656
	v7 := sort.Slice(2, 1)
	_ = v7
	// line 660
	// line 131
	v8 := filepath.join(v7, 2, 1)
	_ = v8
	// line 661
	v9 := r.loadFile(v8, 1)
	_ = v9
	return
	// line 631
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).loadFromDir.func1
// Source: internal/engines/antigravity/telemetry/cache.go:656 (VA: 0x14061cf20, Size: 128 bytes)
func _QuotaCache_loadFromDir_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 656
	// line 657
	if arg0 >= nil {
		goto L_0056
	}
	// line 656
	// line 657
	if arg1 >= nil {
		goto L_0051
	}
	return
L_0051:
L_0056:
	// line 656
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaCache).loadFile
// Source: internal/engines/antigravity/telemetry/cache.go:664 (VA: 0x1406009e0, Size: 1472 bytes)
// Recovered signature: func(string) error
func (r *QuotaCache) loadFile(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 664
	// line 666
	// line 665
	v1 := os.ReadFile(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 666
	if arg3 == nil {
		goto L_0157
	}
	// line 665
	// line 91
	v2 := os.underlyingErrorIs(arg3, arg4, arg5)
	_ = v2
	// line 667
	if v2 != nil {
		goto L_014a
	}
	// line 670
	// line 666
	// line 670
	if arg3 == nil {
		goto L_00cc
	}
	goto L_00cf
L_00cc:
L_00cf:
	// line 26
	v3 := fmt.errorf("failed to read quota cache from %s: %w", 38, arg3, 2, arg5)
	_ = v3
	if v3 != nil {
		goto L_0141
	}
	// line 31
	// line 65
	// line 670
L_0141:
	return
L_014a:
	// line 668
	return
L_0157:
	// line 665
	// line 673
	v4 := strings.TrimSpace(2, arg5)
	_ = v4
	// line 678
	// line 111
	v5 := json_json.Unmarshal(1, 40, arg5)
	_ = v5
	// line 679
	if v5 != nil {
		goto L_0276
	}
	// line 680
	v6 := r.Lock(1, 40, arg5)
	_ = v6
	// line 681
	goto L_04b3
L_0276:
	// line 692
	// line 111
	v7 := json_json.Unmarshal(1, 8, arg5)
	_ = v7
	// line 693
	if v7 != nil {
		goto L_034a
	}
	// line 697
	v8 := r.Lock(1, 8, arg5)
	_ = v8
	// line 698
	goto L_03e5
L_034a:
	// line 694
	if r.filePath == nil {
		goto L_0359
	}
L_0359:
	// line 26
	v9 := fmt.errorf("failed to unmarshal quota cache json: %w", 40, 8, 1, arg5)
	_ = v9
	if v9 != nil {
		goto L_03c1
	}
	// line 31
	// line 65
	// line 694
L_03c1:
	return
	// line 674
	return
L_03d7:
	// line 698
L_03e5:
	// line 699
	// line 698
	// line 700
	v10 := normalizeLoadedQuotaEntry(1, arg5)
	_ = v10
	// line 701
	v11 := strings.ToLower(1, arg5)
	_ = v11
	goto L_0484
L_0484:
	goto L_03d7
	// line 704
	v12 := r.Unlock(r.matrix, 1, arg5)
	_ = v12
	// line 706
	return
L_04a6:
	// line 681
L_04b3:
	// line 682
	// line 681
	// line 683
	v13 := normalizeLoadedQuotaEntry(1, arg5)
	_ = v13
	// line 684
	v14 := strings.ToLower(1, arg5)
	_ = v14
	goto L_0559
L_0559:
	goto L_04a6
	// line 687
	v15 := r.Unlock(r.matrix, 1, arg5)
	_ = v15
	// line 688
	return
	// line 664
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.normalizeLoadedQuotaEntry
// Source: internal/engines/antigravity/telemetry/cache.go:709 (VA: 0x140600fa0, Size: 3968 bytes)
func normalizeLoadedQuotaEntry(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 709
	// line 710
	if arg0 == nil {
		goto L_006f
	}
	// line 713
	// line 714
	// line 715
	goto L_0094
L_006f:
	// line 711
	return
L_0078:
	// line 715
	// line 720
L_0094:
	// line 715
	// line 716
	// line 715
	// line 716
	v1 := strings.TrimSpace(arg5)
	_ = v1
	goto L_0078
	v2 := strings.TrimSpace(arg5)
	_ = v2
	// line 717
	goto L_0158
L_0158:
	goto L_0078
	// line 716
	goto L_0078
	// line 720
	// line 723
	goto L_024f
L_0246:
L_024f:
	if 0 >= nil {
		goto L_036b
	}
	// line 724
	if 0 >= nil {
		goto L_0f54
	}
	// line 723
	// line 724
	v3 := model.ResolveQuotaPool()
	_ = v3
	// line 725
	if 0 == nil {
		goto L_0359
	}
	// line 726
	if 0 >= nil {
		goto L_0f4f
	}
	// line 725
	// line 710
	// line 726
	// line 724
	// line 726
	goto L_0246
L_0359:
	// line 724
	// line 723
	// line 725
	goto L_0246
L_036b:
	// line 729
	// line 730
	v4 := sanitizeExtensionBuckets()
	_ = v4
	// line 732
	goto L_039a
L_039a:
	if 0 != nil {
		goto L_0417
	}
	// line 733
	v5 := ExtractExtensionBuckets()
	_ = v5
	if v5 == nil {
		goto L_03cf
	}
	goto L_03d1
L_03cf:
L_03d1:
	if 0 <= nil {
		goto L_040d
	}
	// line 734
	goto L_0404
L_0404:
	goto L_041a
L_040d:
	// line 738
	// line 733
	goto L_041a
L_0417:
	// line 738
L_041a:
	v6 := strings.ToUpper(v5)
	_ = v6
	// line 1264
	v7 := strings.Index(v6, "SUBSCRIPTION_REQUIRED", 21)
	_ = v7
	// line 63
	// line 738
	if v7 < nil {
		goto L_0457
	}
	// line 742
	// line 738
	goto L_0517
L_0457:
	// line 739
	v8 := strings.ToLower(arg0, 21)
	_ = v8
	// line 1264
	v9 := strings.Index(v8, "request-license", 15)
	_ = v9
	// line 63
	// line 739
	if v9 < nil {
		goto L_0499
	}
	// line 742
	// line 739
	goto L_0517
L_0499:
	// line 740
	goto L_050b
	v10 := strings.ToLower(15)
	_ = v10
	// line 1264
	v11 := strings.Index(v10, "request-license", 15)
	_ = v11
	// line 63
L_050b:
	// line 742
	// line 740
	goto L_0517
L_0517:
	// line 742
	// line 738
	// line 742
	if 0 == nil {
		goto L_062b
	}
	// line 743
	// line 744
	// line 746
	// line 747
	// line 748
	// line 749
	// line 751
	// line 747
	// line 748
	// line 749
	// line 751
	// line 747
	// line 748
	// line 749
	// line 750
	// line 751
	// line 752
	// line 753
L_062b:
	// line 757
	goto L_0671
	// line 738
	// line 757
	v12 := NormalizeTier()
	_ = v12
	goto L_0667
L_0667:
L_0671:
	if 0 == nil {
		goto L_0808
	}
	// line 758
	// line 759
	// line 760
	// line 759
	// line 760
	// line 759
	// line 760
	// line 762
	// line 760
	// line 759
	// line 760
	// line 762
	v13 := ResolveCanonicalBuckets(arg0, "claude-4-6")
	_ = v13
	// line 763
	return
L_0808:
	// line 767
	goto L_0837
L_0818:
	// line 777
L_0837:
	// line 767
	// line 768
	v14 := IsSummaryBucketName()
	_ = v14
	if v14 == nil {
		goto L_0818
	}
	// line 777
	goto L_0891
	// line 774
	return
L_087a:
	// line 777
L_0891:
	// line 778
	// line 777
	// line 778
	v15 := strings.TrimSpace()
	_ = v15
	v16 := strings.ToLower(v15)
	_ = v16
	// line 804
	goto L_0f12
	// line 816
	// line 779
	// line 816
	// line 804
	// line 805
	// line 806
	// line 807
	// line 267
	// line 807
	// line 810
	goto L_0a63
	// line 808
L_0a63:
	// line 812
	goto L_0a7c
L_0a7c:
	goto L_087a
	// line 813
	// line 814
	goto L_087a
	// line 830
	// line 813
	goto L_087a
	// line 780
	// line 781
	// line 782
	// line 783
	// line 267
	// line 783
	// line 786
	goto L_0bb7
	// line 784
L_0bb7:
	// line 788
	goto L_0bd1
L_0bd1:
	goto L_087a
	// line 789
	// line 790
	goto L_087a
	// line 830
	// line 789
	goto L_087a
	// line 816
	// line 779
	// line 816
	// line 817
	// line 818
	// line 819
	// line 267
	// line 819
	// line 822
	goto L_0d33
	// line 820
L_0d33:
	// line 824
	goto L_0d4c
L_0d4c:
	goto L_087a
	// line 825
	// line 826
	goto L_087a
	// line 830
	// line 825
	goto L_087a
	// line 792
	// line 793
	// line 794
	// line 795
	// line 267
	// line 795
	// line 798
	goto L_0eb3
	// line 796
L_0eb3:
	// line 800
	goto L_0ecc
L_0ecc:
	goto L_087a
	// line 801
	// line 802
	goto L_087a
	// line 830
	// line 801
	goto L_087a
L_0f12:
	// line 830
	// line 779
	goto L_087a
	// line 830
	v17 := appendQuotaSummaryModels(arg0)
	_ = v17
	// line 831
	v18 := ResolveCanonicalBuckets(arg0)
	_ = v18
	// line 832
	return
L_0f4f:
	// line 726
L_0f54:
	// line 724
	// line 709
	goto L_0000
	return
}
