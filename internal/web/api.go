package web

import (
	"encoding/json"
	"fmt"
	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/presets"
	"net/http"
	"strings"
)

// apiHandler 持有依赖，处理 /api/v1/* 路由。
type apiHandler struct {
	resolveCLI func() (string, error)
	// presetOpts 是预设源解析的注入点：生产 nil（DefaultOptions：锁定远端地址），
	// 测试注入 httptest 地址（hermetic，不触网）。
	presetOpts func() *presets.ResolveOptions
}

func newAPIHandler() *apiHandler { return &apiHandler{} }

func (h *apiHandler) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/providers", h.handleProvidersCollection)
	mux.HandleFunc("/api/v1/providers/probe", h.handleProvidersProbe)
	mux.HandleFunc("/api/v1/usage/", h.handleUsage)
	mux.HandleFunc("/api/v1/providers/", h.handleProviderItem)
	mux.HandleFunc("/api/v1/presets", h.handlePresetsCollection)
	mux.HandleFunc("/api/v1/remote-presets", h.handleRemotePresets)
	mux.HandleFunc("/api/v1/presets/", h.handlePresetItem)
	mux.HandleFunc("/api/v1/presets/refresh", h.handlePresetsRefresh)
	mux.HandleFunc("/api/v1/mode", h.handleMode)
	mux.HandleFunc("/api/v1/language", h.handleLanguage)
	mux.HandleFunc("/api/v1/shell-integration", h.handleShellIntegration)
	mux.HandleFunc("/api/v1/shell-integration/install", h.handleShellIntegrationInstall)
	mux.HandleFunc("/api/v1/update/check", h.handleUpdateCheck)
	mux.HandleFunc("/api/v1/update", h.handleUpdateRun)
	mux.HandleFunc("/api/v1/routes", h.handleRoutes)
	mux.HandleFunc("/api/v1/router/ensure", h.handleRouterEnsure)
	mux.HandleFunc("/api/v1/keychain", h.handleKeychain)
	return mux
}

// handleProvidersCollection 处理 GET（列）和 POST（建）。
func (h *apiHandler) handleProvidersCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listProviders(w, r)
	case http.MethodPost:
		h.createProvider(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleProviderItem 处理 GET/PUT/DELETE 单个 provider。
func (h *apiHandler) handleProviderItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/providers/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing provider id")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getProvider(w, r, id)
	case http.MethodPut:
		h.updateProvider(w, r, id)
	case http.MethodDelete:
		h.deleteProvider(w, r, id)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *apiHandler) listProviders(w http.ResponseWriter, _ *http.Request) {
	a, err := app.New()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := map[string]providerDTO{}
	for id, p := range a.Config.Providers {
		out[id] = toDTO(p)
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": out})
}

func lockedApp() (*app.App, func(), error) {
	release, err := config.Lock()
	if err != nil {
		return nil, nil, err
	}
	a, err := app.New()
	if err != nil {
		release()
		return nil, nil, err
	}
	a.Prefs, err = prefs.Load()
	if err != nil {
		release()
		return nil, nil, err
	}
	a.Secrets = providerStore()
	return a, release, nil
}

func (h *apiHandler) createProvider(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID            string            `json:"id"`
		Name          string            `json:"name"`
		Preset        string            `json:"preset,omitempty"`
		APIKey        string            `json:"apiKey,omitempty"`
		Overrides     map[string]string `json:"overrides,omitempty"`
		APIFormat     string            `json:"apiFormat,omitempty"`
		AuthField     string            `json:"authField,omitempty"`
		Settings      json.RawMessage   `json:"settings,omitempty"`
		IsolationMode prefs.Mode        `json:"isolationMode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if in.ID == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	// 校验 id 合法（防路径穿越）——id 来自请求体，会拼进 profile 目录路径。
	if err := config.ValidateID(in.ID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.Name == "" {
		in.Name = in.ID
	}
	if !in.IsolationMode.Valid() {
		writeError(w, http.StatusBadRequest, "isolationMode must be empty, settings-only, full or proxy")
		return
	}

	data, err := resolveProviderSettings(in.Preset, in.APIKey, in.Overrides, in.APIFormat, in.AuthField, in.Settings)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	a, release, err := lockedApp()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if a.Config.HasID(in.ID) {
		writeError(w, http.StatusConflict, "provider already exists")
		return
	}
	envSaved, aerr := providerEnv(data)
	if aerr != nil {
		writeError(w, http.StatusBadRequest, aerr.Error())
		return
	}
	provider := config.Provider{
		ID:            in.ID,
		Name:          in.Name,
		Env:           envSaved,
		IsolationMode: in.IsolationMode,
		PresetID:      in.Preset,
		APIFormat:     in.APIFormat,
		AuthField:     in.AuthField,
	}
	if err := a.SaveProvider(provider, data); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, toDetailDTO(a.Config.Providers[in.ID], in.ID))
}

func (h *apiHandler) getProvider(w http.ResponseWriter, _ *http.Request, id string) {
	a, release, err := lockedApp()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	p, ok := a.Config.Providers[id]
	if !ok {
		writeError(w, http.StatusNotFound, "provider not found")
		return
	}
	writeJSON(w, http.StatusOK, toDetailDTO(p, id))
}

func (h *apiHandler) updateProvider(w http.ResponseWriter, r *http.Request, id string) {
	// 官方 provider 使用系统默认配置、不建 profile，写 settings 会被 EnsureRaw 静默丢弃。
	// 故在 API 层明确拒绝，避免"看似保存成功、实则丢失"的误导（前端也禁用了编辑入口）。
	if id == config.OfficialProviderID {
		writeError(w, http.StatusBadRequest, i18n.T("errors.web.officialSettings"))
		return
	}
	var in struct {
		Revision      string            `json:"revision"`
		Name          string            `json:"name"`
		Preset        string            `json:"preset,omitempty"`
		APIKey        string            `json:"apiKey,omitempty"`
		Overrides     map[string]string `json:"overrides,omitempty"`
		APIFormat     string            `json:"apiFormat,omitempty"`
		AuthField     string            `json:"authField,omitempty"`
		Settings      json.RawMessage   `json:"settings,omitempty"`
		IsolationMode prefs.Mode        `json:"isolationMode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if !in.IsolationMode.Valid() {
		writeError(w, http.StatusBadRequest, "isolationMode must be empty, settings-only, full or proxy")
		return
	}
	if in.Name == "" {
		in.Name = id
	}

	data, err := resolveProviderSettings(in.Preset, in.APIKey, in.Overrides, in.APIFormat, in.AuthField, in.Settings)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	a, release, err := lockedApp()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if _, ok := a.Config.Providers[id]; !ok {
		writeError(w, http.StatusNotFound, "provider not found")
		return
	}
	if in.Revision != "" && in.Revision != toDetailDTO(a.Config.Providers[id], id).Revision {
		writeError(w, http.StatusConflict, "provider changed since editing began")
		return
	}
	envSaved, aerr := providerEnv(data)
	if aerr != nil {
		writeError(w, http.StatusBadRequest, aerr.Error())
		return
	}
	provider := config.Provider{
		ID:            id,
		Name:          in.Name,
		Env:           envSaved,
		IsolationMode: in.IsolationMode,
		PresetID:      in.Preset,
		APIFormat:     in.APIFormat,
		AuthField:     in.AuthField,
	}
	if err := a.SaveProvider(provider, data); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toDetailDTO(a.Config.Providers[id], id))
}

