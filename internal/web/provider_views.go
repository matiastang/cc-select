package web

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/cc-select/cc-select/internal/config"
	"github.com/cc-select/cc-select/internal/prefs"
	"github.com/cc-select/cc-select/internal/profile"
	"github.com/cc-select/cc-select/internal/router"
	"strings"
)

// providerDTO 是列表视图（GET /providers）里单个 provider 的精简表示。
// 列表故意脱敏：API key 永远不返回明文，只返回 hasKey 布尔。见 docs/tech-stack.md §5 正确性要点。
// 完整配置（含明文，供编辑回填）走 GET /providers/{id} 的 providerDetailDTO。
type providerDTO struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Env           map[string]string `json:"env"`           // 仅非敏感值，用于列表摘要展示
	HasKey        bool              `json:"hasKey"`        // 是否配置了敏感变量（如 API key）
	VarKeys       []string          `json:"varKeys"`       // env 变量名列表（不含值，便于前端展示）
	IsolationMode string            `json:"isolationMode"` // per-provider 覆盖；空串 = 继承全局
}

// providerDetailDTO 是单个 provider 的完整表示（GET /providers/{id}）。
// Settings 是 profile settings.json 的磁盘原文——即便用户手改了文件也如实反映。
// 使用钥匙串的字段只返回已绑定引用，不将运行时明文回填到编辑器。
type providerDetailDTO struct {
	Revision      string          `json:"revision"`
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Settings      json.RawMessage `json:"settings"`      // settings.json 磁盘原文；官方/缺失为 {}
	IsolationMode string          `json:"isolationMode"` // per-provider 覆盖；空串 = 继承全局
	Preset        string          `json:"preset"`        // 创建/编辑时选用的 preset id
	APIFormat     string          `json:"apiFormat"`     // 高级选项：API 格式
	AuthField     string          `json:"authField"`     // 高级选项：认证字段
}

// isSensitiveVar 判断变量名是否敏感（用于 toDTO 脱敏：值不回传前端）。
func isSensitiveVar(name string) bool {
	up := strings.ToUpper(name)
	for _, sub := range []string{"KEY", "TOKEN", "SECRET", "PASSWORD", "PASS"} {
		if strings.Contains(up, sub) {
			return true
		}
	}
	return false
}

// toDTO 把 provider 转为列表用的脱敏 DTO（不泄露敏感值）。env 从 profile settings.json 读真值。
func toDTO(p config.Provider) providerDTO {
	env, _ := displayedEnv(p)
	dto := providerDTO{
		ID:            p.ID,
		Name:          p.DisplayName(),
		Env:           map[string]string{},
		VarKeys:       make([]string, 0, len(env)),
		IsolationMode: string(p.IsolationMode),
	}
	for k, v := range env {
		if strings.TrimSpace(k) == "" {
			continue
		}
		dto.VarKeys = append(dto.VarKeys, k)
		if isSensitiveVar(k) {
			dto.HasKey = true
			continue // 敏感值不回传前端
		}
		dto.Env[k] = v
	}
	return dto
}

// toDetailDTO 返回 provider 的可编辑 settings（编辑回填用）。
// 从磁盘现读 settings.json，保证反映真实内容（即便用户手改过文件）。
// 官方 provider 或文件缺失时 Settings 退化为空对象 {}。
func toDetailDTO(p config.Provider, id string) providerDetailDTO {
	raw, _ := profile.ReadRaw(id)
	// Include manual profile edits as well as metadata, independently for each provider.
	declaration, _ := json.Marshal(p)
	digest := sha256.New()
	digest.Write(declaration)
	digest.Write(raw)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	// Mode P 派生产物保护（specs/001 实测发现）：use(proxy) 会把 profile env 覆写为
	// 仅含代理 BASE_URL，真值在 providers.json（上抬后）。编辑页若以派生产物回填，
	// 用户一次保存就会把真值覆盖丢失——此处把 env 部分替换回真值（非 env 字段保留）。
	if len(p.Env) > 0 {
		raw = restoreEnvFromTruth(raw, p)
	}
	return providerDetailDTO{
		Revision:      fmt.Sprintf("%x", digest.Sum(nil)),
		ID:            id,
		Name:          p.DisplayName(),
		Settings:      json.RawMessage(raw),
		IsolationMode: string(p.IsolationMode),
		Preset:        p.PresetID,
		APIFormat:     p.APIFormat,
		AuthField:     p.AuthField,
	}
}

// New proxy layouts always hold a derived env. Legacy files lack layout metadata.
func displayedEnv(p config.Provider) (map[string]string, error) {
	if p.ProfileMode == prefs.ModeProxy && len(p.Env) > 0 {
		return p.Env, nil
	}
	env, err := profile.ReadEnvFor(p.ID, p.ProfileMode)
	if p.ProfileMode == "" && len(p.Env) > 0 && isProxyArtifactEnv(env) {
		return p.Env, nil
	}
	return env, err
}

// isProxyArtifactEnv 判定 env 是否为 use(proxy) 的派生产物形态：
// 仅含一个 ANTHROPIC_BASE_URL 且其值恰为当前 daemon 地址。
func isProxyArtifactEnv(env map[string]string) bool {
	if len(env) != 1 {
		return false
	}
	addr, err := router.ResolveAddr()
	if err != nil {
		return false
	}
	return env["ANTHROPIC_BASE_URL"] == "http://"+addr
}

func restoreEnvFromTruth(raw []byte, p config.Provider) []byte {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw
	}
	envAny, ok := m["env"].(map[string]any)
	if !ok && p.ProfileMode != prefs.ModeProxy {
		return raw
	}
	v, _ := envAny["ANTHROPIC_BASE_URL"].(string)
	legacyProxy := p.ProfileMode == "" && len(envAny) == 1 && isProxyArtifactEnv(map[string]string{"ANTHROPIC_BASE_URL": v})
	if m != nil && (p.ProfileMode == prefs.ModeProxy || legacyProxy) {
		m["env"] = p.Env
	} else {
		changed := false
		for k, value := range p.Env {
			if _, exists := envAny[k]; exists && config.IsKeychainPlaceholder(value) {
				envAny[k] = value
				changed = true
			}
		}
		if !changed {
			return raw
		}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return raw
	}
	return b
}
