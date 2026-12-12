package switcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// QuotaPoolMode controls which model family quota pool governs automatic switching and candidate ranking.
const (
	PoolModeAuto   = "auto"
	PoolModeGemini = "gemini"
	PoolModeClaude = "claude"
	PoolModeBoth   = "both"
)

// Canonical subscription tier group identifiers exposed for per-tier enable/disable controls.
const (
	TierGroupUltra = "ULTRA"
	TierGroupPro   = "PRO"
	TierGroupTrial = "TRIAL"
	TierGroupFree  = "FREE"
)

// CanonicalTierGroup maps raw Cloud Code / stored tier names into the 4 Control Center tier groups.
func CanonicalTierGroup(tier string) string {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case "ULTRA", "ENTERPRISE":
		return TierGroupUltra
	case "PRO_TRIAL", "TRIAL":
		return TierGroupTrial
	case "FREE":
		return TierGroupFree
	default:
		return TierGroupPro
	}
}

// DefaultWeeklyQuotaThreshold is the recommended deep-drain threshold (2%) for the 7-day Weekly quota window
// when separated from the short-term 5-hour (QuotaThreshold) window.
const DefaultWeeklyQuotaThreshold = 0.02

// Config holds dynamic runtime settings for the Pure-Go account switcher.
// QuotaThreshold governs the short-term 5-hour (Hourly) quota window across all accounts, while
// WeeklyQuotaThreshold governs the 7-day Weekly quota window independently across all accounts (0 = inherit QuotaThreshold).
type Config struct {
	AutoSwitchEnabled    bool    `json:"auto_switch_enabled"`
	QuotaThreshold       float64 `json:"quota_threshold"`
	WeeklyQuotaThreshold float64 `json:"weekly_quota_threshold,omitempty"`
	LowCreditsThreshold  int     `json:"low_credits_threshold"`
	PreferHighWeekly     bool    `json:"prefer_high_weekly"`
	PreferUltra          bool    `json:"prefer_ultra"`
	AllowUltra           bool    `json:"allow_ultra"`
	AllowPro             bool    `json:"allow_pro"`
	AllowTrial           bool    `json:"allow_trial"`
	AllowFree            bool    `json:"allow_free"`
	TiersConfigured      bool    `json:"tiers_configured,omitempty"`
	SmartBurnRate        bool    `json:"smart_burn_rate"`
	LastMileDrain        bool    `json:"last_mile_drain"`
	QuotaPoolMode        string  `json:"quota_pool_mode"`
	AutoResumeStalled    bool    `json:"auto_resume_stalled"`
	AutoPrimeTimers      bool    `json:"auto_prime_timers"`
	PreWarm5hCount       int     `json:"pre_warm_5h_count"`
	PollIntervalSec      int     `json:"poll_interval_sec"`
}

// DefaultConfig returns the standard Pure-Go switcher configuration (20% 5-hour threshold, unset WeeklyQuotaThreshold inheriting 5h until separated, Smart Burn-Rate + Last-Mile Drain + Auto Prime Timers enabled, auto pool).
func DefaultConfig() Config {
	return Config{
		AutoSwitchEnabled:   true,
		QuotaThreshold:      0.20,
		LowCreditsThreshold: 50,
		PreferHighWeekly:    true,
		PreferUltra:         true,
		AllowUltra:          true,
		AllowPro:            true,
		AllowTrial:          true,
		AllowFree:           true,
		TiersConfigured:     true,
		SmartBurnRate:       true,
		LastMileDrain:       true,
		QuotaPoolMode:       PoolModeAuto,
		AutoResumeStalled:   true,
		AutoPrimeTimers:     true,
		PreWarm5hCount:      3,
		PollIntervalSec:     180,
	}
}

// EffectiveFiveHourThreshold returns the clamped short-term 5-hour (Hourly) quota switch threshold (2%..95%, defaulting to 20%),
// applied uniformly across all accounts regardless of subscription tier.
func (c Config) EffectiveFiveHourThreshold() float64 {
	base := c.QuotaThreshold
	if base <= 0 {
		base = 0.20
	}
	if base < 0.02 {
		return 0.02
	}
	if base > 0.95 {
		return 0.95
	}
	return base
}

// EffectiveWeeklyThreshold returns the clamped 7-day Weekly quota switch threshold (1%..95%) when WeeklyQuotaThreshold
// is configured, or inherits EffectiveFiveHourThreshold() when WeeklyQuotaThreshold is unset (0). Applied uniformly across all accounts.
func (c Config) EffectiveWeeklyThreshold() float64 {
	if c.WeeklyQuotaThreshold < 0 {
		return 0.01
	}
	if c.WeeklyQuotaThreshold > 0 {
		if c.WeeklyQuotaThreshold < 0.01 {
			return 0.01
		}
		if c.WeeklyQuotaThreshold > 0.95 {
			return 0.95
		}
		return c.WeeklyQuotaThreshold
	}
	return c.EffectiveFiveHourThreshold()
}

