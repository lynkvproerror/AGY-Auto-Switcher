// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/antigravity/manager/account_manager.go).
package manager

import (
	"as-auto-switcher/internal/engines/antigravity/clireloader"
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/continuation"
	"as-auto-switcher/internal/engines/antigravity/model"
	"as-auto-switcher/internal/engines/antigravity/reloader"
	"as-auto-switcher/internal/engines/antigravity/scanner"
	"as-auto-switcher/internal/engines/antigravity/store"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	"as-auto-switcher/internal/engines/antigravity/wincred"
	"as-auto-switcher/internal/platform/paths"
	"as-auto-switcher/internal/platform/proc"
	"context"
	"crypto/sha256"
	"encoding/base64"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// SwitchOptions size=40 bytes
type SwitchOptions struct {
	ForceLogout                bool     // +0x0
	InterruptedConversationIDs []string // +0x8
	IsFreeAccount              bool     // +0x20
}

// CandidateAccountItem size=24 bytes
type CandidateAccountItem struct {
	Email      string // +0x0
	HasToken   bool   // +0x10
	Added      bool   // +0x11
	FileExists bool   // +0x12
}

// sessionGuard size=56 bytes
type sessionGuard struct {
	once       sync.Once          // +0x0
	gate       chan struct{}      // +0x10
	revision   atomic.Uint64      // +0x18
	pending    atomic.Int32       // +0x20
	cancelMu   sync.Mutex         // +0x24
	readCancel context.CancelFunc // +0x30
}

// SwitchResult size=104 bytes
type SwitchResult struct {
	Success             bool                              `json:"success"`                        // +0x0
	Message             string                            `json:"message"`                        // +0x8
	TargetEmail         string                            `json:"target_email"`                   // +0x18
	PreviousEmail       string                            `json:"previous_email"`                 // +0x28
	Duration            time.Duration                     `json:"duration"`                       // +0x38
	ActiveThreads       []continuation.ActiveThread       `json:"active_threads,omitempty"`       // +0x40
	HotSwapped          bool                              `json:"hot_swapped"`                    // +0x58
	CredentialSwitched  bool                              `json:"credential_switched,omitempty"`  // +0x59
	ContinuationSummary *continuation.ContinuationSummary `json:"continuation_summary,omitempty"` // +0x60
}

// AccountDisplayItem size=136 bytes
type AccountDisplayItem struct {
	Email        string             `json:"email"`                 // +0x0
	Name         string             `json:"name,omitempty"`        // +0x10
	AvatarURL    string             `json:"avatar_url,omitempty"`  // +0x20
	ProfileDir   string             `json:"profile_dir,omitempty"` // +0x30
	State        model.AccountState `json:"state"`                 // +0x40
	Status       string             `json:"status"`                // +0x50
	IsActive     bool               `json:"is_active"`             // +0x60
	HasToken     bool               `json:"has_token"`             // +0x61
	DisplayBadge string             `json:"display_badge"`         // +0x68
	Tier         string             `json:"tier,omitempty"`        // +0x78
}

// AccountOverview size=160 bytes
type AccountOverview struct {
	Versioned             bool                  `json:"-"`                               // +0x0
	Revision              uint64                `json:"revision"`                        // +0x8
	IdentitySource        string                `json:"identity_source"`                 // +0x10
	WarningCodes          []string              `json:"warning_codes,omitempty"`         // +0x20
	ActiveEmail           string                `json:"active_email"`                    // +0x38
	NewlyCapturedEmails   []string              `json:"newly_captured_emails,omitempty"` // +0x48
	Accounts              []AccountDisplayItem  `json:"accounts"`                        // +0x60
	LanguageServerRunning bool                  `json:"language_server_running"`         // +0x78
	CLIRunning            bool                  `json:"cli_running,omitempty"`           // +0x79
	ServerInfo            *connector.ServerInfo `json:"server_info,omitempty"`           // +0x80
	Warnings              []string              `json:"warnings,omitempty"`              // +0x88
}

// AccountManager size=280 bytes
type AccountManager struct {
	session                  sessionGuard                                     // +0x0
	storedSnapshot           map[string]AccountDisplayItem                    // +0x38
	discoveredSnapshot       map[string]bool                                  // +0x40
	mu                       sync.RWMutex                                     // +0x48
	store                    *store.AccountStore                              // +0x60
	discoveredStore          *store.DiscoveredStore                           // +0x68
	reloader                 *reloader.SessionReloader                        // +0x70
	cliReloader              *clireloader.Reloader                            // +0x78
	continuation             *continuation.Service                            // +0x80
	cliContinuation          *continuation.Service                            // +0x88
	chromeDir                string                                           // +0x90
	clientFinder             func(context.Context) (*connector.Client, error) // +0xa0
	desktopRunningFn         func(context.Context) bool                       // +0xa8
	userInfoFetcher          func(context.Context, string) (string, error)    // +0xb0
	wincredReader            func() (*model.TokenData, error)                 // +0xb8
	wincredCandidatesReader  func() ([]wincred.TokenCandidate, error)         // +0xc0
	wincredWriter            func(*model.TokenData) error                     // +0xc8
	oauthRefresher           connector.OAuthRefresher                         // +0xd0
	hasCustomReloader        bool                                             // +0xe0
	hasCustomWincredHandlers bool                                             // +0xe1
	hasCustomOAuthHooks      bool                                             // +0xe2
	resolvedTokenEmails      map[string]string                                // +0xe8
	resolvedTokenOrder       []string                                         // +0xf0
	trackedAccounts          map[string]bool                                  // +0x108
	deletedOfflineEmails     map[string]bool                                  // +0x110
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.ensureCLIContinuationDefaults
// Source: internal/engines/antigravity/manager/account_manager.go:120 (VA: 0x1406209e0, Size: 640 bytes)
func ensureCLIContinuationDefaults(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 120
	// line 121
	if arg0 != nil {
		goto L_003f
	}
	// line 122
	// line 23
	v1 := new(struct{})
	_ = v1
	// line 24
L_003f:
	// line 124
	v2 := paths.AntigravityCLIDataDir(v1, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 125
	v3 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v3
	// line 126
	// line 131
	v4 := filepath.join(v3, 2, arg3, arg4, arg5)
	_ = v4
	// line 126
	goto L_00ed
	// line 128
L_00ed:
	v5 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v5
	// line 129
	// line 131
	v6 := filepath.join(v5, 2, arg3, arg4, arg5)
	_ = v6
	// line 129
	goto L_0177
	// line 131
L_0177:
	v7 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v7
	if arg1 == nil {
		goto L_0242
	}
	// line 84
	// line 132
	goto L_01c0
	// line 87
	// line 471
	v8 := filepath.Dir(arg3, arg5)
	_ = v8
	// line 132
L_01c0:
	// line 131
	v9 := filepath.join(v8, 4, arg3, arg5)
	_ = v9
	// line 132
	goto L_0247
L_0242:
	// line 134
L_0247:
	return
	// line 120
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager
// Source: internal/engines/antigravity/manager/account_manager.go:138 (VA: 0x140620c60, Size: 1856 bytes)
func NewAccountManager(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 138
	// line 139
	if arg0 != nil {
		goto L_00da
	}
	// line 141
	v1 := store.NewAccountStore(arg2, arg3, arg4, arg5)
	_ = v1
	// line 142
	// line 143
	// line 26
	v2 := fmt.errorf("failed initializing account store: %w", 37, arg2, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_00c1
	}
	// line 31
	// line 65
	// line 143
L_00c1:
	return
	// line 146
L_00da:
	// line 147
	if arg1 != nil {
		goto L_013b
	}
	// line 148
	// line 52
	// line 53
	// line 54
	// line 55
	// line 56
	// line 57
	// line 152
	// line 93
L_013b:
	// line 152
	// line 93
	// line 131
	v3 := filepath.join(2, "di", arg5)
	_ = v3
	// line 152
	v4 := store.NewDiscoveredStore(v3, 2, "di", arg5)
	_ = v4
	// line 153
	if v4 != nil {
		goto L_0234
	}
	// line 154
	// line 26
	v5 := fmt.errorf("failed resolving discovered store: %w", 37, 2, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_0223
	}
	// line 31
	// line 65
	// line 154
L_0223:
	return
L_0234:
	// line 152
	// line 156
	// line 23
	v6 := new(struct{})
	_ = v6
	// line 24
	// line 84
	// line 157
	goto L_027d
	// line 87
	// line 471
	v7 := filepath.Dir(1, arg5)
	_ = v7
	// line 157
L_027d:
	// line 131
	v8 := filepath.join(v7, 3, 1, arg5)
	_ = v8
	// line 157
	// line 158
	v9 := ensureCLIContinuationDefaults(1, v7, arg5)
	_ = v9
	// line 771
	// line 173
	goto L_03d8
	v10 := os.Getenv("ANTIGRAVITY_SESSION_LIVE_QA", 27, "0", 1, v7, arg5)
	_ = v10
	// line 187
	goto L_03d8
	// line 173
	goto L_03d8
L_03d8:
	// line 183
	// line 121
	v11 := paths.AntigravityCLIDataDir(v10, "0", 1, arg5)
	_ = v11
	// line 120
	// line 121
	goto L_0448
L_0448:
	// line 120
	// line 121
	// line 122
	// line 190
	v12 := scanner.GetDefaultChromeUserDataDir(72, v11, 1, arg5)
	_ = v12
	// line 72
	// line 73
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	goto L_0506
L_0506:
	// line 76
	// line 80
	// line 198
	// line 199
	// line 200
	// line 183
	v13 := new(struct{})
	_ = v13
	// line 184
	// line 146
	// line 192
	// line 184
	// line 193
	// line 185
	// line 186
	// line 187
	// line 188
	// line 189
	// line 190
	// line 191
	// line 200
	// line 184
	goto L_0663
	// line 185
	// line 186
	// line 187
	// line 188
	// line 189
	// line 190
	// line 191
	// line 184
	// line 192
	// line 183
	// line 193
	// line 183
	// line 194
	// line 195
	// line 196
	// line 198
	// line 199
	// line 200
	// line 146
L_0663:
	// line 184
	// line 185
	// line 186
	// line 187
	// line 188
	// line 189
	// line 190
	// line 191
	// line 192
	// line 193
	// line 194
	// line 195
	// line 196
	// line 197
	// line 198
	// line 199
	// line 200
	// line 203
	return
	// line 138
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager.func1
// Source: internal/engines/antigravity/manager/account_manager.go:163 (VA: 0x140632660, Size: 320 bytes)
func _NewAccountManager_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 163
	// line 164
	v1 := connector.DiscoverLanguageServerContext(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 165
	// line 164
	// line 36
	v2 := new(struct{})
	_ = v2
	// line 37
	// line 38
	// line 39
	// line 41
	// line 42
	goto L_00a4
L_00a4:
	// line 41
	// line 42
	// line 43
	// line 45
	// line 46
	// line 47
	// line 46
	goto L_00f8
	// line 47
L_00f8:
	// line 46
	// line 47
	// line 168
	return
	// line 166
	return
	// line 163
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager.func2
// Source: internal/engines/antigravity/manager/account_manager.go:170 (VA: 0x1406327a0, Size: 128 bytes)
func _NewAccountManager_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 170
	// line 217
	v1 := connector.fetchGoogleUserInfoEmailFromURL(arg0, arg1, arg3, 45, arg2)
	_ = v1
	// line 171
	return
	// line 170
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager.func3
// Source: internal/engines/antigravity/manager/account_manager.go:174 (VA: 0x140632820, Size: 32 bytes)
func _NewAccountManager_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 174
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager.func4
// Source: internal/engines/antigravity/manager/account_manager.go:175 (VA: 0x140632840, Size: 32 bytes)
func _NewAccountManager_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 175
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager.func5
// Source: internal/engines/antigravity/manager/account_manager.go:176 (VA: 0x140632860, Size: 32 bytes)
func _NewAccountManager_func5(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 176
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.NewAccountManager.func6
// Source: internal/engines/antigravity/manager/account_manager.go:178 (VA: 0x140632880, Size: 32 bytes)
func _NewAccountManager_func6(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 178
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetClientFinder
// Source: internal/engines/antigravity/manager/account_manager.go:207 (VA: 0x1406213a0, Size: 224 bytes)
// Recovered signature: func(func(context.Context) (*connector.Client, error))
func (r *AccountManager) SetClientFinder(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 207
	// line 211
	// line 207
	// line 208
	// line 209
	// line 208
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 209
	// line 210
	goto L_008b
L_008b:
	r.clientFinder = arg1
	// line 211
	return
	return
	// line 207
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetClientFinder.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:209 (VA: 0x1406316a0, Size: 64 bytes)
func _AccountManager_SetClientFinder_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 209
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetWincredHandlers
// Source: internal/engines/antigravity/manager/account_manager.go:214 (VA: 0x140621480, Size: 288 bytes)
// Recovered signature: func(func() (*model.TokenData, error), func(*model.TokenData) error)
func (r *AccountManager) SetWincredHandlers(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 214
	// line 221
	// line 214
	// line 215
	// line 216
	// line 215
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 216
	// line 217
	// line 218
	// line 217
	goto L_00b3
	// line 218
	// line 219
	// line 217
	// line 218
	// line 219
L_00b3:
	// line 217
	r.wincredReader = arg1
	// line 218
	r.wincredWriter = arg2
	// line 219
	r.wincredCandidatesReader = 0
	// line 220
	r.hasCustomWincredHandlers = 1
	// line 221
	return
	return
	// line 214
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetWincredHandlers.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:216 (VA: 0x1406316e0, Size: 64 bytes)
func _AccountManager_SetWincredHandlers_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 216
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetWincredCandidatesReader
// Source: internal/engines/antigravity/manager/account_manager.go:224 (VA: 0x1406215a0, Size: 224 bytes)
// Recovered signature: func(func() ([]wincred.TokenCandidate, error))
func (r *AccountManager) SetWincredCandidatesReader(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 224
	// line 229
	// line 224
	// line 225
	// line 226
	// line 225
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 226
	// line 227
	goto L_008b
L_008b:
	r.wincredCandidatesReader = arg1
	// line 228
	r.hasCustomWincredHandlers = 1
	// line 229
	return
	return
	// line 224
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetWincredCandidatesReader.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:226 (VA: 0x140631720, Size: 64 bytes)
func _AccountManager_SetWincredCandidatesReader_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 226
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetOAuthRefresher
// Source: internal/engines/antigravity/manager/account_manager.go:232 (VA: 0x140621680, Size: 256 bytes)
// Recovered signature: func(connector.OAuthRefresher)
func (r *AccountManager) SetOAuthRefresher(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 232
	// line 237
	// line 232
	// line 233
	// line 234
	// line 233
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 234
	// line 235
	r.oauthRefresher = arg1
	goto L_0096
L_0096:
	// line 236
	// line 237
	return
	return
	// line 232
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetOAuthRefresher.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:234 (VA: 0x140631760, Size: 64 bytes)
func _AccountManager_SetOAuthRefresher_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 234
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetUserInfoFetcher
// Source: internal/engines/antigravity/manager/account_manager.go:240 (VA: 0x140621780, Size: 256 bytes)
// Recovered signature: func(func(context.Context, string) (string, error))
func (r *AccountManager) SetUserInfoFetcher(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 240
	// line 244
	// line 240
	// line 241
	// line 242
	// line 241
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 242
	// line 243
	goto L_0091
L_0091:
	r.userInfoFetcher = arg1
	// line 244
	if arg1 == nil {
		goto L_00a4
	}
	// line 245
	r.hasCustomOAuthHooks = 1
L_00a4:
	// line 247
	return
	return
	// line 240
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetUserInfoFetcher.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:242 (VA: 0x1406317a0, Size: 64 bytes)
func _AccountManager_SetUserInfoFetcher_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 242
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetDesktopRunningDetector
// Source: internal/engines/antigravity/manager/account_manager.go:250 (VA: 0x140621880, Size: 224 bytes)
// Recovered signature: func(func(context.Context) bool)
func (r *AccountManager) SetDesktopRunningDetector(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 250
	// line 254
	// line 250
	// line 251
	// line 252
	// line 251
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 252
	// line 253
	goto L_008b
L_008b:
	r.desktopRunningFn = arg1
	// line 254
	return
	return
	// line 250
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetDesktopRunningDetector.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:252 (VA: 0x1406317e0, Size: 64 bytes)
func _AccountManager_SetDesktopRunningDetector_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 252
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetCLIReloader
// Source: internal/engines/antigravity/manager/account_manager.go:257 (VA: 0x140621960, Size: 224 bytes)
// Recovered signature: func(*clireloader.Reloader)
func (r *AccountManager) SetCLIReloader(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 257
	// line 261
	// line 257
	// line 258
	// line 259
	// line 258
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 259
	// line 260
	goto L_0088
L_0088:
	r.cliReloader = arg1
	// line 261
	return
	return
	// line 257
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetCLIReloader.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:259 (VA: 0x140631820, Size: 64 bytes)
func _AccountManager_SetCLIReloader_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 259
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetCLIContinuationService
// Source: internal/engines/antigravity/manager/account_manager.go:265 (VA: 0x140621a40, Size: 256 bytes)
// Recovered signature: func(*continuation.Service)
func (r *AccountManager) SetCLIContinuationService(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 265
	// line 268
	// line 265
	// line 266
	// line 267
	// line 266
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 267
	// line 268
	if arg1 == nil {
		goto L_0075
	}
	// line 269
	v2 := ensureCLIContinuationDefaults(arg1, r.store, r, arg3, arg4, arg5)
	_ = v2
L_0075:
	// line 271
	goto L_009d
L_009d:
	r.cliContinuation = v2
	// line 272
	return
	return
	// line 265
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetCLIContinuationService.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:267 (VA: 0x140631860, Size: 64 bytes)
func _AccountManager_SetCLIContinuationService_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 267
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).CLIContinuationService
// Source: internal/engines/antigravity/manager/account_manager.go:275 (VA: 0x140621b40, Size: 192 bytes)
// Recovered signature: func() *continuation.Service
func (r *AccountManager) CLIContinuationService(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 275
	// line 276
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 277
L_004e:
	// line 278
	return
	return
	// line 275
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).CLIContinuationService.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:277 (VA: 0x1406318a0, Size: 64 bytes)
func _AccountManager_CLIContinuationService_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 277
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
	// line 277
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).HasRunningCLI
// Source: internal/engines/antigravity/manager/account_manager.go:282 (VA: 0x140621c00, Size: 256 bytes)
// Recovered signature: func() bool
func (r *AccountManager) HasRunningCLI(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 282
	// line 283
	if r == nil {
		goto L_00d3
	}
	// line 286
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0043
	}
	// line 283
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 287
L_0043:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_006a
	}
	// line 288
	// line 122
	v2 := r.rUnlockSlow(-1, r.cliReloader, arg3, arg4, arg5)
	_ = v2
	// line 289
L_006a:
	if r.cliReloader == nil {
		goto L_00cb
	}
	// line 771
	// line 292
	v3 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, r.cliReloader, arg3, arg4, arg5)
	_ = v3
	// line 243
	// line 292
	// line 293
	return
	// line 295
	// line 292
	goto L_00c0
	// line 295
L_00c0:
	v4 := r.cliReloader.HasRunningCLI(arg3, arg4, arg5)
	_ = v4
	return
L_00cb:
	// line 290
	return
L_00d3:
	// line 284
	return
	// line 282
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).ActiveCLIModelHint
// Source: internal/engines/antigravity/manager/account_manager.go:299 (VA: 0x140621d00, Size: 256 bytes)
// Recovered signature: func() string
func (r *AccountManager) ActiveCLIModelHint(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 299
	// line 300
	if r == nil {
		goto L_00d7
	}
	// line 303
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0043
	}
	// line 300
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 304
L_0043:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_006a
	}
	// line 305
	// line 122
	v2 := r.rUnlockSlow(-1, r.cliReloader, arg3, arg4, arg5)
	_ = v2
	// line 306
L_006a:
	if r.cliReloader == nil {
		goto L_00cd
	}
	// line 771
	// line 309
	v3 := os.Getenv("ANTIGRAVITY_CLI_LIVE_QA", 23, r.cliReloader, arg3, arg4, arg5)
	_ = v3
	// line 243
	// line 309
	// line 310
	return
	// line 312
	// line 309
	goto L_00c2
	// line 312
L_00c2:
	v4 := r.cliReloader.ActiveModelHint(arg3, arg4, arg5)
	_ = v4
	return
L_00cd:
	// line 307
	return
L_00d7:
	// line 301
	return
	// line 299
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetChromeDir
// Source: internal/engines/antigravity/manager/account_manager.go:316 (VA: 0x140621e00, Size: 256 bytes)
// Recovered signature: func(string)
func (r *AccountManager) SetChromeDir(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 316
	// line 320
	// line 316
	// line 317
	// line 318
	// line 317
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 318
	// line 319
	goto L_0096
L_0096:
	r.chromeDir = arg1
	// line 320
	return
	return
	// line 316
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetChromeDir.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:318 (VA: 0x1406318e0, Size: 64 bytes)
func _AccountManager_SetChromeDir_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 318
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetReloader
// Source: internal/engines/antigravity/manager/account_manager.go:322 (VA: 0x140621f00, Size: 224 bytes)
// Recovered signature: func(*reloader.SessionReloader)
func (r *AccountManager) SetReloader(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 322
	// line 327
	// line 322
	// line 323
	// line 324
	// line 323
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 324
	// line 325
	goto L_0088
L_0088:
	r.reloader = arg1
	// line 326
	// line 327
	return
	return
	// line 322
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetReloader.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:324 (VA: 0x140631920, Size: 64 bytes)
func _AccountManager_SetReloader_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 324
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetContinuationService
// Source: internal/engines/antigravity/manager/account_manager.go:332 (VA: 0x140621fe0, Size: 448 bytes)
// Recovered signature: func(*continuation.Service)
func (r *AccountManager) SetContinuationService(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 332
	// line 335
	// line 332
	// line 333
	// line 334
	// line 333
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 334
	// line 335
	if arg1 != nil {
		goto L_0074
	}
	goto L_0095
L_0074:
	v2 := strings.TrimSpace(arg1, arg3, arg4, arg5)
	_ = v2
	// line 338
L_0095:
	// line 335
	if arg1 == nil {
		goto L_014f
	}
	if r.store == nil {
		goto L_0157
	}
	// line 84
	// line 336
	goto L_00d4
	// line 87
	// line 471
	v3 := filepath.Dir(arg1, r, arg5)
	_ = v3
	// line 336
L_00d4:
	// line 131
	v4 := filepath.join(v3, 3, r, arg5)
	_ = v4
	// line 336
	// line 338
	// line 336
	goto L_0157
L_014f:
	// line 338
L_0157:
	r.continuation = arg1
	// line 339
	return
	return
	// line 332
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetContinuationService.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:334 (VA: 0x140631960, Size: 64 bytes)
func _AccountManager_SetContinuationService_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 334
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).ContinuationService
// Source: internal/engines/antigravity/manager/account_manager.go:342 (VA: 0x1406221a0, Size: 192 bytes)
// Recovered signature: func() *continuation.Service
func (r *AccountManager) ContinuationService(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 342
	// line 343
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 344
L_004e:
	// line 345
	return
	return
	// line 342
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).ContinuationService.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:344 (VA: 0x1406319a0, Size: 64 bytes)
func _AccountManager_ContinuationService_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 344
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
	// line 344
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).Store
// Source: internal/engines/antigravity/manager/account_manager.go:349 (VA: 0x140622260, Size: 192 bytes)
// Recovered signature: func() *store.AccountStore
func (r *AccountManager) Store(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 349
	// line 350
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 351
L_004e:
	// line 352
	return
	return
	// line 349
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).Store.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:351 (VA: 0x1406319e0, Size: 64 bytes)
func _AccountManager_Store_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 351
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
	// line 351
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).AccountStore
// Source: internal/engines/antigravity/manager/account_manager.go:356 (VA: 0x140622320, Size: 64 bytes)
// Recovered signature: func() *store.AccountStore
func (r *AccountManager) AccountStore(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 356
	// line 357
	v1 := r.Store(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	return
	// line 356
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).DiscoveredStore
// Source: internal/engines/antigravity/manager/account_manager.go:361 (VA: 0x140622360, Size: 192 bytes)
// Recovered signature: func() *store.DiscoveredStore
func (r *AccountManager) DiscoveredStore(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 361
	// line 362
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 363
L_004e:
	// line 364
	return
	return
	// line 361
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).DiscoveredStore.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:363 (VA: 0x140631a20, Size: 64 bytes)
func _AccountManager_DiscoveredStore_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 363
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
	// line 363
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetDiscoveredStore
// Source: internal/engines/antigravity/manager/account_manager.go:368 (VA: 0x140622420, Size: 224 bytes)
// Recovered signature: func(*store.DiscoveredStore)
func (r *AccountManager) SetDiscoveredStore(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 368
	// line 372
	// line 368
	// line 369
	// line 370
	// line 369
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 370
	// line 371
	goto L_0088
L_0088:
	r.discoveredStore = arg1
	// line 372
	return
	return
	// line 368
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetDiscoveredStore.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:370 (VA: 0x140631a60, Size: 64 bytes)
func _AccountManager_SetDiscoveredStore_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 370
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SetAccountStatus
// Source: internal/engines/antigravity/manager/account_manager.go:375 (VA: 0x140622500, Size: 480 bytes)
// Recovered signature: func(string, string) error
func (r *AccountManager) SetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 375
	// line 377
	// line 375
	// line 376
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 377
	// line 380
	// line 381
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0090
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v2
	// line 382
L_0090:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00b7
	}
	// line 382
	// line 383
	// line 122
	v3 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v3
	// line 384
L_00b7:
	if r.store == nil {
		goto L_0105
	}
	// line 387
	v4 := r.store.SetAccountStatus(arg1, arg2, arg3, arg4, arg5)
	_ = v4
	return
L_0105:
	// line 65
	// line 385
	return
	// line 378
	return
	return
	// line 375
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).GetAccountStatus
// Source: internal/engines/antigravity/manager/account_manager.go:391 (VA: 0x1406226e0, Size: 256 bytes)
// Recovered signature: func(string) string
func (r *AccountManager) GetAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 391
	// line 72
	// line 392
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 393
	// line 398
L_004d:
	// line 393
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0083
	}
	// line 393
	// line 394
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg3, arg5)
	_ = v2
	// line 398
	// line 395
	// line 398
L_0083:
	// line 395
	if r.store == nil {
		goto L_00b2
	}
	// line 398
	v3 := r.store.GetAccountStatus(arg1, arg2, arg3, -1, arg5)
	_ = v3
	// line 399
	if arg2 != nil {
		goto L_009a
	}
L_009a:
	// line 400
	return
	// line 402
	return
L_00b2:
	// line 396
	return
	// line 391
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).RemoveAccount
// Source: internal/engines/antigravity/manager/account_manager.go:409 (VA: 0x1406227e0, Size: 1472 bytes)
// Recovered signature: func(context.Context, string) error
func (r *AccountManager) RemoveAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 409
	// line 411
	// line 409
	// line 410
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 411
	// line 414
	// line 415
	v2 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 416
	// line 415
	// line 421
	v4 := r.resolveActiveIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v4
	// line 422
	goto L_0110
	v5 := strings.EqualFold(v3, arg4, arg5)
	_ = v5
	// line 460
L_0110:
	// line 422
	if v5 != nil {
		goto L_0330
	}
	// line 426
	v6 := r.Lock(v3, arg4, arg5)
	_ = v6
	// line 427
	// line 428
	v7 := r.Unlock(r.discoveredStore, arg4, arg5)
	_ = v7
	// line 431
	v8 := r.resolveActiveIdentity(arg1, arg2, arg4, arg5)
	_ = v8
	// line 432
	goto L_01b0
	v9 := strings.EqualFold(v3, arg4, arg5)
	_ = v9
	// line 460
L_01b0:
	// line 432
	if v9 != nil {
		goto L_02f3
	}
	// line 437
	if r.store == nil {
		goto L_02cf
	}
	// line 438
	v10 := r.store.DeleteAccount(v3, arg4, arg5)
	_ = v10
	if v10 == nil {
		goto L_0290
	}
	// line 439
	if v10 == nil {
		goto L_01f8
	}
L_01f8:
	// line 26
	v11 := fmt.errorf("lỗi xóa tệp tài khoản: %w", 33, 1, arg5)
	_ = v11
	if v11 != nil {
		goto L_0261
	}
	// line 31
	// line 65
	// line 439
L_0261:
	return
L_0290:
	// line 441
	// line 460
L_02cf:
	// line 445
	if r.discoveredStore == nil {
		goto L_047d
	}
	// line 446
	v12 := r.discoveredStore.ListDiscoveredRecords(r.storedSnapshot, 1, arg4, arg5)
	_ = v12
	// line 447
	if 1 != nil {
		goto L_0478
	}
	// line 448
	goto L_03d4
L_02f3:
	// line 433
	return
L_0330:
	// line 423
	return
	// line 417
	return
	// line 412
	return
L_03c3:
	// line 448
L_03d4:
	// line 449
	v13 := strings.EqualFold(v3, arg4, arg5)
	_ = v13
	if v13 == nil {
		goto L_03c3
	}
	// line 450
	v14 := r.discoveredStore.SetDiscoveredAdded(v3, arg4, arg5)
	_ = v14
	if v14 != nil {
		goto L_0449
	}
	// line 453
	// line 454
	goto L_0478
L_0449:
	// line 451
	return
L_0478:
	// line 460
L_047d:
	if arg4 != nil {
		goto L_0525
	}
	if arg4 != nil {
		goto L_0525
	}
	// line 461
	v15 := r.Lock(r.discoveredSnapshot, arg4, arg5)
	_ = v15
	// line 462
	if r.deletedOfflineEmails != 0 {
		goto L_04f6
	}
	// line 463
	goto L_04ec
L_04ec:
	r.deletedOfflineEmails = v15
	// line 465
L_04f6:
	// line 466
	v16 := r.Unlock(r.deletedOfflineEmails, v3, arg5)
	_ = v16
L_0525:
	// line 469
	return
	return
	// line 409
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).ScanChromeAccounts
// Source: internal/engines/antigravity/manager/account_manager.go:473 (VA: 0x140622da0, Size: 1312 bytes)
// Recovered signature: func() ([]string, error)
func (r *AccountManager) ScanChromeAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 473
	// line 475
	// line 473
	// line 474
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 475
	// line 478
	// line 479
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00ad
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v2
	// line 480
L_00ad:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0104
	}
	// line 480
	// line 481
	// line 122
	v3 := r.rUnlockSlow(-1, r.discoveredStore, arg5)
	_ = v3
	// line 487
	// line 483
L_0104:
	if r.discoveredStore == nil {
		goto L_01fd
	}
	// line 487
	v4 := scanner.ScanChromeAccountDetails(r.chromeDir, -1, r.discoveredStore, arg5)
	_ = v4
	// line 488
	if -1 != nil {
		goto L_0127
	}
	// line 493
	goto L_02f0
L_0127:
	// line 489
	if -1 == nil {
		goto L_0136
	}
L_0136:
	// line 26
	v5 := fmt.errorf("không quét được Chrome: %w", 32, 1, arg5)
	_ = v5
	if v5 != nil {
		goto L_01a1
	}
	// line 31
	// line 65
	// line 489
L_01a1:
	return
L_01fd:
	// line 65
	// line 484
	return
	// line 476
	return
L_02d4:
	// line 493
L_02f0:
	// line 494
	v6 := strings.TrimSpace()
	_ = v6
	v7 := strings.ToLower(v6)
	_ = v7
	// line 495
	// line 493
	// line 496
	goto L_02d4
	// line 494
	// line 498
	v8 := r.discoveredStore.SaveDiscovered()
	_ = v8
	// line 499
	goto L_03f0
	// line 493
	// line 499
	if 0 != nil {
		goto L_03c7
	}
	goto L_03f0
L_03c7:
L_03f0:
	goto L_042d
L_042d:
	goto L_02d4
	// line 501
	return
	return
	// line 473
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).GetCandidateAccounts
// Source: internal/engines/antigravity/manager/account_manager.go:514 (VA: 0x1406232c0, Size: 1792 bytes)
// Recovered signature: func(...string) ([]CandidateAccountItem, error)
func (r *AccountManager) GetCandidateAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 514
	// line 72
	// line 515
	// line 94
	// line 72
	if 1 >= nil {
		goto L_006a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 517
	// line 576
L_006a:
	// line 517
	// line 516
	// line 517
	if r.trackedAccounts == nil {
		goto L_0083
	}
	goto L_0085
L_0083:
L_0085:
	// line 516
	// line 517
	if 0 > 8 {
		goto L_00ff
	}
L_00bc:
	if 0 != 8 {
		goto L_00bc
	}
L_00ff:
	// line 518
	goto L_0193
	// line 519
	// line 518
L_0193:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_01c6
	}
	// line 521
	// line 122
	v2 := r.rUnlockSlow(-1, r.session, r.store, arg5)
	_ = v2
L_01c6:
	// line 523
	if r.discoveredStore == nil {
		goto L_029d
	}
	// line 527
	v3 := r.discoveredStore.ListDiscoveredRecords(r.session, r.store, arg5)
	_ = v3
	// line 528
	// line 527
	// line 532
	// line 534
	if r.store == nil {
		goto L_0332
	}
	// line 825
	v4 := r.store.listAccounts(3, arg5)
	_ = v4
	// line 535
	// line 537
	goto L_032d
	// line 529
	return
L_029d:
	// line 65
	// line 524
	return
L_02de:
	// line 537
	// line 538
	v5 := strings.TrimSpace(16, arg5)
	_ = v5
	v6 := strings.ToLower(v5, 16, arg5)
	_ = v6
	// line 537
L_032d:
	if 0 > nil {
		goto L_02de
	}
L_0332:
	// line 543
	// line 544
L_0389:
	if 0 != nil {
		goto L_0389
	}
	// line 545
	goto L_0400
L_03e4:
	// line 548
	// line 545
L_0400:
	if 0 <= nil {
		goto L_0536
	}
	// line 546
	v7 := strings.TrimSpace(3, arg5)
	_ = v7
	v8 := strings.ToLower(v7, 3, arg5)
	_ = v8
	// line 547
	// line 550
	// line 548
	// line 550
	// line 548
	// line 550
	// line 548
	goto L_03e4
	goto L_03e4
L_0536:
	// line 557
	// line 573
	goto L_05e5
	// line 574
	// line 573
L_05e5:
	// line 576
	goto L_0640
L_0604:
	// line 577
	// line 576
L_0640:
	if arg2 > nil {
		goto L_0604
	}
	// line 580
	v9 := sort.Slice(1, arg1, v8)
	_ = v9
	// line 589
	return
	// line 514
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).GetCandidateAccounts.func1
// Source: internal/engines/antigravity/manager/account_manager.go:557 (VA: 0x140631b80, Size: 448 bytes)
func _AccountManager_GetCandidateAccounts_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 557
	// line 558
	v1 := strings.TrimSpace(arg0, arg1, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg4, arg5)
	_ = v2
	// line 559
	// line 558
	// line 559
	// line 560
	return
	// line 562
	// line 563
	v3 := v2.HasDiscovered(arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0187
	}
	// line 566
	// line 564
	// line 566
	// line 564
	// line 566
	// line 564
	goto L_0182
L_0182:
L_0187:
	// line 571
	return
	// line 557
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).GetCandidateAccounts.func2
// Source: internal/engines/antigravity/manager/account_manager.go:580 (VA: 0x140631aa0, Size: 224 bytes)
func _AccountManager_GetCandidateAccounts_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 580
	// line 581
	if arg0 >= nil {
		goto L_009c
	}
	if arg1 >= nil {
		goto L_0097
	}
	// line 584
	// line 585
	return
	// line 587
	return
	// line 582
	return
L_0097:
	// line 581
L_009c:
	// line 580
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).AddDiscoveredAccount
// Source: internal/engines/antigravity/manager/account_manager.go:593 (VA: 0x1406239c0, Size: 704 bytes)
// Recovered signature: func(string) error
func (r *AccountManager) AddDiscoveredAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 593
	// line 595
	// line 593
	// line 594
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 595
	// line 598
	// line 599
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 600
	v4 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v4
	// line 601
	if r.trackedAccounts != 0 {
		goto L_00d9
	}
	// line 602
	goto L_00cf
L_00cf:
	r.trackedAccounts = v4
	// line 604
L_00d9:
	// line 605
	if r.deletedOfflineEmails == nil {
		goto L_012a
	}
	// line 606
	// line 608
L_012a:
	// line 609
	v5 := r.Unlock(r.deletedOfflineEmails, r.discoveredStore, r.trackedAccounts, arg5)
	_ = v5
	// line 611
	if r.discoveredStore == nil {
		goto L_020a
	}
	// line 614
	v6 := r.discoveredStore.SetDiscoveredAdded(v3, 1, r.trackedAccounts, arg5)
	_ = v6
	if v6 != nil {
		goto L_01e1
	}
	// line 617
	if r.discoveredSnapshot != 0 {
		goto L_019f
	}
	// line 618
	goto L_019b
L_019b:
	r.discoveredSnapshot = v6
L_019f:
	// line 620
	// line 621
	return
L_01e1:
	// line 615
	return
L_020a:
	// line 65
	// line 612
	return
	// line 596
	return
	return
	// line 593
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).DeleteDiscoveredAccount
// Source: internal/engines/antigravity/manager/account_manager.go:626 (VA: 0x140623c80, Size: 544 bytes)
// Recovered signature: func(string) error
func (r *AccountManager) DeleteDiscoveredAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 626
	// line 628
	// line 626
	// line 627
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 628
	// line 631
	// line 632
	v2 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.ToLower(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 633
	v4 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v4
	// line 635
	// line 634
	// line 635
	if r.trackedAccounts == nil {
		goto L_00c5
	}
	// line 636
L_00c5:
	// line 638
	v5 := r.Unlock(r.trackedAccounts, v3, arg4, arg5)
	_ = v5
	// line 640
	if r.discoveredStore == nil {
		goto L_015e
	}
	// line 643
	v6 := r.discoveredStore.DeleteDiscovered(v3, arg4, arg5)
	_ = v6
	if v6 == nil {
		goto L_011a
	}
	// line 644
	return
L_011a:
	// line 646
	// line 647
	return
L_015e:
	// line 65
	// line 641
	return
	// line 629
	return
	return
	// line 626
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).TrackAccount
// Source: internal/engines/antigravity/manager/account_manager.go:651 (VA: 0x140623ea0, Size: 352 bytes)
// Recovered signature: func(string)
func (r *AccountManager) TrackAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 651
	// line 653
	// line 651
	// line 652
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 653
	// line 652
	// line 656
	// line 657
	// line 656
	v3 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v3
	// line 657
	// line 658
	if r.trackedAccounts != 0 {
		goto L_00d7
	}
	// line 659
	goto L_00cd
