# cc-select

**[English](../../README.md) | [中文](./README.zh.md) | [日本語](./README.ja.md)**

Claude Code 的 Shell 级 AI 服务商隔离 —— 每个终端窗口可自选 provider。

`cc-select` 让同一台机器上的不同终端窗口在使用 Claude Code 时选择不同的 AI 模型服务商。它是 [cc-switch](https://github.com/farion1231/cc-switch) 的 shell 级对应方案：cc-switch 通过改写 `~/.claude/settings.json` 做全局切换，而 `cc-select` 只影响当前终端及其子进程。

## 安装

### macOS / Linux（Homebrew）

一条命令安装（无需先执行 `brew tap`）：

```bash
brew install matiastang/cc-select/cc-select
```

也可以先显式添加 tap 再安装：

```bash
brew tap matiastang/cc-select
brew install cc-select
```

### Windows（Scoop）

一条命令安装（无需先执行 `scoop bucket add`）：

```powershell
scoop install https://raw.githubusercontent.com/matiastang/scoop-cc-select/main/cc-select.json
```

也可以先显式添加 bucket 再安装：

```powershell
scoop bucket add cc-select https://github.com/matiastang/scoop-cc-select
scoop install cc-select
```

### macOS / Linux（安装脚本）

如果你没有 Homebrew，可以用官方脚本安装或更新：

```bash
curl -fsSL https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.sh | sh
```

安装到指定目录：

```bash
curl -fsSL https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.sh | sh -s -- --dir /usr/local/bin
```

脚本会自动检测已有安装的目录并替换其中的二进制；否则默认安装到 `~/.local/bin`（必要时使用 `/usr/local/bin`）。

### Windows（安装脚本）

如果你没有 Scoop，可以用官方 PowerShell 脚本安装或更新：

```powershell
irm https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.ps1 | iex
```

脚本会安装到 `%LOCALAPPDATA%\cc-select`，将其加入用户 PATH，并原地更新已有安装。

> 注意：Windows ARM64 尚未支持，目前仅发布 Windows amd64 构建。

### 手动安装

从 [GitHub Releases](https://github.com/matiastang/cc-select/releases) 下载对应平台的压缩包，将 `cc-select`（Windows 为 `cc-select.exe`）解压到 `PATH` 中的某个目录，然后继续下面的 shell 集成步骤。

## 更新

更新方式取决于你当初的安装方式：

| 安装方式 | 更新命令 |
|---|---|
| Homebrew | `brew upgrade cc-select` |
| Scoop | `scoop update cc-select` |
| 安装脚本 / 手动下载 | `cc-select update` |

`cc-select update` 会检查 GitHub Releases，下载对应平台的压缩包，对照 `checksums.txt` 做 SHA-256 校验，然后原地替换二进制（替换前会先备份当前二进制）。对于 Homebrew/Scoop 安装和 dev 构建，它会拒绝自更新——这些情况请改用包管理器命令或安装脚本。

常用 flag：

```bash
cc-select update --check    # 仅检查是否有新版本
cc-select update --dry-run  # 下载并校验，但不替换二进制
```

更新后，已在运行的进程（包括正在运行的 `cc-select gui`）仍是旧版本——重启它们以使用新版本。当有新版本可用时，Web 配置页的页头也会显示更新按钮。

## 桌面客户端

从 [GitHub Releases](https://github.com/matiastang/cc-select/releases) 下载基于 [Wails v3](https://v3.wails.io) 的桌面客户端。

| 平台 | 下载文件 |
|---|---|
| macOS（Apple Silicon） | `cc-select-desktop_<version>_darwin_arm64.zip`，内含 `CC Select.app` |
| Windows x64 | `cc-select-desktop_<version>_windows_x64.zip` 仅含 `CC Select.exe`。需要安装器时可另行下载 `cc-select-desktop_<version>_windows_x64-installer.exe`。 |
| Linux x64 | `cc-select-desktop_<version>_linux_x64.AppImage`，运行前请赋予文件执行权限。 |

桌面客户端与 Web 配置页共用界面，与 CLI 共享 `~/.cc-select/` 下的数据和语言偏好。在「桌面端」可设置登录自启和关窗后驻留托盘。点击托盘中的服务商会复制 `ccs use <id>`，在目标终端执行后才会切换。

- 关闭「启动时自动检查更新」也会停止定时检查。你仍可在页头点击「检查更新」。点击「立即更新」下载并校验后，再点击「重启并应用」完成更新。若重启失败，可直接重试，无需重新下载。
- 点击「安装 ccs 到 PATH」可安装内置的 `cc-select` 可执行文件。要使用 `ccs`，还需完成下方的 Shell 集成。应用会保留比内置版本更新的 CLI、符号链接和识别出的托管安装。通过 Homebrew 或 Scoop 安装的 CLI 请用原包管理器更新。覆盖未识别的同名程序前需要确认。

从源码构建时，先执行 `make desktop-build`，再运行 `./bin/cc-select-desktop`。如需打包，请执行 `make desktop-package`，详见 [desktop/README.md](../../desktop/README.md)。

## 快速开始

### 1. Shell 集成

`cc-select init` 会输出 `ccs` 所需的 shell 包装函数。把它追加到 shell 启动文件后重载即可：

```bash
# macOS / Linux — zsh
cc-select init >> ~/.zshrc && source ~/.zshrc

# macOS / Linux — bash
cc-select init >> ~/.bashrc && source ~/.bashrc
```

```powershell
# Windows — PowerShell
if (!(Test-Path $PROFILE)) { New-Item -Path $PROFILE -ItemType File -Force }
cc-select init >> $PROFILE
. $PROFILE
```

> 已支持的 shell：**zsh / bash / PowerShell**。Windows 的 CMD 不支持；fish 暂未支持。
>
> 不想手动改启动文件？运行 `cc-select gui`，在网页界面点「一键安装」即可——它会自动写入启动文件（Windows 上还会自动创建 `$PROFILE` 并处理编码）。

### 2. 添加服务商

推荐通过 Web 配置界面操作：

```bash
cc-select gui
```

也可以在命令行中添加：

```bash
cc-select add glm
```

如果其他窗口先保存了同一服务商，编辑器会提示冲突并保留草稿。请先复制改动，重新打开该服务商，读取最新配置后再应用改动。若服务商使用密钥认证，更换服务地址或认证字段后，请先重新输入对应的密钥，再测试连接或保存。

### 3. 查看已添加的服务商

```bash
ccs list
```

### 4. 只在当前 shell 切换到该服务商

```bash
ccs use glm
```

## Windows 首次运行（SmartScreen / Smart App Control）

cc-select 是**未签名的开源**二进制。在 Windows 上：

- **SmartScreen**（所有用户）：首次运行可能提示「Windows 已保护你的电脑」——点「更多信息」→「仍要运行」。
- **Smart App Control (SAC)**（仅当你开启时）：SAC 会拦截未签名/未知 exe，且**没有**「仍要运行」选项。若已开启，需关闭 SAC（永久不可逆）或在未开启 SAC 的机器上运行。详见 [docs/windows-support.md §7](../windows-support.md#7-smart-app-control-与未签名可执行文件)。

## 工作原理

子进程无法修改父 shell 的环境变量，因此 `cc-select` 拆成两层协作：

1. `cc-select` 二进制只**打印** shell 语句（主要是 `export CLAUDE_CONFIG_DIR=...`）。
2. `ccs()` shell 函数（由 `cc-select init` 注入到 `~/.zshrc` 等启动脚本）在当前 shell 中 `eval` 这些语句。

选择自定义服务商时，`ccs use <provider>` 会将 `CLAUDE_CONFIG_DIR` 指向当前模式对应的配置目录。Claude Code 启动时会读取其中的 `settings.json`。

## 隔离模式

- **Mode B — `settings-only`（默认）**：每个 provider 仅隔离 `settings.json`；历史、插件、commands 等通过链接共享回 `~/.claude`。
- **Mode A — `full`**：整个 profile 目录完全隔离。
- **Mode P — `proxy`**（v0.0.6，可选启用）：本地路由 daemon 实现会话内热切——当前 provider 限额时，在运行中的 Claude Code 会话里执行 `cc-select route switch <provider>` 即可。详见 [docs/isolation-modes.md §10](../isolation-modes.md)。

v0.0.7 起（需 Claude Code ≥ 2.1.242）：新会话的 `/model` 显示当前 provider 的真实模型——由其所配 `ANTHROPIC_MODEL` / `ANTHROPIC_DEFAULT_*_MODEL` 派生、隐藏内置 Anthropic 目录——三种隔离模式统一生效。Mode P 下列表还随 `route switch` 在会话内刷新、无需重启，选择器中的选择会被代理如实执行。旧版 Claude Code 上 `use` 会给一行升级提示（注入无害但无效果）。已知限制：「当前模型」标记是 Claude Code 启动期字段，热切后会有滞后，直至在 `/model` 中选择或重启会话。

使用 `cc-select mode` 查看/设置全局默认；用 `cc-select edit <id> --mode ...` 或 `ccs use <id> --mode ...` 做 per-provider 覆盖或一次性覆盖。详见 [docs/isolation-modes.md](../isolation-modes.md)。

## 限额用完了？切换服务商接着干

当前会话的 provider 用量耗尽（如 GLM 的 5 小时窗口到了）时，可以切换到另一家并**继续同一段对话**——默认 Mode B 下，会话历史跨 provider 共享：

```bash
# 在运行中的会话里：Ctrl+D（或 /exit）退出——历史已自动保存
ccs use minimax        # 当前终端切换到另一家
claude --continue      # 带完整上下文继续最近一次会话
```

这就是文档化的「限额救急」工作流。注意：它依赖 Mode B 的历史共享；Mode A（`full`）下每个 provider 的历史各自隔离，跨 provider 续会话不适用。

**Mode P 下连退出都不用**：在运行中的会话里直接执行 `cc-select route switch <provider>`（在 Claude Code 内用 `!` 前缀）——后续请求即由新 provider 服务，v0.0.7 起 `/model` 列表也随之刷新、无需重启。

## 为什么 Claude Code 的 `!` 里用不了 `ccs`？

`ccs` 是 `cc-select init` 注入到 shell 启动文件（`.zshrc` / `.bashrc` / `$PROFILE`）里的**shell 函数**，只存在于加载过它的交互 shell 中。Claude Code 的 `!` 前缀命令由**非交互 bash**（Windows 上是 Git Bash）执行，不加载任何启动文件，因此报 `ccs: command not found`。这与本项目必须采用 wrapper 设计是同一条 Unix 约束：子进程无法向你的 shell 注入函数。

在 Claude Code 内（以及任何非交互 shell / 脚本中），请直接调用二进制：

```bash
! cc-select route switch glm
```

`route` 系列子命令专为免 wrapper 场景设计：只写路由表，不输出 eval 语句。注意此上下文中 `cc-select use <id>` 只会打印 export 语句而不生效——已启动的 Claude Code 进程的环境无法事后改变（设计如此）；会话内切换请用 Mode P 的 `route switch`。

## 安全说明

系统钥匙串**默认关闭**，`~/.cc-select/providers.json` 可能包含明文密钥。在 Web 配置页或桌面客户端的「安全」中开启后，只有该文件中的 `ANTHROPIC_API_KEY` 和 `ANTHROPIC_AUTH_TOKEN` 会迁入钥匙串。开启期间，清单为新保存和迁移的密钥保留带版本的 `$keychain:` 引用。关闭后已有引用会保留，密钥不会自动写回明文。

在 `full` 和 `settings-only` 直连模式下，Claude Code 仍需从当前配置目录的 `settings.json` 读取**明文密钥**。在 `proxy` 模式下，本地路由服务使用真实密钥，该模式的运行文件中不写入真实密钥。旧版配置首次切换到 `proxy` 时，若环境变量仅存在于原来的 `settings.json` 中，cc-select 会按当前钥匙串偏好将它们导入服务商清单。

## 构建

```bash
make all      # 构建前端 + 二进制，输出到 ./bin/cc-select
make test     # 运行 Go 单元测试
make vet      # 运行 go vet
make e2e      # 运行 Playwright 端到端测试
make check    # 运行所有静态检查（格式、类型、Lint、脚本、mod tidy）
make quality-coverage       # Go 内部包和前端覆盖率
go test -race -cover ./desktop  # 桌面端测试，需本机原生构建环境
```

## 本地开发

在仓库根目录执行一次命令即可安装依赖并注册 git hooks：

```bash
npm install
```

本地运行所有静态检查：

```bash
make check
```

自动格式化全部代码：

```bash
make fmt
```

`git commit` 时会通过 pre-commit hook 自动校验；任何静态检查不通过都会拦截提交。

## 许可

Apache License 2.0
