// Package config 负责读写 cc-select 的 provider 配置。
//
// 配置存于单个 JSON 文件（~/.cc-select/providers.json），采用原子写
// （写临时文件 + rename）保证多进程并发安全。详见 docs/architecture.md §3。
//
// API key 当前以明文落入 profile settings.json（见 docs/engineering-decisions.md §5）；
// 本包已预留 keychain 占位机制（$keychain:<service>），未来可由 internal/secrets
// 解析为真值后再写入 profile。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/prefs"
)

// KeychainPlaceholderPrefix 标记一个 env 值是 Keychain 引用而非明文。
// 例："$keychain:cc-select:glm:ANTHROPIC_AUTH_TOKEN" → 从 Keychain 取该 service 的值。
const KeychainPlaceholderPrefix = "$keychain:"

// validID 限定 provider ID 的合法字符。ID 会被拼进文件系统路径
// （~/.cc-select/profiles/<id>），故必须排除 /、\、空白等可造成路径穿越的字符。
var validID = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

var reservedID = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])([.]|$)`)

// ValidateID 校验 provider ID 是否安全可用作目录名。
// 仅允许 [A-Za-z0-9._-]，且拒绝 "." 与 ".."（它们能通过字符白名单却指向上级目录）。
// 这是防路径穿越的唯一关口——所有写入/删除 profile 的入口都应先调用它。
func ValidateID(id string) error {
	if id == "" {
		return i18n.E("errors.provider.emptyID")
	}
	if id == "." || id == ".." {
		return fmt.Errorf(i18n.T("errors.provider.invalidID"), id)
	}
	if !validID.MatchString(id) || strings.HasSuffix(id, ".") || reservedID.MatchString(id) {
		return fmt.Errorf(i18n.T("errors.provider.invalidChars"), id)
	}
	return nil
}

// Provider 是单个服务商配置。ID 是用户可见的短名（如 glm），Name 是展示名。
// Env 是要 export 的环境变量；值为 Keychain 占位时在 use 时解析为真值。
// IsolationMode 是该 provider 的 per-provider 隔离模式覆盖（见 docs/isolation-modes.md）；
// 空串 = 继承全局（prefs.json），由 prefs.ResolveMode 三级合并解析。
// PresetID/APIFormat/AuthField 记录创建/编辑时使用的 preset 与高级选项，便于回填；
// 空串表示自定义配置或未设置，不影响 profile 生效逻辑。
type Provider struct {
	// Generation distinguishes identical snapshots separated by a save or recreation.
	Generation string `json:"generation,omitempty"`
	// ProfileMode records the last saved layout, independent of one-off activations.
	ProfileMode   prefs.Mode        `json:"profileMode,omitempty"`
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Env           map[string]string `json:"env,omitempty"`
	IsolationMode prefs.Mode        `json:"isolationMode,omitempty"`
	PresetID      string            `json:"preset,omitempty"`
	APIFormat     string            `json:"apiFormat,omitempty"`
	AuthField     string            `json:"authField,omitempty"`
}

// DisplayName returns the user-facing name for the provider.
// The official provider always uses the current locale's translation.
func (p Provider) DisplayName() string {
	if p.ID == OfficialProviderID {
		return i18n.T("errors.provider.officialBuiltin")
	}
	if p.Name != "" {
		return p.Name
	}
	return p.ID
}

// Config 是完整的配置文件内容。
type Config struct {
	Providers map[string]Provider `json:"providers"`
}

// ConfigPath 返回配置文件的绝对路径（~/.cc-select/providers.json）。
// 通过 CC_SELECT_CONFIG 环境变量可覆盖（便于测试）。
func ConfigPath() (string, error) {
	if p := os.Getenv("CC_SELECT_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cc-select", "providers.json"), nil
}

// UsedVars 返回所有 provider 的 env 中出现过的变量名集合（去重，顺序不稳定）。
// 用于切换时做"全量 unset"——见 docs/engineering-decisions.md §1。
//
// 运行时从配置派生，不持久化进 JSON，保证永远准确、无陈旧。
func (c *Config) UsedVars() []string {
	seen := map[string]struct{}{}
	for _, p := range c.Providers {
		for k := range p.Env {
			seen[k] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	return out
}

// ActiveVar 是记录"当前 shell 激活了哪个 provider"的环境变量名。
// use 命令导出它，current 命令读它。见 docs/engineering-decisions.md §3。
const ActiveVar = "CC_SELECT_ACTIVE"

// TerminalIDVar 是 Mode P 的终端身份环境变量名（specs/001 研究 D6）：
// 每 shell 守卫生成一次，值即路由 daemon 的伪 token（ccs-<128bit hex>）。
// route/current 命令读它；路由表 ~/.cc-select/routes.json 以它为主键。
const TerminalIDVar = "CC_SELECT_TID"

// AuthTokenVar 是 claude 的鉴权 env 变量名（Mode P 下承载伪 token，
// daemon 侧替换为 provider 真实密钥后转发上游）。
const AuthTokenVar = "ANTHROPIC_AUTH_TOKEN"

// IsKeychainPlaceholder 判断一个 env 值是否为 Keychain 占位。
func IsKeychainPlaceholder(v string) bool {
	return len(v) > len(KeychainPlaceholderPrefix) &&
		v[:len(KeychainPlaceholderPrefix)] == KeychainPlaceholderPrefix
}

// KeychainService 从占位值中解析出 Keychain service 名。非占位返回空串。
func KeychainService(v string) string {
	if !IsKeychainPlaceholder(v) {
		return ""
	}
	return v[len(KeychainPlaceholderPrefix):]
}

// OfficialProviderID 是内置的官方 Claude provider 的 ID（env 为空 = 切换时 unset 一切）。
const OfficialProviderID = "claude-official"

// Default 返回一个带内置官方 provider 的空配置（首次运行/文件缺失时用）。
func Default() *Config {
	return &Config{
		Providers: map[string]Provider{
			OfficialProviderID: {
				ID:   OfficialProviderID,
				Name: "",
				Env:  nil,
			},
		},
	}
}
