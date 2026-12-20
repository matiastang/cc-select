// entry.go 定义请求上下文里传递的路由条目（鉴权中间件 → 转发层）。
package router

import (
	"context"
	"sync"

	"github.com/cc-select/cc-select/internal/routes"
)

type entryCtxKey struct{}

// requestRoute 仅在当前请求内共享配置快照。env 返回的 map 只读，下一请求会重新读取。
type requestRoute struct {
	routes.Entry
	env func() (map[string]string, error)
}

func withEntry(ctx context.Context, e routes.Entry) context.Context {
	return context.WithValue(ctx, entryCtxKey{}, requestRoute{
		Entry: e,
		env:   sync.OnceValues(func() (map[string]string, error) { return providerEnvFor(e.Provider) }),
	})
}

func entryFrom(ctx context.Context) requestRoute {
	entry, _ := ctx.Value(entryCtxKey{}).(requestRoute)
	return entry
}
