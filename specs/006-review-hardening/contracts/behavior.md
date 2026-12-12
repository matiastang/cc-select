# 兼容与错误

- use 输出仅供 wrapper 使用，非零退出不应用环境。current 跟随有效代理路由。显式跨终端切换不能写本终端目录。
- Provider CRUD 保持现有 HTTP 路径。无效请求返回 4xx，存储失败返回错误并允许重试。测试连接的已存密钥仅用于原目标。
- Desktop 不得把 GUI 当成 CLI。三平台共享一份校验文件。旧版 settings 迁移失败保留源文件。
