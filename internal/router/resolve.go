// resolve.go 在每次请求时读取当前密钥，避免进程长期持有已轮换或删除的值。
package router

import (
	"fmt"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/secrets"
)

type keychainResolver struct{ store secrets.SecretStore }

// NewKeychainResolver 构造解析器。占位符在轮换前后相同，不能作为缓存键。
func NewKeychainResolver(store secrets.SecretStore) EnvResolver {
	return &keychainResolver{store: store}
}

func (c *keychainResolver) Resolve(v string) (string, error) {
	if !config.IsKeychainPlaceholder(v) {
		return v, nil
	}
	svc := config.KeychainService(v)
	got, err := c.store.Get(svc)
	if err != nil {
		return "", fmt.Errorf("keychain get %q failed: %w", svc, err)
	}
	return got, nil
}
