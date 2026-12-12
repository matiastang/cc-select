// Package rcinteg 负责「shell 集成一键安装」的全部领域逻辑：
// 生成带 marker 的 ccs() 代码块、定位各 shell 的 rc 文件、幂等地写入/替换/备份。
//
// 设计要点（见 docs/distribution.md §2）：
//   - 扩展点是 shell 类型而非 OS：加 shell 只加一个 Strategy，不改控制流。
//   - marker 块自描述：rc 里的集成段带固定 begin/end 标记，检测/幂等/升级/卸载共用。
//   - 委托而非硬算：PowerShell 的 $PROFILE 让 pwsh/powershell 自己报，不维护脆弱路径表。
//   - 引擎与 IO 解耦：composeManaged 只操作「路径+snippet」字符串，易测。
//
// 依赖方向：rcinteg → shell（渲染）。不依赖 web/cli，可被 CLI init、Web API、未来
// cc-select install 命令共同复用，杜绝多份实现漂移。
package rcinteg

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/shell"
)

// rc 文件中受管理代码块的边界标记。模板（init_zsh.tmpl / init_powershell.tmpl）
// 渲染出的 snippet 自带这两行；此处常量用于在用户 rc 中定位/替换整块。
// 模板里的标记行必须以此处子串开头，由 TestRenderInit_ZshContainsMarker /
// TestRenderInit_PowerShellSnippet 锁定一致性。
const (
	markerBegin = "# >>> cc-select shell integration"
	markerEnd   = "# <<< cc-select shell integration <<<"
)

// utf8BOM 是 UTF-8 字节顺序标记。Windows PowerShell 5.1 靠它把 .ps1 识别为 UTF-8
// （无 BOM 则按系统 ANSI——中文 Windows 即 GBK——读取，UTF-8 中文注释字节错位会
// 破坏语法）。Unix rc 不需要。
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// 安装动作枚举。
const (
	ActionAppended = "appended" // 首次写入
	ActionUpdated  = "updated"  // marker 块已存在，内容更新
	ActionNoop     = "noop"     // marker 块已存在且内容未变
	ActionManual   = "manual"   // 无法自动写，返回 snippet 给用户手动处理
)

// Strategy 描述某 shell 的 rc 文件定位策略。扩展点：新增 shell 实现此接口即可。
type Strategy interface {
	// Resolve 返回目标 rc 文件绝对路径。home 来自 os.UserHomeDir()（测试可注入）。
	// 无法自动定位（如 PowerShell 未安装）时返回 error，调用方据此降级为手动指引。
	Resolve(home string) (rcPath string, err error)
}

// Status 是 GET /shell-integration 返回的当前安装状态。
type Status struct {
	Supported      bool     // 该 shell 是否被 cc-select 支持（fish=false）
	Shell          string   // Detect() 结果
	Installed      bool     // 任一 target rc 已有 marker 块
	Legacy         bool     // rc 中有老的无 marker ccs()（可提示升级）
	RCPath         string   // 主 target 的 rc 路径；空=无法自动写
	CanAutoInstall bool     // false → 前端只给手动指引
	Targets        []Target // 可安装的具体目标（PowerShell 可能有 PS7+PS5.1 两个）
}

// Target 是一个可安装 shell 集成的具体目标（一个 rc 文件）。PowerShell 在同一台机器上
// 可能有 PS7、PS5.1 两个独立 $PROFILE，故 Status 用 Targets 列表逐个表达。
// JSON tag 供 api.go 直接把 []Target 放进响应。
type Target struct {
	ID        string `json:"id"` // powershell7 | powershell5 | zsh | bash
	RCPath    string `json:"rcPath"`
	Installed bool   `json:"installed"` // markerBegin 命中该 rcPath
}

// InstallResult 是 POST /shell-integration/install 的结果。
type InstallResult struct {
	Action  string // appended | updated | noop | manual
	Shell   string
	RCPath  string
	Snippet string // action=manual 时给用户粘贴（不支持 shell 时为空）
	Message string
}

