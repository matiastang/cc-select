package web

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"time"

	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/router"
)

// Server 是 cc-select 的本地 Web 配置服务（仅 127.0.0.1）。
type Server struct {
	port    int
	handler http.Handler
}

// NewServer 创建服务配置。port=0 表示 Start 时由系统分配空闲端口。
func NewServer(port int) *Server {
	// hostGuard 包一层，拒绝非回环 Host（防 DNS 重绑定）——仅 HTTP 服务形态需要。
	return &Server{port: port, handler: hostGuard(Handler())}
}

// HandlerWithCLI 为桌面端提供 CLI 定位器。应用安装或升级 CLI 后无需重启。
func HandlerWithCLI(resolve func() (string, error)) http.Handler {
	api := newAPIHandler()
	api.resolveCLI = resolve
	mux := http.NewServeMux()
	mux.Handle("/api/v1/", api.routes())
	mux.Handle("/", http.FileServer(http.FS(assetsFS())))
	return mux
}

// Handler 导出完整内容 handler（API + 静态资产），供桌面端（Wails v3 AssetServer）
// 复用——同一前端、同一 API、同一份数据（specs/003-desktop-client research R1）。
// 注意：不含 hostGuard。桌面形态无 TCP 监听，不存在浏览器 DNS 重绑定向量；
// 且 WebView 的 Host 是 wails.localhost 系 origin，回环校验反而会全部拒绝。
func Handler() http.Handler { return HandlerWithCLI(nil) }

// Start 阻塞地服务 HTTP 请求，直到 ctx 取消或出错。port=0 时用系统分配的空闲端口。
// 返回的 actualPort 是实际监听端口（启动后通过 Port 回调或日志获取见 gui.go）。
func (s *Server) Start(ctx context.Context, onReady func(actualPort int)) error {
	addr := fmt.Sprintf("127.0.0.1:%d", s.port)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           s.handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 用 net.Listen 提前拿到实际端口（port=0 场景），再在 goroutine 里 Serve。
	ln, err := listen(addr)
	if err != nil {
		return fmt.Errorf(i18n.T("errors.web.listen"), addr, err)
	}
	if onReady != nil {
		onReady(actualPort(ln))
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.Serve(ln) }()

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutCtx)
	case err := <-serveErr:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	}
}

// 由已安装 CLI 管理守护进程，保证健康检查使用 CLI 自身的版本号。
func (h *apiHandler) ensureRouter(ctx context.Context) (string, error) {
	if h.resolveCLI == nil {
		return ensureRouterFn()
	}
	bin, err := h.resolveCLI()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, bin, "router", "ensure").Run(); err != nil {
		return "", fmt.Errorf("cc-select router ensure: %w", err)
	}
	return router.ResolveAddr()
}