L_00cd:
	r.trackedAccounts = v3
	// line 661
L_00d7:
	// line 662
	return
	// line 654
	return
	return
	// line 651
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).TrackAccount.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:657 (VA: 0x140631d40, Size: 64 bytes)
func _AccountManager_TrackAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 657
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).UntrackAccount
// Source: internal/engines/antigravity/manager/account_manager.go:665 (VA: 0x140624000, Size: 288 bytes)
// Recovered signature: func(string)
func (r *AccountManager) UntrackAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 665
	// line 667
	// line 665
	// line 666
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 667
	// line 666
	// line 670
	// line 671
	// line 670
	v3 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v3
	// line 671
	// line 672
	if r.trackedAccounts == nil {
		goto L_00b4
	}
	// line 673
L_00b4:
	// line 675
	return
	// line 668
	return
	return
	// line 665
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).UntrackAccount.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:671 (VA: 0x140631d80, Size: 64 bytes)
func _AccountManager_UntrackAccount_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 671
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SwitchAccount
// Source: internal/engines/antigravity/manager/account_manager.go:691 (VA: 0x140624120, Size: 224 bytes)
// Recovered signature: func(context.Context, string, ...bool) (*SwitchResult, error)
func (r *AccountManager) SwitchAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 691
	// line 692
	// line 693
	if arg6 == nil {
		goto L_004f
	}
	// line 694