// resolveShell 把用户传入的 shell 名归一化：去空白 + 转小写，接受 PowerShell/Zsh/BASH
// 等自然写法；空串/未知则回退 shell.Detect()。避免大小写导致 shell.For 拒绝。
func resolveShell(name string) shell.Shell {
	s := shell.Shell(strings.ToLower(strings.TrimSpace(name)))
	if s == shell.Unknown {
		return shell.Detect()
	}
	return s
}

// RenderInit 生成带 marker 的 ccs() 集成代码块。shellName 为空或自然大小写均可。
// 返回 snippet、实际使用的 shell、错误。CLI init 与 Web 安装共用此函数，杜绝漂移。
func RenderInit(shellName string) (snippet string, s shell.Shell, err error) {
	return renderInitForCLI(shellName, os.Executable)
}

func renderInitForCLI(shellName string, resolve func() (string, error)) (snippet string, s shell.Shell, err error) {
	bin, err := resolve()
	if err != nil {
		return "", shell.Unknown, fmt.Errorf(i18n.T("errors.rcinteg.locateExe"), err)
	}
	// 解析符号链接拿真实路径；EvalSymlinks 出错返回空串，必须用临时变量承接，不能直接覆盖 bin。
	if resolved, err := filepath.EvalSymlinks(bin); err == nil {
		bin = resolved
	}
	s = resolveShell(shellName)
	emitter, err := shell.For(s)
	if err != nil {
		return "", s, err
	}
	return emitter.InitSnippet(bin), s, nil
}

// DetectStatus 探测当前 shell 的集成状态（供 GET）。
// PowerShell 单独处理：PS7(pwsh) 与 PS5.1(powershell.exe) 的 $PROFILE 是两个不同文件，
// 逐个探测并填 Targets；顶层 Installed=任一已装、RCPath=主 target(PS7 优先)。
func DetectStatus() Status {
	s := shell.Detect()
	st := Status{Shell: string(s)}
	strat, ok := strategyFor(s)
	if !ok {
		// fish 等不支持。
		st.Supported = false
		return st
	}
	st.Supported = true

	if s == shell.PowerShell {
		for _, pt := range detectPwshProfileTargets() {
			content, _ := os.ReadFile(pt.Path)
			c := string(content)
			installed := strings.Contains(c, markerBegin)
			st.Targets = append(st.Targets, Target{ID: pt.ID, RCPath: pt.Path, Installed: installed})
			if installed {
				st.Installed = true
			} else if hasLegacy(c, s) {
				st.Legacy = true
			}
		}
		if len(st.Targets) > 0 {
			st.RCPath = st.Targets[0].RCPath
			st.CanAutoInstall = true
		}
		// 无任何 PowerShell 变体可解析（如未装 PowerShell）→ CanAutoInstall=false，前端降级 manual。
		return st
	}

	// zsh / bash：单 profile 单目标。
	home, err := os.UserHomeDir()
	if err != nil {
		st.CanAutoInstall = false
		return st
	}
	rc, err := strat.Resolve(home)
	if err != nil || rc == "" {
		st.CanAutoInstall = false
		return st
	}
	st.RCPath = rc
	st.CanAutoInstall = true
	content, _ := os.ReadFile(rc)
	c := string(content)
	if strings.Contains(c, markerBegin) {
		st.Installed = true
	} else if hasLegacy(c, s) {
		st.Legacy = true
	}
	st.Targets = []Target{{ID: string(s), RCPath: rc, Installed: st.Installed}}
	return st
}

// Install 把集成写入指定 shell 的 rc（供 POST）。PowerShell 用 target 选择具体变体
// （"powershell5"→PS5.1，其余/"powershell7"/空→PS7）；zsh/bash 忽略 target。
// 不支持的 shell（fish 等）返回 manual 结果（无 snippet + 提示），而非 error。
func Install(shellName, target string) (InstallResult, error) {
	return InstallWithCLI(shellName, target, os.Executable)
}

