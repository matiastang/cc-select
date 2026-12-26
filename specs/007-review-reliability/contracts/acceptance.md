# 接口与兼容

- GET /api/v1/providers/{id} 返回可供编辑的版本信息。编辑器 PUT 带回该版本，过期返回 409 或 412。版本比较先于写入。旧无版本调用保持兼容。列表不返回敏感值，空环境变量名为非法输入。
- POST /api/v1/providers 同时给出 preset 与 settings 时，完整设置优先，保留预设元信息。仅 preset 调用继续接受 apiKey 和 overrides。
- route status 与 switch 的 --tid 均优先于继承身份。无效显式值不得回退。
- 桌面更新须有明确的重启操作。Web 继续使用原来的 CLI 自更新语义。Windows 自更新归档顶层只有一个可执行文件。
