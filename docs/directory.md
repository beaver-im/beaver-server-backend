# 工程目录

路径均相对仓根。生成物以契约和生成命令为准，不手改。

| 路径 | 职责 | 修改提示 |
|---|---|---|
| `app/admin/admin_api/admin_api.api` | HTTP 契约统一入口 | 新增业务契约时在此 import |
| `app/admin/admin_api/api/*.api` | 按管理业务拆分的契约 | 先改这里，再生成 |
| `app/admin/admin_api/admin.go` | 服务进程入口 | 启动迁移、装配路由、注册 ETCD |
| `app/admin/admin_api/internal/handler/` | goctl 生成的 HTTP 接入层 | 不手写等价实现 |
| `app/admin/admin_api/internal/logic/` | 管理业务实现 | 普通业务扩展点 |
| `app/admin/admin_api/internal/types/` | 契约请求/响应类型 | 由契约生成 |
| `app/admin/admin_api/internal/config/` | 服务配置结构 | 与 yaml 字段同步 |
| `app/admin/admin_api/internal/middleware/` | 服务中间件 | 鉴权、CORS 等边界 |
| `app/admin/admin_api/internal/svc/` | 依赖装配与操作审计 | 不把 remote 客户端散落到 logic |
| `app/admin/admin_api/etc/admin.yaml` | 本地运行配置 | 含环境相关值，不复制敏感内容进文档 |
| `app/admin/admin_models/` | 管理域本地模型 | 只属 `beaver_admin` |
| `database/` | 建库、AutoMigrate | 启动时也会执行，谨慎验证 |
| `remote/<domain>/` | 出站 S2S 客户端 | 跨团队 API 调用入口 |
| `types/remote/<domain>/` | 出站请求/响应 DTO | 不引用他仓类型 |
| `commonconfig/` | 出站地址注册表 | 配置加载后供 remote 使用 |
| `common/`、`core/`、`utils/` | 本仓基础能力 | 各仓独立演进，不跨仓 import |
| `template/` | goctl 模板 | 生成时显式指向本仓 |
| `deploy/docker/` | Dockerfile、根 compose、按域 yaml、config 规则与 start/stop/update | 环境操作需授权 |
| `deploy/k8s/` | Kubernetes 清单（namespace / ConfigMap / Secret / Deployment+Service） | 草稿态，apply 前需渲染占位符 |
| `scripts/check-knowledge.mjs` | 文档只读校验 | 不编译、不测试 |
| `docs/` | 工程手册与 ADR | 不含产品需求与流水账 |

## 快速定位

- 加管理接口：`api/<业务>.api` → 生成 handler/types → `internal/logic/<业务>/`。
- 加跨团队能力：`types/remote/<domain>/` → `remote/<domain>/` → `svc.NewServiceContext` 初始化。
- 加本地表：`app/admin/admin_models/` → `database/` 迁移清单 → 业务读写。
- 查启动故障：`admin.go` → `config.Config` → `svc.NewServiceContext` → `deploy/docker/admin/`。