L_004f:
	// line 696
	v1 := r.SwitchAccountWithOptions(arg1, arg2, arg3, arg4)
	_ = v1
	return
	// line 691
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).isDesktopRunning
// Source: internal/engines/antigravity/manager/account_manager.go:699 (VA: 0x140624200, Size: 1728 bytes)
func (r *AccountManager) isDesktopRunning(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 699
	// line 72
	// line 700
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0079
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 701
	// line 706
	// line 711
L_0079:
	// line 701
	// line 702
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00e0
	}
	// line 701
	// line 703
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg3, r.hasCustomReloader)
	_ = v2
	// line 706
	// line 705
	// line 706
	// line 709
	// line 711
L_00e0:
	// line 705
	if r.desktopRunningFn != nil {
		goto L_01a9
	}
	// line 771
	// line 708
	goto L_0139
	v3 := os.Getenv("ANTIGRAVITY_SESSION_LIVE_QA", 27, arg3, -1)
	_ = v3
	goto L_0128
L_0128:
	// line 709
	// line 711
	// line 708
	goto L_0139
L_0139:
	if 0 != nil {
		goto L_0198
	}
	// line 711
	if arg3 != nil {
		goto L_018a
	}
	// line 715
	v4 := proc.FindProcesses("antigravity", 11, arg3, -1)
	_ = v4
	// line 716
	if arg3 != nil {
		goto L_017f
	}
	// line 715
	// line 719
	// line 240
	// line 1245
	v5 := syscall.getCurrentProcessId(v4, arg3, -1)
	_ = v5
	// line 720
	// line 1245
	// line 720
	goto L_01c4
L_017f:
	// line 717
	return
L_018a:
	// line 712
	return
L_0198:
	// line 709
	return
L_01a9:
	// line 706
	return
L_01bd:
	// line 720
L_01c4:
	// line 721
	// line 724
	// line 720
	// line 721
	// line 720
	// line 724
	v6 := strings.TrimSpace(v4, -1)
	_ = v6
	// line 1179
	v7 := strings.Replace(v6, "\\", 1)
	_ = v7
	// line 724
	v8 := strings.ToLower(v7, "\\", 1)
	_ = v8
	// line 457
	v9 := filepath.Base(v8, "\\", 1)
	_ = v9
	// line 725
	v10 := strings.TrimSpace(v9, "\\", 1)
	_ = v10
	v11 := strings.ToLower(v10, "\\", 1)
	_ = v11
	// line 726
	v12 := strings.TrimSpace("\\", 1)
	_ = v12
	v13 := strings.ToLower(v12, "\\", 1)
	_ = v13
	// line 729
	// line 731
	// line 729
	goto L_03e1
	// line 731
	// line 729
	goto L_03e1
	goto L_03e1
	goto L_03e1
	// line 730
	goto L_03e1
	goto L_03e1
	// line 731
	// line 1264
	// line 731
	// line 730
	// line 1264
L_03e1:
	// line 730
	if v13 == nil {
		goto L_03ef
	}
	goto L_0471
L_03ef:
	// line 731
	goto L_0471
	goto L_0471
	// line 1264
	// line 731
	// line 1264
L_0471:
	// line 731
	if v11 == nil {
		goto L_047c
	}
	goto L_04f3
L_047c:
	// line 1264
	v14 := strings.Index(v13, "auto_switcher", 13, v11, 8530224957692866145)
	_ = v14
	// line 63
	// line 732
	if v14 < nil {
		goto L_04b3
	}
	// line 736
	// line 1264
	// line 736
	// line 1264
	// line 732
	goto L_04f3
L_04b3:
	// line 1264
	v15 := strings.Index(v13, "auto-switcher", 13, v11, 8530224957692866145)
	_ = v15
	// line 63
	// line 736
	// line 1264
	// line 732
	// line 1264
L_04f3:
	// line 732
	goto L_057b
	// line 1264
	v16 := strings.Index(v11, "auto_switcher", 13, 8530224957692866145)
	_ = v16
	// line 63
	// line 733
	if v16 < nil {
		goto L_053b
	}
	// line 736
	// line 737
	// line 736
	// line 737
	// line 733
	goto L_057b
L_053b:
	// line 1264
	v17 := strings.Index(v11, "auto-switcher", 13, 8530224957692866145)
	_ = v17
	// line 63
	// line 736
	// line 737
	// line 733
	// line 737
L_057b:
	// line 733
	// line 721
	// line 720
	// line 734
	goto L_01bd
	// line 736
	goto L_0665
	// line 737
	// line 738
	// line 1264
	v18 := strings.Index(v8, "/antigravity.app/contents/macos/", 32, v11, 8530224957692866145)
	_ = v18
	// line 63
	// line 737
	if v18 >= nil {
		goto L_0665
	}
	// line 721
	// line 720
	// line 737
	goto L_01bd
