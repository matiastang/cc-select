# 007 验收步骤

1. 为每个 T 编号先运行聚焦测试，记录原实现的失败原因，以相同用例复测。纯拆分先跑行为保护测试。文档核查引用与需求编号。
2. 依次在临时配置模拟写失败、两窗口竞争、旧 profile 上抬、损坏偏好、代理路由和字段删除。断言旧文件、旧地址与密钥仍能配对，错误可见且可以重试。
3. 前端运行 npm run coverage 和 npm run test:e2e。验证无效 JSON 不提交、OAuth、默认认证、代理标签和保存后重读。发布检查用 python3 scripts/test_desktop_release.py，桌面用 go test -race ./desktop。
4. make check、make quality-coverage、go test -race ./internal/...、make integration。单独记录工具和桌面语句覆盖率。列表基准使用 200 条本地假配置，验证低于 10.4 MB/op。
5. 原门槛为 Go 75%，前端语句/分支/函数/行 79/80/77/79%。第一阶段目标为 80%、85/83/82/85%，桌面与工具各 70%。长期目标 Go 85%、前端 90/85/90/90%、桌面 80%、工具 85%。仅在实测稳定后上调。
6. 发布前用隔离安装包在 macOS、Windows、Linux 完成升级重启，验证新版本、旧配置、CLI 探测和系统自启。记录本机未验证的步骤，不推断为已通过。
