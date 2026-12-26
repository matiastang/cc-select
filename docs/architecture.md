# 架构设计

> 本文给出 `cc-select` 的整体架构：双形态分工、eval 两层结构、数据模型、配置生效语义。
> 上游：需求 [R1](./requirements.md#r1-shell-级模型服务商隔离)/[R4](./requirements.md#r4-图形化界面配置服务商)，约束见 [需求分析](./requirements-analysis.md#4-核心架构约束动手前必读)。

---

## 1. 要解决什么问题

Claude Code 默认只读一份全局配置 `~/.claude/settings.json`。当用户需要在同一台机器的不同终端里同时跑多个模型服务商时，全局配置会导致"一改全改"。

`cc-select` 的架构目标是把"全局配置"拆成"按终端选择"：

- 每个终端自己决定用哪家 provider；
- 配置（provider 的 URL/key/model）集中管理，但切换只在当前 shell 生效；
- GUI 负责可视化配置，CLI 负责秒切。

---

## 2. 双形态：GUI 配置 + CLI 切换

`cc-select` 是**双形态**工具：GUI 负责"配置 provider"，CLI + `ccs` 命令负责"切换 provider"。两者读写**同一份配置**，职责分离、天然解耦。

```
┌─────────────────────────────────────────────────────────┐
│  GUI 配置界面  (provider 的增删改查,可视化表单)            │
│   - 列出所有 provider,点击编辑(URL/Key/Model 输入框)      │
│   - 双形态同源:ccs gui 起本地 Web / Wails 桌面 App         │
└───────────────────────────┬─────────────────────────────┘
                            │ 读写
                            ▼
        ┌───────────────────────────────────────┐
        │  共享配置存储 (JSON 两层)                │
        │  ← GUI 写配置,CLI 读配置                │
        └───────────────────┬───────────────────┘
                            │ 读取
                            ▼
┌─────────────────────────────────────────────────────────┐
│  cc-select CLI 二进制  (读配置,输出 export 语句)           │
│   - use / list / current / init / language 等           │
│   - 只"输出"要 export 的内容,绝不改调用方 shell 环境       │
└───────────────────────────┬─────────────────────────────┘
                            │  cc-select use glm → 输出 export 语句
                            ▼
┌─────────────────────────────────────────────────────────┐
│  ccs 别名 + shell 函数  (装到 ~/.zshrc / ~/.bashrc)        │
│   - ccs 是 cc-select 的短别名,二者功能等价                │
│   - 仅 use 走 eval "$(cc-select use glm)" ← 关键这步       │
│   - 由 shell 自己执行 export,因此能改"当前"shell 环境       │
│   - 维护 CC_SELECT_ACTIVE 变量;未来可在 PS1 显示当前 provider│
└───────────────────────────┬─────────────────────────────┘
                            │
                            ▼
            claude  (继承父 shell 的环境变量,用对应服务商)
```

职责划分：
- **GUI** → 配置（慢工出细活：填长 key、批量管理、可视化）。
- **`ccs` 命令** → 切换（秒切：终端敲一行）。

---

## 3. 切换层：CLI + shell wrapper（核心约束）

切换这条链路必须拆成 CLI 二进制 + `ccs` shell 函数两层，原因见 [需求分析 §4](./requirements-analysis.md#4-核心架构约束动手前必读)（子进程不能改父 shell 环境）。

`ccs` 不是二进制，而是 shell 函数——只有函数体内的 `eval` 才能在"当前这个 shell"里执行 export。命令细节见 [CLI 设计](./cli-design.md)。

### 3.0 切换机制：CLAUDE_CONFIG_DIR（关键）

**`ccs use X` 不再 export 一堆 `ANTHROPIC_*`，而是只 export 一个 `CLAUDE_CONFIG_DIR` 指向 X 的独立配置目录。**

背景：实测确认 claude 启动时优先用 `~/.claude/settings.json` 的 env、**覆盖** shell 环境变量（见 [工程细节 §6](./engineering-decisions.md#6-为何改用-claude_config_dir)）。所以 export `ANTHROPIC_*` 对 claude 无效。改用 claude 官方支持的 `CLAUDE_CONFIG_DIR`——指向独立目录后，claude 读该目录的 `settings.json`，隔离且生效。

- **普通 provider** 通过 `CLAUDE_CONFIG_DIR` 指向对应的隔离目录，各模式路径见第 4 节。
- **官方 provider**（`claude-official`）：`unset CLAUDE_CONFIG_DIR`，让 claude 回默认 `~/.claude`（复用用户既有登录态/全局配置）

shell 集成机制（`eval` 注入）不变，只是注入的变量从"一堆 ANTHROPIC_*"换成"一个 `CLAUDE_CONFIG_DIR`"。

> 默认模式共享历史，仅隔离设置。Full 保留独立目录，proxy 使用本地路由。详见 [隔离粒度设计](./isolation-modes.md)。

### 3.1 跨平台约束（满足 Q6：macOS/Linux/Windows）

需同时跑在三大平台，架构各层需注意：

| 层 | 跨平台要点 |
|---|---|
| 环境变量隔离机制 | macOS/Linux 用 `export`/`unset`；Windows PowerShell 用 `$env:VAR`（process scope，**与 `export` 同义**）。详见 [Windows 评估](./windows-support.md)。 |
| shell 集成 | 已实现 zsh / bash（共用 emitter）、PowerShell；`init` 按 shell 类型分发（zsh/bash/fish/PowerShell）。fish 待后续接入。 |
| 存储位置 | 配置目录按 OS 惯例（`~/.cc-select/` 可统一，或 Windows 用 `%USERPROFILE%`）。 |
| GUI（Web/桌面双形态） | Web：HTTP 服务 + 浏览器跨平台天然一致；桌面：Wails v3 三平台出包（Linux 依赖系统 WebKitGTK，缺失时应用内报错指引）。 |

> **Windows 评估结论：可行 ✅**。Windows 上 shell 级隔离与 Unix 同构——PowerShell 的 `$env:VAR`（process scope，不持久）等价于 `export`，子进程同样继承；Claude Code 官方支持 native Windows + `ANTHROPIC_BASE_URL` 路由。PowerShell 集成与 `$PROFILE` 写入（含 UTF-8 BOM 处理）已由 CI 的「Windows PowerShell integration」步骤覆盖。唯一限制：**仅支持 PowerShell，不支持 CMD**（CMD 无函数/profile 机制，只有全局污染的 `setx`）。详见 [Windows 支持评估](./windows-support.md)。

---

<a id="4-数据模型元信息索引-profile-真值-偏好三层"></a>

## 4. 数据模型与保存顺序

配置默认位于 `~/.cc-select`。JSON 文件分别原子写入，服务商与偏好变更在同一把文件锁下执行。

| 文件 | 内容 |
|---|---|
| `providers.json` | 供应商 ID、名称、隔离模式覆盖、预设、认证字段、API 格式及 env 声明。`profileMode` 标识上次保存的布局，`generation` 区分同名重建和重复保存。旧记录允许缺少这两个字段。 |
| `profiles/<id>/settings.json` | Full 模式的运行设置，保留手工设置和独立历史。 |
| `runtime/<id>/settings-only/settings.json` | 从全局设置合并非 env 字段，使用供应商自己的 env。 |
| `runtime/<id>/proxy/…/settings.json` | 代理运行设置。env 仅含本地路由地址。终端隔离目录使用终端标识的摘要，原值通过 shell 注入。 |
| `prefs.json` | 全局模式、语言、钥匙串开关和桌面偏好。模式优先级依次为单次 `--mode`、供应商覆盖、全局偏好和默认的 settings-only。 |

官方供应商没有独立目录。旧记录仅有运行配置时，首次切换代理先按钥匙串偏好迁移 env。偏好或密钥读取失败会阻止相关保存。语言初始化可单独回退，帮助和版本命令仍可用。

### 凭据和并发编辑

钥匙串默认关闭。开启后，声明中的 `ANTHROPIC_AUTH_TOKEN` 和 `ANTHROPIC_API_KEY` 使用带版本的引用。**Full 和 settings-only 的运行文件仍需写入可供 Claude 读取的明文**。关闭该选项不会自动把已有引用转回明文。详见 [技术选型](./tech-stack.md)。

1. 详情接口根据供应商声明与运行文件原始字节计算 `revision`，随后才将运行时凭据还原为已保存的引用。列表不返回敏感字段值。
2. 编辑器带回版本。服务端在锁内重新读取并校验，不匹配时返回 HTTP 409，界面保留草稿。旧客户端未传版本时仍可保存，无法获得这项冲突保护。
3. CLI 和 Web 共用 `app.SaveProvider`。校验引用的供应商、字段及目标地址后，暂存新密钥，再构造运行文件并发布声明。声明写入失败时恢复原文件并撤销暂存。提交后尽力移除失效的版本化引用，保留兼容旧格式的条目。
4. 删除时先提交声明变更，再清理目录。目录删除失败时尝试恢复声明。多文件和系统钥匙串之间没有跨进程崩溃恢复日志。

列表使用单次请求的配置快照，直连模式逐项读取对应运行文件。代理模式从声明取得上游，避免路由地址变化导致编辑时丢失供应商配置。

---

## 5. GUI 配置界面

GUI 专门做 provider 的可视化配置（增删改查）。

**选定形态：双形态并存**（满足 [R4](./requirements.md#r4-图形化界面配置服务商)/[Q2](./requirements.md#待用户确认的开放问题含已定决策)，2026-10-26 起生效）：① **本地 Web 服务**——`cc-select gui` 起本地 HTTP 服务，自动打开浏览器访问配置页；② **Wails v3 桌面 App**（v0.1.0，Issue #12）——双击即开原生窗口，支持托盘常驻 / 开机自启 / 应用内自更新。两者是**同一前端、同一份配置存储**，界面与数据零分叉。

| 方案 | 状态 | 说明 | 优点 | 缺点 |
|---|---|---|---|---|
| **本地 Web 服务 + 浏览器** | ✅ **保留** | `cc-select gui` 起服务，自动开浏览器 | 无需打包桌面 App、跨平台天然、与 CLI 语言解耦 | 非常驻，每次要起服务 |
| **Wails v3 桌面 App** | ✅ **转正（v0.1.0）** | `desktop/` 原生窗口 + 系统托盘 | 体验最好，可常驻 | 需打包，体积较大（zip ≤40MB 门禁） |
| Tauri / Electron | 🔁 备选 | — | — | 未采用：Wails 与 Go 同栈，可直接复用 `internal/*` |

> 决策沿革：最初只选 Web 路线，关键收益是 **GUI 与 CLI 实现语言解耦**——语言选型（[Q1](./requirements.md#待用户确认的开放问题含已定决策)）可独立按 CLI 开发效率决定，不被 GUI 绑架。后按用户需求（Issue #12）将桌面形态转正：因配置存储本就是共享文件（见 §4），且 Wails 允许直接复用 Go 业务包与既有 Web handler，扩展桌面形态对 CLI 零影响、对 Web 形态零改动。

**桌面端架构**（`desktop/`，设计契约见 [specs/003](../specs/003-desktop-client/)）：桌面包只做"壳"——窗口、资产服务、托盘、更新与系统集成，业务逻辑全部复用 `internal/*` 包。桥接层（`desktop/bridge.go`）在既有 `internal/web.Handler()`（API + 静态资产，零改动复用）之上叠加桌面专属语义：`/api/v1/desktop/*` 命名空间（info / settings / cli / tray）与 update 端点桥接到 Wails Updater。桌面专属能力：系统托盘（点击 provider 复制 `ccs use <id>` 命令，切换仍在终端执行以保持 per-shell 隔离）、应用内一键安装 `ccs` 到 PATH（内嵌 CLI 二进制）、开机自启、应用内自更新（与 CLI 同一 GitHub Releases 通道）。桌面偏好（托盘常驻 / 自启 / 自动检查更新）存于同一份 `prefs.json`。

当前配置界面（Web 与桌面同源，同一前端）提供：
- provider 列表（脱敏显示 env 键名，敏感值不返回前端）；
- 创建/编辑 provider：
  - **Preset 下拉**：选择内置供应商 preset 自动填充 Base URL、默认模型、模型映射等 env 字段；
  - **结构化字段编辑器**：API Key、Base URL、模型映射、Claude 通用开关、高级选项（API 格式 / 认证字段）；
  - **原始 JSON tab**：直接编辑完整 `settings.json`（与 preset 模式二选一，保持向后兼容）；
- 全局隔离模式切换；
- 顶部 banner 一键安装 shell 集成；
- 语言切换（en/zh）。

---

## 6. 配置生效语义（满足 R8，必须讲清）

GUI 保存供应商时会更新声明和所选布局的运行文件。各终端仍使用各自的 `CLAUDE_CONFIG_DIR` 和路由身份。GUI 无法修改父终端的环境变量。

| 操作 | 生效范围 |
|---|---|
| 编辑当前布局的供应商 | 使用该运行文件的终端下次启动 Claude 时读取新值。运行中是否即时加载取决于字段与客户端版本。 |
| 修改布局或全局默认模式 | 在目标终端重新执行 `ccs use <id>` 以切换运行目录。 |
| 通过代理切换路由 | 后续请求按该终端的路由表选择上游，其他终端保持原路由。 |

`current` 优先查询当前终端的有效路由，找不到时使用 `CC_SELECT_ACTIVE`。配置范围和重读行为见 [验收测试](./acceptance-tests.md)。

---

## 7. 多语言（i18n）

CLI 与 Web GUI 共享语言偏好，支持 en / zh：

- 优先级：`CC_SELECT_LANGUAGE` 环境变量 > `~/.cc-select/prefs.json` 的 `language` > 操作系统检测 > 默认英文。
- CLI 提供 `cc-select language [en|zh]` 命令查看/设置。
- Web GUI 顶部有语言切换器，切换后同步保存到后端偏好。

详见 [CLI 设计](./cli-design.md) 与 [验收测试 AC12](./acceptance-tests.md#ac12-多语言i18n）。
