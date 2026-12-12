# Tasks · R13

## Setup & foundation
- [x] [T000] 归档 docs/codereview，核对需求、质量基线和隔离测试目录。

## US1 · 每项先复现，再实现并回归
- [x] [T001] [US1] 重复使用 full 会删除独立历史 · internal/profile/link.go
- [x] [T002] [US1] full 保存的自定义设置在首次使用时丢失 · internal/profile/build.go
- [x] [T003] [US1] 大小写不同的 ID 可以共用同一份 profile · internal/config/config.go
- [x] [T020] [US1] 旧版配置迁移失败后仍覆盖源文件 · internal/profile/build.go
- [x] [T006] [US1] CLI、Web 和桌面并发保存会覆盖彼此 · internal/config/store.go
- [x] [T005] [US1] Web 保存失败仍留下半成品 · internal/web/api.go
- [x] [T004] [US1] 编辑预设后直接保存会覆盖已存配置 · internal/frontend/src/features/providers/JsonForm.tsx
- [x] [T018] [US1] 预设的认证字段切换未生效 · internal/presets/presets.go
- [x] [T019] [US1] 路由清理和预设保存有 panic 分支 · internal/web/api.go
- [x] [T017] [US1] 编辑已有环境变量时旧值胜出 · internal/cli/edit.go
- [x] [T021] [US1] 不完整的 Shell 标记会吞掉后续配置 · internal/rcinteg/integration.go

## US2 · 每项先复现，再实现并回归
- [x] [T008] [US2] 代理切换失败可能继续使用旧路由 · internal/shell/init_zsh.tmpl
- [x] [T009] [US2] 退出代理后状态与凭据残留 · internal/switcher/switcher.go
- [x] [T016] [US2] 非法模式默默降级 · internal/cli/use.go
- [x] [T007] [US2] 同一 provider 的终端共享可变设置 · internal/cli/use.go
- [x] [T011] [US2] 钥匙串失败可能静默保存明文 · internal/web/api.go
- [x] [T012] [US2] 更新钥匙串后代理继续用旧密钥 · internal/router/resolve.go
- [x] [T013] [US2] 代理未清理客户端携带的另一种认证头 · internal/router/forward.go
- [x] [T015] [US2] 大请求被截断 · internal/router/modelrewrite.go
- [x] [T022] [US2] 连接测试未区分钥匙串引用与真实值 · internal/web/api.go

## US3 · 每项先复现，再实现并回归
- [x] [T024] [US3] CLI 版本识别 · desktop/cliinstall.go
- [x] [T025] [US3] 首次安装目录 · desktop/cliinstall.go
- [x] [T010] [US3] 桌面端将 GUI 程序当成 CLI · desktop/bridge.go
- [x] [T014] [US3] 三个桌面发布任务互相覆盖校验文件 · .github/workflows/release.yml
- [x] [T023] [US3] 桌面安装并发测试存在数据竞争 · desktop/updatebridge_test.go

## 循环复审增项

- [x] [T026] 桌面识别已安装但未进入 PATH 的 CLI，拒绝回退目录中的软链接 · desktop/cliinstall.go
- [x] [T027] 路由启动失败时保留服务端提示并显示网络错误 · internal/frontend/src/features/mode-routes/RoutesPanel.tsx
- [x] [T028] 探测和用量请求遇到重定向时停止，避免向其他目标转发凭据 · internal/probe/probe.go
- [x] [T029] 识别 PowerShell 首行的 UTF-8 BOM，重复安装只保留一段受管配置 · internal/rcinteg/integration.go
- [x] [T030] 同一请求的模型改写与转发复用一次读取的供应商快照 · internal/router/envelope.go
- [x] [T031] 非法 Shell 或代理身份在写运行配置、启动路由之前被拒绝 · internal/cli/use.go
- [x] [T032] 直连模式无法读取钥匙串时无副作用退出，保留现有设置 · internal/profile/build.go
- [x] [T033] 各入口串行更新偏好，损坏偏好保留原始文件 · internal/config/transaction.go

## 集成与复审
- [x] [T090] 复核交叉路径、补录 docs/requirements.md 与回归测试
- [x] [T091] 全量回归、回流 docs/acceptance-tests.md，归档验收报告

先完成 T000。四组可在独立副本并行：存储、表单、终端、桌面。T006 先于 T005，T008 先于 T007，T024 和 T025 先于 T010。合流后串行复审。
