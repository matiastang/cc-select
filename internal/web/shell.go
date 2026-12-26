package web

import (
	"encoding/json"
	"github.com/cc-select/cc-select/internal/rcinteg"
	"net/http"
	"os"
)

func (h *apiHandler) handleShellIntegration(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	st := rcinteg.DetectStatus()
	writeJSON(w, http.StatusOK, map[string]any{
		"supported":      st.Supported,
		"shell":          st.Shell,
		"installed":      st.Installed,
		"legacy":         st.Legacy,
		"rcPath":         st.RCPath,
		"canAutoInstall": st.CanAutoInstall,
		"targets":        st.Targets,
	})
}

// handleShellIntegrationInstall 处理 POST：一键安装 shell 集成。
// 无法自动写（PowerShell 未装等）时降级为 manual，返回 snippet 给前端展示。
func (h *apiHandler) handleShellIntegrationInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var in struct {
		Shell  string `json:"shell"`
		Target string `json:"target"` // PowerShell 变体：powershell7 | powershell5；空=PS7 优先
	}
	_ = json.NewDecoder(r.Body).Decode(&in) // shell/target 可选，空=自动检测
	resolve := h.resolveCLI
	if resolve == nil {
		resolve = os.Executable
	}
	res, err := rcinteg.InstallWithCLI(in.Shell, in.Target, resolve)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"action":  res.Action,
		"shell":   res.Shell,
		"rcPath":  res.RCPath,
		"snippet": res.Snippet,
		"message": res.Message,
	})
}
