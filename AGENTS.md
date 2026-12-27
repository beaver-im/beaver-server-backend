# Beaver Server Admin：协作者入口

主手册：[docs/README.md](docs/README.md)。本文件只保留硬约束和任务路由，不复制全书。

## 项目边界

- 本仓是 Go / go-zero 管理面独立仓，模块名 `github.com/beaver-im/beaver-server-admin`，服务入口为 `app/admin/admin_api`。
- `.api` 是 HTTP 契约事实源。先改 `app/admin/admin_api/api/*.api`，用本仓 `template/` 生成，再写 logic；禁止手写等价 handler/routes/types。
- 业务前缀为 `/beaver-backend/api/admin/<group>/v1/<action>`。`auth_public` 是登录与 Token 认证公开面，其余已登记 group 挂 `JwtS2s`。
- 管理端用户票在网关校验；本服务按契约验证注入的机器票。公开面不等于免除业务校验。
- 本仓独占 `beaver_admin`。禁止跨库 SQL/JOIN/事务、持有他服务 DSN 或引用他仓 model；跨团队只走 `remote/` + `types/remote/` 的 S2S API。
- `admin.go` 启动时执行 `database.RunMigrations`。启动服务会写库表，未经授权不得运行。

## 执行边界

- 修改前检查暂存、未暂存和未跟踪差异；不覆盖他人工作，不擅自暂存、提交、推送、还原。
- 不读取或输出 `.env`、真实密钥、数据库口令和用户隐私数据；部署、迁移、启动和压测另行授权。
- Go 文件保留完整双语版权头（`SPDX-License-Identifier: Apache-2.0`）。
- 出站方法使用精确 `Api` 结尾，每接口独立 Req/Res；业务侧直接调用 remote 包级函数，不在 svc 中再持有一套客户端。
- 服务不设置 CORS，统一由 gateway_api 处理，避免重复响应头。
- 源码、契约和配置是实现事实源；手册冲突时以源码为准，并在同一任务内修正文档。

## 任务入口

| 任务 | 先读 |
|---|---|
| 架构、启动、数据库与跨仓边界 | [第 1 章](docs/01-architecture/README.md) |
| 新目录、命名、改动落点 | [第 2 章](docs/02-layout/README.md) |
| 新增/修改 HTTP、鉴权、remote | [第 3 章](docs/03-contracts/README.md) |
| 改表、审计、事务 | [第 4 章](docs/04-data/README.md) |
| 配置、部署、验证 | [第 5 章](docs/05-build/README.md) |
| 评审、文档维护 | [第 6 章](docs/06-workflow/README.md) |

文档校验：`node scripts/check-knowledge.mjs`。该脚本只检查登记、链接、章节顺序和路径，不编译、不测试、不联网。