// IsTierEnabled reports whether accounts belonging to tier ("ULTRA", "PRO", "PRO_TRIAL"/"TRIAL", "FREE")
// are currently allowed to participate in candidate selection and automatic switching.
// Uninitialized Go Config{} struct literals (where TiersConfigured and all 4 Allow* fields are false)
// default to allowing all 4 tiers for backward compatibility.
func (c Config) IsTierEnabled(tier string) bool {
	if !c.TiersConfigured && !c.AllowUltra && !c.AllowPro && !c.AllowTrial && !c.AllowFree {
		return true
	}
	switch CanonicalTierGroup(tier) {
	case TierGroupUltra:
		return c.AllowUltra
	case TierGroupTrial:
		return c.AllowTrial
	case TierGroupFree:
		return c.AllowFree
	default:
		return c.AllowPro
	}
}

func normalizePoolMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case PoolModeGemini:
		return PoolModeGemini
	case PoolModeClaude, "3p":
		return PoolModeClaude
	case PoolModeBoth, "all":
		return PoolModeBoth
	default:
		return PoolModeAuto
	}
}

func normalizeConfig(c Config) Config {
	if !c.TiersConfigured && !c.AllowUltra && !c.AllowPro && !c.AllowTrial && !c.AllowFree {
		c.AllowUltra = true
		c.AllowPro = true
		c.AllowTrial = true
		c.AllowFree = true
		c.TiersConfigured = true
	} else if c.AllowUltra || c.AllowPro || c.AllowTrial || c.AllowFree {
		c.TiersConfigured = true
	}
	if c.QuotaThreshold < 0.02 {
		c.QuotaThreshold = 0.02
	} else if c.QuotaThreshold > 0.95 {
		c.QuotaThreshold = 0.95
	}
	if c.WeeklyQuotaThreshold < 0 || (c.WeeklyQuotaThreshold > 0 && c.WeeklyQuotaThreshold < 0.01) {
		c.WeeklyQuotaThreshold = 0.01
	} else if c.WeeklyQuotaThreshold > 0.95 {
		c.WeeklyQuotaThreshold = 0.95
	}
	if c.LowCreditsThreshold < 0 {
		c.LowCreditsThreshold = 0
	} else if c.LowCreditsThreshold > 10000 {
		c.LowCreditsThreshold = 10000
	}
	c.QuotaPoolMode = normalizePoolMode(c.QuotaPoolMode)
	if c.PreWarm5hCount < 0 {
		c.PreWarm5hCount = 0
	} else if c.PreWarm5hCount > 10 {
		c.PreWarm5hCount = 10
	}
	if c.PollIntervalSec < 30 {
		c.PollIntervalSec = 30
	} else if c.PollIntervalSec > 3600 {
		c.PollIntervalSec = 3600
	}
	return c
}

// ConfigStore manages thread-safe reading and atomic JSON persistence of Config.
type ConfigStore struct {
	mu   sync.RWMutex
	path string
	cfg  Config
}

// NewConfigStore loads switcher configuration from path if present, otherwise initializes DefaultConfig.
func NewConfigStore(path string) *ConfigStore {
	cs := &ConfigStore{
		path: path,
		cfg:  DefaultConfig(),
	}
	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			loaded := DefaultConfig()
			if json.Unmarshal(raw, &loaded) == nil {
				var legacy struct {
					Quota  *float64 `json:"quota_threshold"`
					Weekly *float64 `json:"weekly_quota_threshold"`
					FiveHr *float64 `json:"five_hour_quota_threshold"`
					Ultra  *float64 `json:"ultra_quota_threshold"`
				}
				if json.Unmarshal(raw, &legacy) == nil {
					if legacy.Quota == nil && legacy.FiveHr != nil {
						loaded.QuotaThreshold = *legacy.FiveHr
					}
					if legacy.Weekly != nil {
						if *legacy.Weekly <= 0 {
							loaded.WeeklyQuotaThreshold = 0.01
						} else {
							loaded.WeeklyQuotaThreshold = *legacy.Weekly
						}
					} else if legacy.Ultra != nil && *legacy.Ultra > 0 {
						loaded.WeeklyQuotaThreshold = *legacy.Ultra
					}
				}
				cs.cfg = normalizeConfig(loaded)
			}
		}
	}
	return cs
}

// Get returns a snapshot of the active runtime configuration.
func (cs *ConfigStore) Get() Config {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.cfg
}

// Update validates, applies, and persists a new configuration to disk atomically.
func (cs *ConfigStore) Update(next Config) (Config, error) {
	return cs.Modify(func(_ Config) Config {
		return next
	})
}

// Modify atomically reads, transforms, validates, and persists Config under a single exclusive lock.
func (cs *ConfigStore) Modify(fn func(Config) Config) (Config, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	norm := normalizeConfig(fn(cs.cfg))
	cs.cfg = norm
	if cs.path != "" {
		if err := writeJSONAtomicFile(cs.path, norm); err != nil {
			return norm, err
		}
	}
	return norm, nil
}

func writeJSONAtomicFile(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if lastErr = os.Rename(tmp, path); lastErr == nil {
			return nil
		}
		time.Sleep(time.Duration(attempt+1) * 5 * time.Millisecond)
	}
	_ = os.Remove(tmp)
	return lastErr
}