L_0665:
	// line 739
	return
	// line 742
	return
	// line 699
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.mergeContinuationSummaries
// Source: internal/engines/antigravity/manager/account_manager.go:745 (VA: 0x1406248c0, Size: 1152 bytes)
func mergeContinuationSummaries(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 745
	// line 746
	if arg0 != nil {
		goto L_0032
	}
	if arg1 == nil {
		goto L_044c
	}
	// line 749
	if arg0 == nil {
		goto L_0443
	}
L_0032:
	// line 752
	if arg1 == nil {
		goto L_043d
	}
	// line 746
	// line 759
	// line 760
	// line 755
	// line 756
	// line 757
	// line 758
	// line 759
	// line 760
	// line 759
	goto L_0116
	// line 760
L_0116:
	// line 755
	// line 759
	// line 760
	// line 762
	goto L_01f7
L_01f7:
	// line 763
	goto L_02b1
L_02b1:
	// line 764
	goto L_0379
L_0379:
	// line 765
	goto L_0433
L_0433:
	// line 766
	return
L_043d:
	// line 753
	return
L_0443:
	// line 750
	return
L_044c:
	// line 747
	return
	// line 745
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.verifyWrittenCredentialInCompositeStore
// Source: internal/engines/antigravity/manager/account_manager.go:769 (VA: 0x140624d40, Size: 640 bytes)
func verifyWrittenCredentialInCompositeStore(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 769
	// line 770
	if arg0 == nil {
		goto L_011e
	}
	// line 773
	v1 := wincred.ReadTokenCandidates(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 774
	if arg3 != nil {
		goto L_00a8
	}
	// line 773
	// line 777
	v2 := strings.TrimSpace(arg0, arg3, arg4, arg5)
	_ = v2
	// line 778
	v3 := strings.TrimSpace(arg0, arg3, arg4, arg5)
	_ = v3
	// line 779
	goto L_0140
	// line 774
L_00a8:
	// line 775
	if arg3 == nil {
		goto L_00b4
	}
L_00b4:
	// line 26
	v4 := fmt.errorf("post-write credential verification read failed: %w", 50, v1, 1, arg5)
	_ = v4
	if v4 != nil {
		goto L_0118
	}
	// line 31
	// line 65
	// line 775
L_0118:
	return
L_011e:
	// line 771
	return
	// line 779
L_0140:
	// line 780
	// line 779
	// line 783
	if 1 != nil {
		goto L_016a
	}
	goto L_01c0
L_016a:
	// line 779
	// line 783
	v5 := strings.TrimSpace(1)
	_ = v5
	goto L_019b
L_019b:
	// line 779
	// line 784
	// line 783
	// line 784
	// line 783
	// line 784
L_01c0:
	// line 783
	if 0 != nil {
		goto L_021f
	}
	// line 784
	goto L_0216
	v6 := strings.TrimSpace(1)
	_ = v6
	goto L_01fb
L_01fb:
	// line 779
	// line 784
	// line 783
	// line 784
L_0216:
	// line 783
L_021f:
	// line 785
	return
	// line 65
	// line 788
	return
	// line 769
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SwitchAccountWithOptions
// Source: internal/engines/antigravity/manager/account_manager.go:792 (VA: 0x140624fc0, Size: 17312 bytes)
// Recovered signature: func(context.Context, string, SwitchOptions) (*SwitchResult, error)
func (r *AccountManager) SwitchAccountWithOptions(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 792
	// line 794
	// line 792
	// line 793
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 794
	// line 797
	// line 798
	v2 := time.Now(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 799
	v3 := strings.TrimSpace(arg3, arg4, arg2, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg2, arg3, arg4, arg5)
	_ = v4
	// line 800
	// line 799
	// line 803
	v5 := r.clearDeletedOffline(v4, arg3, arg4, arg5)
	_ = v5
	// line 806
	if r.store == nil {
		goto L_01a9
	}
	// line 79
	// line 806
	// line 84
	// line 807
	goto L_0134
	// line 79
	// line 87
	// line 471
	v6 := filepath.Dir(arg3, arg5)
	_ = v6
	// line 807
L_0134:
	// line 131
	v7 := filepath.join(v6, 3, arg3, arg5)
	_ = v7
	// line 811
	// line 807
	goto L_01b5
	// line 806
	goto L_01b5
L_01a9:
L_01b5:
	// line 811
	v8 := r.resolveActiveIdentity(arg1, arg2, arg3, arg5)
	_ = v8
	// line 812
	goto L_0247
	// line 815
	// line 822
	// line 856
	// line 812
	// line 822
	// line 812
	goto L_0247
	// line 815
L_0247:
	// line 812
	if 0 == nil {
		goto L_03a6
	}
	// line 815
	v9 := fmt.Sprintf("Tài khoản %s hiện đang hoạt động.", 44, 1, arg5)
	_ = v9
	// line 818
	v10 := time.Since(v2, arg2, 1, arg5)
	_ = v10
	// line 813
	v11 := new(struct{})
	_ = v11
	// line 814
	// line 815
	// line 816
	// line 817
	// line 815
	goto L_033f
	// line 816
	// line 817
L_033f:
	// line 815
	// line 816
	// line 817
	// line 818
	// line 813
	// line 1234
	// line 813
	// line 1234
	return
L_03a6:
	// line 822
	v12 := fmt.Sprintf("Bắt đầu chuyển tài khoản từ %s sang %s", 50, 2, arg5)
	_ = v12
	v13 := LogSwitchEvent("logs/switch_timeline", 20, "SWITCH_START", 12, v12)
	_ = v13
	// line 824
	// line 825
	// line 833
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0522
	}
	// line 74
	v14 := sync.runtime_SemacquireRWMutexR(r, v2, arg2)
	_ = v14
	// line 834
	// line 894
L_0522:
	// line 834
	// line 835
	// line 836
	// line 837
	// line 838
	// line 839
	// line 840
	if r.hasCustomWincredHandlers == 0 {
		goto L_0587
	}
	goto L_063b
L_0587:
	// line 771
	// line 840
	goto L_063b
	v15 := os.Getenv("ANTIGRAVITY_SESSION_LIVE_QA", 27, 20, v2, arg2)
	_ = v15
	goto L_05d3
L_05d3:
	// line 841
	// line 894
	// line 851
	// line 894
	// line 967
	// line 852
	// line 845
	// line 851
	// line 924
	// line 840
	// line 894
	// line 840
	goto L_063b
L_063b:
	// line 841
	// line 842
	// line 94
	// line 120
	if -1 >= nil {
		goto L_06f1
	}
	// line 843
	// line 122
	v16 := r.rUnlockSlow(-1, 20, v2, arg2)
	_ = v16
	// line 856
	// line 894
	// line 851
	// line 894
	// line 858
	// line 852
	// line 845
	// line 851
	// line 924
L_06f1:
	// line 845
	if r.continuation != nil {
		goto L_07ed
	}
	// line 846
	// line 23
	v17 := new(struct{})
	_ = v17
	// line 24
	// line 847
	if r.store == nil {
		goto L_07e2
	}
	// line 23
	// line 84
	// line 848
	goto L_0754
	// line 87
	// line 471
	v18 := filepath.Dir(20, arg2)
	_ = v18
	// line 848
L_0754:
	// line 131
	v19 := filepath.join(v18, 3, arg2)
	_ = v19
	// line 848
	// line 851
L_07e2:
L_07ed:
	v20 := ensureCLIContinuationDefaults(r.cliContinuation, r.store, v18, arg2)
	_ = v20
	// line 852
	if r.cliReloader != nil {
		goto L_085f
	}
	// line 853
	// line 121
	v21 := paths.AntigravityCLIDataDir(v20, r.cliReloader, v18, arg2)
	_ = v21
	// line 120
	// line 121
	// line 122
	// line 120
L_085f:
	// line 856
	v22 := r.isDesktopRunning(arg1, arg2, v18)
	_ = v22
	// line 858
	// line 856
	// line 858
	if v22 == nil {
		goto L_08f7
	}
	if r.clientFinder == nil {
		goto L_090a
	}
	// line 859
	if arg2 != nil {
		goto L_08e5
	}
	if arg1 == nil {
		goto L_08e5
	}
	// line 860
	v23 := arg1.AuthLogout(arg2, v18)
	_ = v23
L_08e5:
	// line 856
	// line 1109
	// line 864
	goto L_090a
L_08f7:
	// line 1109
	// line 858
	goto L_090a
	// line 1109
L_090a:
	// line 864
	// line 865
	// line 909
	// line 900
	// line 865
	goto L_09b6
	// line 812
	// line 865
	if r.store == nil {
		goto L_09b6
	}
	// line 866
	v24 := r.store.GetAccountEnvelope(v8, arg2)
	_ = v24
	goto L_098a
	if 0 != nil {
		goto L_0969
	}
	goto L_098a
L_0969:
	// line 867
	v25 := strings.TrimSpace(r.store, arg2)
	_ = v25
	v26 := strings.EqualFold(v25, "FREE", 4, arg2)
	_ = v26
L_098a:
	// line 909
	// line 1109
	// line 900
	// line 876
	// line 856
	goto L_09b6
	// line 900
L_09b6:
	// line 876
	// line 856
	// line 878
	if v22 != nil {
		goto L_09d4
	}
	goto L_0a46
L_09d4:
	// line 880
	// line 879
	v27 := v17.CaptureSnapshot(v26)
	_ = v27
	// line 884
L_0a46:
	v28 := r.cliReloader.CaptureInstances(v26)
	_ = v28
	// line 886
	// line 885
	v29 := v20.CaptureSnapshot()
	_ = v29
	// line 889
	goto L_0b39
L_0b39:
	// line 885
	// line 891
	// line 892
	// line 884
	// line 892
	goto L_0ba4
L_0ba4:
	// line 893
	goto L_0c28
L_0c28:
	// line 894
	v30 := fmt.Sprintf("Đã snapshot desktop=%d thread(s), cli_instances=%d, cli_threads=%d", 68, 3)
	_ = v30
	v31 := time.Since(v2, arg2, 3)
	_ = v31
	v32 := LogSwitchEvent("logs/switch_timeline", 20, "SNAPSHOT_DONE", 13, v30)
	_ = v32
	// line 897
	// line 1965
	v33 := r.captureSessionInternal(arg1, arg2, v30)
	_ = v33
	// line 900
	if r.store == nil {
		goto L_4246
	}
	// line 903
	v34 := r.store.GetAccount(v4, v30)
	_ = v34
	// line 904
	// line 903
	// line 914
	if v34 != nil {
		goto L_0dfd
	}
	goto L_0e12
L_0dfd:
	v35 := v34.IsValid(1, v30)
	_ = v35
	// line 929
L_0e12:
	// line 914
	if v35 != nil {
		goto L_3ec8
	}
	// line 924
	if r.wincredWriter == nil {
		goto L_3e41
	}
	// line 929
	// line 267
	// line 929
	goto L_0e72
	v36 := time.Until(v30)
	_ = v36
	// line 930
	// line 929
	// line 982
L_0e72:
	// line 929
	if 300000000000 == nil {
		goto L_1119
	}
	// line 930
	// line 932
	if r.oauthRefresher == nil {
		goto L_0ea5
	}
	// line 935
	// line 932
	goto L_0f59
L_0ea5:
	// line 933
	// line 72
	// line 73
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	goto L_0f43
L_0f43:
	// line 935
L_0f59:
	// line 936
	if arg1 == nil {
		goto L_0f8f
	}
	// line 889
	// line 936
	goto L_10fa
L_0f8f:
	if 56 == nil {
		goto L_10ef
	}
	// line 937
	// line 914
	// line 256
	if v34 == nil {
		goto L_10b5
	}
	// line 936
	// line 937
	// line 260
	// line 937
	// line 260
	// line 267
	// line 260
	// line 262
	// line 263
	// line 937
	// line 263
	// line 267
	// line 263
	// line 265
	// line 266
	// line 937
	// line 266
	// line 267
	// line 266
	// line 267
	// line 268
	// line 269
	// line 271
L_10b5:
	// line 102
	v37 := r.store.saveAccount(v4, v34)
	_ = v37
	// line 889
	// line 938
	goto L_10fa
	// line 889
	// line 936
	goto L_10fa
L_10ef:
	// line 889
L_10fa:
	// line 965
	// line 982
	goto L_1124
	// line 889
	// line 930
	goto L_1124
L_1119:
	// line 889
L_1124:
	// line 947
	// line 948
	v38 := r.cliReloader.StopInstances(arg1, arg2, v28)
	_ = v38
	if v38 == nil {
		goto L_1326
	}
	// line 951
	if v38 == nil {
		goto L_1182
	}
	goto L_1185
L_1182:
L_1185:
	// line 948
	// line 951
	v39 := fmt.Sprintf("Không thể đóng phiên Antigravity CLI cũ: %v", 50, arg2, 1)
	_ = v39
	// line 954
	v40 := time.Since(v2, arg2, 1)
	_ = v40
	// line 949
	v41 := new(struct{})
	_ = v41
	// line 951
	// line 952
	// line 953
	// line 951
	goto L_1255
	// line 952
	// line 953
L_1255:
	// line 951
	// line 952
	// line 953
	// line 954
	// line 955
	goto L_12c0
L_12c0:
	// line 949
	// line 1234
	// line 949
	// line 1234
	return
L_1326:
	// line 959
	v42 := fmt.Sprintf("Đã đóng êm %d phiên CLI và nghỉ lắng đọng 2.0s", 60, 1, v8)
	_ = v42
	v43 := time.Since(v2, arg2, 1, v8)
	_ = v43
	v44 := LogSwitchEvent("logs/switch_timeline", 20, "CLI_STOP_DONE", 13, v42)
	_ = v44
	// line 965
	v45 := strings.EqualFold("gcp", 3, v42)
	_ = v45
	if v45 == nil {
		goto L_1429
	}
	// line 982
	// line 965
	goto L_1445
L_1429:
	goto L_1445
L_1445:
	// line 967
	if r.reloader == nil {
		goto L_145c
	}
	// line 968
	goto L_1460
L_145c:
L_1460:
	// line 970
	// line 971
	// line 965
	// line 970
	// line 972
	v46 := reloader.GetDefaultAppStoragePath(v45, r.reloader)
	_ = v46
	goto L_14cd
	// line 471
	v47 := filepath.Dir(r.reloader)
	_ = v47
	// line 973
	v48 := os.Stat(v47, r.reloader)
	_ = v48
	if 0 == nil {
		goto L_14b3
	}
	goto L_14cd
L_14b3:
	goto L_14cd
L_14cd:
	// line 978
	if 0 == nil {
		goto L_14fe
	}
	// line 979
	v49 := reloader.SyncAppStorageToS(v4, r.reloader)
	_ = v49
L_14fe:
	// line 982
	// line 983
	if v34 != nil {
		goto L_1560
	}
	// line 984
	// line 840
	// line 985
	if 0 != nil {
		goto L_1560
	}
	// line 982
	// line 986
	v50 := verifyWrittenCredentialInCompositeStore(v34, r.reloader)
	_ = v50
	if v50 != nil {
		goto L_1560
	}
L_1560:
	// line 991
	if v34 == nil {
		goto L_1886
	}
	// line 889
	// line 992
	// line 991
	// line 992
	goto L_1606
	// line 993
	v51 := r.cliReloader.Sleep(arg1, arg2, 1000000000, r.reloader)
	_ = v51
	// line 994
	v52 := r.cliReloader.RelaunchAndContinue(arg1, arg2, v28)
	_ = v52
	// line 991
	// line 998
L_1606:
	if v34 == nil {
		goto L_1617
	}
	goto L_161a
L_1617:
L_161a:
	v53 := fmt.Sprintf("Không thể ghi Token vào Windows Credential Manager: %v", 58, arg2, 1)
	_ = v53
	// line 1001
	v54 := time.Since(v2, arg2, 1)
	_ = v54
	// line 1003
	// line 991
	// line 1003
	goto L_16b0
	// line 991
L_16b0:
	// line 1001
	// line 1003
	if v34 == nil {
		goto L_16d7
	}
	goto L_16da
L_16d7:
L_16da:
	// line 26
	v55 := fmt.errorf("%w: %v", 6, arg2, 2, v34)
	_ = v55
	if v55 != nil {
		goto L_1742
	}
	// line 31
	// line 65
	// line 996
L_1742:
	v56 := new(struct{})
	_ = v56
	// line 998
	// line 999
	// line 1000
	// line 998
	goto L_17b5
	// line 999
	// line 1000
L_17b5:
	// line 998
	// line 999
	// line 1000
	// line 1001
	// line 1002
	goto L_1820
L_1820:
	// line 996
	// line 1234
	// line 996
	// line 1234
	return
L_1886:
	// line 1005
	v57 := time.Now(v56, 16, v4, _AccountManager_SwitchAccountWithOptions_func1, v8)
	_ = v57
	// line 1006
	v58 := fmt.Sprintf("Đã ghi token mới của %s vào WinCred", 42, 1, v8)
	_ = v58
	v59 := time.Since(v2, arg2, 1, v8)
	_ = v59
	v60 := LogSwitchEvent("logs/switch_timeline", 20, "WINCRED_WRITE", 13, v58)
	_ = v60
	// line 1013
	// line 856
	// line 1028
	// line 1070
	// line 1028
	goto L_1a0e
	// line 889
	// line 1028
	if 1 == nil {
		goto L_3b66
	}
	// line 856
	// line 1043
	// line 889
	// line 1043
	if 1 != nil {
		goto L_3636
	}
L_1a0e:
	// line 1070
	// line 1083
	v61 := reloader.EnsureAntigravityForeground(v20, v22, v29, 1)
	_ = v61
	// line 967
	// line 1088
	if r.reloader == nil {
		goto L_1b33
	}
	// line 1089
	v62 := r.reloader.RecycleLanguageServer(arg1, arg2, 8000000000, v29, 1)
	_ = v62
	goto L_1b60
L_1b33:
	// line 93
	// line 1091
	// line 93
	v63 := arg1.RecycleLanguageServer(arg2, 8000000000, v29, 1)
	_ = v63
L_1b60:
	// line 1093
	if v63 == nil {
		goto L_1deb
	}
	// line 1094
	// line 1097
	// line 1093
	// line 1097
	if v63 == nil {
		goto L_1bab
	}
	goto L_1bae
L_1bab:
L_1bae:
	v64 := fmt.Sprintf("Khởi động lại Language Server thất bại: %v", 53, arg2, 1)
	_ = v64
	// line 1100
	v65 := time.Since(v2, arg2, 1)
	_ = v65
	// line 1102
	// line 1093
	// line 1102
	if v63 == nil {
		goto L_1c35
	}
L_1c35:
	// line 26
	v66 := fmt.errorf("failed recycling language server: %w", 36, arg2, 1)
	_ = v66
	if v66 != nil {
		goto L_1ca5
	}
	// line 31
	// line 65
	// line 1095
L_1ca5:
	v67 := new(struct{})
	_ = v67
	// line 1097
	// line 1098
	// line 1099
	// line 1097
	goto L_1d1c
	// line 1098
	// line 1099
L_1d1c:
	// line 1097
	// line 1098
	// line 1099
	// line 1100
	// line 1101
	goto L_1d87
L_1d87:
	// line 1095
	// line 1234
	// line 1095
	// line 1234
	return
L_1deb:
	// line 1104
	v68 := time.Since(v2, arg2, v4, _AccountManager_SwitchAccountWithOptions_func1, v8)
	_ = v68
	v69 := LogSwitchEvent("logs/switch_timeline", 20, "KILL_LS", 7, "Language Server đã được yêu cầu khởi động lại", 61)
	_ = v69
	// line 1109
	if r.clientFinder == nil {
		goto L_1e76
	}
	// line 1110
	goto L_1fb5
L_1e76:
	// line 1113
	v70 := connector.DiscoverLanguageServerContext(arg1, arg2, 7, "Language Server đã được yêu cầu khởi động lại", 61)
	_ = v70
	// line 1114
	goto L_1fb5
	if 0 != nil {
		goto L_1ea5
	}
	goto L_1fb5
L_1ea5:
	// line 1113
	// line 1115
	// line 36
	v71 := new(struct{})
	_ = v71
	// line 37
	// line 38
	// line 39
	// line 41
	// line 42
	goto L_1f38
L_1f38:
	// line 41
	// line 42
	// line 43
	// line 45
	// line 46
	// line 47
	// line 46
	goto L_1f9e
	// line 47
L_1f9e:
	// line 46
	// line 47
	// line 1120
L_1fb5:
	if 16 == nil {
		goto L_315a
	}
	// line 1144
	var recv72 any
	v72 := recv72.GetUserStatus(16, arg1, arg2, 48, 61)
	_ = v72
	// line 1145
	// line 1157
	if v72 == nil {
		goto L_200e
	}
	// line 1144
	// line 1157
	v73 := strings.TrimSpace(48, 61)
	_ = v73
L_200e:
	// line 1158
	// line 1164
	v74 := time.Since(v2, arg2, 48, 61)
	_ = v74
	// line 1166
	// line 65
	// line 1159
	v75 := new(struct{})
	_ = v75
	// line 1161
	// line 1162
	// line 1163
	// line 1162
	goto L_20dc
	// line 1163
L_20dc:
	// line 1162
	// line 1163
	// line 1164
	// line 1165
	goto L_2137
L_2137:
	// line 1159
	// line 1234
	// line 1159
	// line 1234
	return
	// line 1169
	v76 := strings.TrimSpace(v72, v8, _AccountManager_SwitchAccountWithOptions_func1, 61)
	_ = v76
	v77 := strings.ToLower(v76, v72, v8, _AccountManager_SwitchAccountWithOptions_func1, 61)
	_ = v77
	// line 1170
	if v77 != nil {
		goto L_24c6
	}
	// line 1171
	// line 1174
	v78 := fmt.Sprintf("Xác thực RAM thất bại: Language Server vẫn đang chạy tài khoản %s, không khớp mục tiêu %s", 110, 2, 61)
	_ = v78
	// line 1177
	v79 := time.Since(v2, arg2, 2, 61)
	_ = v79
	// line 1179
	// line 26
	v80 := fmt.errorf("identity mismatch in RAM: expected %s, got %s", 45, 2, 61)
	_ = v80
	if v80 != nil {
		goto L_2381
	}
	// line 31
	// line 65
	// line 1172
L_2381:
	v81 := new(struct{})
	_ = v81
	// line 1174
	// line 1175
	// line 1176
	// line 1174
	goto L_23f4
	// line 1175
	// line 1176
L_23f4:
	// line 1174
	// line 1175
	// line 1176
	// line 1177
	// line 1178
	goto L_245f
L_245f:
	// line 1172
	// line 1234
	// line 1172
	// line 1234
	return
L_24c6:
	// line 1181
	v82 := fmt.Sprintf("Xác thực RAM thành công: %s", 32, 1, v8)
	_ = v82
	v83 := time.Since(v2, arg2, 1, v8)
	_ = v83
	v84 := LogSwitchEvent("logs/switch_timeline", 20, "RAM_CHECK_DONE", 14, v82)
	_ = v84
	// line 1184
	// line 1190
	// line 1184
	goto L_2608
	// line 1185
	v85 := continuation.ReadSnapshot(v27, v26, 14, v82)
	_ = v85
	if 14 == nil {
		goto L_25eb
	}
	goto L_2608
L_25eb:
L_2608:
	// line 1190
	// line 1191
	goto L_283e
	// line 1192
	v86 := fmt.Sprintf("Bắt đầu gửi tin nhắn tiếp tục phiên vào %d thread", 64, 1)
	_ = v86
	v87 := time.Since(v2, arg2, 1)
	_ = v87
	v88 := LogSwitchEvent("logs/switch_timeline", 20, "DISPATCH_START", 14, v86)
	_ = v88
	// line 1193
	v89 := v17.Dispatch(arg1, arg2, 16)
	_ = v89
	// line 1194
	if v89 == nil {
		goto L_283b
	}
	// line 1193
	// line 1195
	v90 := fmt.Sprintf("Gửi tiếp tục phiên hoàn tất: %d/%d thành công", 57, 2)
	_ = v90
	v91 := time.Since(v2, arg2, 2)
	_ = v91
	v92 := LogSwitchEvent("logs/switch_timeline", 20, "DISPATCH_DONE", 13, v90)
	_ = v92
	// line 1198
L_283b:
L_283e:
	v93 := v17.PruneHistory(2, "DISPATCH_DONE", 13, v90)
	_ = v93
	// line 889
	// line 1205
	if 1 == nil {
		goto L_2a8e
	}
	// line 1015
	// line 1206
	// line 1015
	goto L_28dd
	// line 1016
	v94 := continuation.ReadSnapshot(v29, 13, v90)
	_ = v94
	if 13 == nil {
		goto L_28c0
	}
	goto L_28dd
L_28c0:
L_28dd:
	// line 1206
	// line 1207
	v95 := r.cliReloader.RelaunchAndContinue(arg1, arg2, v28)
	_ = v95
	// line 1208
	v96 := v20.PruneHistory(2, arg2, v28)
	_ = v96
	// line 1191
	// line 1209
	goto L_298d
L_298d:
	if 0 < 0 {
		goto L_29f0
	}
	goto L_2a15
L_29f0:
L_2a15:
	// line 1210
	v97 := mergeContinuationSummaries(v89, v95)
	_ = v97
	// line 1213
	// line 1210
	goto L_2aae
L_2a8e:
	// line 1213
L_2aae:
	v98 := time.Now(v89, v26)
	_ = v98
	// line 1369
	// line 221
	// line 227
	if 0 >= 0 {
		goto L_2b20
	}
	// line 229
	// line 183
	// line 228
	// line 229
L_2b20:
	// line 222
	// line 1213
	// line 1009
	v99 := v17.RecordSwitchCompleted(v98, 59453308800)
	_ = v99
	// line 1010
	v100 := v20.RecordSwitchCompleted(v98, 59453308800)
	_ = v100
	// line 1215
	v101 := fmt.Sprintf("Chuyển sang tài khoản %s thành công!", 43, v98, 1)
	_ = v101
	// line 1216
	if v89 == nil {
		goto L_2ca5
	}
	// line 1217
	// line 1218
	// line 1217
	v102 := fmt.Sprintf("Chuyển sang tài khoản %s thành công! Đã gửi prompt tiếp tục phiên vào %d/%d thread.", 100, 3)
	_ = v102
L_2ca5:
	// line 1221
	v103 := fmt.Sprintf("Chuyển sang %s thành công hoàn tất", 41, 1)
	_ = v103
	v104 := time.Since(v2, arg2, 1)
	_ = v104
	v105 := LogSwitchEvent("logs/switch_timeline", 20, "SWITCH_SUCCESS", 14, v103)
	_ = v105
	// line 1228
	v106 := time.Since(v2, arg2, 14, v103)
	_ = v106
	// line 1223
	v107 := new(struct{})
	_ = v107
	// line 1224
	// line 1225
	// line 1226
	// line 1227
	// line 1225
	goto L_2e13
	// line 1226
	// line 1227
L_2e13:
	// line 1225
	// line 1226
	// line 1227
	// line 1228
	// line 1229
	// line 1232
	// line 1229
	goto L_2e92
	// line 1232
L_2e92:
	// line 1229
	// line 1230
	// line 1232
	// line 1223
	// line 1234
	// line 1223
	// line 1234
	return
	// line 1144
	// line 1146
	// line 1149
	// line 1145
	// line 1149
	if 16 == nil {
		goto L_2f15
	}
	goto L_2f18
L_2f15:
L_2f18:
	v108 := fmt.Sprintf("Không thể xác thực trạng thái người dùng trong RAM sau khi đổi tài khoản: %v", 95, 16, 1)
	_ = v108
	// line 1152
	v109 := time.Since(v2, arg2, 1)
	_ = v109
	// line 1154
	// line 1145
	// line 1154
	if 16 == nil {
		goto L_2fa2
	}
	goto L_2fa5
L_2fa2:
L_2fa5:
	// line 26
	v110 := fmt.errorf("failed verifying user status in RAM: %w", 39, arg2, 1)
	_ = v110
	if v110 != nil {
		goto L_3018
	}
	// line 31
	// line 65
	// line 1147
L_3018:
	v111 := new(struct{})
	_ = v111
	// line 1149
	// line 1150
	// line 1151
	// line 1149
	goto L_308b
	// line 1150
	// line 1151
L_308b:
	// line 1149
	// line 1150
	// line 1151
	// line 1152
	// line 1153
	goto L_30f6
L_30f6:
	// line 1147
	// line 1234
	// line 1147
	// line 1234
	return
L_315a:
	// line 1120
	// line 1121
	// line 1123
	if 16 == nil {
		goto L_3446
	}
	// line 1126
	// line 1123
	// line 1126
	if 16 == nil {
		goto L_31dd
	}
	goto L_31e0
L_31dd:
L_31e0:
	v112 := fmt.Sprintf("Không thể kết nối với Language Server mới sau khi chuyển sang %s: %v", 81, 16, 2, v8)
	_ = v112
	// line 1129
	v113 := time.Since(v2, arg2, 2, v8)
	_ = v113
	// line 1131
	// line 1123
	// line 1131
	if 16 == nil {
		goto L_328f
	}
	goto L_3292
L_328f:
L_3292:
	// line 26
	v114 := fmt.errorf("%s: %w", 6, arg2, 2, v8)
	_ = v114
	if v114 != nil {
		goto L_3301
	}
	// line 31
	// line 65
	// line 1124
L_3301:
	v115 := new(struct{})
	_ = v115
	// line 1126
	// line 1127
	// line 1128
	// line 1126
	goto L_3374
	// line 1127
	// line 1128
L_3374:
	// line 1126
	// line 1127
	// line 1128
	// line 1129
	// line 1130
	goto L_33df
L_33df:
	// line 1124
	// line 1234
	// line 1124
	// line 1234
	return
L_3446:
	// line 1135
	v116 := fmt.Sprintf("Không thể kết nối với Language Server mới sau khi chuyển sang %s", 77, 1, v8)
	_ = v116
	// line 1138
	v117 := time.Since(v2, arg2, 1, v8)
	_ = v117
	// line 1140
	// line 65
	// line 1133
	v118 := new(struct{})
	_ = v118
	// line 1135
	// line 1136
	// line 1137
	// line 1135
	goto L_3568
	// line 1136
	// line 1137
L_3568:
	// line 1135
	// line 1136
	// line 1137
	// line 1138
	// line 1139
	goto L_35d3
L_35d3:
	// line 1133
	// line 1234
	// line 1133
	// line 1234
	return
L_3636:
	// line 1044
	v119 := r.cliReloader.Sleep(arg1, arg2, 1000000000, _AccountManager_SwitchAccountWithOptions_func1, v8)
	_ = v119
	// line 1015
	// line 1045
	// line 1015
	goto L_36c8
	// line 1016
	v120 := continuation.ReadSnapshot(v29, 1000000000, _AccountManager_SwitchAccountWithOptions_func1, v8)
	_ = v120
	if 1000000000 == nil {
		goto L_36ab
	}
	goto L_36c8
L_36ab:
L_36c8:
	// line 1045
	// line 1046
	v121 := r.cliReloader.RelaunchAndContinue(arg1, arg2, v28)
	_ = v121
	// line 1047
	v122 := v20.PruneHistory(2, arg2, v28)
	_ = v122
	// line 1048
	v123 := time.Now(v122, arg2, v28)
	_ = v123
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1048
	// line 1009
	v124 := v17.RecordSwitchCompleted(v123, 59453308800)
	_ = v124
	// line 1010
	v125 := v20.RecordSwitchCompleted(v123, 59453308800)
	_ = v125
	// line 1050
	v126 := fmt.Sprintf("Chuyển sang tài khoản %s thành công!", 43, v123, 1)
	_ = v126
	// line 1051
	if v121 == nil {
		goto L_391c
	}
	// line 1052
	// line 1053
	// line 1052
	v127 := fmt.Sprintf("Chuyển sang tài khoản %s thành công! Đã gửi prompt tiếp tục phiên vào %d/%d thread.", 100, 3)
	_ = v127
L_391c:
	// line 1055
	v128 := fmt.Sprintf("Chuyển CLI sang %s thành công hoàn tất", 45, 1)
	_ = v128
	v129 := time.Since(v2, arg2, 1)
	_ = v129
	v130 := LogSwitchEvent("logs/switch_timeline", 20, "SWITCH_SUCCESS", 14, v128)
	_ = v130
	// line 1061
	v131 := time.Since(v2, arg2, 14, v128)
	_ = v131
	// line 1056
	v132 := new(struct{})
	_ = v132
	// line 1057
	// line 1058
	// line 1059
	// line 1060
	// line 1058
	goto L_3a88
	// line 1059
	// line 1060
L_3a88:
	// line 1058
	// line 1059
	// line 1060
	// line 1061
	// line 1062
	// line 889
	// line 1062
	// line 1065
	// line 1062
	goto L_3b1d
	// line 1065
	// line 889
L_3b1d:
	// line 1062
	// line 1063
	// line 1064
	// line 1065
	// line 1056
	// line 1234
	// line 1056
	// line 1234
	return
L_3b66:
	// line 1029
	v133 := time.Now(v132, 16, 14, v128)
	_ = v133
	// line 1369
	// line 221
	// line 227
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 1029
	// line 1009
	v134 := v17.RecordSwitchCompleted(v133, 59453308800)
	_ = v134
	// line 1010
	v135 := v20.RecordSwitchCompleted(v133, 59453308800)
	_ = v135
	// line 1030
	v136 := fmt.Sprintf("Chuyển nguội sang %s hoàn tất trực tiếp", 50, v133, 1)
	_ = v136
	v137 := time.Since(v2, arg2, 1)
	_ = v137
	v138 := LogSwitchEvent("logs/switch_timeline", 20, "SWITCH_COLD_SUCCESS", 19, v136)
	_ = v138
	// line 1033
	v139 := fmt.Sprintf("Chuyển sang tài khoản %s thành công!", 43, "SWITCH_COLD_SUCCESS", 1)
	_ = v139
	// line 1036
	v140 := time.Since(v2, arg2, 1)
	_ = v140
	// line 1031
	v141 := new(struct{})
	_ = v141
	// line 1032
	// line 1033
	// line 1034
	// line 1035
	// line 1033
	goto L_3dd3
	// line 1034
	// line 1035
L_3dd3:
	// line 1033
	// line 1034
	// line 1035
	// line 1036
	// line 1037
	// line 1031
	// line 1234
	// line 1031
	// line 1234
	return
L_3e41:
	// line 65
	// line 925
	// line 1234
	// line 925
	// line 1234
	return
L_3ec8:
	// line 917
	v142 := fmt.Sprintf("Token của %s không hợp lệ!", 33, 1)
	_ = v142
	// line 920
	v143 := time.Since(v2, arg2, 1)
	_ = v143
	// line 915
	v144 := new(struct{})
	_ = v144
	// line 917
	// line 918
	// line 919
	// line 917
	goto L_3fb5
	// line 918
	// line 919
L_3fb5:
	// line 917
	// line 918
	// line 919
	// line 920
	// line 921
	goto L_4020
L_4020:
	// line 915
	// line 1234
	// line 915
	// line 1234
	return
	// line 907
	v145 := fmt.Sprintf("Chưa có file JSON của %s trong accounts_store/!", 51, 1, v8)
	_ = v145
	// line 910
	v146 := time.Since(v2, arg2, 1, v8)
	_ = v146
	// line 905
	v147 := new(struct{})
	_ = v147
	// line 907
	// line 908
	// line 909
	// line 907
	goto L_4174
	// line 908
	// line 909
L_4174:
	// line 907
	// line 908
	// line 909
	// line 910
	// line 911
	goto L_41df
L_41df:
	// line 905
	// line 1234
	// line 905
	// line 1234
	return
L_4246:
	// line 901
	// line 1234
	// line 901
	// line 1234
	return
	// line 801
	// line 1234
	// line 801
	// line 1234
	return
	// line 797
	// line 1234
	return
	// line 795
	// line 1234
	// line 795
	// line 1234
	return
	// line 792
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SwitchAccountWithOptions.func1
// Source: internal/engines/antigravity/manager/account_manager.go:825 (VA: 0x140631f80, Size: 384 bytes)
func _AccountManager_SwitchAccountWithOptions_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 825
	// line 826
	if arg0 == nil {
		goto L_004f
	}
	// line 825
	// line 827
L_004f:
	// line 826
	// line 825
	// line 826
	// line 825
	// line 829
	if arg1 == nil {
		goto L_008c
	}
	goto L_008f
L_008c:
L_008f:
	// line 826
	// line 829
	v1 := fmt.Sprintf("Thất bại: %v", 16, arg2, 1)
	_ = v1
	v2 := time.Since(1)
	_ = v2
	v3 := LogSwitchEvent("SWITCH_FAILED", 13, v1)
	_ = v3
	// line 830
	return
	// line 825
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SwitchAccountWithOptions.func3
// Source: internal/engines/antigravity/manager/account_manager.go:1013 (VA: 0x140631f00, Size: 128 bytes)
func _AccountManager_SwitchAccountWithOptions_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1013
	// line 1015
	// line 1013
	// line 1016
	v1 := continuation.ReadSnapshot(arg3, arg5)
	_ = v1
	if arg3 == nil {
		goto L_0056
	}
	goto L_006a
L_0056:
L_006a:
	// line 1020
	return
	// line 1013
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SwitchAccountWithOptions.func4
// Source: internal/engines/antigravity/manager/account_manager.go:1070 (VA: 0x140631dc0, Size: 320 bytes)
func _AccountManager_SwitchAccountWithOptions_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1070
	// line 1071
	// line 1070
	// line 1074
	v1 := time.Since()
	_ = v1
	if v1 >= 1000000000 {
		goto L_00af
	}
	// line 1075
	var recv2 any
	v2 := recv2.Sleep()
	_ = v2
L_00af:
	// line 1077
	// line 1078
	var recv3 any
	v3 := recv3.RelaunchAndContinue()
	_ = v3
	// line 1079
	var recv4 any
	v4 := recv4.PruneHistory(2)
	_ = v4
	// line 1080
	return
	// line 1072
	return
	// line 1070
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*sessionGuard).lock
// Source: internal/engines/antigravity/manager/account_manager.go:1248 (VA: 0x140629360, Size: 384 bytes)
// Recovered signature: func(context.Context) error
func (r *sessionGuard) lock(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1248
	// line 67
	// line 1249
	// line 19
	// line 67
	if r.once != nil {
		goto L_006a
	}
	// line 69
	v1 := r.doSlow(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1251
	// line 1257
L_006a:
	// line 1251
	// line 1257
	// line 1250
	// line 1251
	// line 1257
	// line 1250
	// line 1251
	if arg2 != nil {
		goto L_011f
	}
	// line 1252
	if arg2 == nil {
		goto L_0115
	}
	// line 1261
	// line 1253
	// line 1261
	// line 1254
	return
L_0115:
	// line 1256
	return
L_011f:
	// line 1258
	return
	// line 1248
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*sessionGuard).lock.func1
// Source: internal/engines/antigravity/manager/account_manager.go:1249 (VA: 0x140632100, Size: 96 bytes)
func _sessionGuard_lock_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1249
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*sessionGuard).mutate
// Source: internal/engines/antigravity/manager/account_manager.go:1262 (VA: 0x1406294e0, Size: 384 bytes)
func (r *sessionGuard) mutate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1262
	// line 63
	// line 1263
	// line 1264
	// line 195
	// line 1265
	// line 46
	// line 63
	// line 70
	// line 1270
	// line 1266
	// line 1270
	// line 198
	// line 1266
	if r.readCancel == nil {
		goto L_00a1
	}
	// line 1267
	// line 1270
	// line 194
	// line 1270
	// line 198
L_00a1:
	// line 1269
	// line 65
	// line 194
	// line 195
	if r.readCancel == nil {
		goto L_00ca
	}
	// line 198
	// line 1270
L_00ca:
	v1 := r.lock(arg1, arg2, -1, 1, arg5)
	_ = v1
	if v1 != nil {
		goto L_0124
	}
	// line 1275
	goto L_0116
L_0116:
	return
L_0124:
	// line 1271
	// line 195
	// line 1272
	// line 94
	// line 1273
	return
	// line 1262
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*sessionGuard).mutate.func1
// Source: internal/engines/antigravity/manager/account_manager.go:1275 (VA: 0x140632160, Size: 64 bytes)
func _sessionGuard_mutate_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1275
	// line 94
	// line 1261
	// line 1275
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*sessionGuard).read
// Source: internal/engines/antigravity/manager/account_manager.go:1277 (VA: 0x140629660, Size: 416 bytes)
func (r *sessionGuard) read(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1277
	// line 1278
	v1 := r.lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0165
	}
	// line 1281
	v2 := context.WithCancel(arg1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 46
	// line 1281
	// line 1282
	// line 63
	if 1 != nil {
		goto L_0096
	}
	// line 70
	// line 1283
	// line 1288
	// line 198
	// line 1288
L_0096:
	// line 1283
	r.readCancel = arg2
	// line 80
	// line 1284
	if r.pending <= nil {
		goto L_00dd
	}
	// line 1285
	// line 1288
	// line 194
	// line 1288
	// line 198
	// line 1288
L_00dd:
	// line 1287
	// line 65
	// line 194
	// line 195
	if r.pending == nil {
		goto L_00fb
	}
	// line 198
L_00fb:
	// line 1288
	goto L_0146
L_0146:
	// line 1294
	return
L_0165:
	// line 1279
	return
	// line 1277
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*sessionGuard).read.func1
// Source: internal/engines/antigravity/manager/account_manager.go:1288 (VA: 0x1406321a0, Size: 192 bytes)
func _sessionGuard_read_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1288
	// line 46
	// line 1289
	// line 63
	// line 1288
	// line 70
	// line 1290
	// line 1291
	// line 198
	// line 1290
	// line 1291
	// line 1292
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1261
	// line 1293
	// line 1261
	// line 1294
	return
	// line 1288
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).Revision
// Source: internal/engines/antigravity/manager/account_manager.go:1297 (VA: 0x140629800, Size: 32 bytes)
// Recovered signature: func() uint64
func (r *AccountManager) Revision(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1297
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).IsMutating
// Source: internal/engines/antigravity/manager/account_manager.go:1298 (VA: 0x140629820, Size: 32 bytes)
// Recovered signature: func() bool
func (r *AccountManager) IsMutating(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1298
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.normalizeIdentity
// Source: internal/engines/antigravity/manager/account_manager.go:1308 (VA: 0x140629840, Size: 256 bytes)
func normalizeIdentity(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1308
	// line 1309
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1310
	v3 := strings.Count(v2, "@", 1, arg4, arg5)
	_ = v3
	if v3 != 1 {
		goto L_006b
	}
	// line 68
	v4 := strings.IndexAny(v2, " \t\r\n/\\", 6, arg4, arg5)
	_ = v4
	// line 1310
	if v4 < nil {
		goto L_0075
	}
L_006b:
	// line 1311
	return
L_0075:
	// line 1313
	// line 314
	v5 := strings.genSplit(v2, "@", 1, 2)
	_ = v5
	// line 1314
	// line 1315
	return
	// line 1317
	return
	// line 1314
	// line 1308
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.credentialEmail
// Source: internal/engines/antigravity/manager/account_manager.go:1320 (VA: 0x140629940, Size: 1728 bytes)
func credentialEmail(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1320
	// line 1331
	// line 1321
	if arg0 == nil {
		goto L_0404
	}
	// line 1325
	// line 342
	v1 := strings.genSplit(".", 1, -1)
	_ = v1
	// line 1325
	// line 1324
	// line 1325
	goto L_022f
	// line 1326
	v2 := strings.TrimRight("=", 1, -1)
	_ = v2
	v3 := v2.DecodeString(1, -1)
	_ = v3
	// line 1327
	if 1 == nil {
		goto L_00c5
	}
	// line 1324
	// line 1327
	goto L_022f
L_00c5:
	// line 1326
	// line 1328
	// line 111
	v4 := json.Unmarshal(v3, 8, -1)
	_ = v4
	// line 1329
	if v4 == nil {
		goto L_015b
	}
	// line 1324
	// line 1329
	goto L_022f
L_015b:
	// line 1330
	goto L_01a2
L_01a2:
	// line 1324
	// line 1330
	goto L_022f
	// line 1331
	goto L_0224
L_0224:
L_022f:
	// line 1336
	if 0 >= 1 {
		goto L_02b4
	}
	// line 1338
	// line 1336
L_02b4:
	// line 1337
	// line 1336
	// line 1337
	// line 1336
	// line 1337
	// line 1338
	// line 111
	// line 1337
	// line 111
	v5 := json.Unmarshal(8)
	_ = v5
	// line 1338
	if v5 == nil {
		goto L_03ad
	}
	// line 1345
	// line 1338
	goto L_0569
L_03ad:
	// line 1339
	goto L_0440
L_0404:
	// line 1322
	return
L_041f:
	// line 1339
L_0440:
	// line 1340
	goto L_04b4
L_04b4:
	// line 1341
	goto L_051d
	// line 1340
	// line 1341
L_051d:
	goto L_041f
	// line 1340
	goto L_041f
L_0569:
	// line 1346
	if 0 >= nil {
		goto L_0597
	}
L_0597:
	goto L_05c0
L_059d:
L_05c0:
	// line 1347
	v6 := normalizeIdentity()
	_ = v6
	// line 1348
	// line 1346
	// line 1349
	goto L_059d
	// line 1351
	goto L_0651
	// line 1347
	// line 1351
	// line 1346
	// line 1351
	// line 1346
L_0651:
	// line 1351
	if 0 == nil {
		goto L_059d
	}
	// line 1352
	return
	// line 1356
	if 0 != nil {
		goto L_0694
	}
	// line 1357
	return
L_0694:
	// line 1359
	return
	// line 1320
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).isDeletedOffline
// Source: internal/engines/antigravity/manager/account_manager.go:1367 (VA: 0x14062a000, Size: 320 bytes)
// Recovered signature: func(string) bool
func (r *AccountManager) isDeletedOffline(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1367
	// line 1369
	// line 1367
	// line 1368
	v1 := normalizeIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1369
	// line 1372
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0085
	}
	// line 1368
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(v1, arg3, 1, r)
	_ = v2
	// line 1374
	// line 1373
L_0085:
	// line 1374
	if r.deletedOfflineEmails != nil {
		goto L_00b9
	}
	goto L_00d1
L_00b9:
L_00d1:
	return
	// line 1370
	return
	return
	// line 1367
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).isDeletedOffline.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:1373 (VA: 0x140632260, Size: 64 bytes)
func _AccountManager_isDeletedOffline_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1373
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
	// line 1373
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).clearDeletedOffline
// Source: internal/engines/antigravity/manager/account_manager.go:1377 (VA: 0x14062a140, Size: 192 bytes)
// Recovered signature: func(string)
func (r *AccountManager) clearDeletedOffline(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1377
	// line 1379
	// line 1378
	v1 := normalizeIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1379
	// line 1378
	// line 1382
	v2 := r.Lock(arg2, arg3, arg4, arg5)
	_ = v2
	// line 1383
	if r.deletedOfflineEmails == nil {
		goto L_0072
	}
	// line 1384
L_0072:
	// line 1386
	v3 := r.Unlock(r.deletedOfflineEmails, v1, arg4, arg5)
	_ = v3
	// line 1387
	return
	// line 1380
	return
	// line 1377
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.hasStoreRecordOnDisk
// Source: internal/engines/antigravity/manager/account_manager.go:1389 (VA: 0x14062a200, Size: 160 bytes)
func hasStoreRecordOnDisk(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1389
	// line 1390
	if arg0 == nil {
		goto L_006f
	}
	if arg2 == nil {
		goto L_006f
	}
	// line 79
	// line 1393
	v1 := store.SafeAccountPath(arg1, arg2, arg5)
	_ = v1
	// line 1394
	if arg1 == nil {
		goto L_0042
	}
	// line 1395
	return
L_0042:
	// line 1397
	v2 := os.Stat(arg1, arg2, arg5)
	_ = v2
	// line 91
	v3 := os.underlyingErrorIs(arg1, arg2, arg5)
	_ = v3
	// line 1398
	return
L_006f:
	// line 1391
	return
	// line 1389
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.withInjectedIdentity
// Source: internal/engines/antigravity/manager/account_manager.go:1401 (VA: 0x14062a2a0, Size: 1280 bytes)
func withInjectedIdentity(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1401
	// line 1402
	if arg0 == nil {
		goto L_04b7
	}
	// line 1405
	v1 := normalizeIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1406
	// line 1405
	// line 1409
	v2 := new(struct{})
	_ = v2
	// line 1410
	// line 1413
	if arg3 == nil {
		goto L_01f9
	}
	// line 1414
	v3 := new(bool)
	_ = v3
	// line 1415
	goto L_018c
L_018c:
	// line 1417
	// line 1418
	// line 1415
	goto L_01f9
	// line 1411
	v4 := new(bool)
	_ = v4
	// line 1412
	goto L_01ec
L_01ec:
	// line 1417
	// line 1418
L_01f9:
	// line 1417
	goto L_0227
L_0227:
	// line 1418
	// line 1419
	// line 1420
	// line 111
	// line 1419
	// line 111
	v5 := json.Unmarshal(8, v1)
	_ = v5
	// line 1420
	if v5 != nil {
		goto L_02bc
	}
L_02bc:
	// line 1433
	goto L_04a3
	// line 1421
	goto L_0359
L_0359:
	// line 1422
	// line 1423
	// line 1424
	// line 1427
	// line 186
	v6 := json.Marshal("is_gcp_tos", 1)
	_ = v6
	// line 1427
	if 1 == nil {
		goto L_046a
	}
	// line 1430
	goto L_04a3
L_046a:
	// line 1428
	// line 1436
L_04a3:
	return
	// line 1407
	return
L_04b7:
	// line 1403
	return
	// line 1401
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.tokenFingerprint
// Source: internal/engines/antigravity/manager/account_manager.go:1441 (VA: 0x14062a7a0, Size: 416 bytes)
func tokenFingerprint(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1441
	// line 1442
	if arg0 == nil {
		goto L_00e2
	}
	// line 1445
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	// line 1446
	v2 := strings.TrimSpace(arg0, arg3, arg4, arg5)
	_ = v2
	// line 1447
	// line 1448
	return
	// line 1450
	v3 := sha256.Sum256(v1, "|", 1)
	_ = v3
	// line 127
	// line 128
	// line 47
	goto L_0100
L_00e2:
	// line 1443
	return
	// line 49
	// line 47
	// line 50
L_0100:
	// line 47
	if 0 >= 32 {
		goto L_0142
	}
	// line 48
	if 0 >= 64 {
		goto L_0169
	}
	// line 49
	goto L_015a
L_0142:
	// line 129
	// line 1451
	return
L_015a:
	// line 49
L_0169:
	// line 48
	// line 1441
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).lookupResolvedTokenEmail
// Source: internal/engines/antigravity/manager/account_manager.go:1454 (VA: 0x14062a940, Size: 352 bytes)
// Recovered signature: func(string) string
func (r *AccountManager) lookupResolvedTokenEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1454
	// line 1455
	if r == nil {
		goto L_0112
	}
	if arg2 == nil {
		goto L_0112
	}
	// line 1458
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0077
	}
	// line 1455
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1459
	// line 1463
L_0077:
	// line 1459
	// line 1460
	if r.resolvedTokenEmails == nil {
		goto L_00ec
	}
	// line 1463
	return
L_00ec:
	// line 1461
	return
L_0112:
	// line 1456
	return
	return
	// line 1454
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).lookupResolvedTokenEmail.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:1459 (VA: 0x1406322a0, Size: 64 bytes)
func _AccountManager_lookupResolvedTokenEmail_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1459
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
	// line 1459
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).rememberResolvedTokenEmail
// Source: internal/engines/antigravity/manager/account_manager.go:1466 (VA: 0x14062aaa0, Size: 800 bytes)
// Recovered signature: func(string, string)
func (r *AccountManager) rememberResolvedTokenEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1466
	// line 1468
	// line 1466
	// line 1467
	v1 := normalizeIdentity(arg3, arg4, arg2, arg5)
	_ = v1
	// line 1468
	if r == nil {
		goto L_02d0
	}
	if arg2 == nil {
		goto L_02d0
	}
	// line 1467
	// line 1471
	v2 := v1.Lock(r, arg3, arg4, arg5)
	_ = v2
	// line 1472
	// line 1473
	if r.resolvedTokenEmails != 0 {
		goto L_0100
	}
	// line 1474
	goto L_00f6
