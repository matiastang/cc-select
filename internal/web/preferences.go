package web

import (
	"encoding/json"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
	"net/http"
)

// handleMode 只管理全局默认模式。单个供应商的覆盖由供应商编辑接口处理。
func (h *apiHandler) handleMode(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		pr, err := prefs.Load()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		mode := pr.IsolationMode
		if mode == "" {
			mode = prefs.DefaultMode
		}
		writeJSON(w, http.StatusOK, map[string]any{"isolationMode": string(mode)})
	case http.MethodPut:
		var in struct {
			IsolationMode prefs.Mode `json:"isolationMode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}
		if !in.IsolationMode.Valid() || in.IsolationMode == "" {
			writeError(w, http.StatusBadRequest, "isolationMode must be settings-only, full or proxy")
			return
		}
		if err := config.UpdatePrefs(func(p *prefs.Prefs) { p.IsolationMode = in.IsolationMode }); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// 产品决策（2026-08-29）：keychain 迁移默认关闭，不再随 proxy 启用自动触发；
		// 显式开关见 /api/v1/keychain（GUI「保存到钥匙串」设置项）。
		writeJSON(w, http.StatusOK, map[string]any{"isolationMode": string(in.IsolationMode)})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleLanguage 处理 GET/PUT 显示语言偏好（~/.cc-select/prefs.json）。
//   - GET  → {"language": "en" | "zh"}（未设置时返回空串）
//   - PUT  → 同结构，设置语言。
func (h *apiHandler) handleLanguage(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		pr, err := prefs.Load()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"language": pr.NormalizeLanguage()})
	case http.MethodPut:
		var in struct {
			Language string `json:"language"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}
		l := i18n.NormalizeLocale(in.Language)
		if !i18n.IsSupportedLocale(string(l)) {
			writeError(w, http.StatusBadRequest, i18n.T("errors.web.invalidLanguage"))
			return
		}
		if err := config.UpdatePrefs(func(p *prefs.Prefs) { p.Language = string(l) }); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		i18n.SetLocale(l)
		writeJSON(w, http.StatusOK, map[string]any{"language": string(l)})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
