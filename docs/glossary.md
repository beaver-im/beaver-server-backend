# 术语表

| 术语 | 本仓含义 |
|---|---|
| backend_admin | 管理面 HTTP 服务目录与进程名 |
| backend | 契约中的 service 名与管理业务前缀段 |
| goctl | go-zero 代码生成工具；本仓只用于 `.api` → HTTP 接线 |
| JwtS2s | 服务间/网关注入机器票验签中间件 |
| auth_public | 管理员登录与 Token 认证公开 group |
| Admin 票 | 管理面用户身份票，由网关校验后转换/注入机器票 |
| S2S | 跨团队服务间 API 调用，使用 client_credentials + Bearer |
| RemoteProxy | 本服务出站地址与凭据的唯一配置注册表 |
| beaver_backend | 本仓独占 MySQL 数据库 |
| VersionGen | 本地数据增量版本生成器 |
| 操作审计 | `AdminOperationLog` 记录的管理员操作流水 |
| 保护面 | 挂身份中间件、需要可信身份的 HTTP group |
| 公开面 | 不挂身份中间件的 group；仍须按接口做密钥、参数和业务安全校验 |