L_00f6:
	r.resolvedTokenEmails = v2
	// line 1476
L_0100:
	if r.resolvedTokenEmails == nil {
		goto L_0146
	}
	// line 1484
	// line 1476
	goto L_0278
L_0146:
	// line 1477
	// line 1479
	// line 1478
	// line 1479
	r.resolvedTokenOrder = r.resolvedTokenOrder
	// line 1480
	// line 1482
	r.resolvedTokenOrder = r.resolvedTokenOrder
	goto L_0274
L_0274:
L_0278:
	// line 1484
	goto L_02b8
L_02b8:
	// line 1485
	return
L_02d0:
	// line 1469
	return
	return
	// line 1466
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).rememberResolvedTokenEmail.deferwrap1
// Source: internal/engines/antigravity/manager/account_manager.go:1472 (VA: 0x1406322e0, Size: 64 bytes)
func _AccountManager_rememberResolvedTokenEmail_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1472
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).hasPendingUnauthCards
// Source: internal/engines/antigravity/manager/account_manager.go:1487 (VA: 0x14062adc0, Size: 1184 bytes)
// Recovered signature: func() bool
func (r *AccountManager) hasPendingUnauthCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1487
	// line 1488
	if r == nil {
		goto L_013f
	}
	// line 1491
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0059
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 1494
L_0059:
	// line 1492
	// line 1493
	// line 1494
	if r.trackedAccounts == nil {
		goto L_0072
	}
	goto L_0074
