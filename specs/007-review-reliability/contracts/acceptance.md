# 接口与兼容

- GET /api/v1/providers/{id} 返回可供编辑的版本信息。编辑器 PUT 带回 revision，过期返回 409。版本比较先于写入。旧无版本调用保持兼容。列表不返回敏感值，空环境变量名为非法输入。
- POST /api/v1/providers 同时给出 preset 与 settings 时，完整设置优先，保留预设元信息。仅 preset 调用继续接受 apiKey 和 overrides。
- route status 与 switch 的 --tid 均优先于继承身份。无效显式值不得回退。
- 桌面更新须有明确的重启操作。Web 继续使用原来的 CLI 自更新语义。Windows 自更新归档顶层只有一个可执行文件。

## 复审核对

- `revision` 绑定当前声明、保存代次及未脱敏的设置原文。返回编辑器时，受保护的字段仍是引用。同名删除重建或只改运行文件中的凭据都会使旧版本失效。
- 允许省略 `env`。若提供，须为对象且每个值都是字符串，无效内容返回 400。保留顶层自定义字段。只有 POST 进入 `/api/v1/providers/probe` 探测逻辑，同名供应商仍可 GET、PUT 和 DELETE。
- `PUT /api/v1/keychain` 要求明确的布尔值 `enabled`。批量写入失败时不启用该设置，撤销本批新条目并报告失败字段。
- 桌面自动检查使用 `GET /api/v1/update/check?auto=1`。手动检查省略该参数。下载成功返回 `status=staged`，用户确认后发起 `POST /api/v1/update/restart`。重启交接失败可以重试。
