package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/cc-select/cc-select/internal/i18n"
	"github.com/cc-select/cc-select/internal/updater"
)

// 内置 CLI 安装器（US2，FR-004/FR-005；契约 contracts/desktop-api.md §3.3）。
//
// 四态语义：
//   - PATH 无 cc-select        → installed（写入首个可写目标目录）
//   - 已装同版本（本工具格式） → reinstalled（原地幂等覆盖）
//   - 已装旧版本               → upgraded（原地覆盖）
//   - 已装外部/无法识别二进制  → external-binary 冲突（409）；confirmOverwrite 后 overwritten
//   - 目标目录全部无权限       → permission 冲突（409）；unix 依序回落（/usr/local/bin → ~/.bin）
//
// 版本识别格式：`cc-select <version>`（internal/cli 的 --version 输出）。
// 本文件消息暂用英文直串（与 web 层 writeError 兜底一致），i18n 键化记为后续增强。

const (
	conflictExternal   = "external-binary"
	conflictPermission = "permission"
)

// 测试缝（沿用 internal/web/api.go 的 var fn 模式）：单测注入假 LookPath。
var lookPathFn = exec.LookPath

type cliKind int

const (
	cliNone cliKind = iota
	cliOurs
	cliExternal
)

type installResult struct {
	InstalledPath    string `json:"installedPath"`
	InstalledVersion string `json:"installedVersion"`
	Action           string `json:"action"`
	Hint             string `json:"hint,omitempty"`
}

type installConflict struct {
	Kind    string `json:"conflict"`
	Path    string `json:"installedPath,omitempty"`
	Version string `json:"installedVersion,omitempty"`
	Hint    string `json:"hint,omitempty"`
}

type installOptions struct {
	// TargetDirs 是候选安装目录（按序回落）；已安装场景忽略（原地升级）。
	TargetDirs       []string
	EmbeddedVersion  string
	ExtractEmbedded  func(dest string) error
	ConfirmOverwrite bool
}

// cliFileName 平台二进制名（Windows 带 .exe）。
func cliFileName() string {
	if runtime.GOOS == "windows" {
		return "cc-select.exe"
	}
	return "cc-select"
}

// CLI 发布版是裸版本号，git describe 构建可能带 v 前缀或仅有短哈希。
var versionLine = regexp.MustCompile(`^cc-select v?(dev|[0-9a-f]{7,40}(-dirty)?|[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.+-]+)?)$`)

func parseOurVersion(out string) (string, bool) {
	m := versionLine.FindStringSubmatch(out)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// probeCliVersion 执行 <bin> --version 并返回首行去换行输出。
// 带超时：PATH 上若是挂起的损坏 shim，不能拖死 HTTP handler（评审 MED-1）。
func probeCliVersion(bin string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--version").Output()
	if err != nil {
		return "", err
	}
	line := bytes.SplitN(bytes.TrimSpace(out), []byte("\n"), 2)[0]
	return string(bytes.TrimRight(line, "\r")), nil // Windows \r\n 兼容
}

// detectInstalledCLI 探测 PATH 上的 cc-select 状态。
func detectInstalledCLI() (path, version string, kind cliKind) {
	p, err := lookPathFn("cc-select")
	if err != nil || !filepath.IsAbs(p) {
		return "", "", cliNone
	}
	if !inAppImage(p) {
		return inspectCLI(p)
	}

	// AppRun 将挂载目录放在 PATH 首位。只搜索挂载点以外的可执行文件，
	// 避免以 --version 再次启动 GUI 或把只读目录当作安装目标。
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) || inAppImage(dir) {
			continue
		}
		if next, err := lookPathFn(filepath.Join(dir, cliFileName())); err == nil && !inAppImage(next) {
			return inspectCLI(next)
		}
	}
	return "", "", cliNone
}

func inAppImage(path string) bool {
	mount := os.Getenv("APPDIR")
	if !filepath.IsAbs(mount) {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
		if root, e := filepath.EvalSymlinks(mount); e == nil {
			mount = root
		}
	}
	rel, err := filepath.Rel(mount, path)
	return err == nil && filepath.IsLocal(rel)
}

func inspectCLI(p string) (string, string, cliKind) {
	out, err := probeCliVersion(p)
	if err != nil {
		return p, "", cliExternal
	}
	if v, ok := parseOurVersion(out); ok {
		return p, v, cliOurs
	}
	return p, "", cliExternal
}

// GUI 进程可能尚未继承安装时更新的 PATH，每次操作重新定位 CLI。
func resolveDesktopCLI() (string, error) {
	p, _, kind := desktopCLI()
	if kind == cliOurs {
		return p, nil
	}
	return "", errors.New(i18n.T("desktop.cliRequired"))
}

func desktopCLI() (string, string, cliKind) {
	if p, v, kind := detectInstalledCLI(); kind != cliNone && filepath.IsAbs(p) {
		return p, v, kind
	}
	for _, dir := range defaultInstallDirs() {
		if !filepath.IsAbs(dir) || inAppImage(dir) {
			continue
		}
		candidate := filepath.Join(dir, cliFileName())
		if _, v, kind := inspectInstalledFile(candidate); kind == cliOurs {
			return candidate, v, kind
		}
	}
	return "", "", cliNone
}

