# 测试验收

> 本文从需求 [requirements.md](./requirements.md) 反推验收标准：每条需求"做对了"的判定依据。
> 这些是人工/脚手架可执行的验收用例，确保实现符合需求与架构约束（[01](./requirements-analysis.md)/[02](./architecture.md)）。

---

## 用例索引（按需求）

| 用例组 | 验收的需求 | 阶段 |
|---|---|---|
| AC1 隔离性 | R1 | MVP |
| AC2 命令等价 | R2, R3 | MVP |
| AC3 切换正确性 | R2 + [04 §1](./engineering-decisions.md#1-切换时清理上一个-provider) | MVP |
| AC4 current 语义 | [04 §3](./engineering-decisions.md#3-current-命令的语义正确性) | MVP |
| AC5 GUI 配置 | R4 | 阶段 2 |
| AC6 生效语义 | R8 / [02 §6](./architecture.md#6-配置生效语义满足-r8必须讲清) | 阶段 2 |
| AC7 PS1 可视化 | R6 | 阶段 3 |
| AC8 key 安全 | R7 | 阶段 4 |
| AC9 多 shell | R2（扩展） | 阶段 5 |
| AC10 隔离粒度 | [isolation-modes.md](./isolation-modes.md) / [04 §7](./engineering-decisions.md#7-隔离粒度全隔离-vs-仅-settingsjson-隔离双模式) | 阶段 2 |
| AC11 shell 集成一键安装 | [distribution §2](./distribution.md#2-web-配置页一键安装-shell-集成已实现) | 阶段 3 |
| AC12 多语言（i18n） | CLI/GUI 语言偏好 | 阶段 4 |
| AC13 Preset 快速配置 | Preset 供应商模板 | 阶段 2 |
| AC14 自更新 | [distribution §3](./distribution.md#3-自更新已实现) | 阶段 5 |
| AC15 跨 provider 续会话 | R9（P0 降级工作流）/ [isolation-modes §2.1](./isolation-modes.md#21-mode-b-的直接收益跨-provider-续会话限额救急) | v0.0.6 |
| AC16 会话内热切（Mode P） | R9（P1）/ [isolation-modes §10](./isolation-modes.md#10-mode-p代理路由模式v006--r9-新增) | v0.0.6 |
| AC17 真实模型显示与切换 | R10 / [specs/002](../specs/002-model-picker-sync/)（modelPicker 注入 / 映射化改写 / 热切刷新） | v0.0.7 |

---

## AC1. 隔离性（R1）—— MVP 核心

**前提**：两个终端窗口 A、B，已配置 glm、deepseek 两个 provider。

| 步骤 | 预期 |
|---|---|
| 1. 终端 A 执行 `ccs use glm` | A 的 `claude` 走 GLM |
| 2. 终端 B 执行 `ccs use deepseek` | B 的 `claude` 走 DeepSeek |
| 3. 终端 A 再次启动 claude | 仍走 GLM，**未被 B 影响** |
| 4. 终端 B 执行 `echo $ANTHROPIC_BASE_URL` | 显示 DeepSeek 的 URL，不是 GLM 的 |

**判定**：两个终端的环境变量互不可见、互不影响。任一终端切换不改变另一终端。

---

## AC2. 命令等价性（R2, R3）

| 步骤 | 预期 |
|---|---|
| 1. 新终端执行 `cc-select use glm` | 输出 export 语句（不自动生效，符合 [03 §3](./cli-design.md#3-use-的特殊性为何它需要-shell-函数而非-alias)） |
| 2. 新终端执行 `ccs use glm` | **直接切换生效**（eval 注入） |
| 3. `ccs list` 与 `cc-select list` 输出 | 完全一致 |
| 4. `ccs current` 与 `cc-select current` 输出 | 完全一致 |

**判定**：`ccs` 是 `cc-select` 的完整等价别名，而非"只管切换"的子集。

---

## AC3. 切换正确性（R2 + 清理逻辑）

| 步骤 | 预期 |
|---|---|
| 1. `ccs use glm` 后，检查 `$CLAUDE_CONFIG_DIR` | 指向 glm 的 profile 目录 |
| 2. `ccs use claude-official`（空 provider） | `$CLAUDE_CONFIG_DIR` 被 **unset**（空值），不残留 glm 目录 |
| 3. `ccs use deepseek` | `$CLAUDE_CONFIG_DIR` 指向 deepseek 的 profile 目录，glm 配置已清理 |

**判定**：切换时上一个 provider 的 `CLAUDE_CONFIG_DIR` 被正确 unset/覆盖，无残留误导。

---

## AC4. current 语义正确性（04 §3）

| 步骤 | 预期 |
|---|---|
| 1. 终端 A `ccs use glm`，终端 B `ccs use deepseek` | 各自激活不同 provider |
| 2. 终端 A 执行 `ccs current` | 显示 `glm` |
| 3. 终端 B 执行 `ccs current` | 显示 `deepseek` |

**判定**：`current` 读的是 shell 内的 `$CC_SELECT_ACTIVE`，反映**本终端**状态，而非磁盘全局状态。

---

## AC5. GUI 配置（R4）

| 步骤 | 预期 |
|---|---|
| 1. 启动 `cc-select gui` | 打开 GUI 配置界面 |
| 2. 在 GUI 中新增/编辑/删除一个 provider | 操作成功，保存后反映到共享存储 |
| 3. 终端执行 `ccs list` | 能看到 GUI 刚改的 provider |
| 4. GUI 顶部「全局隔离模式」选择器 | 可切换 `settings-only` / `full`，保存后写入 `~/.cc-select/prefs.json` |
| 5. 编辑 provider 时「隔离模式」选择器 | 可选「继承全局 / 仅 settings.json 隔离 / 整目录隔离」，保存后写入 `providers.json` |
| 6. 重新打开 GUI 或切换编辑/列表 | 全局模式和每个 provider 的模式回显为上次保存的值 |

**判定**：GUI 能完成 provider 增删改查，能设置并回显全局与 per-provider 隔离模式，且与 CLI 共享同一份配置存储。

---

## AC6. 配置生效语义（R8）

| 步骤 | 预期 |
|---|---|
| 1. 终端 A 已 `ccs use glm`，并启动 claude | 走 GLM |
| 2. 在 GUI 中修改 glm 的 URL | 保存 |
| 3. 终端 A 中**已在运行**的 claude | **不自动**切到新 URL |
| 4. 终端 A 重新 `ccs use glm` 后启动 claude | 读到新 URL |

**判定**：GUI 改配置是改"模板"，已在用的终端需重新 `ccs use` 才生效。不自动同步（这是隔离的正确语义）。

---

## AC7. PS1 可视化（R6）

| 步骤 | 预期 |
|---|---|
| 1. `ccs use glm` 后查看提示符 | 显示 `[glm]`（或配置的格式） |
| 2. 未切换任何 provider | 提示符不显示或显示默认标记 |
| 3. 用户原有 PS1 自定义 | 不被破坏（或可通过开关配置） |

---

## AC8. key 安全（R7）

> 当前阶段：API key **以明文**落入 `~/.cc-select/profiles/<id>/settings.json`（文件权限 `0600`、目录 `0700`），风险等级同 `~/.claude/settings.json`。`internal/secrets` 与 keychain 占位机制已预留，尚未完全接入 CLI/Web 写入路径。

| 步骤 | 预期 |
|---|---|
| 1. 查看配置存储文件 | API key 以明文存储；文件权限 `0600`、目录 `0700` |
| 2. `ccs use <provider>` 仍能正确注入 key | key 从 profile settings.json 读取后通过 `CLAUDE_CONFIG_DIR` 生效 |
| 3. keychain 升级后 | API key **不以明文**落盘（走 Keychain/加密）；`ccs use` 仍正确 export |

---

## AC9. 多 shell 支持

| 步骤 | 预期 |
|---|---|
| 1. 在 zsh / bash 中分别 `cc-select init` 并 source | 各 shell 均生成可用的 `ccs` 函数 |
| 2. 各 shell 中 `ccs use glm` | 均能切换生效 |
| 3. **Windows**：在 PowerShell 中 `cc-select init`（写入 `$PROFILE`）并重载 | 生成可用的 `ccs` 函数 |
| 4. PowerShell 中 `ccs use glm` 后 `claude` | 走对应服务商（process-scope 隔离生效） |
| 5. 两个 PowerShell 窗口分别 `ccs use` 不同 provider | 互不影响（与 zsh 行为对齐） |
| 6. CMD / fish 中尝试 `ccs` | **不支持**（CMD 见 [windows-support §4](./windows-support.md#4-为何不支持-cmd)；fish 暂未实现） |

---

## AC10. 隔离粒度（双模式）—— Mode A / Mode B

> 设计见 [isolation-modes.md](./isolation-modes.md)；机制见 [工程细节 §7](./engineering-decisions.md#7-隔离粒度全隔离-vs-仅-settingsjson-隔离双模式)。

| 步骤 | 预期 |
|---|---|
| 1. `cc-select mode`（未设置过） | 输出 `settings-only`，提示「未显式设置，使用默认」 |
| 2. 用户已有 `~/.claude`（含 permissions 的 settings.json + projects/）；`cc-select add glm` 后 `ccs use glm` | profile `settings.json` 含 provider env **且保留全局** permissions/model；`projects/` 等为指向 `~/.claude/` 的软链（Mode B 共享） |
| 3. 经 profile 软链写入 `projects/x` | 内容落到共享的 `~/.claude/projects/x`（共享生效） |
| 4. 全局 `cc-select mode full` 后 `ccs use glm` | profile 目录回到只剩 `settings.json`（软链被清理，真隔离） |
| 5. 全局 full，但 `cc-select edit glm --mode settings-only` 后 `ccs use glm` | glm 仍为共享（per-provider 覆盖胜过全局） |
| 6. `ccs use glm --mode full`（一次性，不落盘） | 本次全隔离；`cc-select mode` 全局值不变 |
| 7. `cc-select edit glm --mode default` | 清除 glm 的 per-provider 覆盖（继承全局） |
| 8. 从未装 claude（无 `~/.claude`）时 `ccs use glm` | 不报错；profile 仅 settings.json（无东西可共享），后续产生 `~/.claude` 内容后下次 use 自愈共享 |
| 9. 全局或 provider 模式为 B 时 `ccs use X` 改全局 settings.json/装插件后再次 use | 自愈：profile 自动反映最新全局 + 链接修复 |
| 10. Windows：目录型条目用 junction（免特权）共享；文件型无开发者模式则跳过+告警 | 不强制退化为 Mode A；不报错中断 |
| 11. Web GUI 中 provider 设为 Mode A（full）后保存含 `permissions`/`model` 的 settings.json | 这些非 env 字段原样持久化到 profile settings.json |
| 12. Web GUI 中 provider 设为 Mode B（settings-only）后保存含 `permissions`/`model` 的 settings.json | 仅 `env` 被持久化到 profile；非 env 字段来自全局 `~/.claude/settings.json`（Mode B 语义） |

### 已知前置验证（动手前/发版前）

- `~/.claude.json`（sibling 大状态文件）是否被 `CLAUDE_CONFIG_DIR` 重定位——决定是否需纳入共享。
- 设 `CLAUDE_CONFIG_DIR` 后 claude 是否完全不读全局 `~/.claude/settings.json`——印证合并必要性。
- 详见 [isolation-modes.md §6](./isolation-modes.md#6-已验证项)。

---

## AC11. Web 一键安装 shell 集成

| 步骤 | 预期 |
|---|---|
| 1. 全新环境（rc 无 `ccs`）启动 `cc-select gui` | 顶部 banner 显示「检测到尚未安装 shell 集成」+ 一键安装按钮 |
| 2. 点击「一键安装」（macOS/Linux） | 写入 `~/.zshrc` / `~/.bashrc`，banner 变成功提示，含「新开终端或 source」提醒 |
| 3. 再次打开配置页 | banner 不再出现（marker 检测到已装） |
| 4. 重复点击安装 | 幂等：rc 中只有一个 marker 块（不重复写入） |
| 5. 已装旧版后升级 cc-select 再安装 | 整块替换为新 snippet（updated），块外用户配置不变 |
| 6. Windows PowerShell 点击安装 | 自动写入 `$PROFILE`；不可写则降级为「复制 snippet 手动粘贴」 |
| 7. fish 用户打开配置页 | 显示「fish 暂不支持」 |

**判定**：macOS/Linux 完全自动、幂等、不破坏用户 rc；Windows best-effort 降级；不支持 shell 有明确提示。

---

## 验收自动化建议

- AC1–AC4（隔离、等价、清理、current）可写成 shell 测试脚本：开两个子 shell、设置断言环境变量。
- AC5–AC6 涉及 GUI，需人工或 e2e 框架（项目已用 Playwright）验证。
- AC7–AC9 人工验收为主。

> 每个交付阶段（见 [路线](./roadmap.md)）完成后，对照本文件对应用例组验收，全部通过方可进入下一阶段。

## AC12. 多语言（i18n）

| 步骤 | 预期 |
|---|---|
| 1. `CC_SELECT_LANGUAGE=zh cc-select list` | 输出中文提示（如「未激活任何 provider」） |
| 2. `cc-select language` | 显示当前语言（如 `zh`） |
| 3. `cc-select language en` | 语言切换为英文，返回确认信息 `Language set to en` |
| 4. 在 Web GUI 中切换语言后刷新页面 | GUI 与 CLI 使用同一语言偏好（存储于 `~/.cc-select/prefs.json`） |
| 5. `CC_SELECT_LANGUAGE=fr cc-select list` | 非法语言时按优先级回退（prefs → OS → 默认英文） |
| 6. `cc-select list --help` | 命令的 Short/Long 及 flag 说明随当前语言变化 |

**判定**：CLI 与 GUI 共享语言偏好；环境变量 `CC_SELECT_LANGUAGE` 优先级最高；未知/未设置语言安全回退英文。

---

## AC13. Preset 快速配置

### CLI 侧

| 步骤 | 预期 |
|---|---|
| 1. `cc-select add ds --preset deepseek --api-key sk-xxx` | 创建成功；profile 中 `ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic`，模型为 DeepSeek 默认值 |
| 2. `cc-select add glm --preset zhipu-glm --api-key sk-xxx --model glm-5.1` | model 覆盖 preset 默认值；base URL 保留 preset 默认值 |
| 3. `cc-select add custom --preset custom --api-key sk-xxx --base-url https://example.com` | 以空模板为基础创建 provider |
| 4. `cc-select edit ds --model new-model` | 仅更新 model；base URL、api key 保留 |
| 5. `cc-select edit ds --add-field ANTHROPIC_DEFAULT_SONNET_MODEL=sonnet-5` | 新增/覆盖模型映射字段 |
| 6. `cc-select edit ds --remove-field ANTHROPIC_DEFAULT_SONNET_MODEL` | 删除该字段 |
| 7. `cc-select add bad --preset not-exist` | 报错提示未知 preset |
| 8. `cc-select add ds --preset deepseek`（省略 `--api-key`）| 交互式提示输入 API key；非交互式 stdin 为空时报缺少必填字段 |

### GUI 侧（后续前端 PR 完成后验收）

| 步骤 | 预期 |
|---|---|
| 1. 打开「新增 provider」表单 | 显示「供应商 preset」下拉，分组展示官方/国内官方/聚合平台/第三方/自定义 |
| 2. 选择「DeepSeek」preset | Base URL、默认模型、模型映射等字段自动填充 |
| 3. 仅填写 API Key 并保存 | provider 列表显示 DeepSeek 默认 URL 与模型 |
| 4. 编辑 provider，修改默认模型并保存 | profile 中模型更新，其他字段保留 |

**判定**：CLI 与 GUI 均能通过 preset 快速创建/编辑 provider；preset 只提供默认值，保存后可独立修改；必填字段缺失时给出明确错误。

---

## AC14. 自更新（CLI `update` + GUI 更新按钮）

**前提**：已安装一个旧版本 cc-select（非 dev 构建、非 brew/scoop 安装、目录可写）。

### CLI 侧

| 步骤 | 预期 |
|---|---|
| 1. `cc-select update --check`（有新版时） | 输出「发现更新：当前 → 最新」，exit 0 |
| 2. `cc-select update --check`（已最新） | 输出「已是最新」，exit 0 |
| 3. `cc-select update --dry-run` | 下载并校验通过但不替换；`cc-select --version` 仍是旧版 |
| 4. `cc-select update` | 下载 → SHA-256 校验 → 原子替换；提示重启生效 |
| 5. `cc-select --version`（新开进程） | 显示新版本号 |
| 6. dev 构建执行 `cc-select update` | 拒绝并提示用安装脚本/`make install`，exit 0 |
| 7. brew 安装的执行 `cc-select update` | 拒绝并提示 `brew upgrade cc-select`，exit 0 |
| 8. scoop 安装的执行 `cc-select update` | 拒绝并提示 `scoop update cc-select`，exit 0 |
| 9. 人为篡改下载内容（校验和不匹配） | 报错且旧二进制保持可用（不被破坏） |
| 10. 两个终端同时执行 `cc-select update` | 一个成功，另一个得到「另一个更新正在进行中」 |

### GUI 侧

| 步骤 | 预期 |
|---|---|
| 1. 打开配置页（有新版时） | Header 显示「立即更新 · vX.Y.Z」按钮 |
| 2. 点击按钮 | 按钮变为「正在更新…」并禁用；完成后显示「已更新」卡片 |
| 3. 查看卡片 | 提示关闭页面并在终端重跑 `cc-select gui` 生效 |
| 4. 重开 `cc-select gui` | Header 按钮消失（已最新） |
| 5. dev 构建的 GUI | Header 不显示更新按钮（check 返回 `hasUpdate=false`，组件静默隐藏，不干扰配置页） |
| 6. brew/scoop 安装的 GUI 点击更新 | 显示对应的 `brew upgrade` / `scoop update` 指引卡片 |

**判定**：更新链路「检查→下载→校验→替换」端到端可用；所有拒绝场景给出可操作的指引而非报错；任何失败（网络/校验/并发）都不破坏现有二进制；GUI 更新后明确提示需重启。

---

## AC15. 跨 provider 续会话（R9 P0：限额救急降级工作流）

> 需求见 [requirements.md v0.0.6 / R9](./requirements.md)；依赖 Mode B 的 `projects/`（对话历史）共享，见 [isolation-modes §2.1](./isolation-modes.md#21-mode-b-的直接收益跨-provider-续会话限额救急)。

**前提**：Mode B（默认）下已配置 glm、minimax 两个 provider；终端 A 已用 glm 进行过一段对话。

| 步骤 | 预期 |
|---|---|
| 1. 在 glm 会话中让 Claude 记住一个暗号（如「这个项目的暗号是 pineapple」） | 正常记住 |
| 2. 退出会话（Ctrl+D 或 `/exit`），执行 `ccs use minimax` | 本终端切换到 minimax |
| 3. 执行 `claude --continue` 并问「暗号是什么？」 | **答出 pineapple**——历史跨 provider 延续，任务不从头开始 |
| 4. 继续对话 | 后续模型请求由 minimax 服务 |
| 5. `ccs current` | 显示 minimax |
| 6. 在 Mode A（full）下重复步骤 1–3 | **不适用**：历史随 provider 隔离，`--continue` 看不到 glm 的会话（设计使然，文档已标注） |

**判定**：「退出 → `ccs use <另一家>` → `claude --continue`」三步是受验收保护的标准工作流（R9-P0）；上下文零丢失；仅 Mode B 承诺，Mode A 显式不适用。


---

## AC16. 会话内热切（R9 P1：Mode P）

> 机制见 [isolation-modes §10](./isolation-modes.md#10-mode-p代理路由模式v006--r9-新增)；自动化覆盖：`go test -tags integration ./internal/router/...`（切换时序/在途完成/零串扰）。

**前提**：已配置两个第三方 provider（glm、minimax）；`cc-select mode proxy` 已启用（密钥已迁 keychain）。

| 步骤 | 预期 |
|---|---|
| 1. `ccs use glm` 后 `claude` 正常对话 | 走 GLM；`echo $CC_SELECT_TID` 形如 `ccs-<32hex>`；`cc-select route status` 显示 `provider=glm router=ok` |
| 2. 会话内执行 `cc-select route switch minimax` | 输出 `glm → minimax`，<1s；**会话未重启** |
| 3. 继续对话并引用切换前内容 | 由 MiniMax 服务且上下文完整（AC15 暗号法可复用验证） |
| 4. `cc-select current` | 显示 `minimax`（路由表真值，与切换一致） |
| 5. 另一终端（用 deepseek）持续对话，终端 A 反复 `route switch` ≥10 次 | 终端 B 始终 deepseek，零串扰（自动化：TestIntegration_CrossSwitchZeroCrosstalk） |
| 6. `cc-select router stop` 后继续对话 | 连接失败提示；执行任一 `cc-select` 命令（如 `route status`）自愈后**无需重开会话**继续 |
| 7. `route switch <未配置>` / `route switch claude-official` | 明确报错；当前会话不受影响（原子性，无中间态） |
| 8. 启用后 grep `~/.cc-select/providers.json` 与 `profiles/*/settings.json` | 前者为 `$keychain:` 占位，后者无任何真实密钥（US4） |
| 9. Web GUI | 模式选择器含「代理路由」；「活跃路由」面板显示 daemon 状态与路由表，ensure/prune 可用 |

**判定**：会话内切换下一笔生效、上下文零丢失、终端间零串扰、失败原子、daemon 自愈不重开会话、Mode P 下无明文密钥落盘。

## AC17. Claude Code 内查看并切换真实模型（R10：model-picker-sync）

> 需求见 [requirements.md v0.0.7 / R10](./requirements.md)；机制与契约见 [specs/002](../specs/002-model-picker-sync/)（`contracts/profile-settings.md`、`contracts/proxy-model-routing.md`）。
> 前置：**Claude Code ≥ 2.1.242**（`modelPicker` 起支持；旧版注入无害但无效果，`use` 会提示升级）。

**前提**：glm 配 `ANTHROPIC_MODEL=glm-5.3[1m]` + `ANTHROPIC_DEFAULT_HAIKU_MODEL=glm-5.3-Flash`；minimax 配 `ANTHROPIC_MODEL=mm-m2.7`；Mode P 已启用。

| 步骤 | 预期 |
|---|---|
| 1. `ccs use glm` 后 `claude`，会话内 `/model` | 列表仅含 `glm-5.3[1m]` 与 `glm-5.3-Flash`（去重、无内置目录行、无误导定价）；当前模型 ✔ 正确；横幅显示真实模型 id（自动化：TestInjectModelPicker_*、TestSyncProxy_InjectsPickerFromProviderEnv） |
| 2. `/model` 选 `glm-5.3-Flash`（`s` 键）后发一句话 | 服务商侧调用记录显示该请求模型为 `glm-5.3-Flash`——选择不被改写回主模型（自动化：TestModelRewrite_MappingContract R1；SC-003） |
| 3. 让 Claude 生成会话标题等后台小任务 | 请求仍按槽位映射到 Haiku 槽模型（v1 语义不回归；自动化：MappingContract R4） |
| 4. 会话内 `cc-select route switch minimax`，再 `/model` | **不重启会话**，列表变为 `mm-m2.7`；选择后 MiniMax 侧可验证（自动化：TestRouteSwitch_RefreshesLaunchProfileSettings；SC-002） |
| 5. 热切后另一终端（deepseek）持续对话 | 其路由与 `/model` 显示零影响（SC-004；沿用 AC16 步骤 5 的零串扰语义） |
| 6. `/model` 确认选模型（CC 写 `model` 字段）后立刻 `route switch`，再 `! jq 'keys' $CLAUDE_CONFIG_DIR/settings.json` | `model`/`modelPicker`/`env`/`permissions` 全在，JSON 合法（SC-005；自动化：TestRefreshPicker_*） |
| 7. settings.json 改坏后 `route switch` | 切换成功（路由表真值）+ stderr 告警，显示保持旧样（自动化：TestRouteSwitch_CorruptSettingsSwitchSucceedsWithWarning） |
| 8. `ccs use official`（官方 provider） | 无任何注入，`/model` 与现状一致（INV-5；自动化：TestInjectModelPicker_EmptyPlanNoInjection） |
| 9. 仅配置主模型 `k3.1-pro[1m]`（或 `[1M]`），模拟 CC 发送裸名 `k3.1-pro` + `context-1m-2025-08-07` | 上游收到裸名 `k3.1-pro`，router 不从主模型重新加回后缀；1M beta 请求头原样到达（自动化：TestModelRewrite_StripsContextSuffixOnRewrite） |
| 10. 配置主模型 `glm-main`、Haiku 槽 `glm-flash[1m]`（或 `[1M]`），模拟 CC 从该槽位发送裸名 `glm-flash` + 1M beta 请求头 | 去后缀清单匹配命中原 Haiku 槽，上游收到 `glm-flash` 而非 `glm-main`；beta 请求头原样到达（自动化：TestModelRewrite_MatchesStrippedContextSuffixSlot） |

**判定**：启动即见真实模型（Mode A/B/P 均注入）；热切后选择器不重启跟随刷新；`/model` 选择 100% 生效（代理清单内透传）；终端隔离零串扰；并发写入零字段丢失；刷新失败不阻断路由。
**已知限制**（非缺陷）：`model` 字段是 CC 启动期键、不热重载——热切后本会话「当前模型」标记保持旧值直至用户在 `/model` 选择或重启（列表刷新不受影响）。

## AC18. Wails v3 桌面客户端（v0.1.0 / Issue #12：desktop-client）

> 需求见 [requirements.md v0.1.0](./requirements.md)；契约与验证脚本见 [specs/003](../specs/003-desktop-client/)（`spec.md` 五个 User Story、`contracts/`、`quickstart.md`）。
> 前置：`make desktop-build`（或下载 Release 产物）；冒烟平台 macOS arm64（Windows/Linux 走 CI 产物验证）。

| 步骤 | 预期 |
|---|---|
| 1. 双击启动桌面 App | 直接进入与 Web GUI 同源的配置界面，全程无终端/浏览器（US1；自动化：bridge/info 契约测试 + 桌面测试全绿证明内容层同构） |
| 2. App 内新增 provider，另开终端 `ccs use <id>` | 切换成功——App 与 CLI 读写同一份 `~/.cc-select/`（US1；零回归：既有单测/集成/e2e 全绿） |
| 3. Desktop 区点「安装 ccs 到 PATH」→ 新终端 `cc-select --version` | 版本与 App 内置一致；重复安装幂等；外部同名二进制需确认覆盖；无权限回落 `~/.bin` 并提示（US2；自动化：cliinstall 六用例 + install 端点五用例） |
| 4. 构造 mock release（0.1.1 + SHA256SUMS）后启动 0.1.0 | 更新卡片出现；一键更新→校验→原子替换→提示重启→重启后为新版、数据无损；断网温和降级（US3；自动化：updatebridge 八用例；全流程冒烟走 Release 首发验证） |
| 5. 关闭主窗口 | 默认驻留托盘（图标可重开窗口）；设置「关闭即退出」后关窗进程结束、托盘消失（US4；自动化：tray 契约 + settings 回滚用例） |
| 6. 托盘点任意 provider | 剪贴板为 `ccs use <id>` + 系统通知；**双终端不同 provider 场景下各自 `ccs current` 不变**（R1 红线；自动化：tray 响应无切换动作字段断言） |
| 7. 开启「登录自启」 | 注册 OS 自启（mac 登录项/win 注册表/linux XDG）；自启失败（如策略禁用）→ 开关回滚、prefs 不落盘（US5；自动化：autostart 两用例 + settings 503 回滚） |
| 8. 重复双击 App | 单实例：第二进程退出，既有窗口聚焦（FR-011） |
| 9. web 形态回归：`ccs gui` | 行为与 v0.0.7 完全一致；Desktop 设置区不渲染（info 404 探测，FR-015；自动化：前端 web 模式用例） |

**判定**：桌面开箱即配置（同数据同前端）；CLI 安装四态完整；更新一键完成且失败不损坏；托盘零状态变更（R1）；自启失败整体回滚；既有功能零回归。
**已知限制**（非缺陷）：macOS 首发未签名（右键打开，A2）；`wails3 dev` 热重载模式下 Desktop 专属端点不可达（见 desktop/README.md 边界说明）；Windows/Linux 人工冒烟依赖 CI 产物。

## AC19. UI/UX 改版与快速上手（v0.1.1 / R11：specs/004-ui-ux-redesign）

> 需求见 [requirements.md v0.1.1](./requirements.md)；spec/契约见 [specs/004](../specs/004-ui-ux-redesign/)。
> 双形态（`ccs gui` 与 Wails 桌面）同源验证；自动化 = Go 单测 + vitest + Playwright（19 用例）。

| 步骤 | 预期 |
|---|---|
| 1. 打开 GUI（web/桌面两形态） | 侧边栏六模块导航（web 无「桌面端」）；窄于 880px 折叠为顶部 tab；深浅色三态无破色（US1/US2；自动化：navigation.spec + AppShell/overlay 用例） |
| 2. 首页仅官方 provider | 空状态引导出现，CTA 打开预设画廊（FR-007；自动化：ui-extras.spec） |
| 3. 画廊选 MiniMax → 填 API key → 保存 | ≤3 步建 provider，全程零 JSON；高级配置默认折叠（US3/SC-001；自动化：add-wizard vitest + providers.spec 画廊流） |
| 4. 画廊/通用模块查看预设来源 | 徽标显示 内置/缓存/远端 与更新时间；「刷新预设」手动拉取，失败回落并提示（US5；自动化：source 四情形单测 + RemotePresetsCard 用例） |
| 5. 通用模块关闭远端预设 | 立即回落内置且零网络请求；再开启按缓存复用（FR-014；自动化：开关单测 + prefs 往返） |
| 6. 向导 Step1 点「测试连接」 | 未填 key 禁用；错 key 显示认证失败分类，成功显示延迟与模型回显（US6；自动化：probe 分类单测 + ProbeButton 用例） |
| 7. provider 卡片「刷新用量」 | GLM 显示 5h 窗口百分比（percent-only）；Kimi 开放平台显示余额；无头服务商显示「不支持查询」占位；错误可重试（US7/R11；自动化：usage 适配器单测 + UsagePanel 用例）。Mode P（代理）供应商以 providers.json 真值查询——不受 profile 派生产物（仅代理 BASE_URL）影响，不再误报 auth failed（自动化：TestUsageEndpoint_ModePRestoresTruthEnv） |
| 8. 三平台桌面产物走查 | 六模块 + 深浅色 + 向导全流程正常（FR-022/023；quickstart §4 人工清单——发布门禁） |

**判定**：导航模块化且 web/桌面同源；添加 ≤3 步；远端预设四情形（更新/不可达/损坏/禁用）行为正确；探测与限额查询仅手动触发、token 不出后端、错误脱敏；既有 12 条 v0.0.x 用例零回归。
**已知限制**（非缺陷）：GLM/Kimi 配额端点无官方 SLA（spec 收缩条款）；usage 头探测对未透传限流头的服务商如实显示不支持。

---

## AC20. 代码质量门禁（v0.1.3 / R12：specs/005-quality-gates）

> 需求见 [requirements.md v0.1.3](./requirements.md)；运维真值见 [quality-gates.md](./quality-gates.md)。
> 全部用例为注入式验证（quickstart 场景 1–5），已于实现期逐一实测通过。

| 步骤 | 预期 |
|---|---|
| 1. 注入 cc>15 的函数并 `git commit` | 提交被拦截，报告含 `文件:行 [cyclop] 实测值, max is 15`（US1；实测 `internal/version/inject_complexity.go:4 [cyclop] ... is 21`） |
| 2. 注入 >1000 行的 .go 文件并提交 | 提交被拦截，报告含实测行数与阈值（US1；实测 1203 > 1000） |
| 3. 注入 >150 行的前端函数并提交 | staged 门禁拦截，报告含函数名与实测（US1；实测 `max-lines-per-function (164)`） |
| 4. 全部合规的提交 | 通过，质量检查环节 ≤10s（US1/SC-004；实测 golangci 增量 2–4s） |
| 5. `--no-verify` 绕过后推 PR | CI lint job 失败，日志与本地同口径（US2/SC-003；同一 quality-baseline.json + 同一锁版工具） |
| 6. 对含基线条目的文件做无关修改 | 提交通过（存量不阻塞增量，US3-1；实测 add.go 注释改动 → `make quality-go-new` exit 0） |
| 7. 删除基线条目但保留违规 | 全量扫描拦截该违规（棘轮不可逆，US3-3；实测 validate.go 移除条目后立即报 `基线外违规`） |
| 8. 修复存量后重扫 | 工具输出「基线中 N 条已失效，可删除」（棘轮向下提示，US3-4） |
| 9. 跨文件复制粘贴 ≥60 token 代码块 | `make quality-dup` 失败：`ratchet jscpd-go: 劣化 11 > 基线 10`（US5；实测） |
| 10. 注入无引用导出 | knip 计数上升被拦截：`劣化 16 > 基线`（US7；实测，现基线 11） |
| 11. `make quality-coverage` | Go `75.5% ≥ 阈值 75%` ✓；前端 vitest thresholds（79/80/77/79）✓（US4/SC-006） |
| 12. `make quality-vuln` | `govuln: 无可触达漏洞 ✓` + `npm audit: found 0 vulnerabilities`（US6；Go 1.26.10 后标准库漏洞清零） |
| 13. `make check` 全量 | 既有检查（gofmt/vet/tidy/typecheck/format/scripts/presets）+ 新门禁全绿，零业务代码改动（SC-002 零清算） |

**判定**：每类注入违规 100% 被本地提交或 CI 至少一层拦截且报告含定位信息（SC-001）；基线 diff 方向只紧不松（SC-005）；本地与 CI 同一 make 目标与基线文件（SC-003）。
**已知限制**（非缺陷）：见 [quality-gates.md §5](./quality-gates.md#5-已知限制记录在案非缺陷)——funlen 非空行口径、npm audit 无调用链近似、`--new-from-rev` 行号漂移提示、quality-coverage 为 sh 语法。

## AC21. v0.1.4 可靠性（R13）

- Full 连续启动与跨模式往返保留历史和自定义设置。两个终端共享供应商时，代理模型清单隔离。
- 模拟写入失败、并发写入、别名冲突和迁移失败，原数据可用且失败可见。
- 在临时配置中测试切换退出码、钥匙串失败、凭据绑定、超限代理流及桌面 CLI 路径。
- 在离线构建目录检查发布清单覆盖三个目标平台。逐项用例及提交见 [v0.1.4 验收报告](./codereview/2026-12-13-v0.1.4-acceptance.md)。

## AC22. 审阅整改（R14）

- 临时配置与假钥匙串验证更新失败回滚、旧数据迁移、认证字段及地址绑定、同 ID 过期编辑冲突和偏好损坏。
- 终端参数优先、模板字段移除、选择器清理和完整配置重读。OAuth、proxy、无效 JSON、列表失败均有确定的用户反馈。
- 用替身和归档夹具验证桌面更新、启动、自启恢复、版本比较与独立 CLI。真实制品升级须另记平台及版本。
- 全量回归、覆盖率与性能验收见 [007 验收步骤](../specs/007-review-reliability/quickstart.md)。