func (h *apiHandler) deleteProvider(w http.ResponseWriter, _ *http.Request, id string) {
	if id == config.OfficialProviderID {
		writeError(w, http.StatusBadRequest, "cannot delete built-in provider")
		return
	}
	a, release, err := lockedApp()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if _, ok := a.Config.Providers[id]; !ok {
		writeError(w, http.StatusNotFound, "provider not found")
		return
	}
	if err := a.DeleteProvider(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// resolveProviderSettings 根据 preset 或自定义 settings 生成待写入 profile 的 JSON 数据。
// 新建与编辑都优先使用完整快照，旧客户端可以只传 preset。
func resolveProviderSettings(presetID, apiKey string, overrides map[string]string, apiFormat, authField string, settings json.RawMessage) ([]byte, error) {
	if len(settings) > 0 {
		return normalizeSettings(settings)
	}
	if presetID != "" {
		if _, ok := presets.ByID(presetID); !ok {
			return nil, fmt.Errorf("unknown preset %q", presetID)
		}
		// API 格式与认证字段作为覆盖传入（高级选项）。
		if overrides == nil {
			overrides = make(map[string]string)
		}
		if apiFormat != "" {
			overrides["_api_format"] = apiFormat
		}
		if authField != "" {
			overrides["_auth_field"] = authField
		}
		env, missing, err := presets.BuildEnv(presetID, apiKey, overrides)
		if err != nil {
			return nil, err
		}
		if len(missing) > 0 {
			return nil, fmt.Errorf("missing required fields: %s", presets.FormatMissing(missing))
		}
		settingsObj := map[string]any{"env": env}
		return json.MarshalIndent(settingsObj, "", "  ")
	}
	return nil, fmt.Errorf("settings is required when preset is omitted")
}

// normalizeSettings 校验并规范化用户提交的 settings：必须是非空 JSON 对象，
// 返回缩进美化后的字节（写入 settings.json）。支持 env 之外的任意字段。
func normalizeSettings(raw json.RawMessage) ([]byte, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("settings is required")
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf(i18n.T("errors.web.invalidSettingsJSON"), err)
	}
	if _, ok := v.(map[string]any); !ok {
		return nil, i18n.E("errors.web.settingsMustBeObject")
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf(i18n.T("errors.web.serializeSettings"), err)
	}
	return out, nil
}

// providerEnv validates the submitted declaration before the shared save.
func providerEnv(data []byte) (map[string]string, error) {
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf(i18n.T("profile.parseGlobalSettings"), err)
	}
	envAny, _ := settings["env"].(map[string]any)
	env := map[string]string{}
	for k, v := range envAny {
		if strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("empty environment variable name")
		}
		if s, ok := v.(string); ok {
			env[k] = s
		}
	}
	return env, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
