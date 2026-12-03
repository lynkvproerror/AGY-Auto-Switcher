package switcher

import (
	"encoding/json"
	"fmt"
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

// Config holds dynamic runtime settings for the Pure-Go account switcher.
type Config struct {
	AutoSwitchEnabled   bool    `json:"auto_switch_enabled"`
	QuotaThreshold      float64 `json:"quota_threshold"`
	LowCreditsThreshold int     `json:"low_credits_threshold"`
	PreferHighWeekly    bool    `json:"prefer_high_weekly"`
	PreferUltra         bool    `json:"prefer_ultra"`
	SmartBurnRate       bool    `json:"smart_burn_rate"`
	LastMileDrain       bool    `json:"last_mile_drain"`
	QuotaPoolMode       string  `json:"quota_pool_mode"`
	AutoResumeStalled   bool    `json:"auto_resume_stalled"`
	AutoPrimeTimers     bool    `json:"auto_prime_timers"`
	PreWarm5hCount      int     `json:"pre_warm_5h_count"`
	PollIntervalSec     int     `json:"poll_interval_sec"`
}

// DefaultConfig returns the standard Pure-Go switcher configuration (20% threshold, Smart Burn-Rate + Last-Mile Drain + Auto Prime Timers enabled, auto pool).
func DefaultConfig() Config {
	return Config{
		AutoSwitchEnabled:   true,
		QuotaThreshold:      0.20,
		LowCreditsThreshold: 50,
		PreferHighWeekly:    true,
		PreferUltra:         true,
		SmartBurnRate:       true,
		LastMileDrain:       true,
		QuotaPoolMode:       PoolModeAuto,
		AutoResumeStalled:   true,
		AutoPrimeTimers:     true,
		PreWarm5hCount:      3,
		PollIntervalSec:     180,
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
	if c.QuotaThreshold < 0.02 {
		c.QuotaThreshold = 0.02
	} else if c.QuotaThreshold > 0.95 {
		c.QuotaThreshold = 0.95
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
	norm := normalizeConfig(next)

	cs.mu.Lock()
	cs.cfg = norm
	path := cs.path
	cs.mu.Unlock()

	if path != "" {
		if err := writeJSONAtomicFile(path, norm); err != nil {
			return norm, err
		}
	}
	return norm, nil
}

func writeJSONAtomicFile(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp.%d", path, time.Now().UnixNano())
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
