// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/telemetry/types.go).
package telemetry

type RefreshSource string

type QuotaClient interface {
	FetchQuota() // sig: (context.Context, string) (*CodexQuotaData, error)
}

type RefreshTimer interface {
	Stop() // sig: () bool
}

type RefreshExecutor interface {
	Run() // sig: (context.Context, RefreshRequest, func(RefreshProgress)) RefreshResult
}

type RefreshClock interface {
	AfterFunc() // sig: (time.Duration, func()) RefreshTimer
	Now()       // sig: () time.Time
}

type AccountQuotaClient interface {
	ConsumeResetCredit() // sig: (context.Context, string, *ResetCreditsData, string, string) (ResetConsumeResult, error)
	FetchQuota()         // sig: (context.Context, string) (*CodexQuotaData, error)
	FetchResetCredits()  // sig: (context.Context, string) (*ResetCreditsData, error)
}

// task size=24 bytes
type task struct {
	email string // +0x0
	index int    // +0x10
}

// resetAccountState size=32 bytes
type resetAccountState struct {
	mu       sync.Mutex // +0x0
	cooldown time.Time  // +0x8
}

// ResetConsumeResult size=32 bytes
type ResetConsumeResult struct {
	Code         string `json:"code"`          // +0x0
	WindowsReset *int   `json:"windows_reset"` // +0x10
	Uncertain    bool   `json:"-"`             // +0x18
}

// RefreshRequest size=40 bytes
type RefreshRequest struct {
	ID     uint64        // +0x0
	Source RefreshSource // +0x8
	Email  string        // +0x18
}

// UsageWindow size=32 bytes
type UsageWindow struct {
	UsedPercent        *float64 `json:"used_percent"`         // +0x0
	LimitWindowSeconds int64    `json:"limit_window_seconds"` // +0x8
	ResetAfterSeconds  *int64   `json:"reset_after_seconds"`  // +0x10
	ResetAt            *int64   `json:"reset_at"`             // +0x18
}

// UsageRateLimit size=24 bytes
type UsageRateLimit struct {
	Allowed         bool         `json:"allowed"`          // +0x0
	LimitReached    bool         `json:"limit_reached"`    // +0x1
	PrimaryWindow   *UsageWindow `json:"primary_window"`   // +0x8
	SecondaryWindow *UsageWindow `json:"secondary_window"` // +0x10
}

// AccountResult size=56 bytes
type AccountResult struct {
	Email   string          // +0x0
	Outcome string          // +0x10
	Reason  string          // +0x20
	Data    *CodexQuotaData // +0x30
}

// quotaSnapshot size=48 bytes
type quotaSnapshot struct {
	Version int                        `json:"schema_version"` // +0x0
	SavedAt time.Time                  `json:"saved_at"`       // +0x8
	Count   int                        `json:"account_count"`  // +0x20
	Matrix  map[string]*CodexQuotaData `json:"matrix"`         // +0x28
}

// quotaRunState size=56 bytes
type quotaRunState struct {
	mu           sync.Mutex // +0x0
	lastHTTPDone time.Time  // +0x8
	cursor       string     // +0x20
	rateLimited  int        // +0x30
}

// RefreshReceipt size=56 bytes
type RefreshReceipt struct {
	ID       uint64    // +0x0
	Accepted bool      // +0x8
	Reason   string    // +0x10
	RetryAt  time.Time // +0x20
}

// RefreshProgress size=112 bytes
type RefreshProgress struct {
	Request   RefreshRequest // +0x0
	Processed int            // +0x28
	Total     int            // +0x30
	Account   AccountResult  // +0x38
}

// CodexUsageResponse size=72 bytes
type CodexUsageResponse struct {
	DataAsOf  string          `json:"data_as_of"` // +0x0
	Email     string          `json:"email"`      // +0x10
	AccountID string          `json:"account_id"` // +0x20
	PlanType  string          `json:"plan_type"`  // +0x30
	RateLimit *UsageRateLimit `json:"rate_limit"` // +0x40
}

