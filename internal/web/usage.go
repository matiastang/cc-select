package web

import (
	"github.com/cc-select/cc-select/internal/app"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/usage"
	"net/http"
	"strings"
	"time"
)

// usageSelect / usageEnvOverride 是限额查询的测试注入点（hermetic）。
// 生产：usageSelect = usage.Select（按 base URL host 匹配），env 不改写。
var (
	usageSelect      = usage.Select
	usageEnvOverride func(env map[string]string) map[string]string
)

// handleUsage 处理 POST /api/v1/usage/{providerId}（specs/004 T020 / FR-018-020）。
// 每次调用即实时查询（仅手动刷新，无服务端缓存）；适配器网络失败 → 200 + error 字段
// （前端呈现错误与重试），provider 缺失才是 404（contracts/api.md §2.4）。
func (h *apiHandler) handleUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/usage/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "provider not found")
		return
	}

	a, err := app.New()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, ok := a.Config.Providers[id]; !ok {
		writeError(w, http.StatusNotFound, "provider not found")
		return
	}

	env, err := profile.ReadEnv(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "read provider env: "+err.Error())
		return
	}
	// Mode P 派生产物保护（specs/001，与 displayedEnv/toDetailDTO 同源）：profile 被
	// use(proxy) 覆写为仅代理 BASE_URL 时，真值在 providers.json——查询须用真值，
	// 否则适配器按 127.0.0.1 错配兜底，且无 token 裸打本地 router 必 401（auth failed）。
	if truth := a.Config.Providers[id].Env; len(truth) > 0 && isProxyArtifactEnv(env) {
		env = truth
	}
	// 钥匙串开启时 env 真值是 $keychain: 占位——解析后再探测，否则必然 401。
	env = profile.ResolveKeychainEnv(env)

	adapter := usageSelect(env["ANTHROPIC_BASE_URL"])
	queryEnv := env
	if usageEnvOverride != nil {
		queryEnv = usageEnvOverride(env)
	}

	if adapter == nil {
		writeJSON(w, http.StatusOK, usage.Report{Supported: false, FetchedAt: timeNowUTC(), Reason: "no_public_endpoint"})
		return
	}
	rep, qerr := usage.QueryWith(r.Context(), queryEnv, adapter)
	if qerr != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"supported":  false,
			"providerId": id,
			"fetchedAt":  timeNowUTC(),
			"error":      qerr.Error(),
		})
		return
	}
	rep.ProviderID = id
	writeJSON(w, http.StatusOK, rep)
}

func timeNowUTC() time.Time { return time.Now().UTC() }
