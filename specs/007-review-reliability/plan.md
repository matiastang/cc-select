# Implementation Plan · 007

## Summary

先建立基线。阶段一处理凭据、启动、并发和认证。阶段二处理 CLI、表单与桌面更新。阶段三补齐持续验证、列表性能、拆分 API 与存量质量问题，回流 docs。各独立模块可在隔离副本按各自阶段顺序验证，主分支按依赖逐项集成。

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
