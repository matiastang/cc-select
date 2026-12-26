# 需求

> 本文档是**用户原始诉求的唯一记录源**，如实整理用户提出的要求，不改写诉求本身。
> 后续所有文档（分析、架构、设计、验收）均从本文档推导而来。
> 如需求变更，**先改这里**，再沿影响链更新下游文档（见 [README](./README.md#更新协作规范重要)）。

---

## 核心诉求

> 现在使用 Claude Code 的时候，可以用 cc-switch 来切换不同的模型，但它是**全局的**——切换后所有命令行里都变了。
> 希望实现：**同一台电脑上，不同的 shell（终端窗口）里能使用不同服务商的模型**，而不是一换全换。

### 背景参照

- 现有常见的模型服务商切换方式是**全局**的：直接修改 `~/.claude/settings.json` 中的 `env`，全机器所有终端共享同一份配置。
- 这导致不同终端无法同时使用不同服务商；目标工具 `cc-select` 要做到 **shell 级（per-terminal）隔离**。

> 以社区工具 [cc-switch](https://github.com/farion1231/cc-switch) 为例：它通过重写 `~/.claude/settings.json` 实现全局切换。该方案的能力与局限分析见 [需求分析](./requirements-analysis.md#3-其他方案分析以-cc-switch-为例)。

---

## 明确的需求条目

### R1. Shell 级模型服务商隔离

- 同一台机器上，不同终端窗口可同时使用不同服务商的模型。
- 在某个终端里切换，**只影响该终端及其子进程**，不影响其他终端。

→ 可行性见 [需求分析](./requirements-analysis.md)，架构见 [架构设计](./architecture.md)。

### R2. 命令行切换（`ccs`）

- 提供命令行方式切换当前终端的 provider。
- 切换命令用起来要简单（如终端敲一行）。

→ CLI 设计见 [CLI 设计](./cli-design.md)。

### R3. `cc-select` 与 `ccs` 两个命令都要能用，`ccs` 是 `cc-select` 的别名

> 用户原话：希望 `cc-select` 和 `ccs` 两个指令都能使用，`ccs` 只是 `cc-select` 的一个别名。

- `ccs` 是 `cc-select` 的**短别名**，二者功能完全等价（不是"ccs 只管切换"的子集）。

→ 别名机制见 [CLI 设计 - 命令总览](./cli-design.md)。

### R4. 图形化界面配置服务商

> 用户原话：配置的话要是可以像 cc-switch 一样，有图形化的界面来配置就更好了。

- **配置 provider**（填 URL / key / model）走 GUI，提供可视化表单。
- 切换仍走命令行（`ccs`），两者分工：GUI 配置、命令行切换。
- **GUI 形态为双形态并存**（2026-10-26 更新，见 Q2）：本地 Web 网页（`cc-select gui` 起本地 HTTP 服务、浏览器打开）+ Wails v3 桌面 App（v0.1.0，Issue #12，双击即用、可托盘常驻）。Web 形态轻量、跨平台天然、与 CLI 实现语言解耦；桌面形态体验更好。

→ GUI 形态见 [架构设计 - GUI 配置界面](./architecture.md#5-gui-配置界面)，分发见 [分发与安装](./distribution.md)。

### R5. 安装体验对标现有工具

> 用户原话：我记得命令行装了 cc-switch 并没有手动安装应用，自动就装了 App，这个怎么实现的？我们的方案能实现吗？

- 期望 `cc-select` 也能"命令行一键安装"。
- 安装分两层：CLI 走包管理器/单二进制（Web GUI 随 `cc-select gui` 内置，无需单独安装）；Wails v3 桌面 App（v0.1.0 起）为**可选**增强，从 GitHub Releases 下载（v0.1.2 起三平台产物齐备）。
- 桌面 App 的包管理器分发（Homebrew Cask / winget）作为后续可选渠道保留。

→ 安装方案见 [分发与安装](./distribution.md)。

---

## 隐含 / 派生需求

下列由核心诉求推导得出，需与用户确认是否纳入：

- **R6（派生）状态可视化**：多终端并行时，用户需知道当前终端用的是哪个 provider（PS1 显示）。
- **R7（派生）安全**：API key 的存储需考虑安全（至少 README 说明风险，理想情况接入系统 Keychain）。
- **R8（派生）配置生效语义**：GUI 改了配置后，已运行的终端是否自动同步——这是 shell 级隔离的必然推论，需在文档中讲清并让用户知晓。

---

## 待用户确认的开放问题（含已定决策）

| 编号 | 问题 | 决策 / 当前倾向 |
|---|---|---|
| Q1 | 语言选型（Rust / Node / Go / 脚本） | **已定：Go**。理由：单二进制（用户无需装运行时，对 Windows 友好）、跨三平台交叉编译最省心、启动快（CLI 频繁调用）、标准库即可起 Web 配置页。Node+TS / Rust 作为备选保留。 |
| Q2 | GUI 形态（桌面 App / 本地 Web 服务） | **已定（2026-10-26 更新）：双形态并存**——本地 Web 服务保留（零回归），**Wails v3 桌面 App 转正**（v0.1.0，Issue #12）。Tauri/Electron 仍为备选。 |
| Q3 | 存储格式（JSON / SQLite / 多文件） | **已定：JSON**（原子写）+ key 走 Keychain。SQLite/多文件作为备选保留。 |
| Q4 | 派生需求 R6/R7/R8 是否纳入 | **已纳入**（见上文 R6/R7/R8，验收见 [acceptance-tests.md](./acceptance-tests.md)）。 |
| Q5 | 目标 shell 范围 | **已定：zsh / bash / PowerShell**；fish 作为后续扩展。`init` 与 shell 发射器按 shell 类型可扩展设计。 |
| Q6 | 目标 OS | **已定：macOS、Linux、Windows 三平台都要能跑**。影响：环境变量机制、shell 函数、打包产物需覆盖三平台。 |
| Q7 | CLI/GUI 多语言（i18n） | **已定：支持 en / zh**。语言偏好存 `~/.cc-select/prefs.json`，`CC_SELECT_LANGUAGE` 环境变量可覆盖，CLI 与 Web GUI 共享同一份偏好。 |

> 备选方案保留在 [技术选型](./tech-stack.md)，日后调整实现方案时可回看。

---

## 新增需求记录

### 说明

- 项目所有原始需求在 docs/requirements.md 文件中
- 使用 SpecKit 分析需求，并生成 SpecKit 文件

### 开发基本要求

- 项目需要实现完整的测试，包括单元测试和集成测试。
- 要实现 git commit 规范：commit message 校验（commitlint 或等效实现）+ git hooks 强制拦截。
  - **已定（2026-08-28）**：hooks 管理器沿用项目现有 **lefthook**（功能覆盖 husky 场景，且适配 Go + 前端混合仓库），**不引入 husky**。commit-msg 校验已落地：**commitlint**（`@commitlint/config-conventional`）挂入 lefthook `commit-msg` hook，见 `commitlint.config.js` 与 `lefthook.yml`。
- 项目需要实现 CI/CD，包括 GitHub Actions。先只做校验，不做自动部署，后面再考虑。
- 项目如果使用了 TypeScript，那么需要使用 TypeScript 的类型系统来保证代码的类型安全。
- 项目 main 分支的 push、 PR 需要跑 CI 测试
- 需要先写测试，再写代码，测试驱动开发，开发完成后，测试通过，代码完成
- 每个版本的需求完成后，都需要做完整的**循环 code review 并修复中等严重及以上问题，直到没有中等严重问题**
- **重要** 每一个功能点一个 commit，不要把多个功能点放在一个 commit 中，这样不利于代码的维护和回滚
- 项目需要提供 GitHub Issue 模板，规范 issue 提交（如 Bug 报告、功能建议）

### v0.0.6

#### R9. Claude Code 会话内切换 provider（热切换，不丢上下文）

> 用户原话：开始进入的时候是 GLM，结果 GLM 5 小时窗口用量到了，我想切换到其他服务商（比如 MiniMax）来继续任务。

**场景**：某终端已进入 Claude Code 会话（provider A），A 到达用量限额或不可用时，需切换到 provider B 继续当前任务。

**验收性要求**：

- **上下文延续**：切换后，原会话的对话历史与任务进度可继续，不从头开始。
- **会话内触发**：切换在 Claude Code 会话内即可完成，不要求退出重启会话（「退出 → 重进」仅作为降级手段）。
- **不破坏 R1（shell 级隔离）**：切换只影响当前终端，其他终端正在使用的 provider 不受影响。

**分级交付**：

- **P0（基线，补强现状）**：将「退出 → `ccs use B` → `claude --continue`」的跨 provider 续会话确立为受验收的标准工作流（依赖 Mode B 的 projects/ 共享；需补验收用例与文档说明；Mode A 下不适用，需注明）。
- **P1（完整目标）**：引入**本地路由代理模式**（opt-in 的第三种隔离模式，与现有模式并存）：`ANTHROPIC_BASE_URL` 恒定指向本地代理，代理按 per-terminal 身份查路由表转发；切换 = 改路由表，会话不重启。

**P1 派生要求**：

- 每终端唯一身份标识（伪 token），代理按身份分流，保住 R1。
- 真 API token 收敛到代理侧（接 keychain），不再明文落 profile `settings.json`（顺带收敛 R7 已知风险）。
- 代理须处理：model 名改写、SSE 流式透传、daemon 生命周期、三平台可用（Q6）。

**非目标（本期不做）**：

- 不做限额自动检测 / 自动 failover（仅记录为候选增强）。
- 不替换现有 eval 直连模式，代理模式为 opt-in。

**开放问题**：

| 编号 | 问题 | 当前倾向 |
|---|---|---|
| Q8 | 会话内切换的触发形态 | 候选：CLI 子命令（Bash 内执行）/ MCP 工具 / 代理拦截 in-band 命令（CCR 式）。先 CLI，MCP 作后续增强。 |
| Q9 | daemon 形态与生命周期 | 候选：用户级常驻服务（launchd/systemd/任务计划）vs 首次 use 按需拉起 + 空闲退出。涉及产品形态变化（单二进制无常驻 → 有常驻），需确认。 |
| Q10 | 是否支持自动 failover | 检测 429/限额自动切备用 provider。建议本期不做。 |

→ 可行性分析与架构决策待 SDD 流程（`/speckit-specify`）产出后回填文档链。

### v0.0.7

#### R10. Claude Code 内查看并切换当前 provider 的真实模型（Mode P）

> 用户原话：我想实现使用 Mode P 的时候，在 claude 中能看到当前使用服务商的对应模型（我们自己在对应服务商的 env 中配置的模型），如果在 claude 中切换了服务商，能通过 "/model" 看到新服务商配置的模型，并且能够切换。

**场景**：Mode P 下，Claude Code 的 `/model` 选择器显示的是内置 Anthropic 模型目录（含误导性定价标签），看不到当前路由 provider 配置的真实模型；且代理目前把所有请求的 model 统一改写为主模型（`modelrewrite.go` 的 v1 已知简化），用户在 `/model` 里的选择不生效。

**验收性要求**：

- **启动时显示真实模型**：`ccs use <provider>` 后进入 claude，`/model` 列出该 provider env 中配置的模型（`ANTHROPIC_MODEL` 与 `ANTHROPIC_DEFAULT_*_MODEL`），而非内置目录；当前模型行 ✔ 正确。
- **热切跟随**：会话内 `cc-select route switch <provider>` 后，不重启会话，`/model` 显示新 provider 的模型列表（依赖 Claude Code settings 热重载，已实验证实，见下）。
- **选择生效**：在 `/model` 中选择 provider 模型后，后续请求实际使用该模型，不被代理统一改写为主模型。
- **不破坏既有约束**：R1（终端隔离）与 Mode P 既有语义（在途请求按原 provider 完成、daemon 自愈、终端间零串扰）不受影响。

**分级交付**：

- **P0（最小闭环）**：
  - `use` 生成 profile `settings.json` 时注入该 provider 的 `modelPicker`（模型清单从 provider env 派生）；此能力与模式无关，Mode B 同样受益。
  - 代理 model 改写从「无条件覆写为主模型」改为「当前 provider 模型清单内**透传** + claude-\* 目录 id 按映射**翻译**（无映射时回落主模型，兼容 v1 行为）」。
- **P1（完整目标）**：`route switch` 时同步改写该终端 `CLAUDE_CONFIG_DIR` 下 `settings.json` 的 `modelPicker` 为新 provider 的模型清单，实现热切后 `/model` 跟随刷新。

**P1 派生要求**：

- 写 `settings.json` 需与 Claude Code 自身落盘（`/model` 选择会写 `model` 字段）防竞态：读-改-写合并 + 原子写，不得覆盖 CC 写入的字段。
- 若配置 `availableModels` allowlist，须与注入清单同步，避免选择被 allowlist 拒绝。

**非目标（本期不做）**：

- 不集成 gateway model discovery（实验已判定不可行：仅启动时查询一次、结果缓存、且 id 须含 claude/anthropic 才显示）。
- 不做横幅 / statusline 等显示层定制（`modelPicker` 的 label 顺带生效即可）。
- 不做模型自动选择 / 推荐 / failover（沿用 R9 的非目标）。

**开放问题**：

| 编号 | 问题 | 当前倾向 |
|---|---|---|
| Q11 | 模型清单来源：纯 env 派生（零 schema 变更，最多 4 行）vs provider 显式 `models` 字段（任意多模型 + 自定义 label/description） | 先 env 派生（P0），`models` 字段作 P1 增强 |
| Q12 | 旧版 Claude Code（< v2.1.242，无 `modelPicker`）兼容策略 | 候选：跳过注入并提示升级 vs `ANTHROPIC_CUSTOM_MODEL_OPTION` 单行兜底 |
| Q13 | 热切刷新的写路径：`route` CLI 在会话内执行时直接读继承的 `$CLAUDE_CONFIG_DIR` 定位文件（免额外映射）vs daemon 统一写（需登记 TID → profile 目录） | 倾向前者（与 `route switch` 由 CLI 写 `routes.json` 的现有边界一致；需验证三平台 env 继承） |

→ 可行性已实验定案（2026-08-29，三轮探针实验）：Claude Code ≥ v2.1.242 的 `modelPicker` 支持**会话内热重载**，provider 格式 id（如 `glm-5.3[1m]`）不会被行审查丢弃；另 `docs/engineering-decisions.md` §8「claude env 会话内冻结」前提与现行官方行为（settings 文件含 env 类变更大多热重载）不一致，需随本需求回流修正。设计细节待 SDD 流程产出后回填文档链。

### v0.1.0

使用`Wails v3`（当前v3的最新版本）完成`https://github.com/matiastang/cc-select/issues/12`的需求。
要求：
* 目前已经有的功能不能回归
* 客户端需要支持MacOS、Windows、Linux三个平台，MacOS可以只支持 M 系列芯片
* 客户中能检查并更新，现在虽然也有更新逻辑，但是操作比较麻烦
* 如果还有其他能提升用户体验的功能，也可以加上

**已确认决策（2026-10-26，可行性分析后用户逐项确认）**：

1. **分发关系**：App 内置 `ccs` CLI，并提供「安装到 PATH」按钮（对 cc-switch 用户最友好）。
2. **macOS 签名**：暂无 Apple Developer 账号——首发 unsigned + 文档说明「右键打开」；账号到位后补签名/公证。
3. **Linux 打包**：首发 AppImage 一种格式。
4. **更新渠道**：沿用 GitHub Releases（与 CLI 自更新同渠道）。
5. **体验增强范围**：托盘常驻 + 快捷切换面板、开机自启，均纳入 v0.1.0。

**提示** 如果有需要确认的可以询问我

### v0.1.1

我现在感觉不管是`ccs gui`还是`Wails`客户端，界面都比较丑，你能帮我优化一下吗？同时需要适配一下web端和桌面端，让它们看起来更美观。
还有一些功能优化，比如现在所有设置都是在一个页面，应该考虑到组件化、模块化、可扩展性，将设置页面拆分成多个模块，每个模块负责不同的设置，这样不仅可以让界面看起来更整洁，而且也方便后续的维护和扩展。并且可以引入一些三方库来保证组件的美观和一致性。
基于上面的需求，所以我需要从多个维度考虑，并重新设计一下界面
* 要有产品视角，考虑到用户体验和产品功能，而不是单纯地追求美观。
* 要有UI/UX设计视角，考虑到界面的布局、颜色、字体、图标等元素的设计，以及用户交互的设计。
* 要有技术视角，考虑到实现的技术方案，包括前端框架的选择、组件库的选择、样式语言的选择等。
* 要有产品运营视角，考虑到产品的运营、维护等环节，以及如何让用户更好地使用产品。

追加需求：
借着这次UI/UX的改版调整，希望也优化一下“添加”服务商的相关逻辑，希望添加一些预设的模型服务商，一些常见的模型服务商都加上，用户可以快速选择，只需要做一些基础的配置就行了，很多配置是默认的（每个服务商的默认配置需要查询核实一下），理想情况下，用户就选择对应的模型服务商，加上api-key，就可以了，默认就是最新的模型，大不了用户再单独配置一下模型就行了。要尽量较小用户使用的门槛，让用户能够快速上手，不需要太多的配置，就可以使用。
接入哪些模型服务商可以参考一下其他类似的工具。

再追加一个新功能：

#### R11. 限额查询显示（5 小时 / 周限制）

> 用户原话：要能查询限额显示，比如5小时限制，周限制。我看其他工具都可以，如果模型支持，就需要能查询到，用户可以手动刷新。

**场景**：coding plan 类服务商普遍采用 5 小时滚动窗口 + 周限额；用户需要在 GUI 内直接看到当前 provider 的用量、上限与重置时间，而非去服务商控制台。

**验收性要求**：

- provider 支持时（透传 Anthropic 统一限流响应头，或提供可编程配额端点），可查询并展示 5h / 周窗口的「已用 / 上限 / 重置时间」。
- 查询由 GUI 后端发起（token 不出后端），**仅手动刷新**，不自动探测。
- provider 不支持时优雅降级（显示「不支持查询」），不影响其他功能。

**已定机制（2026-10-26 可行性分析核实）**：Anthropic 系走 `anthropic-ratelimit-unified-*` 响应头（最小请求探测）；GLM Coding Plan / Kimi 等走各家专用配额端点（逐家核实适配）。首批适配 Claude 官方 + GLM + Kimi，其余走通用头探测。

**已确认决策（2026-10-26，可行性分析后用户逐项确认，Q14–Q21 + R11）**：

1. **组件库路线（Q14）**：shadcn/ui 模式——Radix UI + Tailwind CSS + lucide-react，组件收进仓库自有 `components/ui/`；Tailwind 版本视 Linux webkit2gtk 兼容性实测再定（v4 或降级 3.4）。
2. **导航形态（Q15）**：侧边栏导航，窄屏折叠为顶部 tab；单一响应式布局同时服务 Web（`ccs gui`）与桌面双形态（前端不分叉）。
3. **体验增强范围（Q16）**：toast 通知、空状态引导纳入本期；快捷键 / 命令面板等列 backlog。
4. **视觉方向（Q17）**：GitHub 风格加深的低调专业风，在现有色系上升级。
5. **预设覆盖（Q18）**：补齐经核实的常见服务商，首批 MiniMax、通义千问（Kimi 已有预设）；豆包 / Groq / Cerebras / Ollama 等核实通过即顺带加入，核实不过不硬上。
6. **预设维护机制（Q19）**：**本期即做远端热更新**——预设 JSON 托管 GitHub raw（本仓库），内置兜底 + 本地缓存（24h TTL）+ 手动刷新；安全约束：地址锁定本仓库、仅 HTTPS、schema 校验通过才启用、提供关闭开关。
7. **连通性测试（Q20）**：纳入本期。后端 probe 端点（max_tokens=1 真实请求），添加流程与 provider 详情均提供「测试连接」按钮，仅手动触发；与 R11 共用 HTTP 探测基建。
8. **预设默认模型（Q21）**：各家最新旗舰映射主模型（sonnet 位），flash 档映射 haiku 位（沿用现有模板模式）。

→ 可行性分析已完成（现状盘点 / 机制核实 / 工作量 12–20 人日 / 风险清单 / M1–M3 里程碑拆分），SDD 流程待启动（specs/004），结论将随 spec 产出回填文档链。

**提示** 如果有需要确认的可以询问我

### v0.1.2

本版本为修复迭代：

- 修复 Mode P 下用量查询直接访问本地 router 时，派生配置未还原真值导致的 401。
- 修复 Claude Code 剥离 `[1m]` / `[1M]` 上下文后缀后，非主槽位模型误回落主模型，以及 router 转发时重新附加后缀的问题；1M beta 请求头保持原样透传。

### v0.1.3

#### R12. 代码质量门禁：git commit 与 CI 双层校验（规模 / 复杂度等工程化约束）

> 用户原话：当前项目中需要添加一个校验约束，希望的是添加 git commit 和 git ci 的时候都需要有一些校验。主要校验的就是项目中的一些代码规范，比如：每个文件的代码行数、函数的圈复杂度，等保证项目质量的工程化手段。

**场景**：随版本迭代，单文件 / 单函数的体积与分支复杂度会持续增长（劣化），仅靠人工评审难以持续拦截。需要在 git commit（本地）与 GitHub Actions CI（远端）两个执行点建立自动化质量校验，防止项目可维护性变差。

**验收性要求**：

- **双层执行点**：本地 `git commit`（lefthook pre-commit，沿用现有 hooks 管理器，不引入 husky）与 CI（GitHub Actions）均执行质量校验；本地快速反馈，CI 为权威门禁。
- **规模约束**：文件行数、函数长度超限时校验失败，报告须指明文件路径 / 函数位置、实测值与阈值。
- **复杂度约束**：圈复杂度（或认知复杂度）超限的函数被拦截并指明位置。
- **增量门禁**：pre-commit 只校验本次改动的文件，存量代码不因规则引入而全量报红；CI 全量校验时须有存量豁免 / 基线机制（棘轮策略：阈值从当前基线起步，只收紧不放松）。
- **两端一致**：本地与 CI 复用同一套 make 目标与配置，阈值单一来源，不漂移。
- **不破坏既有门禁**：现有 gofmt / vet / mod-tidy、前端 typecheck / eslint / prettier、commitlint、scripts-check、presets-lint、测试流水线全部保留且不受影响。

**已确认决策（2026-11-06，用户逐项确认）**：

1. **增量项范围（Q23）**：四项候选扩展**全部纳入本期**——覆盖率阈值门禁（vitest `coverage.thresholds` + Go coverprofile 阈值校验）、重复代码检测（jscpd / dupl）、依赖漏洞扫描（govulncheck / npm audit）、死代码与未使用导出检测（golangci-lint `unused` / knip）。
2. **Go 侧工具链（Q24）**：**golangci-lint**（社区标准聚合器），配 `.golangci.yml` 统一阈值：`cyclop`（圈复杂度）/ `funlen`（函数长度）/ `dupl`（重复代码）/ `lll`（行长）/ `unused`（死代码）等。

**非目标（本期不做）**：

- 不做架构边界 / 依赖方向约束（depguard / dependency-cruiser），列为后续版本候选。
- 不引入 SonarQube 等重量级质量平台。

**开放问题**：

| 编号 | 问题 | 决策 |
|---|---|---|
| Q22 | 阈值取值（文件行数 / 函数长度 / 圈复杂度 / 覆盖率基线） | **已定案（2026-11-06 实现）**：先测当前代码基线、按棘轮策略从宽松起步（cyclop 15 / funlen 100·60 / lll 160 / dupl 150 / 文件行数 1000 / eslint 500·150·15·4·4 / 覆盖率 Go≥75、前端 79/80/77/79），后续只收紧不放松。实测依据见 [specs/005-quality-gates/research.md](../specs/005-quality-gates/research.md)，维护规则见 [quality-gates.md](./quality-gates.md)。 |

**实现完成（2026-11-06，specs/005 T001–T029 全勾）**：双层门禁已落地——本地 pre-commit（lefthook，增量）+ CI（`make check` 含全量门禁、test job 覆盖率棘轮、lint job 漏洞扫描）。存量违规经 `quality-baseline.json` 显式豁免（棘轮只紧不松）。工具链：golangci-lint v2.15.0 / govulncheck v1.9.0（go tool 锁版）、eslint 5 条规模复杂度规则、jscpd 5.4.2、knip 6.44.1、自研 tools/qualitygate（TDD，含单测）。Go 工具链随标准库漏洞清零升至 1.26.10（Q24 的 staticcheck/errcheck 等默认集未启用：与 R12 规模/复杂度目标正交且存量噪声大，属后续显式决策——research §1）。运维真值见 [quality-gates.md](./quality-gates.md)，验收见 [acceptance-tests.md](./acceptance-tests.md) AC20。回归全绿：make check / quality-coverage / Go 单测+集成 17 包 / vitest 118 / Playwright 19。

### v0.1.4 · R13 代码审查整改（2026-12-13）

- 整改[审查报告](./codereview/2026-12-13-v0.1.4-review.md)全部 23 项，覆盖数据保全、终端隔离、凭据、代理、桌面、发布及测试。编号沿用报告。
- 先归档再按 SpecKit 顺序执行，测试先行。逐项提交，每个提交正文包含“验收报告”、对应编号和验证结果。
- 每轮完成后复审。新增问题同步登记到此处和日期报告，再修复并复验，直至无已知待修项。最终验收报告与首轮审查一并保存在 docs/codereview。
- Q25（本轮兼容设计）继续使用本地 JSON 文件和 Shell wrapper。Full 保留既有真实数据，按模式分开运行配置，代理按终端隔离。保留旧配置的迁移路径。

#### R13 复审增项

- 24–25（设计复核）桌面端兼容 CLI 实际版本输出，支持目录不存在时安全安装。详见[复审记录](./codereview/2026-12-13-v0.1.4-follow-up.md)。

- 26–30（第 1 轮复审）完善桌面 CLI 识别、路由错误展示、凭据请求重定向、PowerShell BOM 和请求内快照一致性。
- 31–33（第 2 轮复审）切换前校验输入，凭据不可用时保留旧设置，串行更新偏好并保护损坏文件。

## 变更记录

| 日期 | 变更 | 来源 |
|---|---|---|
| 2026-06-26 | 初始整理：从多轮需求讨论提炼 R1–R5 + 派生 R6–R8 | 首次创建 |
| 2026-06-26 | 记录 Q2–Q6 决策：GUI=本地Web、存储=JSON、shell=zsh(可扩展)、OS=三平台、R6–R8 纳入；备选方案保留 | 用户确认 |
| 2026-06-26 | Q1 决策：语言定为 **Go**（Node+TS/Rust 备选）。Windows 支持评估完成（可行，仅不支持 CMD）。 | 用户确认 |
| 2026-06-28 | 实测发现"与全局配置冲突"：当 `~/.claude/settings.json` 已存在 `env` 时，直接 export `ANTHROPIC_*` 无法影响 claude。记为已知问题，见 [工程细节 §6](./engineering-decisions.md)。短期建议先清 settings.json 的 env。 | 实测发现 |
| 2026-06-28 | **重大发现**：实测确认 claude 的 settings.json `env` 优先级**高于** shell 环境变量。cc-select 的 shell 隔离机制在"`~/.claude/settings.json` 已有 env 的机器"上**对 claude 完全失效**。推翻此前"同名覆盖"假设。需重新评估方向（多 `CLAUDE_CONFIG_DIR` 等），见 [工程细节 §6](./engineering-decisions.md)。 | 实测发现 |
| 2026-06-28 | **机制重构落地**：改用 `CLAUDE_CONFIG_DIR`（方向 2，已实测验证）。`ccs use X` 指向 `~/.cc-select/profiles/<id>/`，claude 读该目录 settings.json。token 明文落 profile（keychain 占位机制已预留待接入）；官方 provider = unset 回默认。详见 [架构 §3.0](./architecture.md#30-切换机制claude_config_dir关键)、[工程细节 §6](./engineering-decisions.md)。 |
| 2026-06-29 | **文档与实现同步**：更新 CLAUDE.md、docs 状态概览与路线图；统一 docs 与代码中的环境变量名为 `ANTHROPIC_AUTH_TOKEN`；修正 CLI/Windows/验收用例中 `CLAUDE_CONFIG_DIR` 相关示例。 | 文档整理 |
| 2026-07-05 | **文档重构**：保留 cc-switch 作为「其他方案分析」的对比与能力分析；补充 i18n（Q7）已定决策；梳理「问题→方案→架构→实施」叙事主线。 | 文档整理 |
| 2026-08-28 | 新增「新增需求记录」段（说明 + 开发基本要求）；其中 git hooks 管理器决策：**沿用 lefthook、不引入 husky**，commitlint（或等效 commit-msg 校验）为待补项。 | 用户确认 |
| 2026-08-28 | **流程纪律缺口补齐**：commitlint（conventional）挂入 lefthook commit-msg hook；TDD / 循环 code review / commit 粒度写入 SpecKit 宪法 v1.1.0 与 CLAUDE.md；Playwright e2e 纳入 CI。 | 开发补齐 |
| 2026-08-28 | 新增 v0.0.6 需求 R9：Claude Code 会话内切换 provider（限额救急；上下文延续 + 保持 shell 级隔离），含 P0/P1 分级与开放问题 Q8–Q10。 | 用户提出 |
| 2026-08-29 | 新增 v0.0.7 需求 R10：Mode P 下在 Claude Code 内查看并切换当前 provider 真实模型（`modelPicker` 注入 / 热切跟随刷新 / 代理映射化改写），含开放问题 Q11–Q13；可行性经三轮探针实验定案（`modelPicker` 热重载、provider id 存活）。 | 用户提出 |
| 2026-10-26 | 新增 v0.1.0 需求：Wails v3 桌面客户端（Issue #12），含 5 项已确认决策（内置 ccs 装 PATH / macOS 首发 unsigned / Linux 首发 AppImage / 沿用 GitHub Releases / 托盘+自启纳入）；Q2 决策更新为「Web + 桌面双形态并存」；spec 已建（`specs/003-desktop-client/`）。 | 用户确认 |
| 2026-10-26 | **v0.1.0 实现完成**（specs/003 T001–T033 全勾）：US1 打开即配置 / US2 内置 CLI 安装 / US3 Wails Updater 桥接 / US4 托盘（复制命令语义，R1 红线）/ US5 登录自启；发布流水线（三平台 matrix）与 README×3、AC18 验收用例就绪。Go 工具链随 wails v3 beta.34 升至 1.26（宪法技术约束同步修订 v1.2.1）。回归零失败：单测/集成/Playwright e2e 全绿。 | 开发完成 |
| 2026-10-26 | 新增 v0.1.1 需求：`ccs gui` 与 Wails 客户端 UI/UX 改版（设计系统 + 设置页模块化拆分 + 多视角重设计）；追加：添加服务商流程重设计（预设快速上手、补齐常见服务商、默认最新模型）。 | 用户提出 |
| 2026-10-26 | 新增 v0.1.1 需求 R11：限额查询显示（5h/周限制，provider 支持即可查，仅手动刷新）；可行性分析完成并经用户逐项确认 Q14–Q21 决策（shadcn/ui 模式 / 侧边栏导航 / toast+空状态 / GitHub 风格 / 预设补齐 MiniMax+通义 / 远端热更新本期即做 / 连通性测试纳入 / 旗舰默认模型）。 | 用户确认 |
| 2026-10-26 | **v0.1.1 实现完成**（specs/004 T001–T026 全勾）：模块化导航 + 设计系统（Tailwind 3.4/Radix/lucide）、画廊+三步向导、预设单源化（+MiniMax/通义千问，GLM 保鲜 5.3 系）与远端热更新（锁定仓库/HTTPS/整包校验）、连通性测试、R11 限额查询（通用头探测+GLM/Kimi 适配）。循环评审两轮：3 高 + 6 中已清零。回归全绿：Go 单测/集成（含 desktop）/vitest 118/Playwright 19。AC19 就绪。 | 开发完成 |
| 2026-11-02 | **v0.1.2 版本更新**：修复 Mode P 用量查询访问本地 router 的 401；修复 1M 上下文后缀模型的槽位匹配与上游转发，保留 beta 请求头透传；补充对应验收与路由契约。 | 开发完成 |
| 2026-11-06 | 新增 v0.1.3 需求 R12：代码质量门禁（git commit + CI 双层校验文件行数 / 函数长度 / 圈复杂度等规模复杂度约束，增量门禁 + 棘轮策略）；用户确认 Q23（四项增量扩展全纳入）与 Q24（golangci-lint）。 | 用户确认 |
| 2026-11-06 | **v0.1.3 实现完成**（specs/005 T001–T029 全勾）：双层质量门禁（pre-commit 增量 + CI 全量）落地，存量基线豁免 + 棘轮只紧不松；golangci-lint / eslint 5 规则 / jscpd / knip / govulncheck / npm audit / 覆盖率阈值全接入；tools/qualitygate TDD 交付；Go 升 1.26.10 清零标准库漏洞；AC20 与 docs/quality-gates.md 就绪；循环评审 0 中等严重问题；回归全绿（check / coverage / 集成 17 包 / vitest 118 / e2e 19）。 | 开发完成 |
| 2026-12-13 | v0.1.4 R13 代码审查整改与循环验收 | 用户提出 |
| 2026-12-13 | v0.1.4 完成首轮 23 项与复审补录 10 项，验收证据已归档 | 开发验收 |
| 2026-12-26 | R14 · 依据 baa702f 审阅结果，用 Spec Kit 制订 007 规格、阶段计划和可执行验收，逐项 TDD 并独立提交。 | 用户提出 |

## R14 · 保存一致性、桌面更新与测试质量

保留终端隔离和旧数据。修复凭据迁移与轮换、并发更新、启动、命令参数、模型选择、表单和桌面安装更新问题。降低列表读取成本，整理 Web 处理器、文档和质量基线。提升有效测试覆盖，优先验证失败时的用户数据和可恢复性。验收按 AC22 执行，过程记录见 [007](../specs/007-review-reliability/spec.md)。
