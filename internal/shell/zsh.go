package shell

import (
	_ "embed"
	"strings"
	"text/template"
)

// initZshTmpl 是 ccs() 函数体模板（由 //go:embed 嵌入）。
// use 走 eval 注入当前 shell，其余子命令直接转发——满足"ccs 是 cc-select 完整别名"。
var (
	//go:embed init_zsh.tmpl
	initZshTmpl string

	zshTmpl *template.Template
)

func init() {
	zshTmpl = template.Must(template.New("zsh-init").Parse(initZshTmpl))
}

// ZshEmitter 生成 zsh/bash 兼容的 export/unset 语句。
type ZshEmitter struct{}

// Emit 生成可直接 eval 的语句。每个语句独占一行。
// 值用单引号包裹，内部单引号转义为 '\”'——这是 shell 单引号串的标准安全转义，
// 防止 key/URL 中的特殊字符（$、空格、引号、反引号等）被解释。
func (ZshEmitter) Emit(changes []Change) string {
	return syntax{
		set:        "export %s=%s\n",
		setIfUnset: "if [ -z \"${%s:-}\" ]; then\n  export %s=%s\nfi\n",
		setRef:     "export %s=\"$%s\"\n",
		unset:      "unset %s\n",
		quote:      singleQuote,
	}.emit(changes)
}

// zshInitComment 刻意保持 ASCII-only（英文）。cc-select init 的输出会被 shell 重定向
// 捕获（>> ~/.zshrc 等）。为与 PowerShell 路径保持一致、避免日后本地化引入非 ASCII，
// 生成代码的注释统一与 locale 无关（zsh/bash 本身不受 GBK 影响，但同样保持 ASCII）。
// 见 docs/windows-support.md。
const zshInitComment = "# ccs is the short alias for cc-select: use is injected via eval, other subcommands are forwarded directly."

// InitSnippet 渲染 ccs() 函数。
func (ZshEmitter) InitSnippet(binaryPath string) string {
	return renderInit(zshTmpl, binaryPath, zshInitComment)
}

// singleQuote 把任意字符串转成单引号包裹的安全 shell 字面量。
func singleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
