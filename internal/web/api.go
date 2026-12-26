package web

import (
	"encoding/json"
	"github.com/cc-select/cc-select/internal/presets"
	"io"
	"net/http"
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
	mux.HandleFunc("POST /api/v1/providers/probe", h.handleProvidersProbe)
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

func decodeRequest(w http.ResponseWriter, r *http.Request, dest any) bool {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dest); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid JSON: expected one value")
		return false
	}
	return true
}
