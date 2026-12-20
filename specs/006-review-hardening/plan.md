# Implementation Plan · v0.1.4

## Summary
先冻结编号与复现条件。按存储、终端、表单、桌面四个独立工作区验证，逐项提交，集成后检查跨模块行为。先保留原始状态，再切换目录布局。

## Technical Context
Go 1.26，Cobra、React、Wails，JSON 文件、系统凭据库。三平台 CLI 与本地 Web，独立测试临时 HOME。运行时不增加依赖。

## Constitution Check
I–II 保留 wrapper/CLI 分工和官方回退，代理身份独立。II/IV 的目录约定按 R13、技术栈的兼容决策扩展。III 覆盖 Unix、Windows。V–VIII 执行质量门禁、最小权限、文档回流与测试先行。设计复核无未决项。

## Project Structure
spec.md、research.md、data-model.md、contracts/、quickstart.md、tasks.md 对应范围、决策、状态、接口、验证和执行。产品改动限 internal、desktop、scripts、工作流，验收回流 docs。

## Complexity Tracking
跨进程锁沿用路由实现。分离派生文件以避免在多个终端之间同步同一个可变文件。
