package web

import (
	"errors"

	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/secrets"
)

// resolveProbeAuth 支持新建表单使用临时密钥，编辑表单只能使用绑定到原地址的已存引用。
func resolveProbeAuth(id string, env map[string]string) error {
	const token, key = "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY"
	if !config.IsKeychainPlaceholder(env[token]) && !config.IsKeychainPlaceholder(env[key]) {
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return errors.New("cannot read saved provider")
	}
	if err := secrets.ValidateReferences(id, env, cfg.Providers[id].Env); err != nil {
		return err
	}
	for _, field := range []string{token, key} {
		if !config.IsKeychainPlaceholder(env[field]) {
			continue
		}
		value, err := profile.SecretGetter(config.KeychainService(env[field]))
		if err != nil || value == "" {
			return errors.New("cannot read saved key")
		}
		env[field] = value
	}
	return nil
}
