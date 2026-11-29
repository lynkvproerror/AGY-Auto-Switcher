// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/telemetry/client.go).
package telemetry

import (
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/platform/paths"
	"as-auto-switcher/internal/platform/proc"
	"bytes"
	"context"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// QuotaFetchError size=56 bytes
type QuotaFetchError struct {
	Code          int    `json:"code"`                     // +0x0
	Message       string `json:"message"`                  // +0x8
	ErrorKind     string `json:"error_kind,omitempty"`     // +0x18
	ValidationURL string `json:"validation_url,omitempty"` // +0x28
}

// QuotaClient size=120 bytes
type QuotaClient struct {
	refresher               connector.OAuthRefresher // +0x0
	endpoint                string                   // +0x10
	codeAssistEndpoint      string                   // +0x20
	onboardUserEndpoint     string                   // +0x30
	availableModelsEndpoint string                   // +0x40
	httpClient              *http.Client             // +0x50
	userAgent               string                   // +0x58
	retryDelay              time.Duration            // +0x68
	onboardPollInterval     time.Duration            // +0x70
}

// ModelQuotaBucket size=144 bytes
type ModelQuotaBucket struct {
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

// ModelQuotaItem size=112 bytes
type ModelQuotaItem struct {
	Name               string   `json:"name"`                           // +0x0
	DisplayName        string   `json:"display_name,omitempty"`         // +0x10
	Percentage         int      `json:"percentage"`                     // +0x20
	RemainingFraction  *float64 `json:"remaining_fraction,omitempty"`   // +0x28
	ResetTime          string   `json:"reset_time"`                     // +0x30
	SupportsImages     bool     `json:"supports_images,omitempty"`      // +0x40
	ThinkingBudget     int      `json:"thinking_budget,omitempty"`      // +0x48
	Recommended        bool     `json:"recommended,omitempty"`          // +0x50
	MaxTokens          int      `json:"max_tokens,omitempty"`           // +0x58
	MaxOutputTokens    int      `json:"max_output_tokens,omitempty"`    // +0x60
	IsQuotaExhausted   bool     `json:"is_quota_exhausted,omitempty"`   // +0x68
	QuotaInfoMissing   bool     `json:"quota_info_missing,omitempty"`   // +0x69
	Proto3ZeroInferred bool     `json:"proto3_zero_inferred,omitempty"` // +0x6a
}

// rawBucketInfo size=208 bytes
type rawBucketInfo struct {
	RemainingFraction      *float64       `json:"remainingFraction"`        // +0x0
	RemainingFractionSnake *float64       `json:"remaining_fraction"`       // +0x8
	RemainingPercentage    *float64       `json:"remaining_percentage"`     // +0x10
	RemainingPctCamel      *float64       `json:"remainingPercentage"`      // +0x18
	RemainingAmount        *int64         `json:"remainingAmount"`          // +0x20
	RemainingAmountSnake   *int64         `json:"remaining_amount"`         // +0x28
	ResetTimeRaw           jsontext.Value `json:"resetTime"`                // +0x30
	ResetTimeSnakeRaw      jsontext.Value `json:"reset_time"`               // +0x48
	TokenType              string         `json:"tokenType"`                // +0x60
	TokenTypeSnake         string         `json:"token_type"`               // +0x70
	ModelID                string         `json:"modelId"`                  // +0x80
	ModelIDSnake           string         `json:"model_id"`                 // +0x90
	BucketName             string         `json:"bucket_name"`              // +0xa0
	BucketNameCamel        string         `json:"bucketName"`               // +0xb0
	Disabled               *bool          `json:"disabled,omitempty"`       // +0xc0
	DisabledSnake          *bool          `json:"disabled_snake,omitempty"` // +0xc8
}

// AccountQuotaData size=600 bytes
type AccountQuotaData struct {
	Email             string                      `json:"email"`                         // +0x0
	Tier              string                      `json:"tier,omitempty"`                // +0x10
	Claude            ModelQuotaBucket            `json:"claude"`                        // +0x20
	Gemini            ModelQuotaBucket            `json:"gemini"`                        // +0xb0
	RawBuckets        []ModelQuotaBucket          `json:"raw_buckets,omitempty"`         // +0x140
	ExtensionBuckets  map[string]ModelQuotaBucket `json:"extension_buckets,omitempty"`   // +0x158
	Models            []ModelQuotaItem            `json:"models,omitempty"`              // +0x160
	ProjectID         string                      `json:"project_id,omitempty"`          // +0x178
	IsGcpTos          bool                        `json:"is_gcp_tos,omitempty"`          // +0x188
	Credits           []CreditInfo                `json:"credits,omitempty"`             // +0x190
	IsForbidden       bool                        `json:"is_forbidden,omitempty"`        // +0x1a8
	QuotaError        *QuotaFetchError            `json:"quota_error,omitempty"`         // +0x1b0
	ValidationURL     string                      `json:"validation_url,omitempty"`      // +0x1b8
	TosBlocked        bool                        `json:"tos_blocked,omitempty"`         // +0x1c8
	TosBlockSource    string                      `json:"tos_block_source,omitempty"`    // +0x1d0
	TosReason         string                      `json:"tos_reason,omitempty"`          // +0x1e0
	QuotaSummaryStale bool                        `json:"quota_summary_stale,omitempty"` // +0x1f0
	QuotaSummaryError string                      `json:"quota_summary_error,omitempty"` // +0x1f8
	ResetTime         time.Time                   `json:"reset_time"`                    // +0x208
	Status            string                      `json:"status"`                        // +0x220
	ErrorMessage      string                      `json:"error_message,omitempty"`       // +0x230
	LastUpdated       time.Time                   `json:"last_updated"`                  // +0x240
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.parseMajorMinorPatch
// Source: internal/engines/antigravity/telemetry/client.go:90 (VA: 0x140601f20, Size: 416 bytes)
func parseMajorMinorPatch(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 90
	// line 1121
	// line 17
	if arg1 == nil {
		goto L_0035
	}
	// line 102
	// line 103
L_0035:
	// line 91
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 92
	// line 91
	// line 95
	v2 := strings.IndexAny(v1, "-+", 2, arg4, arg5)
	_ = v2
	if v2 < nil {
		goto L_0079
	}
	// line 96
	if v2 <= nil {
		goto L_007e
	}
	goto L_0168
L_0079:
	// line 98
L_007e:
	// line 342
	v3 := strings.genSplit(v1, ".", 1, -1)
	_ = v3
	// line 99
	// line 342
	// line 102
	v4 := strconv.Atoi(1, -1)
	_ = v4
	// line 103
	v5 := strconv.Atoi(v3, 1, -1)
	_ = v5
	// line 104
	// line 105
	return
	// line 108
	goto L_0139
	// line 103
	// line 109
	v6 := strconv.Atoi(v3, -1)
	_ = v6
	// line 113
L_0139:
	return
	// line 100
	return
	// line 93
	return
L_0168:
	// line 96
	// line 90
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.isSemverGreaterOrEqual
// Source: internal/engines/antigravity/telemetry/client.go:116 (VA: 0x1406020c0, Size: 224 bytes)
func isSemverGreaterOrEqual(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 116
	// line 119
	// line 117
	v1 := parseMajorMinorPatch(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 118
	v2 := parseMajorMinorPatch(arg2, arg3, arg4, arg5)
	_ = v2
	// line 117
	// line 119
	// line 118
	// line 119
	// line 122
	if v2 != v1 {
		goto L_0089
	}
	// line 125
	// line 126
	return
	// line 128
	return
L_0089:
	// line 123
	return
	// line 120
	return
	// line 116
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.resolveCloudCodeVersion
// Source: internal/engines/antigravity/telemetry/client.go:139 (VA: 0x1406021a0, Size: 1216 bytes)
func resolveCloudCodeVersion(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 139
	// line 140
	v1 := os.Getenv("ANTIGRAVITY_CLOUD_CODE_VERSION", 30, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.TrimSpace(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 141
	v3 := isSemverGreaterOrEqual(v2, "2.25.0", 6, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0267
	}
	// line 146
	// line 94
	// line 72
	if 1 >= nil {
		goto L_008c
	}
	// line 74
	v4 := sync.runtime_SemacquireRWMutexR(v3, 6, arg4, arg5)
	_ = v4
	// line 94
L_008c:
	// line 147
	goto L_00cb
	v5 := time.Since(6, arg4, arg5)
	_ = v5
	// line 94
L_00cb:
	// line 147
	if 30000000000 != nil {
		goto L_021e
	}
	// line 152
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00f0
	}
	// line 122
	v6 := v5.rUnlockSlow(-1, 6, arg4, arg5)
	_ = v6
L_00f0:
	// line 158
	v7 := connector.GetCachedServerInfo(v6, 6, arg4, arg5)
	_ = v7
	if v7 != nil {
		goto L_010a
	}
	goto L_0160
L_010a:
	v8 := isSemverGreaterOrEqual("2.25.0", 6, arg4, arg5)
	_ = v8
	if v8 != nil {
		goto L_0142
	}
	goto L_0160
L_0142:
	// line 159
	v9 := strings.TrimSpace(6, arg4, arg5)
	_ = v9
	// line 164
L_0160:
	if 1 == nil {
		goto L_016b
	}
	goto L_01cd
L_016b:
	// line 165
	v10 := connector.ReadLatestDaemonHubLSVersion(v9, 6, arg4, arg5)
	_ = v10
	v11 := isSemverGreaterOrEqual(v10, "2.25.0", 6, arg4, arg5)
	_ = v11
	if v11 != nil {
		goto L_01b0
	}
	goto L_01c5
L_01b0:
	// line 166
	v12 := strings.TrimSpace(v10, "2.25.0", 6, arg4, arg5)
	_ = v12
L_01c5:
	// line 171
L_01cd:
	if v11 == nil {
		goto L_01db
	}
	goto L_0285
L_01db:
	// line 172
	v13 := connector.QueryLanguageServerProcesses(1, v12, 6, arg4, arg5)
	_ = v13
	if 6 == nil {
		goto L_0203
	}
	goto L_027d
L_0203:
	// line 173
	goto L_03ef
	// line 172
	goto L_027d
L_021e:
	// line 148
	// line 149
	// line 94
	// line 120
	if -1 >= nil {
		goto L_025e
	}
	// line 148
	// line 122
	var recv14 any
	v14 := recv14.rUnlockSlow(-1, 6, arg4, arg5)
	_ = v14
	// line 150
L_025e:
	return
L_0267:
	// line 142
	return
L_027d:
	// line 190
L_0285:
	if -1 != nil {
		goto L_02a5
	}
	// line 191
	v15 := paths.AntigravityAppBinaryCandidates(-1, v2, v12, 6, arg4, arg5)
	_ = v15
	goto L_0366
L_02a5:
	// line 199
	v16 := v15.Lock(v12, 6, arg4, arg5)
	_ = v16
	// line 200
	goto L_02f1
L_02f1:
	// line 201
	v17 := time.Now(6, arg4, arg5)
	_ = v17
	// line 202
	v18 := v17.Unlock(6, arg4, arg5)
	_ = v18
	// line 204
	return
L_0352:
	// line 191
L_0366:
	// line 192
	v19 := proc.ReadAppVersion(6, arg4, arg5)
	_ = v19
	goto L_03c0
	v20 := isSemverGreaterOrEqual(v19, "2.25.0", 6, arg4, arg5)
	_ = v20
L_03c0:
	if v20 == nil {
		goto L_0352
	}
	goto L_03d3
L_03d3:
	// line 199
	goto L_02a5
L_03db:
	// line 173
L_03ef:
	// line 174
	v21 := strings.TrimSpace(6, arg4, arg5)
	_ = v21
	// line 177
	var recv22 any
	v22 := recv22.FindStringSubmatch(6, arg4, arg5)
	_ = v22
	// line 178
	// line 179
	v23 := strings.TrimSpace(6, arg4, arg5)
	_ = v23
	// line 180
	v24 := isSemverGreaterOrEqual(v23, "2.25.0", 6, arg4, arg5)
	_ = v24
	if v24 == nil {
		goto L_03db
	}
	// line 183
	goto L_027d
	// line 173
	goto L_027d
	// line 139
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.BuildLoadCodeAssistUserAgent
// Source: internal/engines/antigravity/telemetry/client.go:208 (VA: 0x140602660, Size: 160 bytes)
func BuildLoadCodeAssistUserAgent(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 208
	// line 209
	v1 := resolveCloudCodeVersion(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf("antigravity/%s %s/%s google-api-nodejs-client/10.3.0", 52, 3, arg5)
	_ = v2
	return
	// line 208
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.BuildCloudCodeUserAgent
// Source: internal/engines/antigravity/telemetry/client.go:213 (VA: 0x140602700, Size: 160 bytes)
func BuildCloudCodeUserAgent(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 213
	// line 214
	v1 := resolveCloudCodeVersion(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf("antigravity/%s (aidev_client; os_type=%s; arch=%s; cl=1003475615)", 65, 3, arg5)
	_ = v2
	return
	// line 213
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.buildCloudCodeMetadata
// Source: internal/engines/antigravity/telemetry/client.go:234 (VA: 0x1406027a0, Size: 736 bytes)
func buildCloudCodeMetadata(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 234
	// line 244
	// line 235
	// line 238
	v1 := resolveCloudCodeVersion(arg0, "ANTIGRAVITY", 7, arg4, arg5)
	_ = v1
	// line 235
	goto L_0117
L_0117:
	// line 244
	v2 := model.SanitizeCloudCodeProjectID(arg0, arg1, "GEMINI", 10, v1, arg5)
	_ = v2
	// line 245
	goto L_02a4
L_02a4:
	// line 247
	return
	// line 234
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.buildLoadCodeAssistPayload
// Source: internal/engines/antigravity/telemetry/client.go:250 (VA: 0x140602a80, Size: 416 bytes)
func buildLoadCodeAssistPayload(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 250
	// line 251
	v1 := model.SanitizeCloudCodeProjectID(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 252
	// line 253
	v2 := buildCloudCodeMetadata(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 252
	goto L_0094
L_0094:
	// line 256
	// line 257
	goto L_0140
L_0140:
	// line 186
	v3 := json.Marshal(v1, 1)
	_ = v3
	// line 259
	return
	// line 250
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCloudCodeBaseURL
// Source: internal/engines/antigravity/telemetry/client.go:271 (VA: 0x140602c20, Size: 224 bytes)
func ResolveCloudCodeBaseURL(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 271
	// line 273
	// line 272
	v1 := model.SanitizeCloudCodeProjectID(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 273
	v2 := strings.EqualFold(v1, "aicode-consumers", 16, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0050
	}
	goto L_006b
L_0050:
	v3 := strings.EqualFold(v1, "projects/aicode-consumers", 25, arg4, arg5)
	_ = v3
L_006b:
	// line 274
	if arg2 == nil {
		goto L_0096
	}
	// line 273
	// line 274
	if v3 != nil {
		goto L_0096
	}
	// line 275
	return
L_0096:
	// line 277
	return
	// line 271
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaFetchError).Error
// Source: internal/engines/antigravity/telemetry/client.go:411 (VA: 0x140602d00, Size: 32 bytes)
// Recovered signature: func() string
func (r *QuotaFetchError) Error(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 411
	if r == nil {
		goto L_0011
	}
	// line 414
	return
L_0011:
	// line 412
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.FormatGoogleValidationURL
// Source: internal/engines/antigravity/telemetry/client.go:418 (VA: 0x140602d20, Size: 2624 bytes)
func FormatGoogleValidationURL(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 418
	// line 421
	// line 419
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 420
	v2 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v2
	// line 421
	// line 422
	return
	// line 420
	// line 424
	v3 := url.Parse(v1, arg3, arg4, arg5)
	_ = v3
	// line 425
	// line 424
	// line 428
	v4 := strings.ToLower(arg3, arg4, arg5)
	_ = v4
	// line 429
	goto L_0131
	// line 428
	// line 429
	if v4 != nil {
		goto L_00ea
	}
	// line 21
	// line 429
	goto L_0131
L_00ea:
	v5 := v3.Query(19, arg3, arg4, arg5)
	_ = v5
	// line 899
	// line 900
	// line 429
	goto L_0121
	// line 899
	// line 903
L_0121:
	// line 429
	// line 21
L_0131:
	// line 429
	// line 507
	// line 21
	// line 452
	if v4 != nil {
		goto L_0177
	}
	// line 466
	return
L_0177:
	// line 453
	v6 := v3.Query(10, 8, arg4, arg5)
	_ = v6
	// line 899
	// line 900
	// line 454
	goto L_01c0
	// line 899
	// line 903
L_01c0:
	// line 454
	// line 455
	// line 909
	goto L_0212
L_0212:
	goto L_0274
L_0274:
	// line 899
	// line 900
	// line 457
	goto L_02a6
	// line 899
	// line 903
L_02a6:
	// line 457
	// line 458
	// line 909
	goto L_02f2
L_02f2:
	goto L_0354
L_0354:
	// line 899
	// line 900
	// line 460
	goto L_0386
	// line 899
	// line 903
L_0386:
	// line 460
	// line 461
	// line 909
	goto L_03d2
L_03d2:
	goto L_0434
L_0434:
	// line 463
	v7 := v6.Encode(5, 16, arg5)
	_ = v7
	// line 464
	v8 := v3.String(5, 16, arg5)
	_ = v8
	return
	// line 430
	v9 := v3.Query(5, 16, arg5)
	_ = v9
	// line 899
	// line 900
	// line 431
	goto L_04c0
	// line 899
	// line 903
L_04c0:
	// line 431
	// line 432
	// line 909
	goto L_0512
L_0512:
	goto L_0574
L_0574:
	// line 899
	// line 900
	// line 434
	goto L_05a6
	// line 899
	// line 903
L_05a6:
	// line 434
	// line 435
	// line 909
	goto L_05f2
L_05f2:
	goto L_0654
L_0654:
	// line 899
	// line 900
	// line 437
	goto L_0686
	// line 899
	// line 903
L_0686:
	// line 437
	// line 438
	// line 909
	goto L_06d2
L_06d2:
	goto L_0734
L_0734:
	// line 899
	// line 900
	// line 440
	goto L_076c
	// line 899
	// line 903
L_076c:
	// line 441
	v10 := url.Parse(8, 16, arg5)
	_ = v10
	goto L_07c0
	v11 := strings.ToLower(8, 16, arg5)
	_ = v11
	// line 507
	// line 21
	goto L_07b3
L_07b3:
	// line 441
	// line 442
L_07c0:
	// line 441
	if 0 == nil {
		goto L_09a3
	}
	// line 442
	v12 := v10.Query("google.com", 8, 16, arg5)
	_ = v12
	// line 899
	// line 900
	// line 443
	goto L_0800
	// line 899
	// line 903
L_0800:
	// line 443
	// line 444
	// line 909
	goto L_0852
L_0852:
	goto L_08b4
L_08b4:
	// line 445
	v13 := v12.Encode(8, 16, arg5)
	_ = v13
	// line 446
	v14 := v10.String(8, 16, arg5)
	_ = v14
	// line 909
	goto L_093e
L_093e:
	goto L_09a0
L_09a0:
L_09a3:
	// line 449
	v15 := v9.Encode(8, 16, arg5)
	_ = v15
	// line 450
	v16 := v3.String(8, 16, arg5)
	_ = v16
	return
	// line 426
	return
	// line 418
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ParseGoogleAPIErrorWithEmail
// Source: internal/engines/antigravity/telemetry/client.go:470 (VA: 0x140603760, Size: 2496 bytes)
func ParseGoogleAPIErrorWithEmail(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 470
	// line 495
	// line 471
	// line 488
	v1 := strings.TrimSpace(arg1, arg2, 1, arg3, arg4, arg5)
	_ = v1
	// line 495
	// line 111
	v2 := json.Unmarshal(arg1, arg2, 64, arg5)
	_ = v2
	// line 495
	if v2 != nil {
		goto L_01aa
	}
	// line 499
	// line 495
	// line 499
	// line 496
	// line 499
	if arg0 == nil {
		goto L_0146
	}
	goto L_0143
	// line 502
L_0143:
L_0146:
	// line 499
	// line 502
	goto L_0660
	// line 525
	// line 495
	goto L_01d5
L_01aa:
	// line 525
L_01d5:
	s3 := v1 + " " + 1 + arg1 + arg2
	_ = s3
	v4 := connector.IsTOSViolationError(s3, v1)
	_ = v4
	// line 529
	v5 := strings.ToUpper(arg1, arg2, s3, v1)
	_ = v5
	// line 530
	v6 := strings.ToLower(v1, s3)
	_ = v6
	// line 529
	// line 531
	// line 1264
	v7 := strings.Index(v5, "SUBSCRIPTION_REQUIRED", 21)
	_ = v7
	// line 63
	// line 534
	// line 529
	// line 534
	if v4 == nil {
		goto L_0315
	}
	// line 538
	// line 534
	goto L_03ac
L_0315:
	if v4 == nil {
		goto L_0326
	}
	// line 529
	// line 538
	// line 534
	goto L_03ac
L_0326:
	// line 1264
	v8 := strings.Index(v5, "VALIDATION_REQUIRED", 19)
	_ = v8
	// line 63
	// line 534
	if v8 < nil {
		goto L_0351
	}
	goto L_0378
L_0351:
	// line 1264
	v9 := strings.Index(v6, "verify your account", 19)
	_ = v9
	// line 63
L_0378:
	// line 534
	if 1 == nil {
		goto L_0395
	}
	// line 529
	// line 534
	// line 529
	// line 534
	goto L_03ac
L_0395:
	// line 529
	// line 534
	// line 529
	// line 538
L_03ac:
	if v4 == nil {
		goto L_03c5
	}
	// line 546
	// line 538
	goto L_0484
L_03c5:
	if 0 == nil {
		goto L_0474
	}
	if 0 != nil {
		goto L_0464
	}
	// line 539
	if 0 == nil {
		goto L_03f8
	}
	// line 529
	// line 540
	goto L_0484
L_03f8:
	// line 541
	v10 := arg1.FindString(arg2, 19)
	_ = v10
	// line 529
	// line 541
	goto L_044c
	// line 542
	v11 := strings.TrimRight(".,;)", 4)
	_ = v11
	// line 529
L_044c:
	// line 534
	// line 529
	// line 538
	goto L_0484
L_0464:
	// line 529
	// line 546
	// line 538
	goto L_0484
L_0474:
	// line 529
	// line 546
L_0484:
	if v4 != nil {
		goto L_04c2
	}
	if 0 != nil {
		goto L_0490
	}
	// line 529
	// line 546
	goto L_04c2
L_0490:
	// line 547
	v12 := FormatGoogleValidationURL(arg3, arg4)
	_ = v12
	// line 529
	// line 534
	// line 550
	// line 538
L_04c2:
	// line 551
	if v4 == nil {
		goto L_04d6
	}
	// line 554
	goto L_0543
L_04d6:
	// line 538
	// line 551
	if "TOS_VIOLATION" == nil {
		goto L_04e8
	}
	// line 556
	goto L_0543
L_04e8:
	// line 534
	// line 551
	if v4 == nil {
		goto L_04fe
	}
	// line 559
	goto L_0543
L_04fe:
	// line 560
	if arg0 != 401 {
		goto L_0520
	}
	// line 561
	goto L_0543
L_0520:
	// line 562
	if arg0 != 403 {
		goto L_0537
	}
	// line 563
	goto L_0543
L_0537:
L_0543:
	// line 566
	// line 567
	// line 568
	// line 569
	// line 570
	// line 568
	goto L_05d8
	// line 569
	// line 570
L_05d8:
	// line 568
	// line 569
	// line 570
	// line 566
	return
	// line 502
	// line 525
	// line 502
L_0660:
	if arg0 <= nil {
		goto L_094d
	}
	// line 503
	// line 502
	// line 503
	v13 := strings.TrimSpace(v4)
	_ = v13
	v14 := strings.ToUpper(v13, v4)
	_ = v14
	// line 504
	// line 1264
	v15 := strings.Index(v14, "TOS_VIOLATION", 13)
	_ = v15
	// line 63
	// line 504
	if v15 < nil {
		goto L_0742
	}
	// line 507
	// line 504
	goto L_0754
L_0742:
	// line 507
L_0754:
	goto L_0787
	// line 502
	// line 510
	// line 507
	// line 1264
L_0787:
	// line 507
	if v14 != nil {
		goto L_07b7
	}
	// line 1264
	v16 := strings.Index(v14, "VALIDATION", 10)
	_ = v16
	// line 63
	// line 507
	if v16 < nil {
		goto L_07be
	}
	// line 510
	// line 502
	// line 510
L_07b7:
	// line 507
	goto L_07d5
L_07be:
	// line 510
	// line 502
	// line 510
L_07d5:
	// line 513
	// line 510
	goto L_0807
	// line 513
	goto L_0807
L_0807:
	v17 := strings.TrimSpace("validation_url", 14)
	_ = v17
	// line 515
	goto L_0874
	// line 517
	// line 513
	goto L_0874
	// line 517
L_0874:
	goto L_08e0
L_08aa:
	// line 502
	// line 517
	// line 502
L_08e0:
	// line 517
	// line 518
	v18 := strings.TrimSpace()
	_ = v18
	goto L_08aa
	goto L_08aa
L_094d:
	// line 525
	// line 502
	goto L_01d5
	// line 470
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ModelQuotaItem.EffectiveFraction
// Source: internal/engines/antigravity/telemetry/client.go:593 (VA: 0x140604120, Size: 160 bytes)
// Recovered signature: func() float64
func (r ModelQuotaItem) EffectiveFraction(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 593
	// line 594
	return
	// line 593
	// line 596
	// line 597
	// line 598
	// line 601
	// line 602
	return
	// line 604
	return
	// line 599
	return
	// line 606
	// line 593
	// line 606
	// line 607
	return
	// line 609
	// line 610
	// line 613
	// line 614
	return
	// line 616
	return
	// line 611
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*ModelQuotaBucket).UnmarshalJSON
// Source: internal/engines/antigravity/telemetry/client.go:637 (VA: 0x1406041c0, Size: 544 bytes)
// Recovered signature: func([]uint8) error
func (r *ModelQuotaBucket) UnmarshalJSON(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 637
	// line 655
	// line 639
	v1 := new(struct{})
	_ = v1
	// line 653
	goto L_0052
L_0052:
	// line 639
	// line 653
	// line 111
	v2 := json.Unmarshal(arg1, arg2, arg3, v1, arg5)
	_ = v2
	// line 655
	if v2 != nil {
		goto L_01d8
	}
	// line 658
	// line 659
	goto L_00fa
	// line 660
	// line 661
	goto L_00fa
	// line 663
	r.RemainingFraction = -4616189618054758400
	// line 667
L_00fa:
	// line 666
	// line 667
	goto L_0132
	// line 668
	// line 669
	goto L_0132
	// line 671
	r.FiveHourFraction = -4616189618054758400
L_0132:
	// line 674
	// line 675
	goto L_0168
	// line 676
	// line 677
	goto L_0168
	// line 679
	r.WeeklyFraction = -4616189618054758400
L_0168:
	// line 682
	// line 683
	// line 685
	// line 686
	goto L_01a4
	// line 687
	// line 688
L_01a4:
	// line 690
	// line 691
	goto L_01ce
	// line 692
	// line 693
L_01ce:
	// line 695
	return
L_01d8:
	// line 656
	return
	// line 637
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*AccountQuotaData).UnmarshalJSON
// Source: internal/engines/antigravity/telemetry/client.go:727 (VA: 0x1406043e0, Size: 1696 bytes)
// Recovered signature: func([]uint8) error
func (r *AccountQuotaData) UnmarshalJSON(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 727
	// line 736
	// line 729
	// line 734
	goto L_0076
L_0076:
	// line 729
	// line 734
	// line 111
	v1 := json.Unmarshal(arg1, arg2, arg3, 24, arg5)
	_ = v1
	// line 736
	if v1 != nil {
		goto L_04f4
	}
	// line 739
	// line 740
	// line 739
	// line 740
	// line 744
	// line 745
	// line 740
	goto L_0268
	// line 742
	// line 744
	// line 745
	// line 742
L_0268:
	// line 744
	// line 745
	// line 744
	// line 745
	// line 749
	// line 745
	goto L_03ca
	// line 747
	// line 749
	// line 747
L_03ca:
	// line 749
	// line 750
	r.Claude = "claude-4-6"
	// line 752
	// line 753
	r.Gemini = r.Gemini
	// line 755
	if r.ExtensionBuckets != 0 {
		goto L_047f
	}
	// line 756
	goto L_0475
L_0475:
	// line 758
L_047f:
	if r.ExtensionBuckets == nil {
		goto L_0490
	}
	goto L_0492
L_0490:
L_0492:
	if 0 != nil {
		goto L_04fd
	}
	// line 759
	v2 := ExtractExtensionBuckets(r.RawBuckets, "claude-4-6", r.ExtensionBuckets, arg5)
	_ = v2
	goto L_057a
L_04f4:
	// line 737
	return
L_04fd:
	// line 763
	return
L_050a:
	// line 760
	// line 759
L_057a:
	// line 760
	goto L_050a
	// line 727
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.extractProjectID
// Source: internal/engines/antigravity/telemetry/client.go:800 (VA: 0x140604a80, Size: 512 bytes)
func extractProjectID(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 800
	// line 801
	if arg1 == nil {
		goto L_01b8
	}
	// line 804
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 805
	// line 806
	return
	// line 502
	// line 17
	// line 808
	// line 804
	// line 809
	// line 111
	v2 := json.Unmarshal(arg0, arg1, arg2, 16, arg5)
	_ = v2
	// line 810
	if v2 == nil {
		goto L_019e
	}
	// line 17
	// line 502
	// line 17
	// line 814
	// line 815
	// line 111
	v3 := json.Unmarshal(arg0, arg1, arg2, 16, arg5)
	_ = v3
	// line 818
	if v3 == nil {
		goto L_0181
	}
	// line 822
	return
L_0181:
	// line 819
	v4 := model.SanitizeCloudCodeProjectID(16, arg5)
	_ = v4
	return
L_019e:
	// line 811
	v5 := model.SanitizeCloudCodeProjectID(16, arg5)
	_ = v5
	return
L_01b8:
	// line 802
	return
	// line 800
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).customBaseURL
// Source: internal/engines/antigravity/telemetry/client.go:875 (VA: 0x140604c80, Size: 160 bytes)
// Recovered signature: func() string
func (r *QuotaClient) customBaseURL(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 875
	// line 876
	// line 1264
	v1 := strings.Index(r.endpoint, "/v1internal:", 12, arg4, arg5)
	_ = v1
	// line 876
	if v1 <= nil {
		goto L_004f
	}
	// line 877
	if v1 > nil {
		goto L_0073
	}
	return
L_004f:
	// line 879
	v2 := strings.TrimRight(r.endpoint, "/", 1, arg4, arg5)
	_ = v2
	return
L_0073:
	// line 877
	// line 875
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).SetCodeAssistEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:883 (VA: 0x140604d20, Size: 96 bytes)
// Recovered signature: func(string)
func (r *QuotaClient) SetCodeAssistEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 883
	// line 884
	r.codeAssistEndpoint = arg1
	// line 885
	return
	// line 883
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).SetOnboardUserEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:888 (VA: 0x140604d80, Size: 96 bytes)
// Recovered signature: func(string)
func (r *QuotaClient) SetOnboardUserEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 888
	// line 889
	r.onboardUserEndpoint = arg1
	// line 890
	return
	// line 888
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).SetAvailableModelsEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:893 (VA: 0x140604de0, Size: 96 bytes)
// Recovered signature: func(string)
func (r *QuotaClient) SetAvailableModelsEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 893
	// line 894
	r.availableModelsEndpoint = arg1
	// line 895
	return
	// line 893
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).CodeAssistEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:898 (VA: 0x140604e40, Size: 512 bytes)
// Recovered signature: func(...CloudCodeContext) string
func (r *QuotaClient) CodeAssistEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 898
	// line 899
	// line 872
	goto L_007a
	if 1 == 77 {
		goto L_004a
	}
	goto L_007a
L_004a:
	// line 899
	// line 872
	// line 903
	// line 904
	// line 872
	// line 908
L_007a:
	// line 902
	if r.endpoint == nil {
		goto L_00c9
	}
	// line 903
	if arg2 == nil {
		goto L_00b7
	}
	// line 904
	v1 := ResolveCloudCodeBaseURL(arg3, arg4, arg5)
	_ = v1
	s2 := v1 + "/v1internal:loadCodeAssist" + 26 + arg5 + arg6 + arg7
	_ = s2
	return
L_00b7:
	// line 906
	return
L_00c9:
	// line 908
	// line 1264
	v3 := strings.Index("retrieveUserQuotaSummary", 24, 26, arg5)
	_ = v3
	// line 63
	// line 908
	if v3 >= nil {
		goto L_0174
	}
	// line 911
	// line 1264
	v4 := strings.Index(r.endpoint, "retrieveUserQuota", 17, 26, arg5)
	_ = v4
	// line 63
	// line 911
	if v4 < nil {
		goto L_014b
	}
	// line 912
	v5 := strings.Replace(r.endpoint, "retrieveUserQuota", 17, "loadCodeAssist", 14)
	_ = v5
	return
L_014b:
	// line 914
	v6 := r.customBaseURL("retrieveUserQuota", 17, "loadCodeAssist", 14)
	_ = v6
	s7 := v6 + "/loadCodeAssist" + 15 + 14 + 1 + arg7
	_ = s7
	return
L_0174:
	// line 909
	v8 := strings.Replace(r.endpoint, "retrieveUserQuotaSummary", 24, "loadCodeAssist", 14)
	_ = v8
	return
	// line 899
	// line 900
	return
	// line 898
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).OnboardUserEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:918 (VA: 0x140605040, Size: 384 bytes)
// Recovered signature: func(...CloudCodeContext) string
func (r *QuotaClient) OnboardUserEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 918
	// line 919
	// line 872
	goto L_007a
	if 1 == 77 {
		goto L_004a
	}
	goto L_007a
L_004a:
	// line 919
	// line 872
	// line 923
	// line 924
	// line 872
	// line 928
L_007a:
	// line 922
	if r.endpoint == nil {
		goto L_00c9
	}
	// line 923
	if arg2 == nil {
		goto L_00b7
	}
	// line 924
	v1 := ResolveCloudCodeBaseURL(arg3, arg4, arg5)
	_ = v1
	s2 := v1 + "/v1internal:onboardUser" + 23 + arg5 + arg6 + arg7
	_ = s2
	return
L_00b7:
	// line 926
	return
L_00c9:
	// line 928
	// line 1264
	v3 := strings.Index("/v1internal:", 12, 23, arg5)
	_ = v3
	// line 63
	// line 928
	if v3 < nil {
		goto L_0113
	}
	// line 929
	v4 := r.customBaseURL("/v1internal:", 12, 23, arg5)
	_ = v4
	s5 := v4 + "/v1internal:onboardUser" + 23 + arg5 + arg6 + arg7
	_ = s5
	return
L_0113:
	// line 931
	v6 := r.customBaseURL(v4, "/v1internal:onboardUser", 23, arg5)
	_ = v6
	s7 := v6 + "/onboardUser" + 12 + arg5 + arg6 + arg7
	_ = s7
	return
	// line 919
	// line 920
	return
	// line 918
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).AvailableModelsEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:935 (VA: 0x1406051c0, Size: 384 bytes)
// Recovered signature: func(CloudCodeContext) string
func (r *QuotaClient) AvailableModelsEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 935
	// line 936
	// line 872
	// line 936
	// line 872
	goto L_0080
	// line 936
	// line 872
	// line 940
	// line 872
	// line 942
L_0080:
	// line 872
	// line 939
	if r.endpoint == nil {
		goto L_00b0
	}
	// line 940
	v1 := ResolveCloudCodeBaseURL(arg1, arg2, arg4, arg5)
	_ = v1
	s2 := v1 + "/v1internal:fetchAvailableModels" + 32 + arg5 + arg6 + arg7
	_ = s2
	return
L_00b0:
	// line 942
	// line 1264
	v3 := strings.Index("/v1internal:", 12, 32, arg5)
	_ = v3
	// line 63
	// line 942
	if v3 < nil {
		goto L_00fa
	}
	// line 943
	v4 := r.customBaseURL("/v1internal:", 12, 32, arg5)
	_ = v4
	s5 := v4 + "/v1internal:fetchAvailableModels" + 32 + arg5 + arg6 + arg7
	_ = s5
	return
L_00fa:
	// line 945
	v6 := r.customBaseURL(v4, "/v1internal:fetchAvailableModels", 32, arg5)
	_ = v6
	s7 := v6 + "/fetchAvailableModels" + 21 + arg5 + arg6 + arg7
	_ = s7
	return
	// line 936
	// line 937
	return
	// line 935
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).QuotaSummaryEndpoint
// Source: internal/engines/antigravity/telemetry/client.go:949 (VA: 0x140605340, Size: 256 bytes)
// Recovered signature: func(CloudCodeContext) string
func (r *QuotaClient) QuotaSummaryEndpoint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 949
	// line 872
	goto L_006e
	// line 951
	// line 872
	// line 953
L_006e:
	// line 872
	// line 950
	if r.endpoint == nil {
		goto L_009e
	}
	// line 951
	v1 := ResolveCloudCodeBaseURL(arg1, arg2, arg4, arg5)
	_ = v1
	s2 := v1 + "/v1internal:retrieveUserQuotaSummary" + 36 + arg5 + arg6 + arg7
	_ = s2
	return
L_009e:
	// line 953
	return
	// line 949
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.parseCodeAssistResponse
// Source: internal/engines/antigravity/telemetry/client.go:968 (VA: 0x140605440, Size: 1728 bytes)
func parseCodeAssistResponse(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 968
	// line 971
	// line 968
	// line 969
	// line 970
	v1 := new(struct{})
	_ = v1
	// line 111
	v2 := json.Unmarshal(arg0, arg1, arg2, v1, arg5)
	_ = v2
	// line 971
	if v2 != nil {
		goto L_021b
	}
	// line 975
	// line 976
	// line 977
	goto L_012d
	// line 979
L_012d:
	// line 976
	// line 979
	goto L_0155
	// line 976
L_0155:
	// line 979
	// line 982
	// line 979
	goto L_0175
	// line 982
	// line 979
	goto L_0175
	// line 982
	// line 979
	goto L_0175
	// line 982
L_0175:
	// line 983
	// line 985
	// line 986
	// line 989
	v3 := NormalizeTier(v1, 7307499608708837990, arg5)
	_ = v3
	// line 990
	v4 := extractProjectID(7307499608708837990, arg5)
	_ = v4
	// line 991
	// line 993
	// line 996
	goto L_066c
	// line 994
	goto L_02ae
	// line 992
	goto L_02ae
L_021b:
	// line 972
	return
L_02ae:
	// line 1004
	goto L_02d4
L_02b8:
	// line 1018
L_02d4:
	// line 1004
	// line 1005
	// line 1004
	// line 1005
	v5 := strings.TrimSpace(v1)
	_ = v5
	v6 := strings.TrimSpace(v1)
	_ = v6
	// line 1008
	// line 1009
	// line 1010
	// line 1012
	// line 1013
	// line 1014
	// line 1015
	// line 1012
	goto L_02b8
	// line 1018
	// line 1019
	goto L_054f
L_04a8:
	// line 1034
	return
L_053b:
	// line 1019
L_054f:
	// line 1020
	// line 1019
	// line 1020
	v7 := connector.IsTOSViolationError()
	_ = v7
	if v7 == nil {
		goto L_053b
	}
	// line 1021
	v8 := strings.TrimSpace()
	_ = v8
	// line 1022
	// line 1023
	v9 := strings.TrimSpace()
	_ = v9
	// line 1025
	// line 1026
	// line 1027
	goto L_063c
L_063c:
	// line 1028
	// line 1025
	// line 1030
	goto L_04a8
	// line 996
L_066c:
	// line 997
	// line 996
	// line 997
	// line 998
	// line 999
	goto L_02ae
	// line 968
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.resolveOnboardTierID
// Source: internal/engines/antigravity/telemetry/client.go:1037 (VA: 0x140605b00, Size: 416 bytes)
func resolveOnboardTierID(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1037
	// line 1039
	// line 1038
	v1 := new(struct{})
	_ = v1
	// line 111
	v2 := json.Unmarshal(arg0, arg1, arg2, v1, arg5)
	_ = v2
	// line 1039
	if v2 != nil {
		goto L_009c
	}
	// line 1042
	goto L_00ad
L_009c:
	// line 1040
	return
L_00a6:
	// line 1042
L_00ad:
	// line 1043
	// line 1042
	// line 1043
	v3 := strings.TrimSpace(v1, arg5)
	_ = v3
	// line 1047
	// line 1042
	// line 1043
	goto L_00a6
	// line 1044
	v4 := strings.TrimSpace(v1, arg5)
	_ = v4
	return
	// line 1047
	// line 1048
	v5 := strings.TrimSpace(arg5)
	_ = v5
	// line 1049
	return
	// line 1051
	return
	// line 1053
	v6 := strings.TrimSpace(arg5)
	_ = v6
	// line 1054
	return
	// line 1056
	v7 := strings.TrimSpace(v1, arg5)
	_ = v7
	return
	// line 1037
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).tryOnboardUser
// Source: internal/engines/antigravity/telemetry/client.go:1059 (VA: 0x140605ca0, Size: 2176 bytes)
func (r *QuotaClient) tryOnboardUser(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1059
	// line 1061
	// line 1060
	v1 := r.OnboardUserEndpoint(arg4, arg5)
	_ = v1
	// line 1061
	// line 1060
	// line 1061
	v2 := strings.TrimSpace(arg5, arg6, arg4)
	_ = v2
	// line 1062
	return
	// line 1065
	goto L_00d9
	// line 1066
	v3 := model.SanitizeCloudCodeProjectID(arg4, arg5)
	_ = v3
L_00d9:
	// line 1068
	// line 1069
	// line 1068
	goto L_0165
L_0165:
	// line 1070
	v4 := buildCloudCodeMetadata(v3, 6, arg4, arg5)
	_ = v4
	// line 1068
	goto L_01da
L_01da:
	// line 1072
	// line 1073
	goto L_0254
L_0254:
	// line 1075
	// line 186
	v5 := json.Marshal(v3, 1)
	_ = v5
	// line 1076
	if 1 != nil {
		goto L_0526
	}
	// line 186
	// line 1080
	// line 1093
	// line 159
	// line 1081
	// line 1093
	// line 159
	goto L_0390
L_0390:
	// line 1120
	// line 1121
	if 4 == nil {
		goto L_0519
	}
	if 40 == nil {
		goto L_0519
	}
	// line 1124
	// line 1120
	// line 1264
	v6 := strings.Index(v1, "/v1internal:", 12, 40)
	_ = v6
	// line 1129
	if v6 <= nil {
		goto L_0448
	}
	// line 1130
	if v6 > nil {
		goto L_0817
	}
	// line 1137
	// line 1130
	goto L_04e0
L_0448:
	// line 872
	goto L_048f
	goto L_048f
	// line 1132
L_048f:
	// line 1131
	if r.endpoint == nil {
		goto L_04cd
	}
	// line 1065
	// line 1133
	goto L_04d2
	// line 1134
	v7 := ResolveCloudCodeBaseURL(12, 40)
	_ = v7
	goto L_04d2
L_04cd:
	// line 1132
	v8 := v7.customBaseURL(12, 40)
	_ = v8
L_04d2:
	// line 1153
	// line 1137
L_04e0:
	goto L_0560
	// line 1125
	v9 := extractProjectID(12, 40)
	_ = v9
	return
L_0519:
	// line 1122
	return
L_0526:
	// line 1077
	return
	// line 1137
	// line 1153
	// line 1150
	// line 1137
	// line 1150
L_0560:
	// line 1137
	// line 1139
	// line 170
	v10 := time.NewTimer(r.onboardPollInterval, 12, 40)
	_ = v10
	// line 1138
	// line 1139
	// line 1141
	// line 1138
	// line 1141
	if v10 != nil {
		goto L_07fd
	}
	// line 1144
	v11 := strings.TrimSpace(2, 1)
	_ = v11
	// line 1145
	// line 17
	// line 102
	// line 103
	// line 1121
	goto L_0635
	// line 1146
L_0635:
	// line 502
	// line 17
	// line 1146
	// line 17
	// line 1147
	if v11 == nil {
		goto L_066d
	}
	// line 1150
	// line 1147
	goto L_0693
L_066d:
	// line 1148
	s12 := "v1internal/" + 11 + v11 + 1 + _QuotaClient_tryOnboardUser_func1 + arg7
	_ = s12
L_0693:
	// line 1150
	v13 := strings.TrimRight(v8, "/", 1)
	_ = v13
	s14 := v13 + "/" + 1 + s12 + "v1internal/" + arg7
	_ = s14
	// line 1151
	goto L_07c0
	// line 159
	goto L_0772
L_0772:
	// line 1153
L_07c0:
	// line 1155
	if 4 == nil {
		goto L_07f0
	}
	if 40 == nil {
		goto L_07f0
	}
	// line 1158
	// line 1159
	v15 := extractProjectID(40)
	_ = v15
	return
L_07f0:
	// line 1156
	return
L_07fd:
	// line 1140
	return
	// line 1162
	return
L_0817:
	// line 1130
	// line 1059
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).tryOnboardUser.func1
// Source: internal/engines/antigravity/telemetry/client.go:1093 (VA: 0x14061cfa0, Size: 1760 bytes)
func _QuotaClient_tryOnboardUser_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1093
	// line 1094
	v1 := http.NewRequestWithContext(arg0, arg1, arg2, arg3)
	_ = v1
	// line 1095
	// line 1094
	// line 1098
	s2 := "Bearer " + 7 + arg3 + arg4 + arg5
	_ = s2
	// line 40
	// line 22
	v3 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7, arg3)
	_ = v3
	goto L_0134
L_0134:
	goto L_019f
L_019f:
	// line 1099
	// line 40
	// line 22
	v4 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, arg3)
	_ = v4
	goto L_0260
L_0260:
	// line 1100
	// line 40
	// line 22
	v5 := textproto.CanonicalMIMEHeaderKey("Accept", 6, arg3)
	_ = v5
	goto L_0323
L_0323:
	// line 1101
	v6 := arg3.LoadCodeAssistUserAgent()
	_ = v6
	// line 40
	// line 22
	v7 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, arg3)
	_ = v7
	goto L_03af
L_03af:
	goto L_0415
L_0415:
	// line 1102
	// line 40
	// line 22
	v8 := textproto.CanonicalMIMEHeaderKey("X-Goog-Api-Client", 17, arg3)
	_ = v8
	goto L_04df
L_04df:
	// line 1104
	// line 604
	v9 := v1.do(arg3)
	_ = v9
	// line 1105
	// line 604
	// line 1108
	goto L_063e
	// line 1106
	return
	// line 1096
	return
L_054a:
	// line 1108
	v10 := io.ReadAll(arg3)
	_ = v10
	// line 1109
	// line 1110
	// line 1111
	return
	// line 1113
	// line 111
	v11 := json.Unmarshal(v10, 48, arg3)
	_ = v11
	// line 1114
	if v11 == nil {
		goto L_0628
	}
	// line 1115
	return
L_0628:
	// line 1117
	return
L_063e:
	// line 1108
	goto L_054a
	goto L_054a
	// line 1093
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).FetchProjectMetadataWithContext
// Source: internal/engines/antigravity/telemetry/client.go:1167 (VA: 0x140606520, Size: 3584 bytes)
// Recovered signature: func(context.Context, string, string, ...CloudCodeContext) ProjectMetadataResult
func (r *QuotaClient) FetchProjectMetadataWithContext(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1167
	// line 1170
	// line 1167
	// line 1168
	// line 1170
	goto L_00f9
	// line 1171
	// line 1172
	v1 := model.SanitizeCloudCodeProjectID(arg3, arg4, arg5)
	_ = v1
	// line 1174
L_00f9:
	v2 := r.CodeAssistEndpoint(1, arg4, arg5)
	_ = v2
	// line 1175
	// line 1174
	// line 1178
	v3 := buildLoadCodeAssistPayload(v1, 1, arg4, arg5)
	_ = v3
	// line 1179
	if 1 != nil {
		goto L_0811
	}
	// line 1178
	// line 159
	goto L_01d4
L_01d4:
	// line 1182
	v4 := http.NewRequestWithContext(arg1, arg2, "POST", 4, v2)
	_ = v4
	// line 1183
	// line 1182
	// line 1186
	s5 := "Bearer " + 7 + arg3 + arg4 + arg6 + 40
	_ = s5
	// line 40
	// line 22
	v6 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7, arg3, arg4)
	_ = v6
	goto L_02d7
L_02d7:
	goto L_0340
L_0340:
	// line 1187
	// line 40
	// line 22
	v7 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, arg4)
	_ = v7
	goto L_0407
L_0407:
	// line 1188
	// line 40
	// line 22
	v8 := textproto.CanonicalMIMEHeaderKey("Accept", 6, arg4)
	_ = v8
	goto L_04ce
L_04ce:
	// line 1189
	v9 := r.LoadCodeAssistUserAgent(arg4)
	_ = v9
	// line 40
	// line 22
	v10 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, arg4)
	_ = v10
	goto L_0563
L_0563:
	goto L_05cc
L_05cc:
	// line 1190
	// line 40
	// line 22
	v11 := textproto.CanonicalMIMEHeaderKey("X-Goog-Api-Client", 17, arg4)
	_ = v11
	goto L_0694
L_0694:
	// line 1192
	// line 604
	v12 := r.httpClient.do(v4, r, arg4)
	_ = v12
	// line 1193
	// line 604
	// line 1196
	goto L_0d46
	// line 1194
	return
	// line 1184
	return
L_0811:
	// line 1180
	return
	// line 1176
	return
L_093d:
	// line 1196
	v13 := io.ReadAll(2)
	_ = v13
	// line 1197
	// line 1198
	// line 1202
	// line 1207
	v14 := parseCodeAssistResponse(v13)
	_ = v14
	// line 1208
	// line 1207
	// line 1208
	// line 1209
	v15 := resolveOnboardTierID(v13)
	_ = v15
	// line 1212
	// line 1214
	// line 1210
	// line 1214
	v16 := r.tryOnboardUser(arg1, arg2, arg3, arg4, v15)
	_ = v16
	// line 1215
	// line 1219
	return
	// line 1202
	// line 1203
	v17 := ParseGoogleAPIErrorWithEmail(v1, v13, arg5, arg6)
	_ = v17
	// line 1204
	return
	// line 1199
	return
L_0d46:
	// line 1196
	goto L_093d
	goto L_093d
	// line 1167
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).FetchTier
// Source: internal/engines/antigravity/telemetry/client.go:1229 (VA: 0x140607320, Size: 224 bytes)
// Recovered signature: func(context.Context, string) string
func (r *QuotaClient) FetchTier(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1229
	// line 1230
	// line 1224
	v1 := r.FetchProjectMetadataWithContext(arg1, arg2, arg3, arg4)
	_ = v1
	// line 1225
	// line 1231
	return
	// line 1229
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).SetUserAgent
// Source: internal/engines/antigravity/telemetry/client.go:1235 (VA: 0x140607400, Size: 96 bytes)
// Recovered signature: func(string)
func (r *QuotaClient) SetUserAgent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1235
	// line 1236
	r.userAgent = arg1
	// line 1237
	return
	// line 1235
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).UserAgent
// Source: internal/engines/antigravity/telemetry/client.go:1240 (VA: 0x140607460, Size: 224 bytes)
// Recovered signature: func() string
func (r *QuotaClient) UserAgent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1240
	// line 1241
	// line 1244
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 94
L_004d:
	// line 1245
	// line 1246
	// line 94
	// line 120
	if -1 >= nil {
		goto L_008f
	}
	// line 1245
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 1248
	// line 1247
L_008f:
	// line 1248
	return
	// line 1250
	v3 := BuildCloudCodeUserAgent(-1, arg3, arg4, arg5)
	_ = v3
	return
	// line 1241
	// line 1242
	return
	// line 1240
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).LoadCodeAssistUserAgent
// Source: internal/engines/antigravity/telemetry/client.go:1254 (VA: 0x140607540, Size: 224 bytes)
// Recovered signature: func() string
func (r *QuotaClient) LoadCodeAssistUserAgent(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1254
	// line 1255
	// line 1258
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 94
L_004d:
	// line 1259
	// line 1260
	// line 94
	// line 120
	if -1 >= nil {
		goto L_008f
	}
	// line 1259
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 1262
	// line 1261
L_008f:
	// line 1262
	return
	// line 1264
	v3 := BuildLoadCodeAssistUserAgent(-1, arg3, arg4, arg5)
	_ = v3
	return
	// line 1255
	// line 1256
	return
	// line 1254
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).fetchAvailableModels
// Source: internal/engines/antigravity/telemetry/client.go:1287 (VA: 0x140607620, Size: 6848 bytes)
func (r *QuotaClient) fetchAvailableModels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1287
	// line 1294
	// line 1293
	v1 := r.AvailableModelsEndpoint(arg4, arg5)
	_ = v1
	// line 1294
	// line 1293
	// line 1298
	// line 1299
	v2 := model.SanitizeCloudCodeProjectID(arg4, arg5)
	_ = v2
	// line 1300
	goto L_011b
L_011b:
	// line 1302
	// line 186
	v3 := json.Marshal(v1, "project", 1, v2)
	_ = v3
	// line 1304
	// line 1305
	// line 1309
	// line 1305
	goto L_01f3
	// line 1295
	return
L_01bd:
	// line 1312
	// line 159
	// line 1330
	// line 1312
	// line 159
	// line 1320
L_01f3:
	// line 1312
	// line 159
	goto L_025c
L_025c:
	// line 1313
	v4 := http.NewRequestWithContext(arg1, arg2, "POST", 4, v1)
	_ = v4
	// line 1314
	// line 1313
	// line 1317
	s5 := "Bearer " + 7 + arg3 + arg4 + 40
	_ = s5
	// line 40
	// line 22
	v6 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7, arg3, arg4)
	_ = v6
	goto L_0361
L_0361:
	goto L_03ca
L_03ca:
	// line 1318
	// line 40
	// line 22
	v7 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12, arg4)
	_ = v7
	goto L_0494
L_0494:
	// line 1319
	// line 40
	// line 22
	v8 := textproto.CanonicalMIMEHeaderKey("Accept", 6, arg4)
	_ = v8
	goto L_055f
L_055f:
	// line 1320
	v9 := r.UserAgent(arg4)
	_ = v9
	// line 40
	// line 22
	v10 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10, arg4)
	_ = v10
	goto L_05f7
L_05f7:
	goto L_0660
L_0660:
	// line 1321
	// line 40
	// line 22
	v11 := textproto.CanonicalMIMEHeaderKey("X-Goog-Api-Client", 17, arg4)
	_ = v11
	goto L_0727
L_0727:
	// line 1323
	// line 604
	v12 := r.httpClient.do(v4, r, arg4)
	_ = v12
	// line 1324
	// line 604
	// line 1337
	goto L_1a05
	// line 1312
	// line 1326
	// line 604
	// line 1328
	// line 1330
	// line 170
	v13 := time.NewTimer(r.retryDelay)
	_ = v13
	// line 1327
	// line 1328
	// line 1330
	// line 1327
	// line 1330
	if v13 != nil {
		goto L_084d
	}
	// line 1312
	// line 1331
	goto L_01bd
L_084d:
	// line 1329
	return
	// line 1334
	return
	// line 1315
	return
	// line 1482
	return
L_08bd:
	// line 1337
	v14 := io.ReadAll(40)
	_ = v14
	// line 1338
	// line 1339
	if 0 == nil {
		goto L_0a1e
	}
	// line 1312
	// line 1341
	// line 1343
	// line 1345
	// line 170
	v15 := time.NewTimer(r.retryDelay, 40)
	_ = v15
	// line 1342
	// line 1343
	// line 1345
	// line 1342
	// line 1345
	if v15 != nil {
		goto L_09d8
	}
	// line 1312
	// line 1346
	goto L_01bd
L_09d8:
	// line 1344
	return
	// line 1349
	return
L_0a1e:
	// line 1352
	// line 1357
	// line 1361
	// line 1352
	// line 1362
	v16 := ParseGoogleAPIErrorWithEmail(v14, arg5, arg6)
	_ = v16
	// line 1363
	// line 26
	v17 := fmt.errorf("%w: server returned status %d: %s", 33, 3)
	_ = v17
	if v17 != nil {
		goto L_0ba1
	}
	// line 31
	// line 65
	// line 1363
L_0ba1:
	// line 1364
	if v16 == nil {
		goto L_0c89
	}
	goto L_0c70
	// line 1365
	goto L_0c70
	// line 1366
	goto L_0c70
	// line 1367
	// line 1366
	// line 1367
L_0c70:
	// line 1364
	// line 1367
	return
L_0c89:
	// line 1369
	// line 1312
	// line 1369
	goto L_0cc5
	// line 1312
L_0cc5:
	// line 1369
	// line 872
	goto L_0d51
	goto L_0d51
	// line 1376
	// line 1384
	// line 1312
	// line 1376
	// line 872
	// line 1384
	// line 872
	goto L_0d51
	// line 1376
	// line 1369
	goto L_0d51
	// line 1312
	// line 1376
L_0d51:
	// line 1369
	if 0 != nil {
		goto L_0e8d
	}
	// line 1376
	// line 1312
	// line 1376
	goto L_0d84
	// line 1312
L_0d84:
	// line 1376
	// line 1378
	// line 1380
	// line 170
	v18 := time.NewTimer(r.retryDelay, 16, v16)
	_ = v18
	// line 1377
	// line 1378
	// line 1380
	// line 1377
	// line 1380
	if v18 != nil {
		goto L_0e45
	}
	// line 1312
	// line 1381
	goto L_01bd
L_0e45:
	// line 1379
	return
	// line 1384
	return
L_0e8d:
	// line 1371
	// line 1373
	// line 170
	v19 := time.NewTimer(r.retryDelay, v16)
	_ = v19
	// line 1370
	// line 1371
	// line 1373
	// line 1370
	// line 1373
	if v19 != nil {
		goto L_0f39
	}
	// line 1312
	// line 1374
	goto L_01bd
L_0f39:
	// line 1372
	return
	// line 1387
	// line 111
	v20 := json.Unmarshal(v14, 8)
	_ = v20
	// line 1388
	if v20 != nil {
		goto L_104c
	}
	// line 1391
	// line 1396
	goto L_12c6
	// line 1392
	return
L_104c:
	// line 1389
	// line 26
	v21 := fmt.errorf("failed to parse fetchAvailableModels JSON: %w", 45, 1)
	_ = v21
	if v21 != nil {
		goto L_10c3
	}
	// line 31
	// line 65
	// line 1389
L_10c3:
	return
	// line 26
	v22 := fmt.errorf("fetchAvailableModels endpoint returned 404", 42, 16)
	_ = v22
	if v22 != nil {
		goto L_1129
	}
	// line 31
	// line 65
	// line 1358
L_1129:
	return
	// line 1353
	v23 := ParseGoogleAPIErrorWithEmail(403, v14, arg5, arg6, 16)
	_ = v23
	// line 1354
	// line 26
	v24 := fmt.errorf("%w: server returned status %d: %s", 33, 3, 16)
	_ = v24
	if v24 != nil {
		goto L_126c
	}
	// line 31
	// line 65
	// line 1354
L_126c:
	return
L_1289:
	// line 1396
L_12c6:
	// line 1397
	// line 1396
	// line 1397
	v25 := model.ResolveQuotaPool()
	_ = v25
	// line 1398
	v26 := strings.ToLower()
	_ = v26
	// line 1399
	v27 := strings.ToLower()
	_ = v27
	// line 1400
	goto L_14a4
	// line 1399
	// line 1264
	v28 := strings.Index(v26, "gemini", 6)
	_ = v28
	// line 63
	// line 1400
	if v28 < nil {
		goto L_1470
	}
	goto L_14a4
L_1470:
	// line 63
	// line 1264
	v29 := strings.Index(v27, "gemini", 6)
	_ = v29
	// line 1400
	goto L_14a4
	goto L_14a4
	goto L_14a4
L_14a4:
	if 0 == nil {
		goto L_14c5
	}
	// line 1396
	// line 1401
	goto L_1289
L_14c5:
	// line 1411
	// line 1415
	// line 1416
	goto L_14e6
L_14e6:
	// line 1418
	v30 := parseResetTime(6)
	_ = v30
	// line 267
	if v30 != nil {
		goto L_1510
	}
	// line 1419
	goto L_1547
L_1510:
	// line 1418
	// line 1420
	v31 := v30.Format("2006-01-02T15:04:05Z07:00", 25)
	_ = v31
	// line 1422
	// line 267
L_1547:
	// line 1422
	// line 1423
	// line 1434
	// line 1439
	// line 1434
	// line 1439
	// line 267
	// line 1439
	goto L_1608
	// line 1441
	v32 := new(float64)
	_ = v32
	// line 1457
	// line 1443
	goto L_1788
	// line 267
	// line 1439
	goto L_1608
	// line 1436
	v33 := new(float64)
	_ = v33
	// line 1457
	// line 1438
	goto L_1788
	// line 267
L_1608:
	if 0 != nil {
		goto L_162a
	}
	// line 1444
	if 0 != nil {
		goto L_162a
	}
	// line 1453
	goto L_1788
L_162a:
	// line 1446
	v34 := new(float64)
	_ = v34
	// line 1457
	// line 1450
	goto L_1788
	// line 1425
	v35 := new(float64)
	_ = v35
	// line 1426
	if 0 <= nil {
		goto L_168b
	}
	// line 1427
L_168b:
	// line 1429
	if 0 <= nil {
		goto L_16ac
	}
	// line 1430
	goto L_16b6
L_16ac:
L_16b6:
	// line 1433
	// line 35
	// line 101
	// line 100
	// line 102
	// line 104
	// line 106
	// line 105
	goto L_1745
	// line 108
	// line 114
	// line 35
	// line 115
	// line 116
	goto L_1745
L_1745:
	// line 41
	// line 1433
	// line 118
	// line 1457
	// line 1433
	goto L_1788
L_1788:
	// line 1457
	// line 1470
	// line 1458
	// line 1459
	// line 1460
	// line 1461
	// line 1462
	// line 1463
	// line 1464
	// line 1465
	// line 1466
	// line 1467
	// line 1468
	// line 1469
	// line 1470
	// line 1457
	if 0 < 0 {
		goto L_189c
	}
	goto L_18b8
L_189c:
L_18b8:
	// line 1396
	// line 1457
	// line 1396
	// line 1457
	goto L_1289
	// line 1475
	// line 1396
	// line 1475
	v36 := sort.Slice(1)
	_ = v36
	// line 1479
	return
L_1a05:
	// line 1337
	goto L_08bd
	goto L_08bd
	// line 1287
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).fetchAvailableModels.func1
// Source: internal/engines/antigravity/telemetry/client.go:1475 (VA: 0x14061d680, Size: 128 bytes)
func _QuotaClient_fetchAvailableModels_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1475
	// line 1476
	if arg0 >= nil {
		goto L_0056
	}
	// line 1475
	// line 1476
	if arg1 >= nil {
		goto L_0051
	}
	return
L_0051:
L_0056:
	// line 1475
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.parseResetTime
// Source: internal/engines/antigravity/telemetry/client.go:1510 (VA: 0x1406090e0, Size: 1440 bytes)
func parseResetTime(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1510
	// line 1511
	if arg1 == nil {
		goto L_0555
	}
	// line 1514
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	// line 1515
	// line 1516
	return
	// line 502
	// line 17
	// line 1520
	// line 21
	// line 507
	// line 21
	// line 1520
	goto L_00a0
L_00a0:
	if 0 == nil {
		goto L_0293
	}
	// line 1514
	// line 1521
	// line 111
	v2 := json.Unmarshal(arg0, arg1, arg2, 16, arg5)
	_ = v2
	// line 1522
	if v2 != nil {
		goto L_028e
	}
	// line 1523
	v3 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, 16, arg5)
	_ = v3
	// line 1524
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1524
	return
	// line 1526
	v4 := time.Parse("2006-01-02T15:04:05Z07:00", 25, 59453308800, arg5)
	_ = v4
	// line 1527
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1527
	return
	// line 1529
	v5 := time.Parse("2006-01-02 15:04:05Z", 20, 59453308800, arg5)
	_ = v5
L_028e:
	// line 17
L_0293:
	// line 502
	// line 17
	// line 1536
	// line 1537
	// line 111
	v6 := json.Unmarshal(arg0, arg1, arg2, 16, arg5)
	_ = v6
	// line 1541
	if v6 != nil {
		goto L_0412
	}
	// line 1542
	// line 1656
	// line 1657
	// line 1542
	// line 1657
	// line 1658
	// line 1659
	// line 1661
	// line 1660
	goto L_0385
	// line 1542
L_0385:
	// line 1364
	// line 1665
	// line 1542
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1542
	return
L_0412:
	// line 1547
	v7 := new(int64)
	_ = v7
	// line 111
	v8 := json.Unmarshal(arg0, arg1, arg2, v7, arg5)
	_ = v8
	// line 1548
	if v8 != nil {
		goto L_0495
	}
L_0495:
	// line 1552
	return
	// line 1364
	// line 1665
	// line 1549
	// line 1369
	// line 222
	// line 1549
	return
	// line 1530
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1530
	return
L_0555:
	// line 1512
	return
	// line 1510
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*rawBucketInfo).toModelQuotaBucket
// Source: internal/engines/antigravity/telemetry/client.go:1555 (VA: 0x140609680, Size: 1792 bytes)
func (r *rawBucketInfo) toModelQuotaBucket(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1555
	// line 1556
	// line 1557
	// line 1558
	// line 1559
	// line 1563
	// line 1564
	goto L_0141
	// line 1565
	// line 1566
	goto L_0141
	// line 1567
	// line 1568
	goto L_0141
	// line 1569
	// line 1570
L_0141:
	// line 1573
	// line 1574
	goto L_017a
	// line 1576
L_017a:
	// line 1579
	if r.RemainingFraction == nil {
		goto L_0194
	}
	// line 1580
	goto L_01f2
L_0194:
	// line 1581
	if r.RemainingFractionSnake == nil {
		goto L_01ac
	}
	// line 1582
	goto L_01f2
L_01ac:
	// line 1583
	if r.RemainingPercentage == nil {
		goto L_01d0
	}
	// line 1584
	goto L_01f2
L_01d0:
	// line 1585
	if r.RemainingPctCamel == nil {
		goto L_01f2
	}
	// line 1586
L_01f2:
	// line 1591
	if r.RemainingAmount == nil {
		goto L_0208
	}
	// line 1592
	goto L_021c
L_0208:
	// line 1593
	if r.RemainingAmountSnake == nil {
		goto L_021c
	}
	// line 1594
L_021c:
	// line 1597
	if r.Disabled == nil {
		goto L_0234
	}
	// line 1598
	goto L_024f
L_0234:
	// line 1599
	if r.DisabledSnake == nil {
		goto L_024f
	}
	// line 1600
L_024f:
	// line 1603
	// line 1563
	// line 1603
	// line 1604
	v1 := parseResetTime(r.ResetTimeRaw, arg3, arg5)
	_ = v1
	// line 1606
	// line 267
	if v1 != 0 {
		goto L_02d7
	}
	// line 1606
	// line 1607
	v2 := parseResetTime(r.ResetTimeSnakeRaw, arg3, arg5)
	_ = v2
L_02d7:
	// line 1612
	// line 267
	if v2 != 0 {
		goto L_0309
	}
	// line 1612
L_0309:
	// line 1613
	// line 1614
	// line 1617
	v3 := strings.TrimSpace(r.BucketNameCamel, arg3, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg5)
	_ = v4
	// line 1618
	v5 := model.ResolveQuotaPool(r.BucketNameCamel)
	_ = v5
	// line 1619
	v6 := time.Now(v5)
	_ = v6
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1619
	v7 := classifyBucketCycleWindow(v4, v2)
	_ = v7
	// line 1620
	// line 1621
	// line 1622
	// line 1623
	// line 1625
	// line 1626
	goto L_056a
	// line 1619
	// line 1628
	if v7 == nil {
		goto L_056a
	}
	// line 1629
	if v7 < nil {
		goto L_0558
	}
	// line 1630
	// line 1631
L_0558:
	// line 1633
	// line 1634
L_056a:
	// line 1638
	// line 1639
	v8 := model.ResolveQuotaPool(r.BucketNameCamel)
	_ = v8
	// line 1640
	// line 1641
	// line 1640
	// line 1641
	// line 1642
	goto L_065b
	// line 1644
	v9 := extractBucketFallbackToken(v4)
	_ = v9
	// line 1645
L_065b:
	// line 1650
	return
	// line 1555
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.classifyBucketCycleWindow
// Source: internal/engines/antigravity/telemetry/client.go:1655 (VA: 0x140609d80, Size: 576 bytes)
func classifyBucketCycleWindow(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1655
	// line 1678
	// line 1676
	// line 1677
	// line 1678
	// line 1679
	// line 1678
	// line 1680
	if arg2 == nil {
		goto L_0111
	}
	// line 1679
	// line 1680
	if arg3 != nil {
		goto L_00ae
	}
	// line 1678
	// line 1687
	if arg2 != nil {
		goto L_0115
	}
	goto L_0111
L_00ae:
	// line 1264
	v1 := strings.Index(arg0, arg1, "5h", 2, arg4, arg5)
	_ = v1
	// line 63
	// line 1682
	if v1 >= nil {
		goto L_00f7
	}
	// line 1264
	v2 := strings.Index(arg2, arg3, "5h", 2, arg4, arg5)
	_ = v2
	// line 63
	// line 1682
	if v2 < nil {
		goto L_0104
	}
L_00f7:
	// line 1683
	return
L_0104:
	// line 1685
	return
L_0111:
	// line 1679
	// line 1687
	if 1 == nil {
		goto L_011b
	}
L_0115:
	// line 1688
	return
L_011b:
	// line 267
	if arg4 != nil {
		goto L_0131
	}
	// line 1692
	if arg5 == nil {
		goto L_0174
	}
	goto L_0136
L_0131:
	// line 1693
L_0136:
	v3 := arg4.Sub(arg5, arg6)
	_ = v3
	// line 1694
	if 43199999999999 >= nil {
		goto L_01c8
	}
	// line 1697
	if v3 > 86400000000000 {
		goto L_01bb
	}
L_0174:
	// line 1703
	if arg8 != 7 {
		goto L_01b1
	}
	// line 1704
	return
L_01b1:
	// line 1707
	return
L_01bb:
	// line 1698
	return
L_01c8:
	// line 1695
	return
	// line 1655
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.classifyBucketCycleWindow.func1
// Source: internal/engines/antigravity/telemetry/client.go:1656 (VA: 0x14061fee0, Size: 576 bytes)
func _classifyBucketCycleWindow_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1656
	// line 1657
	// line 1264
	v1 := strings.Index(arg0, arg1, "5-hour", 6, arg4, arg5)
	_ = v1
	// line 63
	// line 1657
	if v1 < nil {
		goto L_0039
	}
	goto L_005a
L_0039:
	// line 1264
	v2 := strings.Index(arg0, arg1, "five_hour", 9, arg4, arg5)
	_ = v2
	// line 63
L_005a:
	// line 1657
	if 1 != nil {
		goto L_007e
	}
	// line 1264
	v3 := strings.Index(arg0, arg1, "five-hour", 9, arg4, arg5)
	_ = v3
	// line 63
	// line 1657
	if v3 < nil {
		goto L_0085
	}
L_007e:
	goto L_0087
L_0085:
L_0087:
	// line 1660
	// line 1264
	v4 := strings.Index(arg0, arg1, "7-day", 5, arg4, arg5)
	_ = v4
	// line 63
	// line 1660
	if v4 < nil {
		goto L_00b2
	}
	goto L_00fa
L_00b2:
	// line 1264
	v5 := strings.Index(arg0, arg1, "7_day", 5, arg4, arg5)
	_ = v5
	// line 63
	// line 1660
	if v5 < nil {
		goto L_00d9
	}
	goto L_00fa
L_00d9:
	// line 1264
	v6 := strings.Index(arg0, arg1, "weekly", 6, arg4, arg5)
	_ = v6
	// line 63
L_00fa:
	// line 1660
	if 1 != nil {
		goto L_011e
	}
	// line 1264
	v7 := strings.Index(arg0, arg1, "week", 4, arg4, arg5)
	_ = v7
	// line 63
	// line 1660
	if v7 < nil {
		goto L_0125
	}
L_011e:
	goto L_0127
L_0125:
L_0127:
	// line 1663
	v8 := strings.FieldsFunc(arg0, arg1, "week", 4, arg4, arg5)
	_ = v8
	goto L_0160
L_0151:
L_0160:
	// line 1666
	// line 1669
	// line 1667
	// line 1669
	goto L_0151
	// line 1666
	// line 1669
	goto L_0151
	goto L_0151
	// line 1667
	// line 1668
	goto L_0151
	// line 1669
	// line 1670
	goto L_0151
	// line 1673
	return
	// line 1656
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.classifyBucketCycleWindow.func1.1
// Source: internal/engines/antigravity/telemetry/client.go:1663 (VA: 0x140620120, Size: 96 bytes)
func _classifyBucketCycleWindow_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1663
	// line 1664
	v1 := unicode.IsSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0039
	}
	if arg0 == 45 {
		goto L_0039
	}
	if arg0 == 95 {
		goto L_0039
	}
	if arg0 == 58 {
		goto L_0039
	}
	if arg0 == 47 {
		goto L_0039
	}
	if arg0 != 40 {
		goto L_0042
	}
L_0039:
	goto L_0048
L_0042:
L_0048:
	return
	// line 1663
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.map.init.0
// Source: internal/engines/antigravity/telemetry/client.go:1710 (VA: 0x1405fb3e0, Size: 192 bytes)
func init() {
L_0000:
	// line 1710
	goto L_0068
L_002e:
L_0068:
	if 0 < 32 {
		goto L_002e
	}
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.extractBucketFallbackToken
// Source: internal/engines/antigravity/telemetry/client.go:1745 (VA: 0x140609fc0, Size: 416 bytes)
func extractBucketFallbackToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1745
	// line 1750
	// line 1747
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.FieldsFunc(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 1750
	goto L_0046
L_0042:
L_0046:
	if arg2 < nil {
		goto L_015b
	}
	// line 1751
	// line 1752
	// line 1750
	// line 1751
	// line 1755
	// line 1751
	// line 1750
	// line 1756
	goto L_0042
	// line 1760
	// line 1761
	goto L_00ed
	// line 1763
	// line 1760
	goto L_00ed
	// line 1763
	// line 1760
	goto L_00ed
	// line 1763
	// line 1760
	goto L_00ed
	// line 1771
	// line 1763
L_00ed:
	// line 1764
L_00f9:
	if 0 >= nil {
		goto L_0147
	}
	goto L_0133
	// line 1771
L_0133:
	// line 1765
	if arg5 <= 9 {
		goto L_00f9
	}
	goto L_016b
L_0147:
	// line 1763
	// line 1770
	// line 1751
	// line 1750
	// line 1770
	goto L_0042
L_015b:
	// line 1774
	return
L_016b:
	// line 1771
	return
	// line 1745
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.extractBucketFallbackToken.func1
// Source: internal/engines/antigravity/telemetry/client.go:1747 (VA: 0x14061fe80, Size: 96 bytes)
func _extractBucketFallbackToken_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1747
	// line 1748
	v1 := unicode.IsSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0039
	}
	if arg0 == 45 {
		goto L_0039
	}
	if arg0 == 95 {
		goto L_0039
	}
	if arg0 == 58 {
		goto L_0039
	}
	if arg0 == 47 {
		goto L_0039
	}
	if arg0 != 40 {
		goto L_0042
	}
L_0039:
	goto L_0048
L_0042:
L_0048:
	return
	// line 1747
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.map.init.1
// Source: internal/engines/antigravity/telemetry/client.go:1777 (VA: 0x1405fb4a0, Size: 192 bytes)
func init() {
L_0000:
	// line 1777
	goto L_0068
L_002e:
L_0068:
	if 0 < 28 {
		goto L_002e
	}
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.extractModelItemExtensionToken
// Source: internal/engines/antigravity/telemetry/client.go:1808 (VA: 0x14060a160, Size: 1248 bytes)
func extractModelItemExtensionToken(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1808
	// line 1809
	v1 := model.ResolveQuotaPool()
	_ = v1
	// line 1810
	// line 1813
	v2 := strings.TrimSpace(v1)
	_ = v2
	v3 := strings.ToLower(v2, v1)
	_ = v3
	// line 1814
	v4 := strings.TrimSpace(v1)
	_ = v4
	v5 := strings.ToLower(v4, v1)
	_ = v5
	// line 1264
	v6 := strings.Index(v3, "gemini", 6)
	_ = v6
	// line 63
	// line 1815
	if v6 >= nil {
		goto L_015f
	}
	// line 1264
	v7 := strings.Index(v5, "gemini", 6)
	_ = v7
	// line 63
	// line 1815
	if v7 < nil {
		goto L_01a5
	}
L_015f:
	// line 1819
	goto L_01c6
L_01a5:
	// line 1816
	return
	// line 1811
	return
L_01bf:
	// line 1819
L_01c6:
	if 0 >= 2 {
		goto L_040f
	}
	// line 1820
	// line 1819
	// line 1824
	goto L_0220
	// line 1834
	s8 := v3 + " " + 1
	_ = s8
L_0220:
	// line 1825
	// line 103
	// line 25
	v9 := bytes.IndexByteString(s8, v3, " ")
	_ = v9
	// line 1826
	// line 1829
	// line 25
	// line 1829
	// line 103
	// line 25
	v10 := bytes.IndexByteString(s8, " ")
	_ = v10
	// line 1830
	// line 1834
	goto L_04bc
	// line 1836
	// line 1832
	goto L_02fa
	// line 1836
L_02fa:
	v11 := strings.FieldsFunc(s8, " ")
	_ = v11
	// line 1839
	goto L_0323
L_031f:
L_0323:
	// line 1840
	// line 1841
	// line 1840
	// line 1839
	// line 1844
	// line 1840
	// line 1839
	// line 1845
	goto L_031f
	// line 1848
	goto L_0391
L_0391:
	goto L_03d1
L_03d1:
	// line 1849
	// line 1848
	// line 1854
	// line 1840
	// line 1839
	// line 1855
	goto L_031f
	// line 1819
	// line 1839
	goto L_01bf
L_040f:
	// line 1863
	return
	// line 1857
	v12 := model.ResolveQuotaPool()
	_ = v12
	// line 1858
	return
	// line 1860
	return
L_04bc:
	// line 1834
	// line 1829
	// line 1808
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.extractModelItemExtensionToken.func1
// Source: internal/engines/antigravity/telemetry/client.go:1837 (VA: 0x14061fe40, Size: 64 bytes)
func _extractModelItemExtensionToken_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1837
	if arg0 == 32 {
		goto L_0019
	}
	if arg0 == 9 {
		goto L_0019
	}
	if arg0 == 45 {
		goto L_0019
	}
	if arg0 == 95 {
		goto L_0019
	}
	if arg0 != 58 {
		goto L_0022
	}
L_0019:
	goto L_0028
L_0022:
L_0028:
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.AggregateBuckets
// Source: internal/engines/antigravity/telemetry/client.go:1867 (VA: 0x14060a640, Size: 2592 bytes)
func AggregateBuckets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1867
	// line 1876
	// line 1868
	// line 1869
	// line 1870
	// line 1876
	goto L_01b5
L_0184:
	// line 1932
L_01b5:
	// line 1876
	// line 1877
	// line 1876
	// line 1877
	v1 := model.ResolveQuotaPool()
	_ = v1
	// line 1878
	// line 1881
	// line 1882
	if 0 == 0 {
		goto L_039a
	}
	// line 1876
	// line 1883
	goto L_0390
	// line 1884
L_0390:
	// line 1882
	goto L_0448
L_039a:
	// line 1876
	// line 1888
	if arg0 == nil {
		goto L_03ce
	}
	if arg0 < nil {
		goto L_0441
	}
	if arg0 > nil {
		goto L_03d1
	}
	if arg0 > nil {
		goto L_03d1
	}
	goto L_0441
L_03ce:
L_03d1:
	// line 1889
L_0441:
	// line 1882
L_0448:
	goto L_0184
	// line 1893
	// line 1876
	// line 1894
	goto L_0512
	// line 1895
L_0512:
	// line 1894
	goto L_0184
	// line 1879
	// line 1876
	// line 1880
	goto L_0184
	// line 1878
	goto L_0184
	// line 1876
	// line 1901
	if 0 != nil {
		goto L_0590
	}
	// line 1876
	// line 1901
	// line 1876
	// line 1901
	goto L_058e
	// line 1876
	// line 1901
	// line 1876
L_058e:
	// line 1906
	if 0 == nil {
		goto L_05cd
	}
L_0590:
	if 0 < nil {
		goto L_05bc
	}
	// line 1908
	goto L_05e0
L_05bc:
	// line 1906
	goto L_05e0
L_05cd:
L_05e0:
	// line 1876
	// line 1910
	// line 1911
	// line 1913
	// line 267
	// line 1913
	goto L_06a0
	// line 1914
	goto L_06a0
	// line 267
	if 0 != nil {
		goto L_0679
	}
	// line 1916
	if 0 != nil {
		goto L_0671
	}
	// line 267
	// line 1916
	goto L_067f
	// line 1917
	goto L_067f
L_0671:
	// line 1916
	goto L_067f
L_0679:
L_067f:
	goto L_06a0
	// line 1920
	// line 1910
	goto L_06a0
	// line 1920
L_06a0:
	// line 1876
	// line 1920
	// line 1921
	// line 1923
	// line 267
	// line 1923
	goto L_0758
	// line 1924
	goto L_0758
	// line 267
	if 0 != nil {
		goto L_0739
	}
	// line 1926
	if 0 != nil {
		goto L_0731
	}
	// line 267
	// line 1926
	goto L_073f
	// line 1927
	goto L_073f
L_0731:
	// line 1926
	goto L_073f
L_0739:
L_073f:
	goto L_0758
	// line 1931
	// line 1920
	goto L_0758
	// line 1931
L_0758:
	// line 267
	if 0 != nil {
		goto L_077d
	}
	// line 1931
	if 0 != nil {
		goto L_077d
	}
	// line 1932
	goto L_09a0
	// line 1902
	return
L_077d:
	// line 1940
	if 0 <= nil {
		goto L_078c
	}
	// line 1968
	goto L_0984
L_078c:
	// line 1942
	if 0 <= nil {
		goto L_0848
	}
	// line 1876
	// line 1943
	if 0 == nil {
		goto L_07e8
	}
	if 0 <= nil {
		goto L_07e3
	}
	// line 1876
	// line 1943
	// line 1968
	goto L_0984
	// line 1876
	// line 1943
	goto L_07eb
	// line 1876
	// line 1943
	goto L_0815
L_07e3:
	// line 1876
	// line 1943
	goto L_07eb
L_07e8:
	// line 1876
L_07eb:
	// line 1945
	// line 1968
	goto L_0984
	// line 1876
	// line 1945
	goto L_0815
	// line 1876
L_0815:
	// line 1947
	if 0 == nil {
		goto L_0837
	}
	if 0 <= nil {
		goto L_0837
	}
	// line 1968
	goto L_0984
L_0837:
	goto L_0984
L_0848:
	// line 1952
	if 0 < nil {
		goto L_0913
	}
	// line 1876
	// line 1953
	// line 1876
	// line 1953
	if 0 == nil {
		goto L_0887
	}
	if 0 > nil {
		goto L_0887
	}
	// line 1876
	// line 1953
	goto L_08a3
L_0887:
	// line 1968
	goto L_0984
	// line 1876
	// line 1953
	goto L_08a3
	// line 1876
L_08a3:
	// line 1955
	if 0 == nil {
		goto L_08e3
	}
	if 0 < nil {
		goto L_08de
	}
	// line 1876
	// line 1955
	// line 1876
	// line 1955
	goto L_08e6
	// line 1968
	goto L_0984
L_08de:
	// line 1876
	// line 1955
	goto L_08e6
L_08e3:
	// line 1876
L_08e6:
	// line 1957
	// line 1968
	goto L_0984
	goto L_0984
L_0913:
	// line 1876
	// line 1962
	if 0 == nil {
		goto L_0934
	}
	if 0 < nil {
		goto L_096a
	}
	// line 1876
	// line 1962
	goto L_0940
L_0934:
	// line 1876
L_0940:
	// line 1962
	// line 1876
	// line 1962
	goto L_0959
	// line 1876
L_0959:
	// line 1962
L_096a:
	// line 1968
	goto L_0984
L_0984:
	return
	// line 1932
L_09a0:
	// line 1933
	// line 267
	// line 1933
	// line 1934
	// line 1935
	goto L_077d
	// line 1932
	goto L_077d
	// line 1867
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ExtractExtensionBuckets
// Source: internal/engines/antigravity/telemetry/client.go:1972 (VA: 0x14060b060, Size: 2624 bytes)
func ExtractExtensionBuckets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1972
	// line 1979
	// line 1973
	// line 1974
	// line 1975
	// line 1976
	// line 1977
	// line 1979
	goto L_022b
L_0215:
L_022b:
	// line 1980
	// line 1979
	// line 1980
	v1 := model.ResolveQuotaPool()
	_ = v1
	// line 1981
	// line 1982
	if 0 != nil {
		goto L_034c
	}
	// line 1983
	v2 := strings.TrimSpace()
	_ = v2
	v3 := strings.ToLower(v2)
	_ = v3
	// line 1985
L_034c:
	goto L_037b
L_037b:
	// line 1991
	// line 1992
	if arg0 == nil {
		goto L_04f3
	}
	// line 2001
	// line 1992
	goto L_057c
L_04f3:
	// line 1998
	// line 1994
	// line 1995
L_057c:
	// line 2001
	// line 2002
	// line 2004
	// line 2005
	// line 2006
	// line 2008
	// line 2013
	v4 := strings.TrimSpace(v3)
	_ = v4
	v5 := strings.ToLower(v4, v3)
	_ = v5
	// line 1264
	v6 := strings.Index(v5, "5h", 2)
	_ = v6
	// line 63
	// line 2014
	if v6 >= nil {
		goto L_0637
	}
	if v6 <= nil {
		goto L_0640
	}
L_0637:
	goto L_066d
L_0640:
	if v6 != nil {
		goto L_066b
	}
	// line 267
	// line 2014
	goto L_066d
	goto L_066d
L_066b:
L_066d:
	// line 2015
	// line 2014
	// line 2015
	if 0 == nil {
		goto L_073f
	}
	// line 2017
	// line 2018
	// line 267
	// line 2018
	// line 2021
	goto L_0704
	// line 2019
L_0704:
	// line 2023
	// line 2024
	// line 2027
	// line 2014
L_073f:
	// line 2031
	// line 2032
	// line 2034
	// line 2035
	// line 2038
	// line 2014
	// line 2038
	if 0 != nil {
		goto L_07b5
	}
	if 0 <= nil {
		goto L_07b5
	}
	if 0 < nil {
		goto L_07b5
	}
	// line 2040
	// line 2042
L_07b5:
	if 0 < nil {
		goto L_0857
	}
	// line 2044
	// line 267
	// line 2045
	// line 2048
	goto L_081c
	// line 2046
L_081c:
	// line 2050
	// line 2051
	// line 2054
	// line 2014
L_0857:
	// line 2058
	// line 2059
	// line 2061
	// line 2014
	// line 2061
	if 0 != nil {
		goto L_088c
	}
	// line 2062
L_088c:
	// line 2064
	if 0 < nil {
		goto L_0937
	}
	// line 2066
	// line 2067
	// line 2068
	// line 2069
L_0937:
	// line 2078
	goto L_0215
	// line 2080
	return
	// line 1972
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.findBestFreeWeeklyItem
// Source: internal/engines/antigravity/telemetry/client.go:2101 (VA: 0x14060baa0, Size: 1248 bytes)
func findBestFreeWeeklyItem(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2101
	// line 2105
	goto L_0080
L_0046:
	// line 2106
	// line 2105
	// line 2106
	// line 2105
L_0080:
	if arg1 <= nil {
		goto L_0487
	}
	// line 2106
	// line 2105
	// line 2107
	goto L_0046
	// line 2109
	v1 := modelItemFractionAndReset(arg0, arg1, arg3)
	_ = v1
	// line 2110
	// line 2105
	// line 2111
	goto L_0046
	// line 2113
	if 0 == nil {
		goto L_0477
	}
	// line 2120
	// line 35
	// line 14
	// line 41
	// line 2120
	if 0 <= nil {
		goto L_0250
	}
	// line 2121
	if 0 <= nil {
		goto L_0230
	}
	// line 2126
	// line 2124
	goto L_0046
L_0230:
	// line 2126
	// line 2121
	goto L_0046
L_0250:
	// line 2109
	// line 2129
	v2 := arg0.Sub(arg1)
	_ = v2
	if v2 <= 3600000000000 {
		goto L_02cb
	}
	// line 2105
	// line 2133
	goto L_0046
L_02cb:
	// line 2135
	v3 := arg0.Sub(arg1)
	_ = v3
	if v3 <= 3600000000000 {
		goto L_0345
	}
	// line 2105
	// line 2136
	goto L_0046
L_0345:
	// line 2138
	v4 := strings.ToLower(arg0, arg1)
	_ = v4
	// line 1264
	v5 := strings.Index(v4, "high", 4, arg1)
	_ = v5
	// line 2139
	v6 := strings.ToLower(4, arg1)
	_ = v6
	// line 1264
	v7 := strings.Index(v6, "high", 4, arg1)
	_ = v7
	// line 63
	// line 2140
	if v5 < nil {
		goto L_03c2
	}
	// line 63
	// line 2140
	if v7 < nil {
		goto L_03b9
	}
	// line 63
	// line 2140
	goto L_03c2
L_03b9:
	goto L_040b
L_03c2:
	// line 63
	// line 2140
	if 0 == nil {
		goto L_03d6
	}
	goto L_040b
L_03d6:
L_040b:
	if 0 == nil {
		goto L_043a
	}
	// line 2143
	goto L_0463
L_043a:
L_0463:
	// line 2105
	goto L_0046
L_0477:
	// line 2117
	goto L_0046
L_0487:
	// line 2146
	return
	// line 2101
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.modelItemFractionAndReset
// Source: internal/engines/antigravity/telemetry/client.go:2149 (VA: 0x14060bf80, Size: 544 bytes)
func modelItemFractionAndReset(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2149
	// line 2150
	if arg0 == nil {
		goto L_01ea
	}
	// line 593
	// line 596
	// line 593
	// line 609
	// line 593
	// line 2153
	goto L_00bc
	// line 593
	// line 596
	// line 597
	// line 598
	// line 2153
	goto L_00bc
	// line 601
	// line 2153
	goto L_00bc
	// line 606
	// line 593
	// line 606
	// line 2153
	goto L_00bc
	// line 609
	// line 610
	// line 2153
	goto L_00bc
	// line 613
L_00bc:
	// line 2150
	// line 2153
	// line 2155
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	goto L_01dc
	// line 2156
	v2 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, arg4, arg5)
	_ = v2
	// line 2157
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 2157
	goto L_01dc
	// line 2158
	v3 := time.Parse("2006-01-02T15:04:05Z07:00", 25, 59453308800, arg5)
	_ = v3
	goto L_01dc
	// line 2159
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 2159
L_01dc:
	// line 2162
	return
L_01ea:
	// line 2151
	return
	// line 2149
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.appendQuotaSummaryModels
// Source: internal/engines/antigravity/telemetry/client.go:2165 (VA: 0x14060c1a0, Size: 1728 bytes)
func appendQuotaSummaryModels(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2165
	// line 2166
	if arg0 == nil {
		goto L_00fc
	}
	if arg2 == nil {
		goto L_00fc
	}
	// line 2169
	// line 2170
	goto L_0154
L_00fc:
	// line 2167
	return
L_0105:
	// line 2170
	// line 2171
	// line 2170
	// line 2171
	// line 2198
	// line 2170
L_0154:
	if 0 < nil {
		goto L_0105
	}
	// line 2173
	goto L_0190
L_016b:
	// line 2197
	// line 2198
	// line 2173
L_0190:
	// line 2174
	// line 2173
	// line 2174
	v1 := strings.TrimSpace(3)
	_ = v1
	// line 2175
	goto L_0248
	v2 := IsSummaryBucketName(v1, 1, 3)
	_ = v2
	// line 2191
	// line 2175
	// line 2191
L_0248:
	// line 2175
	if v2 != nil {
		goto L_025e
	}
	if v2 <= nil {
		goto L_026b
	}
L_025e:
	// line 2198
	// line 2176
	goto L_016b
L_026b:
	// line 2182
	if v2 <= nil {
		goto L_0281
	}
L_0281:
	// line 2185
	// line 35
	// line 101
	// line 100
	// line 102
	if v2 >= 1023 {
		goto L_02d3
	}
	// line 104
	// line 106
	// line 105
	// line 2185
	// line 105
	goto L_0311
L_02d3:
	// line 108
	if v2 >= 1075 {
		goto L_030e
	}
	// line 114
	// line 35
	// line 115
	// line 116
	goto L_0311
L_030e:
L_0311:
	// line 2187
	// line 118
	// line 267
	// line 2187
	goto L_03d4
	// line 2185
	// line 2188
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 2188
	var recv3 any
	v3 := recv3.Format("2006-01-02T15:04:05Z07:00", 25)
	_ = v3
	// line 41
	// line 2195
	// line 2190
	// line 2191
L_03d4:
	// line 2195
	// line 2191
	// line 2192
	// line 41
	// line 2185
	// line 2193
	// line 2194
	// line 2195
	// line 2197
	// line 2198
	goto L_016b
	// line 2200
	// line 2201
	// line 2198
	// line 2201
	// line 2198
	// line 2201
	goto L_016b
	// line 2204
	return
	// line 2198
	// line 2165
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.applyCanonicalRawBucket
// Source: internal/engines/antigravity/telemetry/client.go:2222 (VA: 0x14060c860, Size: 704 bytes)
func applyCanonicalRawBucket(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2222
	// line 2228
	if arg1 == nil {
		goto L_010b
	}
	// line 2229
	// line 2230
	// line 267
	// line 2230
	// line 2233
	goto L_00d7
	// line 2231
L_00d7:
	// line 2235
	// line 2228
	// line 2236
	if arg1 == nil {
		goto L_010b
	}
	// line 2237
	// line 2238
	goto L_010b
	// line 2228
	// line 2240
	if arg1 == nil {
		goto L_010b
	}
	// line 2241
	// line 2242
L_010b:
	// line 2244
	// line 2228
	// line 2244
	if arg1 == nil {
		goto L_0125
	}
	// line 2245
L_0125:
	// line 2247
	if arg1 < nil {
		goto L_0204
	}
	if arg1 <= nil {
		goto L_0148
	}
L_0148:
	// line 2228
	// line 2247
	if arg2 == nil {
		goto L_0220
	}
	// line 2248
	// line 2249
	// line 267
	// line 2249
	// line 2252
	goto L_01e8
	// line 2250
L_01e8:
	// line 2254
	// line 2228
	// line 2255
	if arg2 == nil {
		goto L_0220
	}
	// line 2256
	// line 2257
	goto L_0220
L_0204:
	// line 2228
	// line 2259
	if arg2 == nil {
		goto L_0220
	}
	// line 2260
	// line 2261
L_0220:
	// line 2263
	// line 2228
	// line 2263
	if arg2 == nil {
		goto L_023b
	}
	// line 2264
L_023b:
	// line 2266
	return
	// line 2222
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.applyFallbackRawBucket
// Source: internal/engines/antigravity/telemetry/client.go:2268 (VA: 0x14060cb20, Size: 480 bytes)
func applyFallbackRawBucket(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2268
	// line 2274
	if arg1 != nil {
		goto L_0029
	}
L_0029:
	// line 2275
	// line 2276
	// line 2274
	// line 2276
	goto L_0067
	// line 2274
L_0067:
	// line 2276
	// line 2277
	if arg1 == nil {
		goto L_007e
	}
	// line 2278
	// line 2279
L_007e:
	// line 2282
	if arg1 < nil {
		goto L_00f5
	}
	// line 2274
	// line 2282
	if arg2 != nil {
		goto L_0093
	}
L_0093:
	// line 2283
	// line 2284
	// line 2274
	// line 2284
	goto L_00db
	// line 2274
L_00db:
	// line 2284
	// line 2285
	if arg2 == nil {
		goto L_00f5
	}
	// line 2286
	// line 2287
L_00f5:
	// line 2290
	// line 2274
	// line 2290
	if arg1 != nil {
		goto L_0109
	}
L_0109:
	// line 2291
	// line 2293
	// line 2274
	// line 2293
	if arg2 != nil {
		goto L_0123
	}
L_0123:
	// line 2294
	// line 2274
	// line 2296
	if arg1 == nil {
		goto L_0134
	}
	// line 2274
	// line 2297
	if arg2 != nil {
		goto L_0138
	}
	goto L_014f
L_0134:
	// line 2274
	// line 2296
	if arg2 == nil {
		goto L_0166
	}
L_0138:
	// line 2297
	// line 2298
	// line 2299
	goto L_0166
L_014f:
	// line 2300
	// line 2301
L_0166:
	// line 2304
	return
	// line 2268
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.applySummaryBucketToFamily
// Source: internal/engines/antigravity/telemetry/client.go:2306 (VA: 0x14060cd00, Size: 736 bytes)
func applySummaryBucketToFamily(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2306
	// line 2317
	// line 2318
	if arg5 == nil {
		goto L_0035
	}
	// line 2325
	// line 2318
	goto L_0053
L_0035:
	// line 2347
	// line 2318
	goto L_01b5
L_0053:
	// line 2317
	// line 2319
	if arg7 == nil {
		goto L_00ac
	}
	// line 2320
	// line 2321
	// line 2317
	// line 2321
	goto L_00a1
	// line 2317
	// line 2321
	// line 2317
	// line 2324
	// line 2345
L_00a1:
	// line 2321
	goto L_00c0
L_00ac:
	// line 2317
	// line 2347
L_00c0:
	// line 2323
	if arg5 == nil {
		goto L_00d1
	}
	// line 2324
	// line 2325
	goto L_01b5
L_00d1:
	// line 2317
	// line 2326
	if arg8 == nil {
		goto L_01b5
	}
	// line 2327
	goto L_01b5
	// line 2317
	// line 2330
	// line 2317
	// line 2331
	if arg6 == nil {
		goto L_00fb
	}
	// line 2338
	// line 2331
	goto L_0119
L_00fb:
	// line 2347
	// line 2331
	goto L_01b5
L_0119:
	// line 2317
	// line 2332
	if arg7 == nil {
		goto L_0178
	}
	// line 2333
	// line 2334
	// line 2317
	// line 2334
	goto L_016a
	// line 2317
	// line 2334
	// line 2317
	// line 2337
	// line 2345
L_016a:
	// line 2334
	goto L_018a
L_0178:
	// line 2317
	// line 2347
L_018a:
	// line 2336
	if arg6 == nil {
		goto L_0198
	}
	// line 2337
	// line 2338
	goto L_01b5
L_0198:
	// line 2317
	// line 2339
	if arg8 == nil {
		goto L_01b5
	}
	// line 2340
	goto L_01b5
	// line 2347
L_01b5:
	// line 2344
	// line 2317
	// line 2345
	if arg7 == nil {
		goto L_025e
	}
	// line 2344
	// line 2345
	if arg5 == nil {
		goto L_01f1
	}
	// line 2349
	// line 2345
	goto L_0211
	// line 2349
	// line 2345
	goto L_0211
L_01f1:
L_0211:
	// line 2346
	// line 2347
	// line 2344
	// line 2347
	goto L_024a
	// line 2348
	// line 2347
	// line 2348
	// line 2344
L_024a:
	// line 2347
	// line 2348
	// line 2349
	// line 2350
	if arg5 == nil {
		goto L_025e
	}
	// line 2351
L_025e:
	// line 2354
	return
	// line 2306
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets
// Source: internal/engines/antigravity/telemetry/client.go:2358 (VA: 0x14060cfe0, Size: 22048 bytes)
func ResolveCanonicalBuckets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2358
	// line 2359
	if arg0 == nil {
		goto L_032e
	}
	// line 2362
	v1 := NormalizeTier(arg3, arg4, arg5)
	_ = v1
	goto L_0068
L_0068:
	// line 2364
	// line 2365
	// line 2362
	// line 2367
	// line 2365
	goto L_018a
L_018a:
	// line 2367
	// line 2368
	// line 2362
	// line 2371
	// line 2368
	// line 2371
	// line 2372
	goto L_02c0
L_02c0:
	// line 2374
	v2 := sanitizeExtensionBuckets(arg0, "gemini-2-5", arg4, arg5)
	_ = v2
	// line 2375
	v3 := ExtractExtensionBuckets("gemini-2-5", arg4, arg5)
	_ = v3
	goto L_0345
L_032e:
	// line 2360
	return
L_0337:
	// line 2375
L_0345:
	// line 2376
	// line 2379
	// line 2376
	// line 2379
	// line 2380
	// line 2381
	// line 2383
	// line 2384
	// line 2385
	// line 2387
	// line 2388
	// line 2389
	// line 2391
	goto L_0337
	// line 2377
	goto L_0337
	// line 2395
	// line 2396
	// line 2397
	// line 2398
	// line 2399
	// line 2400
	// line 2401
	// line 2402
	// line 2404
	goto L_0864
L_0842:
	// line 2427
L_0864:
	// line 2404
	// line 2405
	// line 2404
	// line 2405
	v4 := strings.TrimSpace()
	_ = v4
	v5 := strings.ToLower(v4)
	_ = v5
	// line 2406
	v6 := model.ResolveQuotaPool()
	_ = v6
	// line 2407
	// line 2416
	// line 2407
	// line 2416
	// line 2420
	// line 2215
	goto L_09ea
L_09ea:
	goto L_0a34
	goto L_0a17
L_0a17:
	goto L_0a34
L_0a34:
	// line 2421
	// line 2219
	goto L_0a60
L_0a60:
	goto L_0ae4
	goto L_0a9d
	goto L_0a9d
L_0a9d:
	goto L_0ae4
	goto L_0ae2
L_0ae2:
L_0ae4:
	// line 2417
	// line 2418
	// line 2417
	v7 := applyCanonicalRawBucket(arg0)
	_ = v7
	goto L_0842
	// line 2408
	// line 2412
	// line 2207
	goto L_0c02
	goto L_0bdd
L_0bdd:
	goto L_0c02
	// line 2211
	// line 2207
L_0c02:
	// line 2413
	// line 2211
	goto L_0c8b
	goto L_0c44
	goto L_0c44
L_0c44:
	goto L_0c8b
	goto L_0c89
L_0c89:
L_0c8b:
	// line 2409
	// line 2410
	// line 2409
	v8 := applyCanonicalRawBucket(arg0)
	_ = v8
	goto L_0842
	// line 2427
	// line 2455
	// line 2362
	// line 2459
	if 0 == nil {
		goto L_0d97
	}
	// line 2460
	// line 2088
	goto L_5168
L_0d97:
	// line 2525
	v9 := time.Now(v8)
	_ = v9
	// line 1369
	// line 221
	// line 227
	if 0 >= nil {
		goto L_0de9
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_0de9:
	// line 222
	// line 2525
	// line 2528
	// line 2590
	// line 2088
	goto L_12c8
L_0e97:
	// line 2765
	// line 2820
	// line 2821
	// line 2823
	goto L_0fb1
L_0f3e:
	// line 2825
	// line 2823
L_0fb1:
	// line 2824
	// line 2825
	goto L_0f3e
	// line 2362
	// line 2828
	if 0 == nil {
		goto L_1165
	}
	// line 2829
	goto L_1180
L_1165:
	// line 2848
	v10 := recomputeQuotaStatus(arg0)
	_ = v10
	// line 2849
	return
L_117b:
	// line 2829
L_1180:
	if 0 >= nil {
		goto L_1165
	}
	// line 2830
	if 0 >= nil {
		goto L_12ba
	}
	// line 2831
	if 0 < nil {
		goto L_12ab
	}
	// line 2832
	if 0 <= nil {
		goto L_1261
	}
	// line 2833
	// line 2834
	// line 267
	// line 2834
	// line 2837
	goto L_1261
	// line 2835
L_1261:
	// line 2840
	// line 2841
	// line 2842
	goto L_117b
L_12ab:
	// line 2840
	// line 2831
	goto L_117b
L_12ba:
	// line 2830
L_12bf:
	// line 2088
	// line 2616
L_12c8:
	// line 2088
	if 0 >= nil {
		goto L_1386
	}
	// line 2089
	// line 2591
	// line 2089
	// line 2591
	// line 2525
	// line 2591
	goto L_1328
L_1328:
	// line 2525
	// line 2591
	// line 2089
	goto L_137e
	// line 2616
	// line 2591
	goto L_12bf
	// line 2616
	// line 2591
	goto L_12bf
	// line 2616
	// line 2591
	goto L_1388
L_137e:
	// line 2616
	// line 2089
	goto L_1388
L_1386:
L_1388:
	// line 2525
	// line 2593
	if 0 != nil {
		goto L_13e2
	}
	// line 2594
	// line 2616
	// line 2088
	// line 2089
	// line 2594
L_13e2:
	// line 2596
	if "claude" == nil {
		goto L_13ef
	}
	// line 2597
	// line 2596
	goto L_17f4
L_13ef:
	// line 2597
	// line 2088
	goto L_1420
L_13f3:
	// line 2616
	// line 2088
	// line 2089
L_1420:
	// line 2088
	// line 2089
	// line 2453
	// line 2598
	// line 2453
	s11 := " " + 1 + 3835489514799852643
	_ = s11
	v12 := strings.ToLower(s11, " ", 1)
	_ = v12
	// line 2599
	v13 := IsSummaryBucketName(" ", 1)
	_ = v13
	if v13 == nil {
		goto L_1514
	}
	goto L_1630
L_1514:
	if _ResolveCanonicalBuckets_func6 == nil {
		goto L_1585
	}
	goto L_1630
L_1585:
	// line 2432
	v14 := model.ResolveQuotaPool()
	_ = v14
	goto L_162c
L_162c:
	// line 2599
L_1630:
	if 0 == nil {
		goto L_1645
	}
	goto L_1703
L_1645:
	// line 593
	// line 596
	// line 593
	// line 609
	// line 593
	// line 2599
	goto L_16f8
	// line 593
	// line 596
	// line 597
	// line 598
	// line 2599
	goto L_16f8
	// line 601
	// line 2599
	goto L_16f8
	// line 606
	// line 593
	// line 606
	// line 2599
	goto L_16f8
	// line 609
	// line 610
	// line 2599
	goto L_16f8
	// line 613
L_16f8:
	// line 2599
L_1703:
	// line 2089
	goto L_17c0
	// line 2603
	v15 := modelItemFractionAndReset(v14)
	_ = v15
	// line 267
	if v15 != nil {
		goto L_172e
	}
	// line 2604
	goto L_1756
L_172e:
	v16 := v15.Sub(3835489514799852643, 3831830340102614115)
	_ = v16
L_1756:
	if 86400000000000 == nil {
		goto L_1762
	}
	// line 2089
	goto L_17c0
L_1762:
	// line 1264
	v17 := strings.Index(v12, "high", 4, 3831830340102614115)
	_ = v17
	// line 63
	// line 2607
	if v17 < nil {
		goto L_1791
	}
	goto L_17b9
L_1791:
	// line 63
	// line 1264
	v18 := strings.Index(v12, "low", 3, 3831830340102614115)
	_ = v18
	// line 2607
L_17b9:
L_17c0:
	// line 2089
	if 1 == nil {
		goto L_13f3
	}
	// line 2616
	// line 2088
	// line 2089
	// line 2597
	goto L_17f4
L_17f4:
	// line 2610
	if 0 != nil {
		goto L_1b0e
	}
	// line 2611
	// line 2088
	goto L_182d
L_1802:
	// line 2616
	// line 2088
	// line 2089
L_182d:
	// line 2088
	// line 2089
	// line 2612
	// line 2089
	// line 2612
	v19 := IsSummaryBucketName("low", 3, 3831830340102614115)
	_ = v19
	if v19 == nil {
		goto L_18b9
	}
	goto L_19d4
L_18b9:
	if _ResolveCanonicalBuckets_func6 == nil {
		goto L_1929
	}
	goto L_19d4
L_1929:
	// line 2432
	v20 := model.ResolveQuotaPool()
	_ = v20
	goto L_19d0
L_19d0:
	// line 2612
L_19d4:
	if 0 != nil {
		goto L_1a9c
	}
	// line 593
	// line 596
	// line 593
	// line 609
	// line 593
	// line 2612
	goto L_1a93
	// line 593
	// line 596
	// line 597
	// line 598
	// line 2612
	goto L_1a93
	// line 601
	// line 2612
	goto L_1a93
	// line 606
	// line 593
	// line 606
	// line 2612
	goto L_1a93
	// line 609
	// line 610
	// line 2612
	goto L_1a93
	// line 613
L_1a93:
	// line 2612
L_1a9c:
	// line 2089
	goto L_1aea
	// line 2615
	v21 := modelItemFractionAndReset(v20)
	_ = v21
	// line 267
	if v21 != nil {
		goto L_1ac2
	}
	// line 2616
	goto L_1aea
L_1ac2:
	v22 := v21.Sub(3835489514799852643, 3831830340102614115)
	_ = v22
L_1aea:
	// line 2089
	if 86400000000000 == nil {
		goto L_1802
	}
	// line 2088
	// line 2621
	// line 2611
	goto L_1b0e
L_1b0e:
	// line 2620
	// line 2088
	goto L_1b20
L_1b14:
	// line 2621
L_1b20:
	// line 2088
	if 0 >= nil {
		goto L_1c05
	}
	// line 2089
	// line 2621
	// line 2089
	// line 2621
	// line 2427
	// line 2621
	goto L_1c0a
	goto L_1ba8
	goto L_1ba8
L_1ba8:
	// line 2089
	goto L_1c0a
	// line 2621
	goto L_1b14
	goto L_1b14
L_1c05:
	// line 2089
L_1c0a:
	// line 2611
	// line 2623
	if 0 != nil {
		goto L_1c60
	}
	// line 2624
	// line 2089
	// line 2088
	// line 2624
L_1c60:
	// line 2626
	if "claude" != nil {
		goto L_1f4d
	}
	// line 2627
	// line 2088
	goto L_1c90
L_1c6d:
	// line 2089
	// line 2088
L_1c90:
	// line 2089
	// line 2453
	// line 2628
	// line 2453
	s23 := v20 + " " + 1
	_ = s23
	v24 := strings.ToLower(s23, v20, " ", 1)
	_ = v24
	// line 2629
	v25 := IsSummaryBucketName(v20, " ", 1)
	_ = v25
	if v25 == nil {
		goto L_1d7b
	}
	goto L_1e52
L_1d7b:
	// line 2432
	v26 := model.ResolveQuotaPool(v20)
	_ = v26
	goto L_1e22
L_1e22:
	// line 2629
	if 0 != nil {
		goto L_1e2b
	}
	goto L_1e52
L_1e2b:
	// line 1264
	v27 := strings.Index(v24, "low", 3)
	_ = v27
	// line 63
L_1e52:
	// line 2629
	if 0 == nil {
		goto L_1f19
	}
	// line 593
	// line 597
	// line 593
	if 0 != nil {
		goto L_1e90
	}
	// line 609
	// line 593
	// line 2629
	goto L_1f0c
	// line 593
	// line 596
	if 0 == nil {
		goto L_1ebb
	}
L_1e90:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_1ea3
	}
	// line 2629
	goto L_1f0c
L_1ea3:
	// line 601
	if 0 <= nil {
		goto L_1f0c
	}
	// line 2629
	goto L_1f0c
L_1ebb:
	// line 606
	// line 593
	// line 606
	// line 2629
	goto L_1f0c
	// line 609
	// line 610
	// line 2629
	goto L_1f0c
	// line 613
L_1f0c:
	// line 2629
	goto L_1f20
L_1f19:
L_1f20:
	// line 2089
	if 0 == nil {
		goto L_1c6d
	}
	// line 2634
	// line 2088
	// line 2627
	goto L_1f4d
L_1f4d:
	// line 2633
	// line 2088
	goto L_1f56
L_1f53:
L_1f56:
	if 0 >= nil {
		goto L_1fd2
	}
	// line 2089
	// line 2634
	// line 2089
	// line 2634
	// line 2089
	// line 2634
	goto L_1f96
L_1f96:
	// line 2089
	goto L_1fd4
	// line 2634
	goto L_1f53
	goto L_1f53
L_1fd2:
L_1fd4:
	// line 2627
	// line 2636
	if 0 != nil {
		goto L_202d
	}
	// line 2637
	// line 2089
	// line 2088
	// line 2637
L_202d:
	// line 2639
	if "gemini" != nil {
		goto L_244a
	}
	// line 2640
	// line 2088
	goto L_2065
L_203a:
	// line 2089
	// line 2088
L_2065:
	// line 2089
	// line 2453
	// line 2641
	// line 2453
	s28 := v20 + " " + 1
	_ = s28
	v29 := strings.ToLower(s28, v20, " ", 1)
	_ = v29
	// line 2642
	v30 := IsSummaryBucketName(v20, " ", 1)
	_ = v30
	if v30 == nil {
		goto L_214d
	}
	goto L_21b1
L_214d:
L_21b1:
	if _ResolveCanonicalBuckets_func6 != nil {
		goto L_21bc
	}
	goto L_22e8
L_21bc:
	// line 2432
	v31 := model.ResolveQuotaPool(v20)
	_ = v31
	goto L_2265
L_2265:
	// line 2642
	if 0 != nil {
		goto L_226e
	}
	goto L_22e8
L_226e:
	// line 2447
	v32 := model.ResolveQuotaPool(v20)
	_ = v32
	// line 2642
L_22e8:
	goto L_2341
	// line 1264
	v33 := strings.Index(v29, "pro", 3)
	_ = v33
	// line 63
	// line 2643
	if v33 >= nil {
		goto L_231a
	}
	goto L_2341
L_231a:
	// line 1264
	v34 := strings.Index(v29, "high", 4)
	_ = v34
	// line 63
L_2341:
	// line 2643
	if 0 == nil {
		goto L_240f
	}
	// line 593
	// line 597
	// line 593
	if 0 != nil {
		goto L_2385
	}
	// line 609
	// line 593
	// line 2643
	goto L_2402
	// line 593
	// line 596
	if 0 == nil {
		goto L_23b0
	}
L_2385:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_2398
	}
	// line 2643
	goto L_2402
L_2398:
	// line 601
	if 0 <= nil {
		goto L_2402
	}
	// line 2643
	goto L_2402
L_23b0:
	// line 606
	// line 593
	// line 606
	// line 2643
	goto L_2402
	// line 609
	// line 610
	// line 2643
	goto L_2402
	// line 613
L_2402:
	// line 2643
	goto L_2415
L_240f:
L_2415:
	// line 2089
	if 0 == nil {
		goto L_203a
	}
	// line 2088
	// line 2640
	goto L_244a
L_244a:
	// line 2646
	if 0 != nil {
		goto L_2844
	}
	// line 2647
	// line 2088
	goto L_2482
L_2457:
	// line 2089
	// line 2088
L_2482:
	// line 2089
	// line 2453
	// line 2648
	// line 2453
	s35 := v20 + " " + 1
	_ = s35
	v36 := strings.ToLower(s35, v20, " ", 1)
	_ = v36
	// line 2649
	v37 := IsSummaryBucketName(v20, " ", 1)
	_ = v37
	if v37 == nil {
		goto L_2571
	}
	goto L_2685
L_2571:
	if _ResolveCanonicalBuckets_func6 == nil {
		goto L_25de
	}
	goto L_2685
L_25de:
	// line 2432
	v38 := model.ResolveQuotaPool(v20)
	_ = v38
	goto L_2685
L_2685:
	// line 2649
	if 0 != nil {
		goto L_2691
	}
	goto L_2740
L_2691:
	// line 2447
	v39 := model.ResolveQuotaPool(v20)
	_ = v39
	// line 2649
	goto L_2740
	// line 1264
	v40 := strings.Index(v36, "high", 4)
	_ = v40
	// line 63
L_2740:
	// line 2649
	// line 2650
	if 0 == nil {
		goto L_2807
	}
	// line 593
	// line 596
	// line 593
	if 0 != nil {
		goto L_277e
	}
	// line 609
	// line 593
	// line 2650
	goto L_27fa
	// line 593
	// line 596
	if 0 == nil {
		goto L_27a9
	}
L_277e:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_2791
	}
	// line 2650
	goto L_27fa
L_2791:
	// line 601
	if 0 <= nil {
		goto L_27fa
	}
	// line 2650
	goto L_27fa
L_27a9:
	// line 606
	// line 593
	// line 606
	// line 2650
	goto L_27fa
	// line 609
	// line 610
	// line 2650
	goto L_27fa
	// line 613
L_27fa:
	// line 2650
	goto L_280d
L_2807:
L_280d:
	// line 2089
	if 0 == nil {
		goto L_2457
	}
	// line 2088
	// line 2647
	goto L_2844
L_2844:
	// line 2653
	if 0 != nil {
		goto L_2c44
	}
	// line 2654
	// line 2088
	goto L_2880
L_2851:
	// line 2089
	// line 2088
L_2880:
	// line 2089
	// line 2453
	// line 2655
	// line 2453
	s41 := v20 + " " + 1
	_ = s41
	v42 := strings.ToLower(s41, v20, " ", 1)
	_ = v42
	// line 2656
	v43 := IsSummaryBucketName(v20, " ", 1)
	_ = v43
	if v43 == nil {
		goto L_2971
	}
	goto L_2a85
L_2971:
	if _ResolveCanonicalBuckets_func6 == nil {
		goto L_29de
	}
	goto L_2a85
L_29de:
	// line 2432
	v44 := model.ResolveQuotaPool(v20)
	_ = v44
	goto L_2a85
L_2a85:
	// line 2656
	if 0 != nil {
		goto L_2a91
	}
	goto L_2b40
L_2a91:
	// line 2447
	v45 := model.ResolveQuotaPool(v20)
	_ = v45
	// line 2656
	goto L_2b40
	// line 1264
	v46 := strings.Index(v42, "flash", 5)
	_ = v46
	// line 63
L_2b40:
	// line 2656
	// line 2657
	if 0 == nil {
		goto L_2c07
	}
	// line 593
	// line 597
	// line 593
	if 0 != nil {
		goto L_2b7e
	}
	// line 609
	// line 593
	// line 2657
	goto L_2bfa
	// line 593
	// line 596
	if 0 == nil {
		goto L_2ba9
	}
L_2b7e:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_2b91
	}
	// line 2657
	goto L_2bfa
L_2b91:
	// line 601
	if 0 <= nil {
		goto L_2bfa
	}
	// line 2657
	goto L_2bfa
L_2ba9:
	// line 606
	// line 593
	// line 606
	// line 2657
	goto L_2bfa
	// line 609
	// line 610
	// line 2657
	goto L_2bfa
	// line 613
L_2bfa:
	// line 2657
	goto L_2c0d
L_2c07:
L_2c0d:
	// line 2089
	if 0 == nil {
		goto L_2851
	}
	// line 2088
	// line 2654
	goto L_2c44
L_2c44:
	// line 2660
	if 0 != nil {
		goto L_3044
	}
	// line 2661
	// line 2088
	goto L_2c80
L_2c51:
	// line 2089
	// line 2088
L_2c80:
	// line 2089
	// line 2453
	// line 2662
	// line 2453
	s47 := v20 + " " + 1
	_ = s47
	v48 := strings.ToLower(s47, v20, " ", 1)
	_ = v48
	// line 2663
	v49 := IsSummaryBucketName(v20, " ", 1)
	_ = v49
	if v49 == nil {
		goto L_2d71
	}
	goto L_2e85
L_2d71:
	if _ResolveCanonicalBuckets_func6 == nil {
		goto L_2dde
	}
	goto L_2e85
L_2dde:
	// line 2432
	v50 := model.ResolveQuotaPool(v20)
	_ = v50
	goto L_2e85
L_2e85:
	// line 2663
	if 0 != nil {
		goto L_2e91
	}
	goto L_2f40
L_2e91:
	// line 2447
	v51 := model.ResolveQuotaPool(v20)
	_ = v51
	// line 2663
	goto L_2f40
	// line 63
	// line 1264
	v52 := strings.Index(v48, "low", 3)
	_ = v52
	// line 2664
L_2f40:
	// line 2663
	// line 2664
	if 0 == nil {
		goto L_3007
	}
	// line 593
	// line 596
	// line 593
	if 0 != nil {
		goto L_2f7e
	}
	// line 609
	// line 593
	// line 2664
	goto L_2ffa
	// line 593
	// line 596
	if 0 == nil {
		goto L_2fa9
	}
L_2f7e:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_2f91
	}
	// line 2664
	goto L_2ffa
L_2f91:
	// line 601
	if 0 <= nil {
		goto L_2ffa
	}
	// line 2664
	goto L_2ffa
L_2fa9:
	// line 606
	// line 593
	// line 606
	// line 2664
	goto L_2ffa
	// line 609
	// line 610
	// line 2664
	goto L_2ffa
	// line 613
L_2ffa:
	// line 2664
	goto L_300d
L_3007:
L_300d:
	// line 2089
	if 0 == nil {
		goto L_2c51
	}
	// line 2088
	// line 2661
	goto L_3044
L_3044:
	// line 2667
	if 0 != nil {
		goto L_33aa
	}
	// line 2668
	// line 2088
	goto L_3080
L_3051:
	// line 2089
	// line 2088
L_3080:
	// line 2089
	// line 2669
	// line 2089
	// line 2669
	v53 := IsSummaryBucketName(3)
	_ = v53
	if v53 == nil {
		goto L_3103
	}
	goto L_3167
L_3103:
L_3167:
	if _ResolveCanonicalBuckets_func6 != nil {
		goto L_3172
	}
	goto L_32a3
L_3172:
	// line 2432
	v54 := model.ResolveQuotaPool(v20)
	_ = v54
	goto L_3220
L_3220:
	// line 2669
	if 0 != nil {
		goto L_3229
	}
	goto L_32a3
L_3229:
	// line 2447
	v55 := model.ResolveQuotaPool(v20)
	_ = v55
	// line 2669
L_32a3:
	// line 593
	// line 596
	// line 593
	if 0 != nil {
		goto L_32e5
	}
	// line 609
	// line 593
	// line 2669
	goto L_3362
	// line 593
	// line 596
	if 0 == nil {
		goto L_3310
	}
L_32e5:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_32f8
	}
	// line 2669
	goto L_3362
L_32f8:
	// line 601
	if 0 <= nil {
		goto L_3362
	}
	// line 2669
	goto L_3362
L_3310:
	// line 606
	// line 593
	// line 606
	// line 2669
	goto L_3362
	// line 609
	// line 610
	// line 2669
	goto L_3362
	// line 613
L_3362:
	// line 2669
	goto L_3375
L_3375:
	// line 2089
	if 0 == nil {
		goto L_3051
	}
	// line 2088
	// line 2668
	goto L_33aa
L_33aa:
	// line 2672
	if 0 != nil {
		goto L_361d
	}
	// line 2673
	// line 2088
	goto L_33e2
L_33b7:
	// line 2089
	// line 2088
L_33e2:
	// line 2089
	// line 2674
	// line 2089
	// line 2674
	v56 := IsSummaryBucketName()
	_ = v56
	if v56 == nil {
		goto L_346c
	}
	goto L_3513
L_346c:
	// line 2432
	v57 := model.ResolveQuotaPool(v20)
	_ = v57
	goto L_3513
L_3513:
	// line 2674
	if 0 == nil {
		goto L_35e2
	}
	// line 593
	// line 596
	// line 593
	if 0 != nil {
		goto L_3557
	}
	// line 609
	// line 593
	// line 2674
	goto L_35d3
	// line 593
	// line 596
	if 0 == nil {
		goto L_3582
	}
L_3557:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_356a
	}
	// line 2674
	goto L_35d3
L_356a:
	// line 601
	if 0 <= nil {
		goto L_35d3
	}
	// line 2674
	goto L_35d3
L_3582:
	// line 606
	// line 593
	// line 606
	// line 2674
	goto L_35d3
	// line 609
	// line 610
	// line 2674
	goto L_35d3
	// line 613
L_35d3:
	// line 2674
	goto L_35e8
L_35e2:
L_35e8:
	// line 2089
	if 0 == nil {
		goto L_33b7
	}
	// line 2679
	// line 2088
	// line 2673
	goto L_361d
L_361d:
	// line 2678
	// line 2088
	goto L_3626
L_3623:
L_3626:
	if 0 >= nil {
		goto L_36c5
	}
	// line 2089
	// line 2679
	// line 2089
	// line 2679
	// line 2089
	// line 2679
	goto L_3679
	goto L_3679
L_3679:
	// line 2089
	goto L_36c7
	// line 2679
	goto L_3623
	goto L_3623
L_36c5:
L_36c7:
	// line 2673
	// line 2681
	if 0 != nil {
		goto L_3724
	}
	// line 2682
	// line 2089
	// line 2088
	// line 2682
L_3724:
	// line 2684
	if "gemini" != nil {
		goto L_3aea
	}
	// line 2685
	// line 2088
	goto L_3764
L_3731:
	// line 2089
	// line 2088
L_3764:
	// line 2089
	// line 2453
	// line 2686
	// line 2453
	s58 := v20 + " " + 1
	_ = s58
	v59 := strings.ToLower(s58, v20, " ", 1)
	_ = v59
	// line 2687
	v60 := IsSummaryBucketName(v20, " ", 1)
	_ = v60
	if v60 == nil {
		goto L_3850
	}
	goto L_3980
L_3850:
	// line 2432
	v61 := model.ResolveQuotaPool(v20)
	_ = v61
	goto L_38f7
L_38f7:
	// line 2687
	if 0 != nil {
		goto L_3902
	}
	goto L_3980
L_3902:
	// line 2447
	v62 := model.ResolveQuotaPool(v20)
	_ = v62
	// line 2687
L_3980:
	goto L_39e0
	// line 1264
	v63 := strings.Index(v59, "pro", 3)
	_ = v63
	// line 63
	// line 2688
	if v63 >= nil {
		goto L_39b2
	}
	goto L_39e0
L_39b2:
	// line 1264
	v64 := strings.Index(v59, "low", 3)
	_ = v64
	// line 63
L_39e0:
	// line 2688
	if 0 == nil {
		goto L_3aa7
	}
	// line 593
	// line 596
	// line 593
	if 0 != nil {
		goto L_3a1e
	}
	// line 609
	// line 593
	// line 2688
	goto L_3a9a
	// line 593
	// line 596
	if 0 == nil {
		goto L_3a49
	}
L_3a1e:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_3a31
	}
	// line 2688
	goto L_3a9a
L_3a31:
	// line 601
	if 0 <= nil {
		goto L_3a9a
	}
	// line 2688
	goto L_3a9a
L_3a49:
	// line 606
	// line 593
	// line 606
	// line 2688
	goto L_3a9a
	// line 609
	// line 610
	// line 2688
	goto L_3a9a
	// line 613
L_3a9a:
	// line 2688
	goto L_3aad
L_3aa7:
L_3aad:
	// line 2089
	if 0 == nil {
		goto L_3731
	}
	// line 2088
	// line 2685
	goto L_3aea
L_3aea:
	// line 2691
	if 0 != nil {
		goto L_3e80
	}
	// line 2692
	// line 2088
	goto L_3b2a
L_3af7:
	// line 2089
	// line 2088
L_3b2a:
	// line 2089
	// line 2453
	// line 2693
	// line 2453
	s65 := v20 + " " + 1
	_ = s65
	v66 := strings.ToLower(s65, v20, " ", 1)
	_ = v66
	// line 2694
	v67 := IsSummaryBucketName(v20, " ", 1)
	_ = v67
	if v67 == nil {
		goto L_3c16
	}
	goto L_3cc0
L_3c16:
	// line 2432
	v68 := model.ResolveQuotaPool(v20)
	_ = v68
	goto L_3cc0
L_3cc0:
	// line 2694
	if 0 != nil {
		goto L_3ccc
	}
	goto L_3d70
L_3ccc:
	// line 2447
	v69 := model.ResolveQuotaPool(v20)
	_ = v69
	// line 2694
	goto L_3d70
	// line 1264
	v70 := strings.Index(v66, "low", 3)
	_ = v70
	// line 63
L_3d70:
	// line 2694
	// line 2695
	if 0 == nil {
		goto L_3e38
	}
	// line 593
	// line 596
	// line 593
	if 0 != nil {
		goto L_3dae
	}
	// line 609
	// line 593
	// line 2695
	goto L_3e2b
	// line 593
	// line 596
	if 0 == nil {
		goto L_3dda
	}
L_3dae:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_3dc2
	}
	// line 2695
	goto L_3e2b
L_3dc2:
	// line 601
	if 0 <= nil {
		goto L_3e2b
	}
	// line 2695
	goto L_3e2b
L_3dda:
	// line 606
	// line 593
	// line 606
	// line 2695
	goto L_3e2b
	// line 609
	// line 610
	// line 2695
	goto L_3e2b
	// line 613
L_3e2b:
	// line 2695
	goto L_3e40
L_3e38:
L_3e40:
	// line 2089
	if 0 == nil {
		goto L_3af7
	}
	// line 2088
	// line 2692
	goto L_3e80
L_3e80:
	// line 2698
	if 0 != nil {
		goto L_419d
	}
	// line 2699
	// line 2088
	goto L_3ec0
L_3e8d:
	// line 2089
	// line 2088
L_3ec0:
	// line 2089
	// line 2453
	// line 2700
	// line 2453
	s71 := v20 + " " + 1
	_ = s71
	v72 := strings.ToLower(s71, v20, " ", 1)
	_ = v72
	// line 2701
	v73 := IsSummaryBucketName(v20, " ", 1)
	_ = v73
	if v73 == nil {
		goto L_3fb0
	}
	goto L_408b
L_3fb0:
	// line 2432
	v74 := model.ResolveQuotaPool(v20)
	_ = v74
	goto L_4057
L_4057:
	// line 2701
	if 0 != nil {
		goto L_4062
	}
	goto L_408b
L_4062:
	// line 1264
	v75 := strings.Index(v72, "low", 3)
	_ = v75
	// line 63
L_408b:
	// line 2701
	// line 2702
	if 0 == nil {
		goto L_4154
	}
	// line 593
	// line 597
	// line 593
	if 0 != nil {
		goto L_40ca
	}
	// line 609
	// line 593
	// line 2702
	goto L_4147
	// line 593
	// line 596
	if 0 == nil {
		goto L_40f5
	}
L_40ca:
	// line 597
	// line 598
	if 0 <= nil {
		goto L_40dd
	}
	// line 2702
	goto L_4147
L_40dd:
	// line 601
	if 0 <= nil {
		goto L_4147
	}
	// line 2702
	goto L_4147
L_40f5:
	// line 606
	// line 593
	// line 606
	// line 2702
	goto L_4147
	// line 609
	// line 610
	// line 2702
	goto L_4147
	// line 613
L_4147:
	// line 2702
	goto L_4160
L_4154:
L_4160:
	// line 2089
	if 0 == nil {
		goto L_3e8d
	}
	// line 2730
	// line 2728
	// line 2699
	goto L_419d
L_419d:
	// line 2709
	if 0 == nil {
		goto L_425b
	}
	if 0 <= nil {
		goto L_4266
	}
	// line 2710
	v76 := modelItemFractionAndReset(arg0)
	_ = v76
	// line 2718
	// line 2721
	// line 2730
	// line 2712
	// line 2728
	// line 2710
	goto L_4266
L_425b:
	// line 2712
L_4266:
	if 0 == nil {
		goto L_43f9
	}
	if 0 <= nil {
		goto L_43f9
	}
	// line 2713
	v77 := modelItemFractionAndReset(arg0)
	_ = v77
	// line 2362
	// line 2713
	goto L_42e0
	// line 2362
L_42e0:
	// line 2713
	// line 2714
	if v77 == nil {
		goto L_43be
	}
	// line 2715
	// line 2718
	// line 2765
	// line 2715
	goto L_43ce
L_43be:
	// line 2718
	// line 2765
L_43ce:
	// line 2718
	// line 2721
	// line 2730
	// line 2718
	// line 2728
L_43f9:
	// line 2718
	if 0 == nil {
		goto L_446c
	}
	if 0 <= nil {
		goto L_446c
	}
	// line 2719
	v78 := modelItemFractionAndReset(arg0)
	_ = v78
	// line 2721
	// line 2730
	// line 2721
	// line 2728
L_446c:
	// line 2721
	if 0 == nil {
		goto L_45e0
	}
	if 0 <= nil {
		goto L_45e0
	}
	// line 2722
	v79 := modelItemFractionAndReset(arg0)
	_ = v79
	// line 2362
	// line 2722
	goto L_44dd
	// line 2362
L_44dd:
	// line 2722
	// line 2723
	if v79 == nil {
		goto L_45b8
	}
	// line 2724
	// line 2820
	// line 2765
	// line 2724
	goto L_45c8
L_45b8:
	// line 2820
	// line 2765
L_45c8:
	// line 2730
	// line 2820
	// line 2728
L_45e0:
	goto L_4600
L_45e4:
	// line 2820
	// line 2728
L_4600:
	// line 2729
	// line 2730
	v80 := IsSummaryBucketName(_ResolveCanonicalBuckets_func6, arg0)
	_ = v80
	// line 2729
	// line 2730
	if v80 != nil {
		goto L_45e4
	}
	// line 2729
	// line 2733
	// line 2435
	goto L_4720
	// line 2733
	// line 2738
L_4720:
	// line 2435
	// line 2436
	v81 := strings.ToLower(_ResolveCanonicalBuckets_func6)
	_ = v81
	v82 := strings.FieldsFunc(v81, _ResolveCanonicalBuckets_func6)
	_ = v82
	goto L_476e
L_4767:
L_476e:
	// line 2439
	// line 2436
	// line 2439
	goto L_515a
	goto L_4767
	// line 2733
	v83 := strings.ToLower(_ResolveCanonicalBuckets_func6, v82, 7234307546238118244)
	_ = v83
	// line 1264
	v84 := strings.Index(v83, "disabled", 8, v82, 7234307546238118244)
	_ = v84
	// line 63
L_47da:
	// line 2733
	if "disabled" == nil {
		goto L_47eb
	}
	// line 2730
	// line 2736
	goto L_45e4
L_47eb:
	// line 2738
	v85 := extractModelItemExtensionToken(v84, 8, v82, 7234307546238118244)
	_ = v85
	// line 2739
	// line 2730
	// line 2740
	goto L_45e4
	// line 2738
	// line 2742
	// line 2743
	// line 2362
	// line 2761
	// line 2765
	// line 2743
	goto L_4aae
	// line 2749
	// line 2745
	// line 2746
	// line 2362
L_4aae:
	// line 2752
	goto L_4c69
	// line 2450
	// line 2435
	goto L_4bf1
	// line 2752
	// line 2761
	// line 2765
L_4bf1:
	// line 2435
	if _ResolveCanonicalBuckets_func6 >= 2 {
		goto L_4c65
	}
	// line 2436
	v86 := strings.ToLower(_ResolveCanonicalBuckets_func6)
	_ = v86
	v87 := strings.FieldsFunc(v86, _ResolveCanonicalBuckets_func6)
	_ = v87
	goto L_4c40
L_4c40:
	// line 2439
	// line 2436
	// line 2439
	goto L_5129
L_4c65:
	// line 2435
L_4c69:
	// line 2752
	// line 2435
	goto L_5063
L_4d20:
	// line 2752
	if 0 == nil {
		goto L_4dcc
	}
	// line 2435
	goto L_4f8f
L_4dcc:
L_4dce:
	// line 2752
	if 0 == nil {
		goto L_4e28
	}
	// line 2753
	if 0 <= nil {
		goto L_4e78
	}
	// line 2754
	v88 := modelItemFractionAndReset(v87)
	_ = v88
	// line 2761
	// line 2765
	// line 2754
	goto L_4e78
L_4e28:
	// line 2757
	if 0 <= nil {
		goto L_4e78
	}
	// line 2758
	v89 := modelItemFractionAndReset(v88)
	_ = v89
	// line 2761
	// line 2765
L_4e78:
	// line 2761
	// line 2730
	// line 2761
	goto L_45e4
	// line 2820
	// line 2728
	goto L_0e97
	// line 2435
	// line 2754
	// line 2761
	// line 2765
L_4f8f:
	// line 2435
	if _ResolveCanonicalBuckets_func6 >= 2 {
		goto L_4ff6
	}
	// line 2436
	v90 := strings.ToLower(_ResolveCanonicalBuckets_func6)
	_ = v90
	v91 := strings.FieldsFunc(v90, _ResolveCanonicalBuckets_func6)
	_ = v91
	goto L_4fd6
L_4fd6:
	// line 2439
	// line 2436
	// line 2439
	goto L_4ffe
L_4ff6:
	// line 2752
	goto L_4dce
L_4ffe:
	// line 2435
	// line 2754
	// line 2761
	// line 2765
	// line 2752
	goto L_4ff6
	// line 2435
	// line 2752
	// line 2761
	// line 2765
L_5063:
	// line 2435
	if _ResolveCanonicalBuckets_func6 >= 2 {
		goto L_50f3
	}
	// line 2436
	v92 := strings.ToLower(_ResolveCanonicalBuckets_func6)
	_ = v92
	v93 := strings.FieldsFunc(v92, _ResolveCanonicalBuckets_func6)
	_ = v93
	goto L_50ae
L_50a7:
L_50ae:
	// line 2439
	// line 2436
	// line 2439
	if 133506565236087 != nil {
		goto L_50a7
	}
	goto L_50fb
	goto L_50a7
L_50f3:
	// line 2752
	goto L_4d20
L_50fb:
	// line 2435
	// line 2752
	// line 2761
	// line 2765
	// line 2752
	goto L_50f3
L_5129:
	// line 2435
	// line 2752
	// line 2761
	// line 2765
	// line 2450
	goto L_4c65
L_515a:
	// line 2733
	goto L_47da
L_5165:
	// line 2088
L_5168:
	if 0 >= nil {
		goto L_523e
	}
	// line 2089
	// line 2461
	// line 2089
	// line 2461
	goto L_5241
	goto L_51e6
	goto L_51e6
L_51e6:
	// line 2089
	goto L_5241
	// line 2461
	goto L_5165
	goto L_5165
L_523e:
L_5241:
	// line 2463
	if 0 != nil {
		goto L_52b1
	}
	// line 2465
	v94 := findBestFreeWeeklyItem(1, _ResolveCanonicalBuckets_func6)
	_ = v94
	// line 2478
	// line 2088
	// line 2490
	// line 2362
	// line 2465
	// line 2709
L_52b1:
	// line 2477
	if v94 != nil {
		goto L_52f1
	}
	// line 2478
	v95 := findBestFreeWeeklyItem(_ResolveCanonicalBuckets_func6)
	_ = v95
	// line 2484
	// line 2088
	// line 2490
	// line 2362
	// line 2478
	// line 2709
L_52f1:
	// line 2483
	if v95 != nil {
		goto L_5351
	}
	// line 2484
	v96 := findBestFreeWeeklyItem(_ResolveCanonicalBuckets_func6)
	_ = v96
	// line 2496
	// line 2088
	// line 2490
	// line 2362
	// line 2484
	// line 2709
L_5351:
	// line 2489
	// line 2088
	goto L_5360
L_5357:
L_5360:
	if 0 >= nil {
		goto L_5406
	}
	// line 2089
	// line 2490
	// line 2089
	// line 2490
	goto L_53b6
	goto L_53b6
L_53b6:
	// line 2089
	goto L_5409
	// line 2490
	goto L_5357
	goto L_5357
L_5406:
L_5409:
	// line 2484
	// line 2492
	if 0 != nil {
		goto L_54a0
	}
	// line 2496
	v97 := findBestFreeWeeklyItem(_ResolveCanonicalBuckets_func6)
	_ = v97
	// line 2508
	// line 2362
	// line 2496
	// line 2709
L_54a0:
	// line 2507
	if v97 != nil {
		goto L_5519
	}
	// line 2508
	v98 := findBestFreeWeeklyItem(_ResolveCanonicalBuckets_func6)
	_ = v98
	// line 2515
	// line 2362
	// line 2508
	// line 2709
L_5519:
	// line 2514
	if v98 != nil {
		goto L_558f
	}
	// line 2515
	v99 := findBestFreeWeeklyItem(_ResolveCanonicalBuckets_func6)
	_ = v99
	// line 2520
	// line 2362
	// line 2515
	// line 2709
L_558f:
	// line 2519
	if v99 != nil {
		goto L_55f1
	}
	// line 2520
	v100 := findBestFreeWeeklyItem(_ResolveCanonicalBuckets_func6)
	_ = v100
	// line 2728
	// line 2730
	// line 2362
	// line 2520
	// line 2709
L_55f1:
	// line 2730
	// line 2728
	goto L_419d
	// line 2358
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func1
// Source: internal/engines/antigravity/telemetry/client.go:2431 (VA: 0x14061fa40, Size: 224 bytes)
func _ResolveCanonicalBuckets_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2431
	// line 2432
	v1 := model.ResolveQuotaPool()
	_ = v1
	if arg1 == nil {
		goto L_008f
	}
	goto L_00a5
L_008f:
L_00a5:
	return
	// line 2431
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func2
// Source: internal/engines/antigravity/telemetry/client.go:2434 (VA: 0x14061fb20, Size: 320 bytes)
func _ResolveCanonicalBuckets_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2434
	// line 2435
	goto L_0080
	// line 2439
	// line 2435
L_0080:
	// line 2436
	v1 := strings.ToLower(arg3, arg5)
	_ = v1
	v2 := strings.FieldsFunc(v1, arg3, arg5)
	_ = v2
	goto L_00b9
L_00b2:
L_00b9:
	// line 2439
	if arg1 != nil {
		goto L_00b2
	}
	// line 2436
	// line 2439
	// line 2436
	// line 2439
	// line 2436
	// line 2439
	goto L_00b2
	// line 2444
	return
	// line 2440
	return
	// line 2434
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func2.1
// Source: internal/engines/antigravity/telemetry/client.go:2437 (VA: 0x14061fc60, Size: 64 bytes)
func _ResolveCanonicalBuckets_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2437
	if arg0 == 32 {
		goto L_0025
	}
	if arg0 == 45 {
		goto L_0025
	}
	if arg0 == 95 {
		goto L_0025
	}
	if arg0 == 58 {
		goto L_0025
	}
	if arg0 == 47 {
		goto L_0025
	}
	if arg0 != 41 {
		goto L_002c
	}
L_0025:
	goto L_0032
L_002c:
L_0032:
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func2.func1
// Source: internal/engines/antigravity/telemetry/client.go:2437 (VA: 0x140620180, Size: 64 bytes)
func _ResolveCanonicalBuckets_func2_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2437
	if arg0 == 32 {
		goto L_0025
	}
	if arg0 == 45 {
		goto L_0025
	}
	if arg0 == 95 {
		goto L_0025
	}
	if arg0 == 58 {
		goto L_0025
	}
	if arg0 == 47 {
		goto L_0025
	}
	if arg0 != 41 {
		goto L_002c
	}
L_0025:
	goto L_0032
L_002c:
L_0032:
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func3
// Source: internal/engines/antigravity/telemetry/client.go:2446 (VA: 0x14061fca0, Size: 128 bytes)
func _ResolveCanonicalBuckets_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2446
	// line 2447
	v1 := model.ResolveQuotaPool()
	_ = v1
	return
	// line 2446
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func6
// Source: internal/engines/antigravity/telemetry/client.go:2455 (VA: 0x14061ef00, Size: 384 bytes)
func _ResolveCanonicalBuckets_func6(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2455
	// line 2456
	// line 2435
	goto L_00c8
L_00c8:
	// line 2436
	v1 := strings.ToLower(arg3, arg5)
	_ = v1
	v2 := strings.FieldsFunc(v1, arg3, arg5)
	_ = v2
	goto L_0100
L_00f5:
L_0100:
	// line 2439
	// line 2436
	// line 2439
	goto L_0168
	goto L_00f5
	// line 2456
	v3 := strings.ToLower(v2, arg3, 7234307546238118244, arg5)
	_ = v3
	// line 1264
	v4 := strings.Index(v3, "disabled", 8, 7234307546238118244, arg5)
	_ = v4
	// line 63
L_015f:
	// line 2456
	return
L_0168:
	goto L_015f
	// line 2455
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func8
// Source: internal/engines/antigravity/telemetry/client.go:2465 (VA: 0x14061ed60, Size: 416 bytes)
func _ResolveCanonicalBuckets_func8(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2465
	// line 2466
	// line 2465
	// line 2466
	v1 := IsSummaryBucketName(arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00e9
	}
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	goto L_00e5
L_00e5:
	// line 2466
	if 0 != nil {
		goto L_00f4
	}
L_00e9:
	// line 2467
	return
L_00f4:
	// line 2469
	// line 2470
	v3 := modelItemFractionAndReset()
	_ = v3
	// line 267
	if v3 != nil {
		goto L_016d
	}
	goto L_016f
L_016d:
L_016f:
	// line 2471
	return
	// line 2473
	return
	// line 2465
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func9
// Source: internal/engines/antigravity/telemetry/client.go:2478 (VA: 0x14061fd20, Size: 288 bytes)
func _ResolveCanonicalBuckets_func9(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2478
	// line 2479
	v1 := model.ResolveQuotaPool()
	_ = v1
	// line 2480
	v2 := IsSummaryBucketName()
	_ = v2
	if v2 != nil {
		goto L_00f6
	}
	goto L_00f8
L_00f6:
L_00f8:
	return
	// line 2478
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func10
// Source: internal/engines/antigravity/telemetry/client.go:2484 (VA: 0x14061ec80, Size: 224 bytes)
func _ResolveCanonicalBuckets_func10(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2484
	// line 2485
	v1 := IsSummaryBucketName(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0032
	}
	goto L_00bb
L_0032:
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	goto L_00bb
L_00bb:
	// line 2485
	return
	// line 2484
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func12
// Source: internal/engines/antigravity/telemetry/client.go:2496 (VA: 0x14061ea60, Size: 544 bytes)
func _ResolveCanonicalBuckets_func12(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2496
	// line 2497
	// line 2496
	// line 2497
	v1 := IsSummaryBucketName(arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0162
	}
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	goto L_00e6
L_00e6:
	// line 2497
	if 0 == nil {
		goto L_0162
	}
	// line 2447
	v3 := model.ResolveQuotaPool()
	_ = v3
	// line 2497
L_0162:
	// line 2498
	return
	// line 2500
	// line 2501
	v4 := modelItemFractionAndReset()
	_ = v4
	// line 267
	if v4 != nil {
		goto L_01e4
	}
	goto L_01e6
L_01e4:
L_01e6:
	// line 2502
	return
	// line 2504
	return
	// line 2496
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func13
// Source: internal/engines/antigravity/telemetry/client.go:2508 (VA: 0x14061e900, Size: 352 bytes)
func _ResolveCanonicalBuckets_func13(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2508
	// line 2509
	// line 2508
	// line 2509
	v1 := IsSummaryBucketName(arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0045
	}
	goto L_0148
L_0045:
	goto L_0148
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	goto L_0148
L_0148:
	// line 2509
	return
	// line 2508
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func14
// Source: internal/engines/antigravity/telemetry/client.go:2515 (VA: 0x14061e7c0, Size: 320 bytes)
func _ResolveCanonicalBuckets_func14(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2515
	// line 2516
	v1 := IsSummaryBucketName(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0032
	}
	goto L_0127
L_0032:
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	goto L_00c0
L_00c0:
	// line 2516
	if 0 != nil {
		goto L_00c8
	}
	goto L_0127
L_00c8:
	// line 2447
	v3 := model.ResolveQuotaPool()
	_ = v3
	// line 2516
L_0127:
	return
	// line 2515
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func15
// Source: internal/engines/antigravity/telemetry/client.go:2520 (VA: 0x14061e6e0, Size: 224 bytes)
func _ResolveCanonicalBuckets_func15(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2520
	// line 2521
	v1 := IsSummaryBucketName(arg2, arg3, arg4, arg5)
	_ = v1
	if v1 == nil {
		goto L_0032
	}
	goto L_00bb
L_0032:
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	goto L_00bb
L_00bb:
	// line 2521
	return
	// line 2520
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func16
// Source: internal/engines/antigravity/telemetry/client.go:2528 (VA: 0x14061da80, Size: 3168 bytes)
func _ResolveCanonicalBuckets_func16(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2528
	// line 2530
	// line 2528
	// line 2530
	goto L_013d
L_00bc:
	// line 2572
	// line 2531
	// line 2532
	// line 2530
	// line 2432
	// line 2530
	// line 2432
L_013d:
	// line 2530
	// line 2531
	// line 2532
	// line 2531
	// line 2532
	v1 := IsSummaryBucketName(arg2, arg1)
	_ = v1
	if v1 == nil {
		goto L_01db
	}
	// line 2432
	// line 2532
	goto L_02f5
L_01db:
	// line 2432
	// line 2532
	goto L_02f5
	// line 2432
	v2 := model.ResolveQuotaPool()
	_ = v2
	if arg1 == nil {
		goto L_02d5
	}
	goto L_02f2
L_02d5:
L_02f2:
	// line 2532
L_02f5:
	if v2 == nil {
		goto L_032b
	}
	// line 2530
	// line 2533
	goto L_00bc
L_032b:
	// line 2530
	// line 2535
	if arg2 != nil {
		goto L_0345
	}
	goto L_03cf
L_0345:
	// line 2447
	v3 := model.ResolveQuotaPool()
	_ = v3
	// line 2530
	// line 2535
	// line 2432
L_03cf:
	// line 2535
	// line 2530
	// line 2536
	goto L_00bc
	// line 2538
	v4 := modelItemFractionAndReset(arg0, arg1, arg2, arg3)
	_ = v4
	// line 2539
	// line 267
	if v4 != nil {
		goto L_045c
	}
	// line 2539
	// line 2530
	// line 2540
	goto L_00bc
L_045c:
	// line 2538
	// line 267
	if arg0 != nil {
		goto L_0494
	}
	// line 2542
	if arg1 == nil {
		goto L_04c5
	}
	goto L_049c
L_0494:
L_049c:
	v5 := arg0.Before(arg1, arg2)
	_ = v5
	if v5 == nil {
		goto L_04d0
	}
	// line 2545
L_04c5:
	// line 2538
	// line 2543
	goto L_0500
L_04d0:
	// line 2545
L_0500:
	// line 267
	if 0 != nil {
		goto L_0538
	}
	// line 2545
	goto L_0540
L_0538:
L_0540:
	v6 := arg0.After(arg1, arg2, arg3)
	_ = v6
	if v6 == nil {
		goto L_0599
	}
	// line 2530
	// line 2545
	goto L_00bc
L_0599:
	// line 2530
	// line 2545
	goto L_00bc
	// line 2528
	// line 267
	if arg0 != nil {
		goto L_0605
	}
	// line 2549
	if arg3 != nil {
		goto L_0605
	}
	// line 2530
	// line 2549
	// line 2432
	// line 2549
	goto L_06d4
L_0605:
	// line 267
	if 0 != nil {
		goto L_0637
	}
	// line 2549
	// line 2572
	// line 2530
	// line 2549
	// line 2432
	// line 2549
	goto L_06d4
L_0637:
	v7 := arg3.Sub(arg0, arg2)
	_ = v7
	// line 2432
	// line 2530
	// line 2432
	// line 2572
	// line 2530
	// line 2569
	// line 2572
	// line 2553
	// line 2554
	// line 2567
	// line 2549
	// line 2552
L_06d4:
	// line 2530
	// line 2552
	// line 2432
	// line 2552
	goto L_0778
L_06fd:
	// line 2530
	// line 2552
	// line 2432
	// line 2530
	// line 2569
	// line 2572
	// line 2553
	// line 2554
	// line 2567
	// line 2552
	// line 2432
L_0778:
	// line 2552
	if 0 >= nil {
		goto L_0c0f
	}
	// line 2553
	// line 2554
	// line 2553
	// line 2554
	v8 := IsSummaryBucketName(arg2, arg1)
	_ = v8
	if v8 == nil {
		goto L_0816
	}
	// line 2432
	// line 2554
	goto L_0930
L_0816:
	// line 2432
	// line 2554
	goto L_0930
	// line 2432
	v9 := model.ResolveQuotaPool()
	_ = v9
	if arg1 == nil {
		goto L_0910
	}
	goto L_092d
L_0910:
L_092d:
	// line 2554
L_0930:
	if v9 == nil {
		goto L_0952
	}
	// line 2530
	// line 2552
	// line 2555
	goto L_06fd
L_0952:
	// line 2530
	// line 2557
	if arg2 != nil {
		goto L_096c
	}
	goto L_09f6
L_096c:
	// line 2447
	v10 := model.ResolveQuotaPool()
	_ = v10
	// line 2530
	// line 2557
	// line 2432
L_09f6:
	// line 2557
	// line 2530
	// line 2552
	// line 2558
	goto L_06fd
	// line 2560
	v11 := modelItemFractionAndReset()
	_ = v11
	// line 2561
	// line 267
	if v11 != nil {
		goto L_0a56
	}
	// line 2561
	// line 2530
	// line 2552
	// line 2562
	goto L_06fd
L_0a56:
	// line 2560
	// line 2549
	// line 2565
	if 86400000000000 == nil {
		goto L_0ae4
	}
	// line 2530
	// line 2566
	// line 2567
	v12 := arg3.Sub(v11)
	_ = v12
	goto L_0ad8
	// line 2569
	v13 := v12.Sub(arg3, arg0, arg1, arg2)
	_ = v13
L_0ad8:
	// line 2579
	// line 2530
	goto L_0b40
L_0ae4:
	// line 2572
	v14 := v13.Sub(arg3)
	_ = v14
	// line 2530
	// line 2573
	// line 2574
	goto L_0b40
	// line 2576
	if v14 <= nil {
		goto L_0b3c
	}
	goto L_0b40
L_0b3c:
L_0b40:
	// line 2579
	// line 2582
	goto L_0be1
	goto L_0be1
	// line 2530
	// line 2582
	goto L_0be1
L_0be1:
	if 1 == nil {
		goto L_06fd
	}
	// line 2584
	goto L_06fd
	// line 2552
	// line 2580
	goto L_06fd
L_0c0f:
	// line 2587
	return
	// line 2528
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ResolveCanonicalBuckets.func33
// Source: internal/engines/antigravity/telemetry/client.go:2765 (VA: 0x14061d700, Size: 896 bytes)
func _ResolveCanonicalBuckets_func33(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2765
	// line 2766
	// line 2767
	// line 2765
	// line 2767
	goto L_0044
	// line 2765
L_0044:
	// line 2767
	goto L_004b
	// line 2765
L_004b:
	// line 2769
	// line 2770
	// line 2771
	// line 2772
	// line 267
	// line 2772
	// line 2774
	// line 267
	// line 2774
	// line 2775
	goto L_0104
	// line 2773
L_0104:
	// line 2778
	// line 2779
	// line 2780
	// line 267
	// line 2780
	// line 2781
	// line 2784
	// line 2785
	// line 2786
	// line 2787
	// line 2788
	// line 267
	// line 2788
	// line 2789
	// line 2791
	return
	// line 2795
	// line 2796
	// line 2797
	// line 2798
	// line 267
	// line 2798
	// line 2799
	goto L_0345
	// line 2802
	// line 2803
	// line 267
	// line 2803
	// line 2804
	goto L_0345
	// line 2795
	// line 2807
	// line 2808
	// line 2809
	// line 267
	// line 2809
	// line 2810
	goto L_0345
	// line 2812
	// line 2813
	// line 2814
	// line 267
	// line 2814
	// line 2815
L_0345:
	// line 2818
	return
	// line 2765
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.recomputeQuotaStatus
// Source: internal/engines/antigravity/telemetry/client.go:2851 (VA: 0x140612600, Size: 1216 bytes)
func recomputeQuotaStatus(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2851
	// line 2852
	if arg0 == nil {
		goto L_049b
	}
	// line 2855
	// line 2856
	// line 2855
	// line 2857
	if arg0 < nil {
		goto L_003b
	}
	// line 2856
	// line 2857
	goto L_0050
L_003b:
	// line 2856
	// line 2857
	if arg0 < nil {
		goto L_0495
	}
	// line 2855
	// line 2863
	if arg0 < nil {
		goto L_0062
	}
	// line 2856
L_0050:
	// line 2865
	// line 2855
	// line 2865
	goto L_0080
L_0062:
	// line 2856
	// line 2855
L_0080:
	// line 2867
	if arg0 < nil {
		goto L_010f
	}
	// line 2868
	if arg0 > nil {
		goto L_0092
	}
	if arg0 <= nil {
		goto L_00be
	}
L_0092:
	// line 2870
	// line 267
	// line 2870
	goto L_00b9
	// line 2871
L_00b9:
	// line 2856
	goto L_011e
L_00be:
	// line 267
	if 0 != nil {
		goto L_00fe
	}
	// line 2873
	if 0 != nil {
		goto L_00f6
	}
	// line 267
	// line 2873
	goto L_0104
	// line 2874
	goto L_0104
L_00f6:
	// line 2873
	goto L_0104
L_00fe:
L_0104:
	// line 2856
	goto L_011e
L_010f:
	// line 2877
	// line 2856
	// line 2877
L_011e:
	// line 267
	if 0 != nil {
		goto L_012a
	}
	// line 2877
	if 0 == nil {
		goto L_0181
	}
L_012a:
	// line 2878
	// line 2855
	// line 2856
	// line 2877
	// line 2878
	// line 2856
	// line 2881
	// line 2855
	// line 2878
L_0181:
	// line 2881
	// line 2883
	// line 2855
	// line 2884
	// line 2856
	// line 2884
	// line 2885
	goto L_0489
	// line 2856
	// line 2884
	goto L_0212
	// line 2855
	// line 2884
	goto L_0266
	// line 2856
	// line 2884
	goto L_0212
	// line 2856
L_0212:
	// line 2886
	// line 2887
	goto L_0489
	// line 2855
	// line 2886
	goto L_0266
	// line 2855
L_0266:
	// line 2888
	// line 2889
	goto L_0489
	// line 2891
	goto L_0489
	// line 2893
	// line 2856
	// line 2894
	// line 2855
	// line 2894
	// line 2855
	// line 2894
	goto L_035c
	// line 2895
	goto L_0489
	// line 2855
	// line 2894
	goto L_035c
	// line 2855
L_035c:
	// line 2896
	// line 2856
	// line 2896
	// line 2897
	goto L_0489
	// line 2899
	goto L_0489
	// line 2855
	// line 2901
	// line 2856
	// line 2901
	goto L_0414
	// line 2856
L_0414:
	// line 2901
	// line 2904
	goto L_0489
	// line 2902
L_0489:
	// line 2906
	return
	// line 2882
	return
L_0495:
	// line 2858
	return
L_049b:
	// line 2853
	return
	// line 2851
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).RetrieveUserQuota
// Source: internal/engines/antigravity/telemetry/client.go:2909 (VA: 0x140612ac0, Size: 384 bytes)
// Recovered signature: func(context.Context, string) (*AccountQuotaData, error)
func (r *QuotaClient) RetrieveUserQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2909
	// line 2911
	// line 2910
	v1 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v1
	// line 2911
	// line 2914
	if r.refresher == 0 {
		goto L_00fb
	}
	// line 2918
	// line 2919
	// line 2921
	v2 := r.RetrieveUserQuotaWithToken(arg1, arg2, arg5)
	_ = v2
	// line 2922
	if 0 == nil {
		goto L_00ee
	}
	// line 2923
	return
L_00ee:
	// line 2925
	return
L_00fb:
	// line 2915
	return
	// line 2912
	return
	// line 2909
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).RetrieveUserQuotaWithToken
// Source: internal/engines/antigravity/telemetry/client.go:2933 (VA: 0x140612c40, Size: 16864 bytes)
// Recovered signature: func(context.Context, string, *model.TokenData) (*AccountQuotaData, *model.TokenData, bool, error)
func (r *QuotaClient) RetrieveUserQuotaWithToken(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2933
	// line 2938
	if arg5 == nil {
		goto L_00cf
	}
	v1 := strings.TrimSpace(arg2, arg3, arg4, arg5)
	_ = v1
	goto L_00cb
	v2 := strings.TrimSpace(arg5, arg3, arg4)
	_ = v2
L_00cb:
	if arg5 == nil {
		goto L_0143
	}
L_00cf:
	// line 2939
	// line 3247
	// line 2939
	// line 3247
	return
L_0143:
	// line 2941
	if r.refresher != 0 {
		goto L_017c
	}
	v3 := time.Now(arg5)
	_ = v3
	v4 := arg5.NeedsRefresh(v3)
	_ = v4
	if v4 != nil {
		goto L_1df6
	}
	// line 2946
L_017c:
	v5 := connector.EnsureFreshToken(arg1, arg2, r.refresher, arg5)
	_ = v5
	// line 2947
	if r.refresher == nil {
		goto L_0464
	}
	// line 2948
	// line 2947
	// line 2948
	goto L_01d7
	// line 2947
L_01d7:
	// line 2948
	if r.refresher == nil {
		goto L_01f4
	}
L_01f4:
	// line 26
	v6 := fmt.errorf("%w: failed to refresh access token: %v", 38, r, 2)
	_ = v6
	if v6 != nil {
		goto L_0258
	}
	// line 31
	// line 65
	// line 2948
L_0258:
	// line 2953
	// line 2954
	v7 := time.Now(16, 2)
	_ = v7
	// line 1369
	// line 221
	// line 227
	if v6 >= nil {
		goto L_02d3
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_02d3:
	// line 222
	// line 2954
	// line 2949
	v8 := new(struct{})
	_ = v8
	// line 2950
	goto L_033c
L_033c:
	// line 2951
	// line 2952
	// line 2953
	// line 2952
	goto L_03a1
	// line 2953
	// line 2954
	// line 2952
	// line 2953
	// line 2954
L_03a1:
	// line 2952
	// line 2953
	// line 2954
	// line 2956
	// line 3247
	// line 2956
	// line 3247
	return
L_0464:
	// line 2946
	// line 2959
	// line 2963
	// line 2959
	// line 2963
	v9 := model.SanitizeCloudCodeProjectID(16)
	_ = v9
	// line 2964
	goto L_04d0
L_04d0:
	// line 2966
	v10 := context.WithTimeout(arg1, arg2, 15000000000, 16)
	_ = v10
	// line 2967
	v11 := r.FetchProjectMetadataWithContext(v10, arg3)
	_ = v11
	// line 2968
	// line 2970
	v12 := model.SanitizeCloudCodeProjectID(arg3)
	_ = v12
	// line 2971
	// line 2972
	v13 := model.SanitizeCloudCodeProjectID(v8, arg3)
	_ = v13
	// line 2974
	// line 2975
	// line 2980
	// line 2975
	goto L_0684
	// line 2976
L_0684:
	// line 2972
	// line 2980
	v14 := v8.UpdateCloudCodeContext(v13, arg3)
	_ = v14
	// line 2987
	// line 2984
	// line 3000
	// line 3001
	v15 := time.Now(v14, arg3)
	_ = v15
	// line 1369
	// line 221
	// line 2988
	// line 2989
	// line 227
	// line 2988
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 3001
	// line 2992
	v16 := new(struct{})
	_ = v16
	// line 2993
	// line 2994
	// line 2993
	// line 2995
	// line 2993
	goto L_07ff
	// line 2994
	// line 2995
L_07ff:
	// line 2993
	// line 2994
	// line 2995
	// line 2996
	// line 2997
	// line 2998
	// line 2999
	// line 3000
	goto L_0900
	// line 3001
	// line 3000
	// line 3001
L_0900:
	// line 2992
	// line 3000
	// line 3001
	// line 3003
	// line 3004
	// line 3003
	// line 3004
	// line 3005
	// line 3006
	// line 3005
	// line 3006
	// line 3008
	// line 3009
	// line 3010
	// line 3011
	// line 3013
	// line 3011
	// line 3013
	// line 3011
	// line 3012
	// line 3013
	// line 3014
	// line 3015
	// line 26
	v17 := fmt.errorf("%w: %s", 6, 2, arg3)
	_ = v17
	if v17 != nil {
		goto L_0b81
	}
	// line 31
	// line 65
	// line 3015
L_0b81:
	// line 3247
	// line 3015
	// line 3247
	return
	// line 3020
	v18 := r.fetchAvailableModels(arg1, arg2, arg3)
	_ = v18
	// line 3021
	// line 3022
	goto L_0c80
	// line 3053
L_0c80:
	// line 3024
	// line 3025
	// line 3026
	// line 3027
	// line 3020
	// line 3029
	// line 3030
	// line 3031
	// line 3032
	// line 3034
	// line 3032
	// line 3034
	// line 3032
	// line 3033
	// line 3034
	// line 3035
	// line 3038
	goto L_0e50
	// line 3036
	// line 3040
L_0e50:
	// line 3247
	// line 3040
	// line 3247
	return
	// line 3042
	// line 3043
	// line 3044
	// line 3045
	// line 3046
	// line 3247
	// line 3046
	// line 3247
	return
	// line 3053
	v19 := NormalizeTier(arg5, arg3)
	_ = v19
	// line 3054
	v20 := ResolveCanonicalBuckets(v16, arg5, arg3)
	_ = v20
	// line 3055
	// line 3247
	// line 3055
	// line 3247
	return
	// line 3071
	// line 3053
	goto L_1078
	// line 3071
L_1078:
	// line 872
	goto L_10ba
	// line 953
	// line 872
	// line 3071
L_10ba:
	// line 872
	// line 950
	if r.endpoint == nil {
		goto L_10f9
	}
	// line 951
	v21 := ResolveCloudCodeBaseURL(v13, arg3)
	_ = v21
	s22 := v21 + "/v1internal:retrieveUserQuotaSummary" + 36 + arg3 + v13
	_ = s22
	// line 3059
	goto L_1101
L_10f9:
	// line 953
L_1101:
	// line 3059
	// line 3060
	// line 3061
	// line 872
	goto L_118c
	goto L_118c
	// line 3061
	// line 3084
	// line 872
	// line 186
	// line 872
	goto L_118c
	// line 3084
L_118c:
	// line 3061
	if 0 != nil {
		goto L_1249
	}
	// line 3063
	// line 1264
	v23 := strings.Index(r.endpoint, "retrieveUserQuotaSummary", 24, 36)
	_ = v23
	// line 63
	// line 3063
	if v23 >= nil {
		goto L_11da
	}
	// line 186
	// line 3084
	// line 3063
	goto L_12a6
L_11da:
	// line 3064
	goto L_1234
L_1234:
	// line 186
	// line 3084
	// line 3064
	goto L_12a6
L_1249:
	// line 3062
	goto L_129b
L_129b:
	// line 186
L_12a6:
	// line 3066
	// line 186
	v24 := json.Marshal(s22, "project", 1, v13)
	_ = v24
	// line 159
	goto L_1350
L_1350:
	// line 3068
	v25 := http.NewRequestWithContext(arg1, arg2, "POST", 4, r.endpoint)
	_ = v25
	// line 3069
	// line 3070
	// line 3069
	// line 3070
	goto L_13d2
	// line 3069
L_13d2:
	// line 3070
	// line 26
	v26 := fmt.errorf("%w: failed to create http request: %v", 37, v24, 2)
	_ = v26
	if v26 != nil {
		goto L_1452
	}
	// line 31
	// line 65
	// line 3070
L_1452:
	// line 3071
	// line 3077
	// line 3070
	// line 3077
	// line 3078
	// line 3079
	// line 3247
	// line 3079
	// line 3247
	return
	// line 3072
	// line 3073
	// line 3074
	v27 := ResolveCanonicalBuckets(v16, v8, 16)
	_ = v27
	// line 3075
	// line 3247
	// line 3075
	// line 3247
	return
	// line 3068
	// line 3081
	s28 := "Bearer " + 7 + 40
	_ = s28
	// line 40
	// line 22
	v29 := textproto.CanonicalMIMEHeaderKey("Authorization", 13, 7)
	_ = v29
	goto L_16c7
L_16c7:
	goto L_1734
L_1734:
	// line 3082
	// line 40
	// line 22
	v30 := textproto.CanonicalMIMEHeaderKey("Content-Type", 12)
	_ = v30
	goto L_17ff
L_17ff:
	// line 3083
	// line 40
	// line 22
	v31 := textproto.CanonicalMIMEHeaderKey("Accept", 6)
	_ = v31
	goto L_18c6
L_18c6:
	// line 3084
	v32 := r.UserAgent()
	_ = v32
	// line 40
	// line 22
	v33 := textproto.CanonicalMIMEHeaderKey("User-Agent", 10)
	_ = v33
	goto L_1961
L_1961:
	goto L_19ca
L_19ca:
	// line 3085
	// line 40
	// line 22
	v34 := textproto.CanonicalMIMEHeaderKey("X-Goog-Api-Client", 17)
	_ = v34
	goto L_1a94
L_1a94:
	// line 3087
	// line 604
	v35 := r.httpClient.do(v16, r)
	_ = v35
	// line 3088
	// line 604
	// line 3100
	// line 3102
	goto L_413a
	// line 3247
	// line 3100
	// line 3247
	return
	// line 3089
	// line 3088
	// line 3089
	goto L_1ba5
	// line 3088
L_1ba5:
	// line 3089
	if v8 == nil {
		goto L_1bc2
	}
L_1bc2:
	// line 26
	v36 := fmt.errorf("%w: http request failed: %v", 27, 2)
	_ = v36
	if v36 != nil {
		goto L_1c25
	}
	// line 31
	// line 65
	// line 3089
L_1c25:
	// line 3090
	// line 3096
	// line 3089
	// line 3096
	// line 3097
	// line 3098
	// line 3247
	// line 3098
	// line 3247
	return
	// line 3091
	// line 3092
	// line 3093
	v37 := ResolveCanonicalBuckets(v16, v8, 16)
	_ = v37
	// line 3094
	// line 3247
	// line 3094
	// line 3247
	return
L_1df6:
	// line 2942
	// line 3247
	// line 2942
	// line 3247
	return
L_1e6a:
	// line 3102
	v38 := io.ReadAll()
	_ = v38
	// line 3103
	// line 3104
	// line 3103
	// line 3104
	goto L_1ea1
	// line 3103
L_1ea1:
	// line 3104
	// line 26
	v39 := fmt.errorf("%w: failed to read response body: %v", 36, 2)
	_ = v39
	if v39 != nil {
		goto L_1f21
	}
	// line 31
	// line 65
	// line 3104
L_1f21:
	// line 3105
	// line 3111
	// line 3104
	// line 3111
	// line 3112
	// line 3113
	// line 3247
	// line 3113
	// line 3247
	return
	// line 3106
	// line 3107
	// line 3108
	v40 := ResolveCanonicalBuckets(v16, v8, 16)
	_ = v40
	// line 3109
	// line 3247
	// line 3109
	// line 3247
	return
	// line 3102
	// line 3116
	// line 3117
	v41 := ParseGoogleAPIErrorWithEmail(v16, arg3, arg4)
	_ = v41
	// line 3118
	// line 26
	v42 := fmt.errorf("%w: server returned status %d: %s", 33, 3)
	_ = v42
	if v42 != nil {
		goto L_2258
	}
	// line 31
	// line 65
	// line 3118
L_2258:
	// line 3119
	if v41 == nil {
		goto L_243c
	}
	// line 3120
	goto L_22f8
	// line 3121
	// line 3123
	// line 3120
	// line 3121
	// line 3123
L_22f8:
	// line 3120
	// line 3121
	// line 3122
	// line 3123
	// line 3124
	// line 3126
	// line 3124
	// line 3126
	// line 3124
	// line 3125
	// line 3126
	// line 3127
	// line 3128
	// line 3247
	// line 3128
	// line 3247
	return
L_243c:
	// line 3130
	goto L_24e5
	v43 := NormalizeTier(arg5, 16)
	_ = v43
	// line 3119
	// line 3130
	goto L_24c8
	// line 3119
	// line 3130
	goto L_249a
	// line 3119
L_249a:
	// line 3130
	if v41 == nil {
		goto L_24c6
	}
	goto L_24c8
	// line 3119
	// line 3130
	goto L_24c8
L_24c6:
L_24c8:
	// line 3119
	// line 3131
	// line 3156
	// line 3130
	// line 3156
L_24e5:
	// line 3130
	// line 3131
	// line 3132
	// line 3134
	// line 3135
	// line 3134
	// line 3135
	// line 3134
	// line 3135
	// line 3136
	// line 3137
	v44 := ResolveCanonicalBuckets(v16, 16)
	_ = v44
	// line 3138
	// line 3247
	// line 3138
	// line 3247
	return
	// line 3119
	// line 3140
	if arg5 == nil {
		goto L_2665
	}
	// line 3141
	// line 3142
	// line 3143
	// line 3145
	// line 3146
	goto L_266d
L_2665:
	// line 3149
L_266d:
	// line 3150
	// line 3151
	// line 3152
	v45 := ResolveCanonicalBuckets(v16, v8, 16)
	_ = v45
	// line 3153
	// line 3247
	// line 3153
	// line 3247
	return
	// line 3155
	// line 3156
	// line 3157
	// line 3247
	// line 3157
	// line 3247
	return
	// line 3102
	// line 3161
	v46 := ParseQuotaSummaryWithBuckets(v16, v8, arg5, 16)
	_ = v46
	// line 3162
	// line 3161
	// line 3163
	// line 111
	v47 := json.Unmarshal(v16, v8, arg5, 48)
	_ = v47
	// line 3164
	if v47 != nil {
		goto L_2fb6
	}
	// line 3165
	// line 3166
	// line 3165
	// line 3166
	// line 3167
	// line 3165
	// line 3167
	// line 3165
	// line 3166
	// line 3165
	// line 3167
	// line 3166
	// line 3165
	// line 3166
	// line 3167
	// line 3168
	v48 := ExtractExtensionBuckets(v46, arg5, 48)
	_ = v48
	// line 3169
	// line 3170
	// line 3168
	goto L_2ed1
	// line 3169
	// line 3170
	// line 3168
	// line 3169
	// line 3170
L_2ed1:
	// line 3168
	// line 3169
	// line 3170
	// line 3171
	v49 := appendQuotaSummaryModels(v16, v46, arg5, 40)
	_ = v49
	// line 3172
	v50 := ResolveCanonicalBuckets(v16, arg5, 40)
	_ = v50
	// line 3173
	// line 3247
	// line 3173
	// line 3247
	return
L_2fb6:
	// line 111
	// line 3178
	// line 111
	v51 := json.Unmarshal(v16, v8, arg5, 72)
	_ = v51
	// line 3179
	if v51 != nil {
		goto L_3093
	}
	// line 3192
	// line 3193
	// line 3194
	// line 3196
	// line 3197
	// line 3200
	// line 3201
	goto L_339f
L_3093:
	// line 3180
	// line 3179
	// line 3180
	goto L_30bc
	// line 3179
L_30bc:
	// line 3180
	// line 26
	v52 := fmt.errorf("%w: failed to parse quota json: %v", 34, 2)
	_ = v52
	if v52 != nil {
		goto L_3141
	}
	// line 31
	// line 65
	// line 3180
L_3141:
	// line 3181
	// line 3187
	// line 3180
	// line 3187
	// line 3188
	// line 3189
	// line 3247
	// line 3189
	// line 3247
	return
	// line 3182
	// line 3183
	// line 3184
	v53 := ResolveCanonicalBuckets(v16, v8, 16)
	_ = v53
	// line 3185
	// line 3247
	// line 3185
	// line 3247
	return
L_3316:
	// line 3202
	// line 3201
L_339f:
	// line 3202
	v54 := v16.toModelQuotaBucket(3, 16, v8)
	_ = v54
	if arg5 < v8 {
		goto L_350a
	}
	goto L_3526
L_350a:
L_3526:
	// line 3201
	// line 3202
	// line 3201
	// line 3202
	goto L_3316
	// line 3206
	v55 := AggregateBuckets(v16, v8, 1)
	_ = v55
	// line 3208
	// line 3209
	// line 3210
	// line 3211
	// line 3212
	// line 3213
	// line 3214
	goto L_3a00
L_399f:
	// line 3241
	// line 3242
	// line 3214
	// line 3161
	// line 3239
L_3a00:
	// line 3214
	// line 3215
	// line 3214
	// line 3215
	v56 := strings.TrimSpace(v8, 1)
	_ = v56
	v57 := strings.ToLower(v56, v8, 1)
	_ = v57
	// line 3216
	v58 := model.ResolveQuotaPool(v11)
	_ = v58
	// line 3217
	// line 3226
	// line 3217
	// line 3226
	// line 3230
	// line 2215
	goto L_3b6e
L_3b6e:
	goto L_3bba
	goto L_3b9d
L_3b9d:
	goto L_3bba
L_3bba:
	// line 3231
	// line 2219
	goto L_3c44
	goto L_3c1d
	goto L_3c1d
L_3c1d:
	goto L_3c44
L_3c44:
	// line 3227
	v59 := applyFallbackRawBucket(v58)
	_ = v59
	goto L_399f
	// line 3218
	// line 3222
	// line 2207
	goto L_3d5a
	goto L_3d35
L_3d35:
	goto L_3d5a
	// line 2211
	// line 2207
L_3d5a:
	// line 3223
	// line 2211
	goto L_3dc4
	goto L_3d9d
	goto L_3d9d
L_3d9d:
	goto L_3dc4
L_3dc4:
	// line 3219
	v60 := applyFallbackRawBucket(v59)
	_ = v60
	goto L_399f
	// line 3237
	// line 3238
	// line 3237
	// line 3238
	// line 3239
	// line 3201
	// line 3237
	// line 3239
	// line 3237
	// line 3238
	// line 3239
	// line 3246
	// line 3161
	// line 3239
	// line 3237
	// line 3238
	// line 3237
	// line 3238
	// line 3239
	// line 3240
	v61 := ExtractExtensionBuckets(v16, v8, arg5)
	_ = v61
	// line 3241
	// line 3242
	// line 3240
	goto L_405d
	// line 3241
	// line 3242
	// line 3240
	// line 3241
	// line 3242
L_405d:
	// line 3240
	// line 3241
	// line 3242
	// line 3243
	v62 := appendQuotaSummaryModels(v16, v8, arg5, 1)
	_ = v62
	// line 3244
	v63 := ResolveCanonicalBuckets(v16, v8, arg5, 1)
	_ = v63
	// line 3246
	// line 3247
	// line 3246
	// line 3247
	return
L_413a:
	// line 3102
	goto L_1e6a
	goto L_1e6a
	// line 2933
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.(*QuotaClient).RetrieveUserQuotaWithToken.deferwrap1
// Source: internal/engines/antigravity/telemetry/client.go:3100 (VA: 0x14061f080, Size: 64 bytes)
func _QuotaClient_RetrieveUserQuotaWithToken_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3100
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/telemetry.ParseQuotaSummaryWithBuckets
// Source: internal/engines/antigravity/telemetry/client.go:3281 (VA: 0x140616e20, Size: 5472 bytes)
func ParseQuotaSummaryWithBuckets(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3281
	// line 3283
	// line 3281
	// line 3282
	// line 111
	v1 := json.Unmarshal(arg0, arg1, arg2, 48, arg5)
	_ = v1
	// line 3283
	if v1 != nil {
		goto L_03e5
	}
	// line 3287
	// line 3288
	// line 3289
	// line 3291
	goto L_018f
	// line 3290
	// line 3289
	goto L_018f
	// line 3290
L_018f:
	// line 3294
	// line 3295
	// line 3296
	// line 3290
	// line 3298
	if 1 == nil {
		goto L_031c
	}
	// line 3299
	return
L_031c:
	// line 3302
	// line 3303
	// line 3304
	// line 3305
	// line 3306
	// line 3307
	// line 3308
	// line 3309
	// line 3312
	v2 := time.Now()
	_ = v2
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 3312
	// line 3314
	goto L_04c6
L_03e5:
	// line 3284
	// line 26
	v3 := fmt.errorf("failed to parse quota summary JSON: %w", 38, 1)
	_ = v3
	if v3 != nil {
		goto L_0461
	}
	// line 31
	// line 65
	// line 3284
L_0461:
	return
L_0494:
	// line 3314
	// line 3366
	// line 3314
L_04c6:
	// line 3315
	// line 3314
	// line 3315
	v4 := strings.ToLower(5)
	_ = v4
	// line 3316
	goto L_0629
L_0585:
	// line 3422
	// line 3316
	// line 1264
L_0629:
	// line 3316
	if 0 <= nil {
		goto L_0494
	}
	// line 3317
	// line 3322
	// line 3316
	// line 3317
	goto L_06b6
L_06b6:
	// line 3322
	v5 := strings.TrimSpace(v4)
	_ = v5
	// line 3319
	// line 3322
	goto L_081c
	// line 3323
	v6 := time.Parse("2006-01-02T15:04:05.999999999Z07:00", 35, v4)
	_ = v6
	// line 3324
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 3324
	goto L_080f
	// line 3325
	v7 := time.Parse("2006-01-02T15:04:05Z07:00", 25, v4)
	_ = v7
	goto L_080f
	// line 3326
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 3326
L_080f:
	// line 3317
	// line 3316
L_081c:
	// line 3333
	// line 3334
	// line 3335
	// line 3338
	// line 3339
	// line 3358
	goto L_08a1
	// line 3317
	// line 3343
	if 0 == nil {
		goto L_0875
	}
	// line 3345
	// line 3343
	goto L_089d
L_0875:
	// line 267
	if v7 != nil {
		goto L_0890
	}
	// line 3343
	if v7 != nil {
		goto L_0890
	}
	// line 3345
	// line 3343
	goto L_089d
L_0890:
L_089d:
	// line 3341
L_08a1:
	// line 3358
	// line 3352
	// line 3353
	// line 3356
	// line 3357
	// line 3358
	// line 3363
	v8 := model.ResolveQuotaPool()
	_ = v8
	// line 3364
	v9 := strings.TrimSpace()
	_ = v9
	v10 := strings.ToLower(v9)
	_ = v10
	// line 3365
	v11 := strings.ToLower()
	_ = v11
	// line 3366
	v12 := classifyBucketCycleWindow(v10, v11, v7)
	_ = v12
	// line 3368
	if v12 == nil {
		goto L_0b56
	}
	// line 3341
	// line 3369
	// line 3370
	// line 3371
	goto L_0b36
	// line 3392
L_0b36:
	// line 3317
	// line 3373
	if 0 == nil {
		goto L_0bf8
	}
	// line 3374
	goto L_0bf8
L_0b56:
	// line 3366
	// line 3376
	// line 3341
	// line 3377
	// line 3378
	// line 3379
	goto L_0bbe
	// line 3392
L_0bbe:
	// line 3317
	// line 3381
	if 0 == nil {
		goto L_0bf8
	}
	// line 3382
	goto L_0bf8
	// line 3392
L_0bf8:
	// line 3386
	goto L_0c25
L_0c25:
	// line 3387
	goto L_0d28
	// line 3366
	// line 3386
	// line 1264
	v13 := strings.Index(v4, "claude", 6, v7)
	_ = v13
	// line 63
	// line 3387
	if v13 < nil {
		goto L_0c91
	}
	goto L_0ce5
L_0c91:
	// line 1264
	v14 := strings.Index(v4, "gpt", 3, v7)
	_ = v14
	// line 63
	// line 3387
	if v14 < nil {
		goto L_0cbe
	}
	goto L_0ce5
L_0cbe:
	// line 1264
	v15 := strings.Index(v4, "3p", 2, v7)
	_ = v15
	// line 63
L_0ce5:
	// line 3392
	// line 3386
	// line 3392
	// line 3387
	// line 3392
	// line 3387
	goto L_0d28
	goto L_0d28
	goto L_0d28
L_0d28:
	// line 3386
	// line 3390
	if 0 != nil {
		goto L_0d35
	}
	// line 3387
	// line 3390
L_0d35:
	// line 3391
	// line 3396
	// line 2215
	goto L_0d81
L_0d81:
	// line 3392
	// line 2215
	goto L_0ddc
	goto L_0db7
L_0db7:
	goto L_0dd9
	// line 3392
	// line 2215
L_0dd9:
	// line 3392
L_0ddc:
	// line 3397
	// line 2219
	goto L_0e05
	// line 3392
L_0e05:
	// line 2219
	goto L_0e6d
	goto L_0e44
	goto L_0e44
L_0e44:
	goto L_0e6d
L_0e6d:
	// line 3394
	// line 3392
	v16 := applySummaryBucketToFamily(v12)
	_ = v16
	// line 3401
	// line 3402
	// line 3403
	if 0 != 0 {
		goto L_112c
	}
	// line 3404
	goto L_112c
	// line 3406
	// line 3407
	// line 3412
	// line 2207
	goto L_1030
	goto L_1004
L_1004:
	goto L_1030
	// line 3408
	// line 2211
	// line 2207
L_1030:
	// line 3413
	// line 2211
	goto L_10a0
	goto L_1072
	goto L_1072
L_1072:
	goto L_10a0
L_10a0:
	// line 3410
	// line 3408
	v17 := applySummaryBucketToFamily(v16)
	_ = v17
	goto L_112c
	// line 3420
	v18 := extractBucketFallbackToken(v10, v16)
	_ = v18
L_112c:
	// line 3422
	goto L_1168
L_1168:
	// line 3316
	// line 3422
	// line 3316
	// line 3422
	goto L_0585
	// line 3314
	// line 3426
	// line 3314
	// line 3426
	// line 3431
	if 0 == nil {
		goto L_1239
	}
	if 0 < nil {
		goto L_1228
	}
	// line 3433
	goto L_124b
L_1228:
	// line 3431
	goto L_124b
L_1239:
L_124b:
	// line 3435
	if 0 == nil {
		goto L_12fa
	}
	if 0 < nil {
		goto L_12ef
	}
	// line 3436
	if 0 > nil {
		goto L_1279
	}
	if 0 <= nil {
		goto L_12a5
	}
L_1279:
	// line 3438
	// line 267
	// line 3438
	// line 3439
	// line 3438
	goto L_1303
	// line 3439
	goto L_1303
L_12a5:
	// line 267
	if 0 != nil {
		goto L_12e4
	}
	// line 3441
	if 0 != nil {
		goto L_12dc
	}
	// line 267
	// line 3441
	// line 3442
	// line 3441
	goto L_12ea
	// line 3442
	goto L_12ea
L_12dc:
	// line 3441
	goto L_12ea
L_12e4:
	// line 3442
L_12ea:
	goto L_1303
L_12ef:
	// line 3435
	goto L_1303
L_12fa:
L_1303:
	// line 3446
	// line 3472
	goto L_14bd
	// line 3448
	// line 3431
	// line 3449
	if 0 == nil {
		goto L_136c
	}
	if 0 <= nil {
		goto L_1367
	}
	// line 3435
	// line 3449
	if 0 == nil {
		goto L_1363
	}
	if 0 <= nil {
		goto L_135e
	}
	// line 3472
	goto L_14bd
L_135e:
	// line 3435
	// line 3449
	goto L_136f
L_1363:
	// line 3431
	// line 3449
	goto L_1399
L_1367:
	// line 3435
	// line 3449
	goto L_136f
L_136c:
	// line 3435
L_136f:
	// line 3451
	if 0 == nil {
		goto L_1397
	}
	if 0 <= nil {
		goto L_1393
	}
	// line 3472
	goto L_14bd
L_1393:
	// line 3431
	// line 3451
	goto L_1399
L_1397:
	// line 3431
L_1399:
	// line 3453
	if 0 == nil {
		goto L_13bb
	}
	if 0 <= nil {
		goto L_13bb
	}
	// line 3472
	goto L_14bd
L_13bb:
	goto L_14bd
	// line 3458
	if 0 < nil {
		goto L_1465
	}
	// line 3435
	// line 3459
	if 0 == nil {
		goto L_1422
	}
	if 0 < nil {
		goto L_141c
	}
	// line 3431
	// line 3459
	if "Low" == nil {
		goto L_140b
	}
	if "Low" > nil {
		goto L_140b
	}
	// line 3431
	// line 3459
	goto L_1424
L_140b:
	// line 3472
	goto L_14bd
L_141c:
	// line 3431
	// line 3459
	goto L_1424
L_1422:
	// line 3431
L_1424:
	// line 3461
	if "Low" == nil {
		goto L_1457
	}
	if "Low" < nil {
		goto L_1457
	}
	// line 3435
	// line 3461
	if 0 == nil {
		goto L_1449
	}
	if 0 <= nil {
		goto L_1457
	}
L_1449:
	// line 3472
	goto L_14bd
L_1457:
	goto L_14bd
L_1465:
	// line 3431
	// line 3466
	if "Low" == nil {
		goto L_1487
	}
	if "Low" < nil {
		goto L_14a3
	}
	// line 3435
	// line 3466
	goto L_1492
L_1487:
	// line 3435
L_1492:
	// line 3466
	if 0 == nil {
		goto L_14b1
	}
	if 0 >= nil {
		goto L_14b1
	}
L_14a3:
	// line 3472
	goto L_14bd
L_14b1:
L_14bd:
	return
	// line 3427
	return
	// line 3281
	goto L_0000
	return
}
