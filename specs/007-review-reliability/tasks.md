# Tasks · 007

每项先复现再实现并复测。测试与变更同提交。P 标识可在不同副本独立进行，合流时复查接口。

## 准备与基础

- [x] T000 建立 specs/007-review-reliability/spec.md、计划、契约、AC22 与审阅基线。

## 一、可靠保存

- [x] T001 [P] [US1] 偏好损坏仍可启动 internal/cli/root.go
- [x] T002 [US1] 暂存轮换凭据与失败恢复 internal/secrets/stage.go、internal/app/providers.go
- [x] T003 [US1] 旧 profile 上抬遵守偏好 internal/profile/build.go
- [x] T004 [P] [US2] 默认认证切换和空键校验 internal/frontend/src/features/providers/useProviderForm.ts、internal/web/providers.go
- [x] T005 [US2] 更换目标时凭据失效，保存与探测一致 internal/web/provider_views.go、internal/web/probe.go、internal/frontend/src/features/providers/JsonForm.tsx
- [x] T006 [US1] 同 ID 过期编辑冲突 internal/web/providers.go、internal/web/provider_views.go、internal/frontend/src/features/providers/JsonForm.tsx

## 二、命令、表单与桌面

- [x] T007 [P] [US2] status 读取显式终端 internal/cli/route.go
- [x] T008 [US2] 添加参数优先级 internal/cli/add.go
- [x] T009 [US2] 编辑删除不恢复模板 internal/cli/edit.go
- [x] T010 [US2] 清理生成的旧模型选项 internal/profile/modelpicker.go
- [x] T011 [P] [US2] OAuth 必填项 internal/frontend/src/features/providers/useProviderForm.ts
- [x] T012 [US2] 预设创建保留完整设置 internal/frontend/src/features/providers/JsonForm.tsx、internal/web/providers.go
- [x] T013 [US2] 代理标签和下拉 internal/frontend/src/features/providers/ProviderCard.tsx
- [x] T014 [US2] 列表错误、重试 internal/frontend/src/features/providers/ProvidersModule.tsx
- [x] T015 [US2] 精确验证非法 JSON internal/frontend/e2e/providers.spec.ts
- [x] T016 [P] [US3] 桌面暂存、重启和失败重试 desktop/updatebridge.go、internal/frontend/src/features/about/CheckUpdateButton.tsx
- [x] T017 [US3] Windows 更新包布局 .github/workflows/release.yml、scripts/desktop_release.py
- [x] T018 [US3] Linux AppImage 路径隔离 desktop/build/linux/Taskfile.yml、desktop/cliinstall.go
- [x] T019 [US3] 自动检查偏好与手动查询 desktop/main.go、internal/frontend/src/App.tsx
- [x] T020 [US3] 防止降级和覆盖托管 CLI desktop/cliinstall.go
- [x] T021 [US3] 自启同步失败恢复 desktop/settings.go

## 三、质量与回归

- [x] T022 [US4] CI 执行前端覆盖率、工具测试和桌面覆盖率 .github/workflows/ci.yml
- [x] T023 [US4] 列表快照与基准 internal/profile/profile.go、internal/web/provider_views.go
- [x] T024 [US4] 拆分处理器移除文件长度豁免 internal/web/api.go、quality-baseline.json
- [x] T025 [P] [US4] 前端入口、模式模块和异常分支测试 internal/frontend/src/App.tsx
- [x] T026 [P] [US4] 桌面生命周期和资产测试 desktop/main.go
- [x] T027 [P] [US4] CLI、偏好、锁跨平台回归 internal/cli、internal/filelock、internal/prefs
- [x] T028 [US4] 工具质量门禁异常路径 tools/qualitygate
- [x] T029 [US4] 处理重复、未用导出和存量豁免 quality-baseline.json
- [x] T030 [US4] 多语言文档、静态资源与基线回流 README.md、docs/language、internal/web/assets
- [x] T031 [US4] 全量回归、复审和验收证据 docs/acceptance-tests.md

## Dependencies & Execution Order

T000 先行。凭据链 T002→003→005→006，前端按 T004→005→006→011–015，CLI 按 T001→007–010，桌面按 T016–021。跨端任务先各自验证再联合测试。T022–029 在相应模块整合后执行，T030–031 最后复审。
