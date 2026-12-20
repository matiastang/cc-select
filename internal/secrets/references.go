package secrets

import (
	"errors"

	"github.com/cc-select/cc-select/internal/config"
)

// ValidateReferences 仅允许复用同一 provider、同一地址、同一字段已保存的钥匙串引用。
// 未保存的地址或切换认证方式时，调用方需要提供新的密钥。
func ValidateReferences(id string, env, stored map[string]string) error {
	for k, v := range env {
		if !config.IsKeychainPlaceholder(v) {
			continue
		}
		if (k != "ANTHROPIC_AUTH_TOKEN" && k != "ANTHROPIC_API_KEY") ||
			id == "" || v != stored[k] || config.KeychainService(v) != ServiceFor(id, k) ||
			env["ANTHROPIC_BASE_URL"] != stored["ANTHROPIC_BASE_URL"] {
			return errors.New("saved key cannot be reused here; enter a new key")
		}
	}
	return nil
}
