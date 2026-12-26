// Package shell 把"环境变量变更集"翻译成具体 shell 语法的语句串。
//
// 这是可扩展核心：shell.go 定义抽象（Change / Emitter / Shell），
// 各 shell 的实现（zsh.go、powershell.go 等）单独成文。
// 新增 shell 只需实现 Emitter 接口 + 加一个 For() 分支。
//
// 与 internal/switcher 解耦：switcher 只负责"算出要做什么变更"，
// shell 只负责"把变更写成某种 shell 能 eval 的语句"。这让切换的正确性
// （清理 + 导出）可在不启动真 shell 的情况下被纯单测覆盖。
package shell

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/cc-select/cc-select/internal/i18n"
)

// Op 描述单个变更的操作类型。
type Op int

const (
	OpSet   Op = iota // export NAME=VALUE
	OpUnset           // unset NAME
	// OpSetIfUnset 仅在该变量当前为空时导出（守卫式）：每 shell 只生效一次，
	// 用于终端身份 CC_SELECT_TID 的生成（specs/001 研究 D6）——多次 use 不换身份。
	OpSetIfUnset
	// OpSetRef 引用式导出：NAME = 同 shell 里另一个变量的当前值（双引号展开）。
	// Value 是**源变量名**（非字面量），由各方言渲染成自己的引用形式——
	// zsh: export NAME="$SRC" / PowerShell: $env:NAME = "$env:SRC"。
	// 用于 Mode P 的 ANTHROPIC_AUTH_TOKEN="$CC_SELECT_TID"（specs/001 D5）。
	OpSetRef
)

// Change 是单个环境变量变更。
type Change struct {
	Op    Op
	Name  string // 环境变量名
	Value string // 仅 OpSet 用
}

// Shell 是支持的 shell 类型。
type Shell string

const (
	Unknown    Shell = ""
	Zsh        Shell = "zsh"
	Bash       Shell = "bash"
	PowerShell Shell = "powershell"
)

// Emitter 把变更集翻译成某种 shell 语法的语句串。
type Emitter interface {
	// Emit 输出可直接被 eval / Invoke-Expression 执行的语句串。
	Emit(changes []Change) string
	// InitSnippet 输出 ccs() shell 函数体（由 cc-select init 注入）。
	// binaryPath 是 cc-select 可执行文件的绝对路径。
	InitSnippet(binaryPath string) string
}

// For 返回指定 shell 的 Emitter。未知 shell 返回错误。
func For(s Shell) (Emitter, error) {
	switch s {
	case Zsh, Bash: // zsh/bash 的 export/unset 语法兼容，共用 ZshEmitter
		return ZshEmitter{}, nil
	case PowerShell:
		return PowerShellEmitter{}, nil
	default:
		return nil, fmt.Errorf(i18n.T("errors.shell.unsupported"), s)
	}
}

// JoinChanges 把多个变更的 Emit 结果拼成一段语句串（实现复用）。
func JoinChanges(parts []string) string {
	return strings.Join(parts, "")
}

// 各 shell 独立定义语法和字面量转义，操作顺序和引用语义保持一致。
type syntax struct {
	set, setIfUnset, setRef, unset string
	quote                          func(string) string
}

func (s syntax) emit(changes []Change) string {
	var b strings.Builder
	for _, c := range changes {
		switch c.Op {
		case OpSet:
			fmt.Fprintf(&b, s.set, c.Name, s.quote(c.Value))
		case OpSetIfUnset:
			fmt.Fprintf(&b, s.setIfUnset, c.Name, c.Name, s.quote(c.Value))
		case OpSetRef:
			fmt.Fprintf(&b, s.setRef, c.Name, c.Value)
		case OpUnset:
			fmt.Fprintf(&b, s.unset, c.Name)
		}
	}
	return b.String()
}

func renderInit(t *template.Template, binaryPath, comment string) string {
	var b strings.Builder
	data := map[string]string{"BinaryPath": binaryPath, "Comment": comment}
	if err := t.Execute(&b, data); err != nil {
		return ""
	}
	return b.String()
}
