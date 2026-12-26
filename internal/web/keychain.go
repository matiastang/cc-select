package web

import (
	"encoding/json"
	"fmt"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/secrets"
	"net/http"
	"strings"
)

// migrateSecretsFn 是存量批量迁移的注入点：生产用系统 keychain，测试换 FakeStore。
var migrateSecretsFn = func(cfg *config.Config) (int, []string) {
	return secrets.MigrateAll(secrets.New(), cfg)
}

var providerStore = secrets.New

// handleKeychain 是钥匙串开关（产品决策 2026-08-29：默认关闭，显式开启才迁移）。
//   - GET → {"enabled": bool}
//   - PUT {"enabled": true} → 存偏好 + 存量明文一次性迁移，响应附 {migrated, failed}
//   - PUT {"enabled": false} → 仅存偏好（已占位化的条目不自动回迁，重新保存明文即恢复）
func (h *apiHandler) handleKeychain(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		pr, err := prefs.Load()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"enabled": pr.KeychainEnabled})
	case http.MethodPut:
		var in struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}
		release, err := config.Lock()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer release()
		pr, err := prefs.Load()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n := 0
		if in.Enabled {
			n, err = migrateKeychainConfig()
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		pr.KeychainEnabled = in.Enabled
		if err := prefs.Save(pr); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"enabled": in.Enabled, "migrated": n, "failed": []string{}})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func migrateKeychainConfig() (int, error) {
	cfg, err := config.Load()
	if err != nil {
		return 0, err
	}
	n, failed := migrateSecretsFn(cfg)
	if len(failed) > 0 {
		return 0, fmt.Errorf("keychain migration failed: %s", strings.Join(failed, ", "))
	}
	return n, config.Save(cfg)
}