// CoordinatorOptions size=48 bytes
type CoordinatorOptions struct {
	Interval   time.Duration         // +0x0
	Clock      RefreshClock          // +0x8
	OnStart    func(RefreshRequest)  // +0x18
	OnProgress func(RefreshProgress) // +0x20
	OnComplete func(RefreshResult)   // +0x28
}

// ResetPreparation size=120 bytes
type ResetPreparation struct {
	Email   string            // +0x0
	Credits *ResetCreditsData // +0x10
	Credit  ResetCredit       // +0x18
	Epoch   uint64            // +0x68
	claimed atomic.Bool       // +0x70
}

// ResetCredit size=80 bytes
type ResetCredit struct {
	ID        string  `json:"id"`                   // +0x0
	ResetType string  `json:"reset_type"`           // +0x10
	Status    string  `json:"status"`               // +0x20
	Title     string  `json:"title"`                // +0x30
	ExpiresAt *string `json:"expires_at"`           // +0x40
	Supported *bool   `json:"is_supported_by_plan"` // +0x48
}

// ResetOutcome size=48 bytes
type ResetOutcome struct {
	Code           string          // +0x0
	Uncertain      bool            // +0x10
	QuotaUpdated   bool            // +0x11
	CreditsUpdated bool            // +0x12
	Err            error           // +0x18
	Data           *CodexQuotaData // +0x28
}

// resetRecord size=120 bytes
type resetRecord struct {
	Email      string    `json:"email"`      // +0x0
	AccountID  string    `json:"account_id"` // +0x10
	Generation string    `json:"generation"` // +0x20
	CreditID   string    `json:"credit_id"`  // +0x30
	RequestID  string    `json:"request_id"` // +0x40
	CreatedAt  time.Time `json:"created_at"` // +0x50
	State      string    `json:"state"`      // +0x68
}

// CodexQuotaData size=296 bytes
type CodexQuotaData struct {
	ResetCredits *ResetCreditsData `json:"reset_credits,omitempty"` // +0x0
	Epoch        uint64            `json:"-"`                       // +0x8
	Source       string            `json:"source"`                  // +0x10
	AccountID    string            `json:"account_id,omitempty"`    // +0x20
	Generation   string            `json:"generation,omitempty"`    // +0x30
	RequestedAt  time.Time         `json:"requested_at"`            // +0x40
	SourceAsOf   time.Time         `json:"source_as_of,omitempty"`  // +0x58
	ServerDate   time.Time         `json:"server_date,omitempty"`   // +0x70
	ErrorCode    string            `json:"error_code,omitempty"`    // +0x88
	Email        string            `json:"email"`                   // +0x98
	PlanType     string            `json:"plan_type"`               // +0xa8
	Fraction5h   float64           `json:"fraction_5h"`             // +0xb8
	Reset5h      time.Time         `json:"reset_5h"`                // +0xc0
	FractionWeek float64           `json:"fraction_week"`           // +0xd8
	ResetWeek    time.Time         `json:"reset_week"`              // +0xe0
	IsWeeklyOnly bool              `json:"is_weekly_only"`          // +0xf8
	HasData      bool              `json:"has_data"`                // +0xf9
	IsError      bool              `json:"is_error"`                // +0xfa
	ErrorMessage string            `json:"error_message"`           // +0x100
	FetchedAt    time.Time         `json:"fetched_at"`              // +0x110
}

// Symbol: as-auto-switcher/internal/engines/codex/telemetry.(*CodexQuotaData).Clone
// Source: internal/engines/codex/telemetry/types.go:57 (VA: 0x1409fe680, Size: 288 bytes)
// Recovered signature: func() *CodexQuotaData
func (r *CodexQuotaData) Clone(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 57
	// line 58
	if r == nil {
		goto L_00e6
	}
	// line 61
	v1 := new(struct{})
	_ = v1
	// line 62
	v2 := r.ResetCredits.Clone(r, arg3, 4, arg5)
	_ = v2
	goto L_00da
L_00da:
	// line 63
	return
L_00e6:
	// line 59
	return
	// line 57
	goto L_0000
	return
}
