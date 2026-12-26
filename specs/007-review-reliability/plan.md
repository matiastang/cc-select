# Implementation Plan · 007

## Summary

先建立基线。阶段一处理凭据、启动、并发和认证。阶段二处理 CLI、表单与桌面更新。阶段三补齐持续验证、列表性能、拆分 API 与存量质量问题，回流 docs。各独立模块可在隔离副本按各自阶段顺序验证，007 分支按依赖逐项集成。

## 阶段与验收

| 阶段 | 任务 | 验收条件 |
|---|---|---|
| 一 · 可靠保存 | T001–006 | 分别注入密钥、运行文件和声明写入失败，旧地址仍取旧密钥。验证旧配置首次代理迁移、同名重建、手工修改和两个编辑窗口。 |
| 二 · 命令与客户端 | T007–021 | CLI 显式参数和删除在重读后生效，浏览器能验证 Full 配置、OAuth、代理和错误反馈。更新要区分暂存和重启，三种平台制品及自启恢复通过离线测试。 |
| 三 · 性能和质量 | T022–031 | 200 项列表分配低于 10.4 MB。静态检查、集成、竞态、覆盖率与浏览器回归通过。以 AC22 记录数据和待实机验证的范围。 |

详细步骤见 [任务清单](tasks.md) 和 [验收步骤](quickstart.md)。变更按行为拆分。重构先用现有或新增测试固定行为，再重复运行同一组测试。

## Technical Context

Go 1.26、Cobra、Wails v3 beta.34、React、Vitest、Playwright。保持本地 JSON 原子写和系统钥匙串。无新增运行依赖。临时 HOME、假存储、本地替身和归档夹具隔离验证。详见 [验收](quickstart.md)。

## Constitution Check

I–IV 保持 wrapper、官方回退、代理身份与跨平台目录约定。V–VI 不放宽质量门槛或凭据保护。VII 更新 R14、AC22、用户文档。VIII 每个行为先写失败测试，再最小修复、重构、同项提交。分支不发布。复审检查凭据边界、状态一致性、平台和旧格式兼容。

## Project Structure

- 规格、任务、研究、状态模型、接口、快速验收位于本目录。
- internal/app、secrets、profile、web 负责写入与读取，internal/cli 负责命令语义。
- internal/frontend/src 与 e2e 负责表单、错误状态和更新交互。desktop、scripts、.github/workflows 负责平台集成。
- tools/qualitygate、Makefile 和 docs 记录质量门禁与验收。

## Complexity Tracking

复用已有锁和保存入口，避免跨请求缓存。对外只增加编辑版本及更新状态。全量基线对比与专项测试分开统计。
