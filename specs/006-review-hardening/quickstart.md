# 验证
用临时 HOME、CC_SELECT_CONFIG、CC_SELECT_CLAUDE_HOME。逐项运行对应测试，再执行 make check、go test -race ./...、make integration、前端 npm run coverage 和 npm run test:e2e。验证独立终端切换、无修改保存、失败重试和三个假发布产物。禁止使用真实凭据或上传发布。
