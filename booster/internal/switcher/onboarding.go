package switcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var appStorageMu sync.Mutex

// DefaultAppStoragePath returns the path to Antigravity's main-process app_storage.json file.
func DefaultAppStoragePath() string {
	appData := strings.TrimSpace(os.Getenv("APPDATA"))
	if appData == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			appData = filepath.Join(home, "AppData", "Roaming")
		}
	}
	if appData == "" {
		return ""
	}
	return filepath.Join(appData, "Antigravity", "app_storage.json")
}

// ReadAppStorageOnboardingEmail reads agy.onboarding.lastLoginUsername (or legacy jetski.onboarding.lastLoginUsername)
// from app_storage.json without modifying the file.
func ReadAppStorageOnboardingEmail(storagePath string) string {
	pathTrim := strings.TrimSpace(storagePath)
	if pathTrim == "" {
		return ""
	}
	appStorageMu.Lock()
	defer appStorageMu.Unlock()

	raw, err := os.ReadFile(pathTrim)
	if err != nil {
		return ""
	}
	var items map[string]any
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return ""
	}
	for _, key := range []string{"agy.onboarding.lastLoginUsername", "jetski.onboarding.lastLoginUsername"} {
		if v, ok := items[key].(string); ok {
			if em := strings.ToLower(strings.TrimSpace(v)); em != "" && strings.Contains(em, "@") {
				return em
			}
		}
	}
	return ""
}

// SyncAppStorageOnboardingEmail atomically updates agy.onboarding.lastLoginUsername and
// agy.onboarding.lastLoginIsGcpTos in app_storage.json while preserving all other keys intact.
func SyncAppStorageOnboardingEmail(storagePath string, email string) (bool, error) {
	pathTrim := strings.TrimSpace(storagePath)
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if pathTrim == "" || normEmail == "" || !strings.Contains(normEmail, "@") {
		return false, nil
	}

	appStorageMu.Lock()
	defer appStorageMu.Unlock()

	items := map[string]any{}
	if raw, err := os.ReadFile(pathTrim); err == nil {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed != "" {
			if uErr := json.Unmarshal([]byte(trimmed), &items); uErr != nil || items == nil {
				return false, errors.New("app_storage.json không phải đối tượng JSON hợp lệ")
			}
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}

	curUser, _ := items["agy.onboarding.lastLoginUsername"].(string)
	curTos, _ := items["agy.onboarding.lastLoginIsGcpTos"].(string)
	_, hasLegacyUser := items["jetski.onboarding.lastLoginUsername"]
	_, hasLegacyTos := items["jetski.onboarding.lastLoginIsGcpTos"]

	if curUser == normEmail && curTos == "false" && !hasLegacyUser && !hasLegacyTos {
		return false, nil
	}

	items["agy.onboarding.lastLoginUsername"] = normEmail
	items["agy.onboarding.lastLoginIsGcpTos"] = "false"
	delete(items, "jetski.onboarding.lastLoginUsername")
	delete(items, "jetski.onboarding.lastLoginIsGcpTos")

	encoded, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return false, err
	}

	dir := filepath.Dir(pathTrim)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}

	tmpPath := fmt.Sprintf("%s.booster.%d.%d.tmp", pathTrim, os.Getpid(), time.Now().UnixNano())
	if err := os.WriteFile(tmpPath, encoded, 0o644); err != nil {
		return false, err
	}

	var renameErr error
	for _, delay := range []time.Duration{0, 50 * time.Millisecond, 100 * time.Millisecond, 180 * time.Millisecond} {
		if delay > 0 {
			time.Sleep(delay)
		}
		if rErr := os.Rename(tmpPath, pathTrim); rErr == nil {
			return true, nil
		} else {
			renameErr = rErr
		}
	}
	_ = os.Remove(tmpPath)
	if wErr := os.WriteFile(pathTrim, encoded, 0o644); wErr == nil {
		return true, nil
	}
	return false, renameErr
}