L_0072:
L_0074:
	// line 1492
	// line 1493
	// line 1494
	if 0 > 8 {
		goto L_00ec
	}
L_00a8:
	if 0 != 8 {
		goto L_00a8
	}
L_00ec:
	// line 1495
	goto L_0185
L_013f:
	// line 1489
	return
	// line 1495
	// line 1496
	// line 1495
L_0185:
	// line 1498
	if r.discoveredSnapshot == nil {
		goto L_01aa
	}
	goto L_01ac
L_01aa:
L_01ac:
	if 0 > 8 {
		goto L_020e
	}
L_01d2:
	if 0 != 8 {
		goto L_01d2
	}
L_020e:
	// line 1499
	goto L_0299
	// line 1500
	// line 1499
L_0299:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_02c7
	}
	// line 1502
	// line 122
	v2 := r.rUnlockSlow(-1, r.session, -9187201950435737472, 3)
	_ = v2
L_02c7:
	// line 1504
	if r.discoveredStore == nil {
		goto L_02e5
	}
	// line 1505
	v3 := r.discoveredStore.ListDiscoveredRecords(r.session, -9187201950435737472, 3)
	_ = v3
	// line 1506
	goto L_0420
L_02e5:
	// line 1517
	goto L_032a
L_031d:
L_032a:
	// line 1518
	// line 1517
	// line 1521
	v4 := normalizeIdentity(-9187201950435737472, 3)
	_ = v4
	// line 1522
	v5 := hasStoreRecordOnDisk(r.store, v4, -9187201950435737472, 3)
	_ = v5
	if v5 != nil {
		goto L_031d
	}
	// line 1523
	return
	// line 1526
	goto L_03bc
L_03af:
L_03bc:
	// line 1527
	// line 1526
	// line 1530
	v6 := normalizeIdentity(-9187201950435737472, 3)
	_ = v6
	// line 1531
	v7 := hasStoreRecordOnDisk(r.store, v6, -9187201950435737472, 3)
	_ = v7
	if v7 != nil {
		goto L_03af
	}
	// line 1532
	return
	// line 1535
	return
L_0417:
	// line 1506
L_0420:
	// line 1507
	// line 1506
	// line 1510
	v8 := normalizeIdentity(-9187201950435737472, 3)
	_ = v8
	// line 1511
	v9 := hasStoreRecordOnDisk(r.store, v8, -9187201950435737472, 3)
	_ = v9
	if v9 == nil {
		goto L_0470
	}
	// line 1506
	// line 1511
	goto L_0417
L_0470:
	// line 1512
	return
	// line 1487
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).fallbackConflictsWithCandidate
// Source: internal/engines/antigravity/manager/account_manager.go:1538 (VA: 0x14062b260, Size: 416 bytes)
func (r *AccountManager) fallbackConflictsWithCandidate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1538
	// line 1540
	// line 1539
	v1 := normalizeIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1540
	if r == nil {
		goto L_0165
	}
	if arg3 == nil {
		goto L_0165
	}
	// line 1539
	// line 1543
	v2 := strings.TrimSpace(r, arg3, arg4, arg5)
	_ = v2
	// line 1544
	// line 1543
	// line 1547
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00b4
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(v2, arg3, r, arg5)
	_ = v3
	// line 1558
	// line 1548
L_00b4:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00e7
	}
	// line 1548
	// line 1549
	// line 122
	v4 := v2.rUnlockSlow(-1, r, arg5)
	_ = v4
	// line 1558
	// line 1550
	// line 1558
L_00e7:
	// line 1550
	if r.store == nil {
		goto L_0155
	}
	// line 1553
	v5 := r.store.GetAccount(v1, -1, r, arg5)
	_ = v5
	// line 1554
	if v5 != nil {
		goto L_0112
	}
	// line 1555
	return
L_0112:
	// line 1557
	v6 := strings.TrimSpace(-1, r, arg5)
	_ = v6
	// line 1558
	goto L_014f
	goto L_014f
L_014f:
	return
L_0155:
	// line 1551
	return
	// line 1545
	return
L_0165:
	// line 1541
	return
	// line 1538
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).enrichCredentialCandidates
// Source: internal/engines/antigravity/manager/account_manager.go:1566 (VA: 0x14062b400, Size: 3232 bytes)
func (r *AccountManager) enrichCredentialCandidates(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1566
	// line 1574
	if r == nil {
		goto L_00bc
	}
	if arg4 != nil {
		goto L_005e
	}
	goto L_00c1
L_005e:
	v1 := normalizeIdentity(arg6, arg7, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1578
	// line 1631
	// line 1575
	// line 1574
	// line 1634
	// line 1574
	goto L_00c1
L_00bc:
L_00c1:
	if 1 != nil {
		goto L_026d
	}
	if arg8 != nil {
		goto L_026d
	}
	// line 1578
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0119
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v2
	// line 1579
	// line 1634
	// line 1631
	// line 1590
L_0119:
	// line 1579
	// line 1580
	// line 1581
	// line 1582
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0181
	}
	// line 1583
	// line 122
	v3 := r.rUnlockSlow(-1, arg2, arg3, arg4, r.oauthRefresher)
	_ = v3
	// line 1585
L_0181:
	v4 := r.HasRunningCLI(arg2, arg3, arg4, r.oauthRefresher)
	_ = v4
	// line 1586
	v5 := r.hasPendingUnauthCards(arg2, arg3, arg4, r.oauthRefresher)
	_ = v5
	// line 1587
	v6 := normalizeIdentity(arg2, arg3, arg4, r.oauthRefresher)
	_ = v6
	// line 1566
	// line 1588
	// line 771
	// line 1588
	goto L_0233
	v7 := os.Getenv("ANTIGRAVITY_SESSION_LIVE_QA", 27, 1, arg3, arg4, r.oauthRefresher)
	_ = v7
	// line 1623
	// line 1619
	// line 1588
	goto L_0233
	// line 1623
	// line 1619
	// line 1588
	goto L_0233
	// line 771
	goto L_0233
L_0233:
	// line 1588
	// line 1590
	// line 1593
	goto L_0286
L_026d:
	// line 1575
	return
L_027f:
	// line 1593
L_0286:
	if r.oauthRefresher <= 0 {
		goto L_0c2b
	}
	// line 1594
	// line 1593
	// line 1597
	v8 := credentialEmail(r.oauthRefresher)
	_ = v8
	v9 := errors.Is(r.oauthRefresher)
	_ = v9
	if v9 != nil {
		goto L_0311
	}
	// line 1674
	// line 1593
	// line 1598
	goto L_027f
L_0311:
	// line 1603
	if r.store != nil {
		goto L_0324
	}
	goto L_0348
L_0324:
	// line 1604
	v10 := r.store.FindEmailByToken()
	_ = v10
	// line 1606
L_0348:
	v11 := tokenFingerprint(v10)
	_ = v11
	// line 1607
	// line 1610
	// line 1607
	goto L_03c2
	// line 1608
	v12 := r.lookupResolvedTokenEmail(v11)
	_ = v12
	// line 1610
	// line 1666
	// line 1608
	goto L_03c2
	// line 1610
L_03c2:
	// line 1588
	// line 1616
	if 0 == nil {
		goto L_0b9e
	}
	// line 1619
	// line 1585
	// line 1619
	goto L_0448
	// line 1585
	// line 1620
	goto L_0448
	// line 1593
	// line 1621
	goto L_0448
	// line 1623
	// line 1588
	// line 1666
	// line 1585
	// line 1621
	// line 1666
L_0448:
	// line 1621
	// line 1586
	// line 1621
	goto L_04ad
	// line 1586
	// line 1622
	if v5 == nil {
		goto L_046c
	}
	goto L_04ad
L_046c:
	// line 1623
	v13 := r.fallbackConflictsWithCandidate(v6, v4, v5)
	_ = v13
	// line 1619
	// line 1588
	// line 1666
	// line 1585
	// line 1586
	// line 1619
	// line 1666
L_04ad:
	// line 1619
	// line 1624
	// line 1674
	// line 1593
	// line 1625
	goto L_027f
	// line 1631
	// line 1634
	v14 := context.WithTimeout(arg1, arg2, 5000000000, v5)
	_ = v14
	// line 1635
	v15 := strings.TrimSpace(5000000000, arg2, arg1, v5)
	_ = v15
	// line 1631
	// line 1635
	if r.oauthRefresher != nil {
		goto L_0569
	}
	// line 1658
	// line 1635
	goto L_09b4
L_0569:
	// line 1636
	if v14 == nil {
		goto L_05a5
	}
	goto L_099c
L_05a5:
	if 0 != nil {
		goto L_05bb
	}
	goto L_099c
L_05bb:
	// line 1637
	v16 := strings.TrimSpace(r.oauthRefresher)
	_ = v16
	goto L_066e
	// line 1638
	v17 := credentialEmail(v16, r.oauthRefresher)
	_ = v17
L_066e:
	// line 1642
	if 0 == nil {
		goto L_0689
	}
	goto L_06b2
L_0689:
	v18 := strings.TrimSpace(r.oauthRefresher)
	_ = v18
	// line 1647
	// line 1642
	// line 1647
L_06b2:
	// line 1642
	if 0 == nil {
		goto L_070b
	}
	if r.userInfoFetcher == nil {
		goto L_070b
	}
	// line 1643
	goto L_0705
	// line 1644
	v19 := normalizeIdentity(r.userInfoFetcher)
	_ = v19
L_0705:
	// line 1647
L_070b:
	v20 := strings.TrimSpace(r.userInfoFetcher)
	_ = v20
	// line 1658
	// line 1647
	goto L_098c
	// line 1648
	v21 := new(struct{})
	_ = v21
	// line 1649
	// line 1650
	v22 := new(bool)
	_ = v22
	// line 1651
	goto L_0870
L_0870:
	// line 256
	// line 1658
	// line 1653
	// line 256
	if v21 == nil {
		goto L_098c
	}
	// line 1653
	// line 259
	// line 1653
	// line 260
	// line 1653
	// line 260
	// line 265
	// line 260
	// line 262
	// line 263
	// line 1653
	// line 263
	// line 265
	// line 263
	// line 265
	// line 266
	// line 267
	// line 268
	// line 269
	// line 271
L_098c:
L_099c:
	// line 1635
	goto L_09b4
	// line 1658
L_09b4:
	if 0 == nil {
		goto L_09d2
	}
	goto L_0a08
L_09d2:
	v23 := strings.TrimSpace(r.oauthRefresher)
	_ = v23
	// line 1663
	// line 1667
	// line 1635
	// line 1658
	// line 1663
L_0a08:
	// line 1658
	if r.userInfoFetcher == nil {
		goto L_0a5f
	}
	// line 1659
	goto L_0a59
	// line 1660
	v24 := normalizeIdentity(r.userInfoFetcher)
	_ = v24
L_0a59:
	// line 1663
L_0a5f:
	// line 1665
	// line 1593
	// line 1674
	// line 1665
	goto L_0b83
	// line 1666
	v25 := r.rememberResolvedTokenEmail(v11, v24)
	_ = v25
	// line 1667
	v26 := tokenFingerprint(v24)
	_ = v26
	goto L_0b0b
	// line 1668
	// line 1667
	// line 1668
L_0b0b:
	// line 1667
	if v26 == nil {
		goto L_0b2f
	}
	// line 1668
	v27 := r.rememberResolvedTokenEmail(v26, v24)
	_ = v27
L_0b2f:
	// line 1670
	v28 := withInjectedIdentity(v24)
	_ = v28
	goto L_0b7f
L_0b7f:
L_0b83:
	// line 1674
	// line 1593
	goto L_027f
L_0b9e:
	// line 1674
	// line 1593
	// line 1617
	goto L_027f
	// line 1611
	v29 := withInjectedIdentity(arg4)
	_ = v29
	goto L_0c0c
L_0c0c:
	// line 1674
	// line 1593
	// line 1612
	goto L_027f
L_0c2b:
	// line 1674
	return
	// line 1566
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.selectMatchingCredential
// Source: internal/engines/antigravity/manager/account_manager.go:1677 (VA: 0x14062c0a0, Size: 1344 bytes)
func selectMatchingCredential(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1677
	// line 1685
	// line 1684
	v1 := normalizeIdentity(arg3, arg4, arg2, arg5)
	_ = v1
	// line 1685
	// line 1684
	// line 1687
	goto L_02f2
	// line 1709
	goto L_00cd
L_00ae:
	// line 1721
	// line 1709
L_00cd:
	// line 1710
	v2 := credentialEmail(arg0)
	_ = v2
	// line 1711
	if 0 != nil {
		goto L_010a
	}
	// line 1714
	if 0 == nil {
		goto L_011e
	}
L_010a:
	if 0 == nil {
		goto L_00ae
	}
	goto L_00ae
L_011e:
	goto L_00ae
	// line 1712
	return
	// line 1685
	// line 1718
	if arg8 != nil {
		goto L_0191
	}
	// line 1719
	v3 := normalizeIdentity(arg5, arg6, arg0)
	_ = v3
	// line 1720
	// line 1719
	// line 1721
	// line 1719
	// line 1721
	goto L_01e0
L_0191:
	// line 1732
	// line 1733
	return
	// line 1735
	return
L_01c8:
	// line 1732
	// line 1733
	goto L_0191
L_01d4:
	// line 1721
L_01e0:
	if 0 <= nil {
		goto L_01c8
	}
	// line 1722
	goto L_0239
	// line 1721
	// line 1722
	// line 1727
	// line 1722
	// line 1721
	// line 1725
	// line 1722
	// line 1727
L_0239:
	// line 1722
	// line 1725
	v4 := credentialEmail(arg0)
	_ = v4
	// line 1726
	v5 := errors.Is(arg0)
	_ = v5
	if v5 != nil {
		goto L_0290
	}
	// line 1727
	// line 1722
	// line 1721
	// line 1726
	goto L_01d4
L_0290:
	// line 1727
	v6 := withInjectedIdentity(v3, arg7, arg0)
	_ = v6
	return
L_02c3:
	// line 1687
	// line 1689
	// line 1696
	// line 1687
	// line 1689
	// line 1687
L_02f2:
	if 0 <= nil {
		goto L_03e1
	}
	// line 1688
	v7 := credentialEmail(v6, arg0)
	_ = v7
	// line 1689
	if 0 != nil {
		goto L_036c
	}
	goto L_0368
	// line 1692
	// line 1690
	// line 1692
L_0368:
	// line 1689
	if 0 != nil {
		goto L_03c6
	}
L_036c:
	// line 1692
	v8 := errors.Is(v6, arg0)
	_ = v8
	if v8 == nil {
		goto L_03b7
	}
	goto L_02c3
	// line 1693
	goto L_02c3
L_03b7:
	// line 1692
	goto L_02c3
L_03c6:
	// line 1690
	return
L_03e1:
	// line 1696
	goto L_0413
L_03eb:
	// line 1699
	// line 1702
	// line 1703
L_0413:
	// line 1696
	if 0 <= nil {
		goto L_0485
	}
	// line 1697
	v9 := credentialEmail(v6, arg0)
	_ = v9
	// line 1698
	v10 := errors.Is(v6, arg0)
	_ = v10
	if v10 == nil {
		goto L_03eb
	}
	// line 1699
	v11 := withInjectedIdentity(v1, arg0)
	_ = v11
	return
L_0485:
	// line 1702
	if 0 == nil {
		goto L_04a2
	}
	// line 1703
	// line 1687
	// line 1703
	return
L_04a2:
	// line 1705
	return
	// line 1677
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).readCredentialCandidates
// Source: internal/engines/antigravity/manager/account_manager.go:1739 (VA: 0x14062c5e0, Size: 896 bytes)
// Recovered signature: func() ([]wincred.TokenCandidate, error)
func (r *AccountManager) readCredentialCandidates(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1739
	// line 1740
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, 1)
	_ = v1
	// line 1741
L_004d:
	// line 1742
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0092
	}
	// line 1741
	// line 1742
	// line 1743
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, r.wincredReader)
	_ = v2
	// line 1745
	// line 1765
