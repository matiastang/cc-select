package web

import (
	"encoding/json"
	"errors"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/secrets"
	"maps"
	"net/http"
)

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
		pr.KeychainEnabled = in.Enabled
		n, err := saveKeychainPreference(pr)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"enabled": in.Enabled, "migrated": n, "failed": []string{}})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// Caller holds config.Lock. Do not remove a new reference while a published
// declaration might still use it, even if the second filesystem write fails.
func saveKeychainPreference(pr *prefs.Prefs) (int, error) {
	if !pr.KeychainEnabled {
		return 0, prefs.Save(pr)
	}
	old, err := config.Load()
	if err != nil {
		return 0, err
	}
	next := config.Config{Providers: maps.Clone(old.Providers)}
	pending := secrets.Pending{Store: providerStore()}
	for id, p := range next.Providers {
		p.Env, err = pending.Protect(id, p.Env)
		if err != nil {
			return 0, pending.Abort(err)
		}
		next.Providers[id] = p
	}
	if pending.Count() == 0 {
		return 0, prefs.Save(pr)
	}
	if err = config.Save(&next); err != nil {
		return 0, pending.Abort(err)
	}
	if err = prefs.Save(pr); err != nil {
		if rollback := config.Save(old); rollback != nil {
			return 0, errors.Join(err, rollback)
		}
		return 0, pending.Abort(err)
	}
	return pending.Count(), nil
}