// PATH 之外仅探测安装目标目录中的常规文件，保留同名软链接的覆盖确认。
func inspectInstalledFile(candidate string) (string, string, cliKind) {
	fi, err := os.Lstat(candidate)
	if os.IsNotExist(err) {
		return "", "", cliNone
	}
	if err != nil || !fi.Mode().IsRegular() {
		return candidate, "", cliExternal
	}
	return inspectCLI(candidate)
}

// cliInstallPolicy 同时用于展示和安装。已识别 CLI 仍可供路由调用，但不替换软链、
// 包管理器的文件或更高版本。confirmOverwrite 仅适用于未识别的普通文件。
func cliInstallPolicy(path, installed, embedded string) (blocked string, upgrade bool) {
	if fi, err := os.Lstat(path); err == nil && !fi.Mode().IsRegular() {
		return "managed", false
	}
	if managedCLI(path) {
		return "managed", false
	}
	if target, err := filepath.EvalSymlinks(path); err == nil && managedCLI(target) {
		return "managed", false
	}
	if installed == "" || installed == "unknown" || installed == strings.TrimPrefix(embedded, "v") {
		return "", false
	}
	cmp, ok := updater.CompareReleaseVersions(installed, embedded)
	if !ok {
		return "unversioned", false
	}
	if cmp > 0 {
		return "newer", false
	}
	return "", cmp < 0
}

func managedCLI(path string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(path, `\`, "/"))
	return updater.DetectManager(path) != updater.ManagerNone || strings.Contains(normalized, "/scoop/shims/")
}

// installEmbeddedCLI 把内置 CLI 安装到 PATH。返回 (结果, 冲突, 错误)：
// 冲突非 nil 时 HTTP 层转 409，错误转 500。
func installEmbeddedCLI(opts installOptions) (installResult, *installConflict, error) {
	path, ver, kind := detectInstalledCLI()

	targets := opts.TargetDirs
	if kind != cliNone {
		targets = []string{filepath.Dir(path)}
	}
	for i, dir := range targets {
		if !filepath.IsAbs(dir) || inAppImage(dir) {
			continue
		}
		dest := filepath.Join(dir, cliFileName())
		if kind == cliNone {
			_, ver, kind = inspectInstalledFile(dest)
		}
		if blocked, _ := cliInstallPolicy(dest, ver, opts.EmbeddedVersion); blocked != "" {
			return installResult{}, &installConflict{Kind: blocked, Path: dest, Version: ver}, nil
		}
		if kind == cliExternal && !opts.ConfirmOverwrite {
			return installResult{}, &installConflict{Kind: conflictExternal, Path: dest, Version: "unknown",
				Hint: fmt.Sprintf("%s is not managed by CC Select; overwrite it explicitly to proceed", dest)}, nil
		}
		if err := stageCLI(dest, opts.ExtractEmbedded); err != nil {
			if !errors.Is(err, os.ErrPermission) {
				return installResult{}, nil, fmt.Errorf("install %s: %w", dest, err)
			}
			if kind != cliNone || i == len(targets)-1 {
				return installResult{}, &installConflict{Kind: conflictPermission, Path: dir, Hint: permissionHint(dir)}, nil
			}
			continue
		}
		return describeInstall(dest, opts.EmbeddedVersion, kind, ver, i > 0), nil, nil
	}
	return installResult{}, &installConflict{Kind: conflictPermission, Hint: permissionHint("")}, nil
}

// pathCliDetector 是 cliDetector 的真实实现：包装 detectInstalledCLI。
// 外部/无法识别的二进制版本记为 "unknown"（前端据此展示覆盖确认，data-model §1.2）。
type pathCliDetector struct{}

func (pathCliDetector) Detect() (string, string, bool) {
	p, v, kind := desktopCLI()
	switch kind {
	case cliNone:
		return "", "", false
	case cliOurs:
		return p, v, true
	default:
		return p, "unknown", true
	}
}

func permissionHint(dir string) string {
	if runtime.GOOS == "windows" {
		return "cannot write to " + dir + "; check directory permissions"
	}
	return fmt.Sprintf("no writable install directory (tried %s); fix permissions or set CC_SELECT_INSTALL_DIR", dir)
}

func describeInstall(dest, embedded string, kind cliKind, ver string, fellBack bool) installResult {
	dir := filepath.Dir(dest)
	res := installResult{InstalledPath: dest, InstalledVersion: embedded}
	switch {
	case kind == cliNone:
		res.Action = "installed"
		if fellBack {
			res.Hint = fmt.Sprintf("installed to %s; add it to your PATH", dir)
		}
	case kind == cliOurs:
		if cmp, _ := updater.CompareReleaseVersions(ver, embedded); cmp < 0 {
			res.Action = "upgraded"
		} else {
			res.Action = "reinstalled"
		}
	default: // cliExternal + confirmed
		res.Action = "overwritten"
	}
	// 二进制已就位是既成事实；PATH 注册（Windows）失败降级为提示而非 500——
	// 避免状态与事实相反（评审 MED-2：重试仍在同一步失败）。
	if err := afterInstall(dir); err != nil {
		res.Hint = fmt.Sprintf("installed to %s, but PATH registration failed: %v", dir, err)
	}
	return res
}

// 首装可能没有目标目录。临时文件与目标位于同一目录，避免覆盖旧文件或并发共用同一路径。
func stageCLI(dest string, extract func(string) error) error {
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".cc-select-incoming-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Close(); err != nil {
		return err
	}
	if err := extract(tmp); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0755); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}
