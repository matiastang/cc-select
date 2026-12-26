package web

import (
	"context"
	"encoding/json"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/presets"
	"net/http"
	"strings"
)

// presetDTO 是 preset 列表/详情返回给前端的结构（不含完整 EnvTemplate，只给必要元信息）。
type presetDTO struct {
	ID           string   `json:"id"`
	DisplayName  string   `json:"displayName"`
	Category     string   `json:"category"`
	WebsiteURL   string   `json:"websiteURL,omitempty"`
	APIKeyURL    string   `json:"apiKeyURL,omitempty"`
	APIFormat    string   `json:"apiFormat"`
	AuthField    string   `json:"authField,omitempty"`
	RequiredVars []string `json:"requiredVars"`
	OptionalVars []string `json:"optionalVars"`
	OAuth        bool     `json:"oauth"`
}

// presetDetailDTO 包含 preset 的完整模板，供前端表单自动填充。
type presetDetailDTO struct {
	presetDTO
	EnvTemplate map[string]string `json:"envTemplate"`
}

func (h *apiHandler) resolveOpts() *presets.ResolveOptions {
	if h.presetOpts != nil {
		return h.presetOpts()
	}
	return presets.DefaultOptions()
}

// handleRemotePresets 处理 GET|PUT /api/v1/remote-presets（specs/004 T012）。
// GET → {enabled}；PUT 全量 {enabled} → prefs.RemotePresetsDisabled 反义。
func (h *apiHandler) handleRemotePresets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		p, err := prefs.Load()
		enabled := true
		if err == nil {
			enabled = !p.RemotePresetsDisabled
		}
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": enabled})
	case http.MethodPut:
		var body struct {
			Enabled *bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Enabled == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body: expect enabled(bool)"})
			return
		}
		if err := config.UpdatePrefs(func(p *prefs.Prefs) { p.RemotePresetsDisabled = !*body.Enabled }); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		// contracts/api.md §2.2：开关在本进程内即时生效（关闭→回落 builtin）；
		// 重新开启时后台补一次解析（NEW-4：避免等重启/手动刷新才恢复远端）。
		presets.SetRemoteDisabled(!*body.Enabled)
		if *body.Enabled {
			// 走注入点保持测试 hermetic（与 handlePresetsRefresh 同一选项源）。
			go presets.EnsureResolved(context.Background(), h.resolveOpts())
		}
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": *body.Enabled})
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

// handlePresetItem 处理 GET /presets/<id>。
func (h *apiHandler) handlePresetItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/presets/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing preset id")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	p, ok := presets.ByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "preset not found")
		return
	}
	writeJSON(w, http.StatusOK, toPresetDetailDTO(p))
}

// handlePresetsCollection 处理 GET /presets（列表）。
func (h *apiHandler) handlePresetsCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	all := presets.All()
	meta := presets.Meta()
	out := make([]presetDTO, len(all))
	for i, p := range all {
		out[i] = toPresetDTO(p)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"presets":    out,
		"categories": presets.Categories(),
		"meta":       meta, // v0.1.1：预设来源与拉取时间（向后兼容的增补字段）
	})
}

// handlePresetsRefresh 处理 POST /api/v1/presets/refresh（specs/004 T013）：
// 用户手动刷新远端预设。永远 200——网络/校验失败不是服务端错误，
// 以 warning 表达回落状态（contracts/api.md §2.1）。
func (h *apiHandler) handlePresetsRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	meta, warning := presets.Refresh(r.Context(), h.resolveOpts())
	body := map[string]any{"meta": meta}
	if warning != "" {
		body["warning"] = warning
	}
	writeJSON(w, http.StatusOK, body)
}

func toPresetDTO(p presets.Preset) presetDTO {
	return presetDTO{
		ID:           p.ID,
		DisplayName:  p.DisplayName,
		Category:     string(p.Category),
		WebsiteURL:   p.WebsiteURL,
		APIKeyURL:    p.APIKeyURL,
		APIFormat:    string(p.APIFormat),
		AuthField:    string(p.AuthField),
		RequiredVars: p.RequiredVars,
		OptionalVars: p.OptionalVars,
		OAuth:        p.OAuth,
	}
}

func toPresetDetailDTO(p presets.Preset) presetDetailDTO {
	return presetDetailDTO{
		presetDTO:   toPresetDTO(p),
		EnvTemplate: p.EnvTemplate,
	}
}
