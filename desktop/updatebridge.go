package main

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

// 更新桥（US3，FR-006/FR-007；契约 contracts/desktop-api.md §2）。
// 拦截 /api/v1/update*，把语义映射到 Wails Updater（headless）：前端
// CheckUpdateButton / 更新卡片零改动（响应与 web 端点同构）。
//
// 红线（research R2）：桌面模式绝不调用 internal/updater 的二进制同路径替换——
// 那会替换桌面 App 自身路径的假设不成立。

// updaterService 是 Wails Updater 的注入缝（真身 *updater.Updater；测试 fake）。
type updaterService interface {
	Check(ctx context.Context) (*updater.Release, error)
	DownloadAndInstall(ctx context.Context) error
	Restart(ctx context.Context) error
}

type updateBridge struct {
	appVersion string
	svc        updaterService
	notify     func(string)
	mu         sync.Mutex // 检查、下载与重启共享 Wails 的待更新版本，须串行。
	pending    string
	staged     bool
	restarting bool
}

// newUpdateBridge 组装更新桥。svc 通常传 app.Updater（Init 之后的实例）。
func newUpdateBridge(appVersion string, svc updaterService, notify func(string)) http.Handler {
	b := &updateBridge{appVersion: appVersion, svc: svc, notify: notify}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/update/check", b.handleCheck)
	mux.HandleFunc("/api/v1/update", b.handleInstall)
	mux.HandleFunc("/api/v1/update/restart", b.handleRestart)
	return mux
}

func (b *updateBridge) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !b.mu.TryLock() {
		writeJSONError(w, http.StatusConflict, "update in progress")
		return
	}
	defer b.mu.Unlock()
	// 与 web 端点同构的字段（internal/web/api.go handleUpdateCheck）。
	out := map[string]any{
		"currentVersion": b.appVersion,
		"latestVersion":  b.appVersion,
		"hasUpdate":      false,
		"devBuild":       b.appVersion == "dev",
	}
	auto := r.URL.Query().Get("auto") == "1"
	if b.staged {
		out["status"] = "staged"
		out["latestVersion"] = b.pending
	} else if auto && !autoCheckEnabled(b.appVersion) {
		out["status"] = "disabled"
	} else if rel, err := b.svc.Check(r.Context()); err == nil && rel != nil {
		if auto && b.notify != nil && b.pending != rel.Version {
			b.notify(rel.Version)
		}
		b.pending = rel.Version
		out["latestVersion"] = rel.Version
		out["hasUpdate"] = true
		out["assetName"] = rel.Artifact.Filename
		out["releaseNotes"] = rel.Notes
		if u, ok := rel.Metadata["html_url"].(string); ok {
			out["htmlUrl"] = u
		}
	} else if err != nil {
		// 温和降级：不 5xx 打断界面（FR-006 验收 3）。
		out["error"] = "check failed"
	}
	writeJSONBody(w, http.StatusOK, out)
}

func (b *updateBridge) handleInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !b.mu.TryLock() {
		writeJSONError(w, http.StatusConflict, "update in progress")
		return
	}
	defer b.mu.Unlock()

	if b.staged {
		writeJSONError(w, http.StatusConflict, "update already staged")
		return
	}

	// 安装不随 HTTP 请求取消而中断（webview 导航/断开不应砍掉下载与校验），
	// 用独立超时上下文（下载大包 + 摘要校验的合理上限）。
	installCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := b.svc.DownloadAndInstall(installCtx); err != nil {
		msg := err.Error()
		// 校验类失败（摘要/签名不匹配）422：当前版本完好（FR-007 验收 2）。
		if strings.Contains(strings.ToLower(msg), "checksum") ||
			strings.Contains(strings.ToLower(msg), "digest") ||
			strings.Contains(strings.ToLower(msg), "signature") {
			writeJSONError(w, http.StatusUnprocessableEntity, msg)
			return
		}
		writeJSONError(w, http.StatusInternalServerError, msg)
		return
	}

	// DownloadAndInstall 只暂存，重启 helper 在用户确认后才执行替换。
	b.staged = true
	writeJSONBody(w, http.StatusOK, map[string]any{
		"status": "staged", "fromVersion": b.appVersion, "toVersion": b.pending, "restartRequired": true,
	})
}

func (b *updateBridge) handleRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !b.mu.TryLock() {
		writeJSONError(w, http.StatusConflict, "update in progress")
		return
	}
	defer b.mu.Unlock()
	if !b.staged || b.restarting {
		writeJSONError(w, http.StatusConflict, "no staged update to restart")
		return
	}
	if err := b.svc.Restart(context.Background()); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	b.restarting = true
	w.WriteHeader(http.StatusNoContent)
}

func autoCheckEnabled(version string) bool {
	p, err := prefs.Load()
	return version != "dev" && err == nil && p.LoadDesktop().AutoUpdateCheck
}