L_0092:
	// line 1745
	if r.wincredCandidatesReader != nil {
		goto L_017e
	}
	// line 1765
	if r.wincredReader == nil {
		goto L_0161
	}
	// line 1768
	// line 1769
	// line 1772
	// line 1768
	// line 1772
	v3 := arg3.IsValid(arg4, r.wincredReader)
	_ = v3
	if v3 != nil {
		goto L_00ea
	}
	// line 1773
	return
L_00ea:
	// line 1775
	goto L_0122
L_0122:
	return
	// line 1770
	return
L_0161:
	// line 1766
	return
L_017e:
	// line 1746
	// line 1747
	// line 1746
	// line 1750
	// line 1751
	// line 1746
	// line 1751
	goto L_01d3
	// line 1748
	return
L_01cc:
	// line 1751
L_01d3:
	if 0 <= nil {
		goto L_0305
	}
	// line 1752
	// line 1751
	// line 1752
	var recv4 any
	v4 := recv4.IsValid()
	_ = v4
	if v4 == nil {
		goto L_02da
	}
	// line 1753
	if 0 < 0 {
		goto L_0246
	}
	goto L_025c
L_0246:
L_025c:
	goto L_02b3
L_02b3:
	// line 1751
	// line 1757
	// line 1753
	goto L_01cc
L_02da:
	// line 1751
	// line 1757
	// line 1752
	goto L_01cc
L_0305:
	// line 1756
	if 0 != nil {
		goto L_0349
	}
	// line 1757
	if 0 == nil {
		goto L_032c
	}
	// line 1758
	return
L_032c:
	// line 1760
	return
L_0349:
	// line 1762
	return
	// line 1739
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).probeLiveIdentity
// Source: internal/engines/antigravity/manager/account_manager.go:1779 (VA: 0x14062c960, Size: 544 bytes)
func (r *AccountManager) probeLiveIdentity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1779
	// line 1780
	if arg2 != nil {
		goto L_01ce
	}
	// line 1783
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, 1)
	_ = v1
	// line 1784
L_005e:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_008f
	}
	// line 1784
	// line 1785
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, 1)
	_ = v2
	// line 1795
	// line 1786
L_008f:
	if r.clientFinder == nil {
		goto L_01be
	}
	// line 1789
	// line 1790
	if arg2 != nil {
		goto L_00b6
	}
	if arg1 != nil {
		goto L_010a
	}
	// line 1801
	if arg2 == nil {
		goto L_00fa
	}
L_00b6:
	// line 1789
	// line 1801
	v3 := errors.Is(arg2, arg4, 1)
	_ = v3
	if v3 != nil {
		goto L_00fa
	}
	// line 1802
	return
L_00fa:
	// line 1804
	return
L_010a:
	// line 1791
	// line 64
	// line 1792
	v4 := arg1.GetUserStatus(arg2, 1)
	_ = v4
	// line 1793
	if v4 == nil {
		goto L_0145
	}
	// line 1794
	v5 := normalizeIdentity(1)
	_ = v5
L_0145:
	// line 65
	// line 1799
	return
	// line 1794
	// line 1795
	v6 := r.clearDeletedOffline(16, 1)
	_ = v6
	// line 1796
	return
L_01be:
	// line 1787
	return
L_01ce:
	// line 1781
	return
	// line 1779
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).readFallbackLoginInfo
// Source: internal/engines/antigravity/manager/account_manager.go:1807 (VA: 0x14062cb80, Size: 160 bytes)
func (r *AccountManager) readFallbackLoginInfo(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1807
	// line 1808
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0035
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 1809
L_0035:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0060
	}
	// line 1809
	// line 1810
	// line 122
	v2 := r.rUnlockSlow(-1, r.reloader, arg3, arg4, arg5)
	_ = v2
	// line 1811
L_0060:
	if r.reloader == nil {
		goto L_0073
	}
	// line 1812
	v3 := r.reloader.ReadAppStorageLastLogin(arg3, arg4, arg5)
	_ = v3
	// line 1813
	return
L_0073:
	// line 1815
	v4 := reloader.ReadAppStorageLastLogin(r.reloader, arg3, arg4, arg5)
	_ = v4
	// line 1816
	return
	// line 1807
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).shouldSkipStaleAppStorageFallback
// Source: internal/engines/antigravity/manager/account_manager.go:1819 (VA: 0x14062cc20, Size: 288 bytes)
func (r *AccountManager) shouldSkipStaleAppStorageFallback(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1819
	// line 1820
	if r == nil {
		goto L_00c9
	}
	if arg3 == nil {
		goto L_00c9
	}
	// line 1823
	if arg5 != 17 {
		goto L_0092
	}
	if arg4 != nil {
		goto L_0070
	}
	// line 1826
	// line 1823
	goto L_0092
L_0070:
	v1 := r.fallbackConflictsWithCandidate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00be
	}
	// line 1826
L_0092:
	v2 := r.HasRunningCLI(arg2, arg3, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_009f
	}
	goto L_00b8
L_009f:
	v3 := r.fallbackConflictsWithCandidate(arg1, arg2, arg3, arg4, arg5)
	_ = v3
L_00b8:
	return
L_00be:
	// line 1824
	return
L_00c9:
	// line 1821
	return
	// line 1819
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).captureSessionWithCandidates
// Source: internal/engines/antigravity/manager/account_manager.go:1829 (VA: 0x14062cd40, Size: 1408 bytes)
func (r *AccountManager) captureSessionWithCandidates(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1829
	// line 1838
	if arg2 != nil {
		goto L_04e8
	}
	// line 1841
	if arg7 == nil {
		goto L_01cd
	}
	// line 1842
	v1 := errors.Is(arg7, arg8, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00d0
	}
	v2 := errors.Is(arg7, arg8, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_00ef
	}
L_00d0:
	// line 1843
	return
L_00ef:
	// line 1845
	// line 1841
	// line 1845
	goto L_0128
	// line 1841
L_0128:
	// line 1845
	if arg7 == nil {
		goto L_0148
	}
	goto L_014b
L_0148:
L_014b:
	// line 26
	v3 := fmt.errorf("%w: %w", 6, 2, arg7)
	_ = v3
	if v3 != nil {
		goto L_01b8
	}
	// line 31
	// line 65
	// line 1845
L_01b8:
	return
L_01cd:
	// line 1847
	// line 1850
	v4 := selectMatchingCredential(arg4, arg5)
	_ = v4
	// line 1851
	if arg4 != nil {
		goto L_04d9
	}
	// line 1850
	// line 1854
	if arg5 != nil {
		goto L_029a
	}
	v5 := r.isDeletedOffline(arg4, arg5)
	_ = v5
	if v5 != nil {
		goto L_04c6
	}
L_029a:
	// line 1857
	if arg2 != nil {
		goto L_04b1
	}
	// line 1860
	// line 94
	// line 72
	if 1 >= nil {
		goto L_02e6
	}
	// line 74
	v6 := sync.runtime_SemacquireRWMutexR(r, arg4, arg5)
	_ = v6
	// line 1861
L_02e6:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0317
	}
	// line 1862
	// line 122
	v7 := r.rUnlockSlow(-1, arg4, arg5)
	_ = v7
	// line 1863
	// line 1866
L_0317:
	// line 1838
	// line 1863
	v8 := r.isAccountAuthorizedForAutoCapture(r.store, arg5)
	_ = v8
	if v8 == nil {
		goto L_049e
	}
	// line 1866
	if r.store == nil {
		goto L_0481
	}
	// line 1869
	v9 := r.store.HasAccount(arg5)
	_ = v9
	if v9 == nil {
		goto L_0366
	}
	goto L_037a
L_0366:
	v10 := hasStoreRecordOnDisk(r.store, arg5)
	_ = v10
L_037a:
	// line 108
	v11 := r.store.saveAccount(v4, 1)
	_ = v11
	// line 1870
	if v11 == nil {
		goto L_0461
	}
	// line 1871
	// line 1870
	// line 1871
	goto L_03d1
	// line 1870
L_03d1:
	// line 1871
	if v11 == nil {
		goto L_03eb
	}
L_03eb:
	// line 26
	v12 := fmt.errorf("%w: %w", 6, 2)
	_ = v12
	if v12 != nil {
		goto L_044b
	}
	// line 31
	// line 65
	// line 1871
L_044b:
	return
L_0461:
	// line 1873
	return
L_0481:
	// line 1867
	return
L_049e:
	// line 1864
	return
L_04b1:
	// line 1858
	return
L_04c6:
	// line 1855
	return
L_04d9:
	// line 1852
	return
L_04e8:
	// line 1839
	return
	// line 1829
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).captureSessionWithCandidates.func1
// Source: internal/engines/antigravity/manager/account_manager.go:1847 (VA: 0x140632320, Size: 128 bytes)
func _AccountManager_captureSessionWithCandidates_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1847
	// line 1848
	v1 := arg0.shouldSkipStaleAppStorageFallback(arg1, arg2)
	_ = v1
	return
	// line 1847
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).resolveIdentityFromProbed
// Source: internal/engines/antigravity/manager/account_manager.go:1876 (VA: 0x14062d2c0, Size: 1728 bytes)
func (r *AccountManager) resolveIdentityFromProbed(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1876
	// line 1884
	if arg2 != nil {
		goto L_044f
	}
	// line 1888
	if arg4 == nil {
		goto L_0082
	}
	// line 1889
	goto L_0088
L_0082:
L_0088:
	// line 1891
	// line 1903
	goto L_0289
	// line 1884
	// line 1892
	// line 1895
	v1 := selectMatchingCredential(arg6)
	_ = v1
	// line 1896
	if 0 != nil {
		goto L_015c
	}
	// line 1900
	if 0 == nil {
		goto L_01e5
	}
L_015c:
	// line 1901
	if 0 < 0 {
		goto L_0178
	}
	goto L_01b5
L_0178:
	// line 1895
	// line 1901
L_01b5:
	goto L_03f0
L_01e5:
	// line 1900
	goto L_03f0
	// line 1895
	// line 1897
	v2 := arg6.isDeletedOffline()
	_ = v2
	if v2 == nil {
		goto L_0227
	}
	goto L_03f0
L_0227:
	// line 1898
	return
	// line 1903
	v3 := errors.Is()
	_ = v3
	// line 1905
	// line 1904
L_0289:
	// line 1903
	if v3 == nil {
		goto L_03ea
	}
	// line 1904
	v4 := errors.Is()
	_ = v4
	if v4 == nil {
		goto L_02ba
	}
	goto L_02e0
L_02ba:
	v5 := errors.Is()
	_ = v5
L_02e0:
	if v5 == nil {
		goto L_036d
	}
	// line 1905
	if 0 < 0 {
		goto L_0307
	}
	goto L_0326
L_0307:
L_0326:
	goto L_0366
L_0366:
	goto L_03e4
L_036d:
	// line 1907
	if 0 < 0 {
		goto L_038c
	}
	goto L_03ab
L_038c:
L_03ab:
L_03e4:
L_03ea:
	// line 1910
L_03f0:
	if 0 == nil {
		goto L_0428
	}
	// line 1913
	if 0 >= 0 {
		goto L_041d
	}
L_041d:
	// line 22
	// line 1913
	// line 22
	goto L_0488
L_0428:
	// line 1911
	return
L_044f:
	// line 1885
	return
L_046f:
	// line 22
	// line 23
	// line 22
L_0488:
	if "live" > nil {
		goto L_046f
	}
	// line 27
	if 0 == nil {
		goto L_0523
	}
	// line 1913
	// line 22
	// line 31
	// line 30
	// line 31
	goto L_0506
L_0506:
	// line 30
	// line 31
	// line 33
	goto L_054d
L_0523:
L_0527:
	// line 1913
	return
L_0546:
	// line 33
L_054d:
	if 0 <= nil {
		goto L_0639
	}
	// line 34
	// line 35
	// line 33
	// line 35
	// line 33
	// line 35
	goto L_0546
L_0639:
	// line 1913
	goto L_0527
	// line 1876
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).resolveIdentityFromProbed.func1
// Source: internal/engines/antigravity/manager/account_manager.go:1892 (VA: 0x1406323a0, Size: 128 bytes)
func _AccountManager_resolveIdentityFromProbed_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1892
	// line 1893
	v1 := arg0.shouldSkipStaleAppStorageFallback(arg1, arg2)
	_ = v1
	return
	// line 1892
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).captureSessionInternal
// Source: internal/engines/antigravity/manager/account_manager.go:1916 (VA: 0x14062d980, Size: 672 bytes)
func (r *AccountManager) captureSessionInternal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1916
	// line 1917
	if arg2 != nil {
		goto L_0254
	}
	// line 1920
	v1 := r.probeLiveIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1921
	if arg2 != nil {
		goto L_0241
	}
	// line 1924
	v2 := r.readCredentialCandidates(arg2, arg3, arg4, arg5)
	_ = v2
	// line 1926
	if arg2 == nil {
		goto L_00d3
	}
	goto L_01da
