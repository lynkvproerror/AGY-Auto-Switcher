// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/updater/types.go).
package updater

import (
	"fmt"
)

type Status string

type InstallMode string

type RegistryLookupFunc any

// HTTPStatusError size=32 bytes
type HTTPStatusError struct {
	URL        string        // +0x0
	StatusCode int           // +0x10
	RetryAfter time.Duration // +0x18
}

// GitHubAsset size=40 bytes
type GitHubAsset struct {
	Name               string `json:"name"`                 // +0x0
	BrowserDownloadURL string `json:"browser_download_url"` // +0x10
	Size               int64  `json:"size"`                 // +0x20
}

// extractFS size=40 bytes
type extractFS struct {
	lstat        func(string) (fs.FileInfo, error)  // +0x0
	readlink     func(string) (string, error)       // +0x8
	symlink      func(string, string) error         // +0x10
	evalSymlinks func(string) (string, error)       // +0x18
	walkDir      func(string, fs.WalkDirFunc) error // +0x20
}

// GitHubRelease size=80 bytes
type GitHubRelease struct {
	TagName    string        `json:"tag_name"`   // +0x0
	Name       string        `json:"name"`       // +0x10
	Draft      bool          `json:"draft"`      // +0x20
	Prerelease bool          `json:"prerelease"` // +0x21
	HTMLURL    string        `json:"html_url"`   // +0x28
	Assets     []GitHubAsset `json:"assets"`     // +0x38
}

// SemVer size=40 bytes
type SemVer struct {
	Major int    // +0x0
	Minor int    // +0x8
	Patch int    // +0x10
	Raw   string // +0x18
}

// ApplyMSIRequest size=128 bytes
type ApplyMSIRequest struct {
	TargetVersion      string             // +0x0
	StagedMSIPath      string             // +0x10
	TempLogPath        string             // +0x20
	InstallRoot        string             // +0x30
	ParentPID          int                // +0x40
	MsiExecPath        string             // +0x48
	RelaunchExePath    string             // +0x58
	WaitTimeoutSeconds int                // +0x68
	ReleaseLock        func()             // +0x70
	LaunchHelper       func(string) error // +0x78
}

// ApplyArchiveRequest size=144 bytes
type ApplyArchiveRequest struct {
	Mode            InstallMode                             // +0x0
	TargetVersion   string                                  // +0x10
	StagedArchive   string                                  // +0x20
	InstallRoot     string                                  // +0x30
	ExecutablePath  string                                  // +0x40
	StagingDir      string                                  // +0x50
	RelaunchExePath string                                  // +0x60
	ReleaseLock     func()                                  // +0x70
	LaunchApp       func(InstallMode, string, string) error // +0x78
	writableCheck   func(string) bool                       // +0x80
	beforeSwapNew   func(string, string) error              // +0x88
}

// State size=208 bytes
type State struct {
	Status              Status      // +0x0
	Mode                InstallMode // +0x10
	CurrentVersion      string      // +0x20
	LatestVersion       string      // +0x30
	StagedPath          string      // +0x40
	InstallRoot         string      // +0x50
	AssetName           string      // +0x60
	ReleaseURL          string      // +0x70
	LastCheckedAt       time.Time   // +0x80
	LastError           string      // +0x98
	Ready               bool        // +0xa8
	ConsecutiveFailures int         // +0xb0
	NextCheckAt         time.Time   // +0xb8
}

// Config size=264 bytes
type Config struct {
	CurrentVersion      string                                    // +0x0
	LatestReleaseURL    string                                    // +0x10
	HTTPClient          *http.Client                              // +0x20
	ExecutablePath      string                                    // +0x28
	LocalAppDataDir     string                                    // +0x38
	MSIRegistrySubKey   string                                    // +0x48
	RegistryLookup      RegistryLookupFunc                        // +0x58
	InitialDelay        time.Duration                             // +0x60
	SkipInitialDelay    bool                                      // +0x68
	CheckInterval       time.Duration                             // +0x70
	MaxParentWalk       int                                       // +0x78
	MinMSISize          int64                                     // +0x80
	MinArchiveSize      int64                                     // +0x88
	SkipDevRepoGuard    bool                                      // +0x90
	OnStateChange       func(State)                               // +0x98
	APITimeout          time.Duration                             // +0xa0
	DownloadTimeout     time.Duration                             // +0xa8
	DownloadIdleTimeout time.Duration                             // +0xb0
	RetryBackoffs       []time.Duration                           // +0xb8
	MaxRetryDelay       time.Duration                             // +0xd0
	DisableRetryJitter  bool                                      // +0xd8
	LogDir              string                                    // +0xe0
	DisableFileLog      bool                                      // +0xf0
	ApplyMSI            func(ApplyMSIRequest) (string, error)     // +0xf8
	ApplyArchive        func(ApplyArchiveRequest) (string, error) // +0x100
}

// Symbol: as-auto-switcher/updater.InstallMode.IsAutoUpdatable
// Source: updater/types.go:24 (VA: 0x140a69fc0, Size: 128 bytes)
// Recovered signature: func() bool
func (r InstallMode) IsAutoUpdatable(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 24
	// line 25
	if arg1 != 3 {
		goto L_0018
	}
L_0018:
	if arg1 != 11 {
		goto L_0042
	}
	goto L_006d
L_0042:
	if arg1 != 13 {
		goto L_006b
	}
	goto L_006d
L_006b:
L_006d:
	return
}

// Symbol: as-auto-switcher/updater.InstallMode.IsArchiveMode
// Source: updater/types.go:29 (VA: 0x140a6a040, Size: 96 bytes)
// Recovered signature: func() bool
func (r InstallMode) IsArchiveMode(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 29
	// line 30
	if arg1 != 11 {
		goto L_002f
	}
	goto L_0059
L_002f:
	if arg1 != 13 {
		goto L_0057
	}
	goto L_0059
L_0057:
L_0059:
	return
}

// Symbol: as-auto-switcher/updater.(*HTTPStatusError).Error
// Source: updater/types.go:116 (VA: 0x140a6a0a0, Size: 128 bytes)
// Recovered signature: func() string
func (r *HTTPStatusError) Error(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 116
	// line 117
	if r == nil {
		goto L_0059
	}
	// line 120
	v1 := fmt.Sprintf("HTTP request returned status %d", 31, 1, arg5)
	_ = v1
	return
L_0059:
	// line 118
	return
	// line 116
	goto L_0000
	return
}