// InstallWithCLI 仅由宿主提供可信路径，禁止读取 HTTP 请求中的二进制路径。
func InstallWithCLI(shellName, target string, resolve func() (string, error)) (InstallResult, error) {
	s := resolveShell(shellName)
	strat, ok := strategyFor(s)
	if !ok {
		return InstallResult{
			Action:  ActionManual,
			Shell:   string(s),
			Message: fmt.Sprintf(i18n.T("errors.rcinteg.unsupportedShell"), s),
		}, nil
	}
	snippet, _, err := renderInitForCLI(string(s), resolve) // 已是受支持 shell，RenderInit 不会因 For 报错
	if err != nil {
		return InstallResult{Shell: string(s)}, err
	}
	if s == shell.PowerShell {
		return installPwshTarget(s, snippet, target)
	}
	return installWith(s, snippet, strat)
}

// installPwshTarget 把 snippet 写入指定 PowerShell 变体的 $PROFILE。target 经
// detectPwshProfileTargets()（可注入）解析到具体路径；target 为空取首个（PS7 优先）。
// 解析不到（如该变体未安装）降级 manual。复用 writeManagedBlock（路径无关）。
func installPwshTarget(s shell.Shell, snippet, target string) (InstallResult, error) {
	var path string
	for _, pt := range detectPwshProfileTargets() {
		if target == "" || pt.ID == target {
			path = pt.Path
			break
		}
	}
	if path == "" {
		return manualResult(s, snippet, manualMessage(s, nil)), nil
	}
	action, err := writeManagedBlock(path, snippet)
	if err != nil {
		return InstallResult{Shell: string(s)}, fmt.Errorf("write %s: %w", path, err)
	}
	return InstallResult{Action: action, Shell: string(s), RCPath: path, Message: successMessage(s, path, action)}, nil
}

// installWith 是 Install 的可注入核心（测试可传 mock strategy）：
// 定位 rc → 写入；Resolve 失败则降级为 manual。
func installWith(s shell.Shell, snippet string, strat Strategy) (InstallResult, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return manualResult(s, snippet, i18n.T("errors.rcinteg.homeDir")), nil
	}
	rc, err := strat.Resolve(home)
	if err != nil || rc == "" {
		return manualResult(s, snippet, manualMessage(s, err)), nil
	}
	action, err := writeManagedBlock(rc, snippet)
	if err != nil {
		return InstallResult{Shell: string(s)}, fmt.Errorf("write %s: %w", rc, err)
	}
	return InstallResult{
		Action:  action,
		Shell:   string(s),
		RCPath:  rc,
		Message: successMessage(s, rc, action),
	}, nil
}

// manualResult 构造降级结果：返回 snippet 让用户手动处理。
func manualResult(s shell.Shell, snippet, msg string) InstallResult {
	return InstallResult{Action: ActionManual, Shell: string(s), Snippet: snippet, Message: msg}
}

// writeManagedBlock 把 snippet 作为 marker 块写入 rcPath（幂等），返回动作类型。
//   - rc 无 marker 块 → 备份后追加（appended）
//   - rc 有 marker 块 → 整块替换（updated）；内容未变则 noop
//
// 任何实际写入（非 noop）前，若原 rc 非空则备份（首次备份不覆盖，保留最早原始态）。
func writeManagedBlock(rcPath, snippet string) (action string, err error) {
	originalBytes, rerr := os.ReadFile(rcPath)
	original := ""
	if rerr == nil {
		original = string(originalBytes)
	} else if !os.IsNotExist(rerr) {
		return "", rerr
	}

	hadMarker := strings.Contains(original, markerBegin)
	// BOM 属于文件编码，不参与首行 marker 匹配，比较和写回时仍予保留。
	content, hasBOM := strings.CutPrefix(original, string(utf8BOM))
	composed, err := composeManaged(content, snippet)
	if err != nil {
		return "", err
	}
	if hasBOM {
		composed = string(utf8BOM) + composed
	}
	if composed == original {
		return ActionNoop, nil
	}

	if original != "" {
		if err := backupRC(rcPath, originalBytes); err != nil {
			return "", err
		}
	}

	if err := atomicWriteRC(rcPath, []byte(composed)); err != nil {
		return "", err
	}
	if hadMarker {
		return ActionUpdated, nil
	}
	return ActionAppended, nil
}