L_00d3:
	if arg3 == nil {
		goto L_00e6
	}
	goto L_01da
L_00e6:
	// line 1924
	// line 1927
	v3 := r.readFallbackLoginInfo(arg2, arg3, arg4)
	_ = v3
	// line 1928
	v4 := r.enrichCredentialCandidates(arg1, arg2, v2)
	_ = v4
	// line 1930
	// line 1928
	goto L_01da
	// line 1930
L_01da:
	v5 := r.captureSessionWithCandidates(arg1, arg2, v1)
	_ = v5
	// line 1931
	return
L_0241:
	// line 1922
	return
L_0254:
	// line 1918
	return
	// line 1916
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).CaptureCurrentSession
// Source: internal/engines/antigravity/manager/account_manager.go:1934 (VA: 0x14062dc20, Size: 288 bytes)
// Recovered signature: func() (string, error)
func (r *AccountManager) CaptureCurrentSession(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1934
	// line 1937
	// line 1934
	// line 1936
	v1 := r.mutate(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1937
	// line 1938
	return
	// line 1940
	// line 1941
	v2 := r.captureSessionInternal(1, arg4, arg5)
	_ = v2
	return
	return
	// line 1934
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).isAccountAuthorizedForAutoCapture
// Source: internal/engines/antigravity/manager/account_manager.go:1944 (VA: 0x14062dd40, Size: 512 bytes)
func (r *AccountManager) isAccountAuthorizedForAutoCapture(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1944
	// line 1945
	v1 := hasStoreRecordOnDisk(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00f6
	}
	// line 1948
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005e
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v2
	// line 1950
L_005e:
	// line 1949
	// line 1950
	goto L_00b6
L_00b6:
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00dd
	}
	// line 1951
	// line 122
	var recv3 any
	v3 := recv3.rUnlockSlow(-1, r, arg3, arg4, arg5)
	_ = v3
	// line 1961
L_00dd:
	// line 1952
	if r.discoveredStore == nil {
		goto L_0106
	}
	// line 1953
	v4 := r.discoveredStore.ListDiscoveredRecords(arg3, arg4, arg5)
	_ = v4
	if arg3 != nil {
		goto L_0101
	}
	// line 1954
	goto L_0120
L_00f6:
	// line 1946
	return
L_0101:
	// line 1961
L_0106:
	return
L_010c:
	// line 1954
L_0120:
	// line 1955
	if arg3 != nil {
		goto L_017f
	}
	// line 1954
	// line 1955
	goto L_018f
L_017f:
	v5 := strings.EqualFold(arg2, arg3, arg5)
	_ = v5
L_018f:
	if v5 == nil {
		goto L_010c
	}
	// line 1954
	// line 1955
	// line 1956
	return
	// line 1944
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.credentialErrorCode
// Source: internal/engines/antigravity/manager/account_manager.go:1968 (VA: 0x14062df40, Size: 320 bytes)
func credentialErrorCode(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1968
	// line 1970
	v1 := errors.Is(arg0, arg1, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0107
	}
	// line 1972
	v2 := errors.Is(arg0, arg1, arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_00f5
	}
	// line 1974
	v3 := errors.Is(arg0, arg1, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_00e3
	}
	// line 1976
	v4 := errors.Is(arg0, arg1, arg4, arg5)
	_ = v4
	if v4 != nil {
		goto L_00bf
	}
	v5 := errors.Is(arg0, arg1, arg4, arg5)
	_ = v5
	if v5 == nil {
		goto L_00d1
	}
L_00bf:
	// line 1977
	return
L_00d1:
	// line 1979
	return
L_00e3:
	// line 1975
	return
L_00f5:
	// line 1973
	return
L_0107:
	// line 1971
	return
	// line 1968
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).GetCurrentActiveEmail
// Source: internal/engines/antigravity/manager/account_manager.go:1983 (VA: 0x14062e080, Size: 96 bytes)
// Recovered signature: func(context.Context) (string, error)
func (r *AccountManager) GetCurrentActiveEmail(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1983
	// line 1984
	v1 := r.resolveActiveIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1985
	return
	// line 1983
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).resolveActiveIdentity
// Source: internal/engines/antigravity/manager/account_manager.go:1988 (VA: 0x14062e0e0, Size: 672 bytes)
func (r *AccountManager) resolveActiveIdentity(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1988
	// line 1989
	if arg2 != nil {
		goto L_0249
	}
	// line 1992
	v1 := r.probeLiveIdentity(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1993
	// line 1992
	// line 1996
	if arg2 != nil {
		goto L_0204
	}
	// line 1999
	v2 := r.readCredentialCandidates(arg3, arg4, arg5)
	_ = v2
	// line 2001
	if arg2 == nil {
		goto L_00d3
	}
	goto L_01ae
L_00d3:
	if arg3 == nil {
		goto L_00e6
	}
	goto L_01ae
L_00e6:
	// line 1999
	// line 2002
	v3 := r.readFallbackLoginInfo(arg3, arg4)
	_ = v3
	// line 2004
	v4 := r.enrichCredentialCandidates(arg1, arg2, v2)
	_ = v4
	// line 2006
L_01ae:
	v5 := r.resolveIdentityFromProbed(arg2, arg3, arg4)
	_ = v5
	// line 2007
	return
L_0204:
	// line 1997
	return
	// line 1994
	return
L_0249:
	// line 1990
	return
	// line 1988
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).GetAccountStates
// Source: internal/engines/antigravity/manager/account_manager.go:2011 (VA: 0x14062e380, Size: 96 bytes)
// Recovered signature: func(context.Context) (*AccountOverview, error)
func (r *AccountManager) GetAccountStates(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2011
	// line 2012
	v1 := r.SyncAndGetAccountStates(arg1, arg2, arg4, arg5)
	_ = v1
	return
	// line 2011
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SyncAndGetAccountStates
// Source: internal/engines/antigravity/manager/account_manager.go:2017 (VA: 0x14062e3e0, Size: 11072 bytes)
// Recovered signature: func(context.Context, bool) (*AccountOverview, error)
func (r *AccountManager) SyncAndGetAccountStates(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2017
	// line 2019
	// line 2017
	// line 2018
	v1 := r.read(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2019
	if arg3 != nil {
		goto L_0ee7
	}
	// line 2018
	// line 2022
	// line 2023
	// line 1297
	// line 181
	// line 2026
	v2 := new(struct{})
	_ = v2
	// line 2032
	v3 := r.probeLiveIdentity(v1, arg3, arg4, arg5)
	_ = v3
	// line 2033
	// line 2036
	v4 := r.readCredentialCandidates(arg3, arg4, arg5)
	_ = v4
	// line 2037
	// line 2041
	// line 2047
	// line 2041
	goto L_0335
	if arg3 == nil {
		goto L_0216
	}
	// line 2047
	// line 2041
	goto L_0335
L_0216:
	// line 2042
	v5 := r.readFallbackLoginInfo()
	_ = v5
	// line 2019
	// line 2043
	goto L_0277
	v6 := r.hasPendingUnauthCards(1)
	_ = v6
	// line 2044
	// line 2043
	// line 2044
L_0277:
	v7 := r.enrichCredentialCandidates(v1, v4)
	_ = v7
	// line 2048
	// line 2047
	// line 2044
	goto L_0335
	// line 2048
	// line 2047
L_0335:
	// line 2048
	// line 2047
	v8 := r.captureSessionWithCandidates(v1, v3)
	_ = v8
	// line 2050
	// line 2047
	// line 2053
	// line 2054
	goto L_04d4
L_04d4:
	goto L_04e2
	// line 2028
L_04e2:
	// line 2019
	// line 2056
	// line 2061
	// line 2056
	goto L_0571
	// line 2041
	// line 2056
	// line 2048
	// line 2056
	goto L_0571
	v9 := errors.Is(v3)
	_ = v9
	// line 2061
	// line 2019
	// line 2061
	// line 2028
	// line 2056
	goto L_0571
	// line 2061
L_0571:
	// line 2057
	goto L_05d7
	// line 2056
	// line 2057
	v10 := errors.Is(v3)
	_ = v10
	// line 2061
	// line 2019
	// line 2061
	// line 2028
	// line 2058
	// line 2057
	// line 2056
L_05d7:
	// line 2057
	if v10 == nil {
		goto L_080a
	}
	// line 2056
	// line 2057
	if 0 != nil {
		goto L_080a
	}
	// line 2058
	v11 := credentialErrorCode(v3)
	_ = v11
	// line 2028
	// line 2058
	// line 2028
	// line 2029
	// line 2028
	// line 2057
	// line 2028
	goto L_06c2
	// line 2057
L_06c2:
	// line 2028
	// line 2029
	goto L_0700
L_0700:
	v12 := fmt.Sprintf("%s: %v", 6, v2, 2, v3)
	_ = v12
	// line 2058
	// line 2029
	// line 2061
L_080a:
	v13 := r.resolveIdentityFromProbed(v3, arg3, arg4)
	_ = v13
	// line 2062
	// line 2065
	goto L_0969
L_0969:
	// line 2066
	// line 2067
	v14 := r.HasRunningCLI(v4, v13)
	_ = v14
	// line 2019
	// line 2068
	goto L_0a18
	// line 2041
	// line 2068
	// line 2048
	// line 2068
	goto L_0a18
	if arg3 == nil {
		goto L_09e9
	}
	goto L_0a18
L_09e9:
	v15 := errors.Is(arg3, arg4, v13)
	_ = v15
	// line 2028
	// line 2068
	goto L_0a18
L_0a18:
	// line 2069
	if arg3 != nil {
		goto L_0a29
	}
	goto L_0a6b
L_0a29:
	// line 2068
	// line 2069
	v16 := errors.Is(arg3, arg4, v13)
	_ = v16
	// line 2028
	// line 2069
	// line 2068
L_0a6b:
	// line 2069
	if v16 == nil {
		goto L_0c42
	}
	// line 2068
	// line 2069
	if 0 != nil {
		goto L_0c42
	}
	// line 2028
	// line 2069
	// line 2028
	// line 2069
	// line 2028
	goto L_0b0d
	// line 2069
L_0b0d:
	// line 2028
	// line 2029
	if arg3 == nil {
		goto L_0b4f
	}
	goto L_0b52
L_0b4f:
L_0b52:
	v17 := fmt.Sprintf("%s: %v", 6, 2)
	_ = v17
	// line 2070
	goto L_0c45
L_0c42:
	// line 2028
L_0c45:
	// line 2072
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0c7b
	}
	// line 74
	v18 := sync.runtime_SemacquireRWMutexR(r, 1, v17)
	_ = v18
	// line 2073
	// line 2028
L_0c7b:
	// line 2073
	// line 2074
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0cb7
	}
	// line 122
	var recv19 any
	v19 := recv19.rUnlockSlow(1, -1, r.store, r.discoveredStore, v17)
	_ = v19
L_0cb7:
	// line 2075
	// line 2076
	// line 830
	v20 := r.store.listAccounts(1, r.discoveredStore, v17)
	_ = v20
	// line 2077
	if 1 == nil {
		goto L_12a0
	}
	// line 830
	// line 2078
	goto L_0f27
	// line 2063
	return
	// line 2051
	return
	// line 2038
	return
	// line 2034
	return
	// line 2024
	return
L_0ee7:
	// line 2020
	return
L_0f1a:
	// line 2078
L_0f27:
	// line 2079
	v21 := hasStoreRecordOnDisk(r.store, 1, r.discoveredStore, v17)
	_ = v21
	if v21 == nil {
		goto L_0f1a
	}
	// line 2080
	goto L_0f1a
	// line 2028
	// line 2083
	// line 2028
	// line 2077
	// line 2028
	goto L_1141
	// line 2077
L_1141:
	// line 2028
	// line 2029
	if 1 == nil {
		goto L_1183
	}
	goto L_1186
L_1183:
L_1186:
	v22 := fmt.Sprintf("%s: %v", 6, 2, "Không đọc đầy đủ kho tài khoản")
	_ = v22
	// line 2085
	goto L_12a0
L_1288:
L_12a0:
	// line 2086
	v23 := strings.TrimSpace(v22, "Không đọc đầy đủ kho tài khoản")
	_ = v23
	v24 := strings.ToLower(v23, v22, "Không đọc đầy đủ kho tài khoản")
	_ = v24
	// line 2087
	v25 := r.store.GetAccountEnvelope(v24, v22, "Không đọc đầy đủ kho tài khoản")
	_ = v25
	// line 2088
	// line 2096
	goto L_135e
	goto L_135e
	goto L_135e
L_135e:
	// line 2099
	// line 2028
	// line 2099
	goto L_1288
	// line 2087
	// line 2089
	if r.storedSnapshot == nil {
		goto L_16c7
	}
	// line 2090
L_16c7:
	// line 2028
	// line 2092
	// line 2028
	// line 2088
	// line 2028
	goto L_1761
	// line 2088
L_1761:
	// line 2028
	// line 2029
	goto L_17a6
L_17a6:
	v26 := fmt.Sprintf("%s: %v", 6, 2, "Không đọc đầy đủ kho tài khoản")
	_ = v26
	// line 2093
	goto L_1288
	// line 2101
	// line 2102
	if r.discoveredStore == nil {
		goto L_1bef
	}
	// line 2103
	v27 := r.discoveredStore.ListDiscoveredRecords(v26, "Không đọc đầy đủ kho tài khoản")
	_ = v27
	// line 2104
	if v26 == nil {
		goto L_1bea
	}
	// line 2103
	// line 2105
	goto L_193b
L_192e:
L_193b:
	// line 2106
	v28 := r.discoveredStore.RecordMissing(v26, "Không đọc đầy đủ kho tài khoản")
	_ = v28
	if v28 != nil {
		goto L_192e
	}
	// line 2107
	goto L_192e
	// line 2028
	// line 2110
	// line 2028
	// line 2104
	// line 2028
	goto L_1a53
	// line 2104
L_1a53:
	// line 2028
	// line 2029
	if v26 == nil {
		goto L_1a95
	}
	goto L_1a98
L_1a95:
L_1a98:
	v29 := fmt.Sprintf("%s: %v", 6, 2, "Không đọc đầy đủ danh bạ Chrome")
	_ = v29
	// line 2112
	goto L_1bea
	// line 2113
	// line 2112
L_1bea:
L_1bef:
	// line 2116
	// line 2117
	goto L_1ca9
L_1c9c:
L_1ca9:
	// line 2118
	// line 2117
	// line 2119
	goto L_1c9c
	// line 2122
	goto L_1e9a
L_1e2d:
	// line 2123
	// line 2122
L_1e9a:
	// line 2123
	goto L_1e2d
	// line 2125
	// line 2126
	v30 := hasStoreRecordOnDisk(r.store, v13, "Không đọc đầy đủ danh bạ Chrome")
	_ = v30
	if v30 == nil {
		goto L_21ba
	}
	// line 2127
L_21ba:
	// line 2131
	goto L_226d
L_21f7:
	// line 2150
	// line 2131
L_226d:
	// line 2132
	// line 2131
	// line 2125
	// line 2132
	goto L_2334
	// line 2125
	// line 2132
	// line 2131
	// line 2132
	goto L_2334
L_2334:
	// line 2133
	goto L_2373
	v31 := hasStoreRecordOnDisk(r.store, "Không đọc đầy đủ danh bạ Chrome")
	_ = v31
	// line 2134
	// line 2133
L_2373:
	// line 2134
	// line 2135
	v32 := telemetry.NormalizeTier("Không đọc đầy đủ danh bạ Chrome")
	_ = v32
	// line 2132
	// line 2137
	if 0 == nil {
		goto L_269c
	}
	// line 2133
	// line 2137
	if v31 != nil {
		goto L_269c
	}
	// line 2138
	// line 2131
	// line 2139
	goto L_24a0
	goto L_24a0
	v33 := errors.Is(v3)
	_ = v33
	goto L_24a0
L_24a0:
	if 0 == nil {
		goto L_27a1
	}
	// line 2028
	// line 2141
	// line 2028
	// line 2139
	// line 2028
	// line 2057
	// line 2028
	goto L_2554
	// line 2057
L_2554:
	// line 2028
	// line 2029
	goto L_2599
L_2599:
	v34 := fmt.Sprintf("%s: %v", 6, 2)
	_ = v34
	// line 2139
	goto L_27a1
L_269c:
	// line 2143
	if 0 == 0 {
		goto L_26f9
	}
	// line 2144
	// line 2139
	// line 2150
	// line 2144
	goto L_27a1
L_26f9:
	// line 2145
	// line 2146
	// line 2139
	// line 2150
	// line 2146
	goto L_27a1
	// line 2148
	// line 2139
	// line 2150
L_27a1:
	// line 2131
	// line 2139
	// line 2150
	goto L_21f7
	// line 2152
	v35 := sort.Slice(1)
	_ = v35
	// line 2162
	// line 2165
	goto L_2944
L_2944:
	r.storedSnapshot = v19
	// line 2166
	var recv36 any
	v36 := recv36.Lock(1, r, v19)
	_ = v36
	// line 2167
	if r.trackedAccounts != 0 {
		goto L_29a8
	}
	// line 2168
	goto L_299e
L_299e:
	r.trackedAccounts = v36
	// line 2172
L_29a8:
	// line 2170
	goto L_2a16
	// line 2163
	return
L_2a0c:
	// line 2170
L_2a16:
	// line 2171
	// line 2170
	// line 2172
	// line 2176
	// line 2170
	// line 2172
	goto L_2a0c
	// line 2175
	var recv37 any
	v37 := recv37.Unlock(1, r)
	_ = v37
	// line 2176
	return
	return
	// line 2017
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/antigravity/manager.(*AccountManager).SyncAndGetAccountStates.func2
// Source: internal/engines/antigravity/manager/account_manager.go:2152 (VA: 0x140632420, Size: 320 bytes)
func _AccountManager_SyncAndGetAccountStates_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2152
	// line 2153
	if arg0 >= nil {
		goto L_011a
	}
	if arg1 >= nil {
		goto L_0115
	}
	// line 2154
	// line 2157
	// line 2160
	// line 2154
	// line 2157
	// line 2158
	return
	// line 2160
	return
	// line 2155
	return
L_0115:
	// line 2153
L_011a:
	// line 2152
	goto L_0000
	return
}
