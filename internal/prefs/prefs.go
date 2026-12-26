// Package prefs 存取 cc-select 自身偏好（与 provider 配置无关的设置）。
//
// 目前只承载「隔离模式」（isolationMode）：决定 profile 目录是全隔离（Mode A）
// 还是仅 settings.json 隔离（Mode B，默认）。详见 docs/isolation-modes.md。
//
// 存储于 ~/.cc-select/prefs.json（与 providers.json 同目录），原子写。
// 仅全局默认值存这里；per-provider 覆盖存于 providers.json 的 Provider.IsolationMode，
// 由 prefs.ResolveMode 做三级优先级合并。
package prefs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/cc-select/cc-select/internal/i18n"
)

// Mode 是隔离模式。
type Mode string

const (
	// ModeSettingsOnly（Mode B，默认）：profile 目录仅 settings.json 隔离，
	// 其余条目链接回 ~/.claude 共享。
	ModeSettingsOnly Mode = "settings-only"
	// ModeFull（Mode A）：profile 目录整体隔离，只有 settings.json。
	ModeFull Mode = "full"
	// ModeProxy（Mode P，R9）：身份/路由分离——profile settings.json 的 env 仅含
	// 恒定的 ANTHROPIC_BASE_URL（本地路由 daemon），动态伪 token 经 shell 注入，
	// provider 路由由 daemon 侧路由表决定（会话内可热切）。见 specs/001。
	ModeProxy Mode = "proxy"
)

// DefaultMode 是未做任何设置时的兜底模式。
const DefaultMode Mode = ModeSettingsOnly

// Prefs 是 prefs.json 的完整内容。
type Prefs struct {
	// IsolationMode 是全局默认隔离模式；空串表示「未设置」，Resolve 时回退 DefaultMode。
	IsolationMode Mode `json:"isolationMode,omitempty"`
	// Language 是用户显示语言；空串表示「未设置」，Resolve 时回退系统检测或 DefaultLocale。
	Language string `json:"language,omitempty"`
	// KeychainEnabled：是否把敏感值保存到系统钥匙串（默认 false——用户显式开启，
	// 产品决策 2026-08-29：不擅自改写用户设置的明文）。开启后：存量迁移 + 后续
	// 保存路径自动占位化。
	KeychainEnabled bool `json:"keychainEnabled,omitempty"`
	// RemotePresetsDisabled 关闭远端预设热更新（specs/004 US5/Q19）：默认 false=启用。
	// 关闭后预设源回落内置，且不发起任何网络请求；旧版本二进制读到该字段会忽略。
	RemotePresetsDisabled bool `json:"remotePresetsDisabled,omitempty"`
	// Desktop 是桌面端（Wails，v0.1.0）偏好；nil 表示「从未设置」，LoadDesktop 归一为默认。
	// 旧版 CLI 读到该未知字段会忽略（encoding/json 行为），双向向后兼容。
	Desktop *DesktopPrefs `json:"desktop,omitempty"`
}

// DesktopPrefs 是桌面端偏好（specs/003-desktop-client data-model §1.1）。
// 三个布尔均显式落盘（不 omitempty）：非 nil 结构体即权威值，显式 false 必须可持久。
type DesktopPrefs struct {
	// TrayResident：关闭主窗口时驻留托盘（默认 true）；false = 关窗即退出。
	TrayResident bool `json:"trayResident"`
	// AutoStart：登录自启（默认 false）。
	AutoStart bool `json:"autoStart"`
	// AutoUpdateCheck：启动时静默检查更新（默认 true）。
	AutoUpdateCheck bool `json:"autoUpdateCheck"`
}

// DefaultDesktopPrefs 返回桌面偏好的默认值。
func DefaultDesktopPrefs() DesktopPrefs {
	return DesktopPrefs{TrayResident: true, AutoStart: false, AutoUpdateCheck: true}
}

// LoadDesktop 返回归一化后的桌面偏好：Desktop==nil（未设置）时给默认值。
func (p *Prefs) LoadDesktop() DesktopPrefs {
	if p.Desktop == nil {
		return DefaultDesktopPrefs()
	}
	return *p.Desktop
}

// NormalizeLanguage validates and normalizes the stored language preference.
// Returns an empty string if unset or unsupported.
func (p *Prefs) NormalizeLanguage() string {
	l := i18n.NormalizeLocale(p.Language)
	if i18n.IsSupportedLocale(string(l)) {
		return string(l)
	}
	return ""
}

// Valid 判断一个模式值是否合法（空串合法，表示「未设置/继承」）。
func (m Mode) Valid() bool {
	switch m {
	case "", ModeSettingsOnly, ModeFull, ModeProxy:
		return true
	}
	return false
}

// path 返回 prefs.json 绝对路径：与 providers.json 同目录。
// 复用 CC_SELECT_CONFIG 环境变量（指向 providers.json），prefs.json 落其同级——测试友好。
func path() (string, error) {
	if p := os.Getenv("CC_SELECT_CONFIG"); p != "" {
		return filepath.Join(filepath.Dir(p), "prefs.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cc-select", "prefs.json"), nil
}

// Load 读取偏好。文件不存在返回空 Prefs（各字段为零值，Resolve 时回退默认），不报错。
// 其他读取错误（权限、损坏 JSON）原样返回。
func Load() (*Prefs, error) {
	p, err := path()
	if err != nil {
		return nil, fmt.Errorf(i18n.T("errors.prefs.path"), err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &Prefs{}, nil
		}
		return nil, fmt.Errorf(i18n.T("errors.prefs.read"), err)
	}
	var pr *Prefs
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf(i18n.T("errors.prefs.parse"), p, err)
	}
	if pr == nil {
		return nil, fmt.Errorf(i18n.T("errors.prefs.parse"), p, i18n.E("errors.web.settingsMustBeObject"))
	}
	return pr, nil
}

// Save 以原子方式写入偏好：先写同目录临时文件（0600），再 rename 覆盖。
func Save(pr *Prefs) error {
	if pr == nil {
		return i18n.E("errors.web.settingsMustBeObject")
	}
	p, err := path()
	if err != nil {
		return fmt.Errorf(i18n.T("errors.prefs.path"), err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf(i18n.T("errors.prefs.createDir"), err)
	}
	data, err := json.MarshalIndent(pr, "", "  ")
	if err != nil {
		return fmt.Errorf(i18n.T("errors.prefs.serialize"), err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(p), ".prefs-*.json.tmp")
	if err != nil {
		return fmt.Errorf(i18n.T("errors.prefs.createTemp"), err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf(i18n.T("errors.prefs.writeTemp"), err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		cleanup()
		return fmt.Errorf(i18n.T("errors.prefs.chmodTemp"), err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf(i18n.T("errors.prefs.closeTemp"), err)
	}
	if err := os.Rename(tmpName, p); err != nil {
		cleanup()
		return fmt.Errorf(i18n.T("errors.prefs.replace"), err)
	}
	return nil
}