// 首次备份失败就停止更新。已存在的普通备份仍保留，不跟随意外链接。
func backupRC(rcPath string, data []byte) error {
	path := rcPath + ".cc-select.bak"
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		if fi, statErr := os.Lstat(path); statErr == nil && fi.Mode().IsRegular() {
			return nil
		}
	}
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(path)
		return errors.Join(werr, cerr)
	}
	return nil
}

// composeManaged 只替换完整且不嵌套的受管块。标记残缺时拒绝猜测用户内容边界。
func composeManaged(original, snippet string) (string, error) {
	snippet = strings.TrimRight(snippet, "\n") + "\n"
	var kept []string
	inBlock := false
	for _, ln := range strings.Split(original, "\n") {
		line := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(line, markerBegin):
			if inBlock {
				return "", i18n.E("errors.rcinteg.invalidMarkers")
			}
			inBlock = true
		case strings.HasPrefix(line, markerEnd):
			if !inBlock {
				return "", i18n.E("errors.rcinteg.invalidMarkers")
			}
			inBlock = false
		case !inBlock:
			kept = append(kept, ln)
		}
	}
	if inBlock {
		return "", i18n.E("errors.rcinteg.invalidMarkers")
	}
	base := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if base == "" {
		return snippet, nil
	}
	return base + "\n\n" + snippet, nil
}

// atomicWriteRC 以临时文件+rename 原子写回 rc 全文，保留原文件权限。
// 若 rc 是符号链接（dotfiles 仓库常见），写到链接指向的真实文件，保留软链
// （回归等价于 shell 的 `>>` 跟随软链行为；避免 os.Rename 把软链替换成普通文件）。
func atomicWriteRC(path string, data []byte) error {
	// .ps1（PowerShell $PROFILE）写 UTF-8 BOM：Windows PowerShell 5.1 靠 BOM 识别 UTF-8，
	// 否则按系统 ANSI(GBK)读，UTF-8 中文注释字节错位会破坏语法。已有 BOM 则不重复加。
	// Unix rc（.zshrc/.bashrc）维持无 BOM。
	if strings.HasSuffix(strings.ToLower(path), ".ps1") && !bytes.HasPrefix(data, utf8BOM) {
		data = append(utf8BOM, data...)
	}
	writePath := path
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			writePath = resolved
		}
	}
	dir := filepath.Dir(writePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf(i18n.T("errors.rcinteg.createDir"), err)
	}
	perm := os.FileMode(0o644)
	if fi, err := os.Stat(writePath); err == nil {
		perm = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(dir, ".cc-select-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, writePath); err != nil {
		cleanup()
		return err
	}
	return nil
}

// hasLegacy 检测老的无 marker 集成块（各 shell 函数定义语法不同）。best-effort。
func hasLegacy(content string, s shell.Shell) bool {
	switch s {
	case shell.Zsh, shell.Bash:
		return strings.Contains(content, "ccs()")
	case shell.PowerShell:
		return strings.Contains(content, "function ccs")
	}
	return false
}

// strategyFor 返回 shell 对应的 rc 定位策略。新增 shell 在此注册。
func strategyFor(s shell.Shell) (Strategy, bool) {
	switch s {
	case shell.Zsh, shell.Bash:
		return unixStrategy{shell: s}, true
	case shell.PowerShell:
		return pwshStrategy{}, true
	}
	return nil, false
}

func successMessage(s shell.Shell, rc string, action string) string {
	switch action {
	case ActionNoop:
		return fmt.Sprintf(i18n.T("errors.rcinteg.upToDate"), s, rc)
	case ActionUpdated:
		return fmt.Sprintf(i18n.T("errors.rcinteg.updated"), s, rc)
	}
	switch s {
	case shell.PowerShell:
		return fmt.Sprintf(i18n.T("errors.rcinteg.writtenPowershell"), rc)
	default:
		return fmt.Sprintf(i18n.T("errors.rcinteg.writtenUnix"), rc, rc)
	}
}

func manualMessage(s shell.Shell, resolveErr error) string {
	if s == shell.PowerShell {
		return i18n.T("errors.rcinteg.manualPowershell")
	}
	if resolveErr != nil {
		return fmt.Sprintf(i18n.T("errors.rcinteg.manualRc"), resolveErr)
	}
	return i18n.T("errors.rcinteg.manualGeneric")
}
