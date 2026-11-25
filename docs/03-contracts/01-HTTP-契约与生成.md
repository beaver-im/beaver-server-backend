# 3.1 HTTP 契约与生成

[返回本章](README.md) · [全书目录](../README.md)

## 契约入口

`app/backend_admin/backend_admin.api` 是总入口，以 import 汇总 `api/*.api`。先修改业务契约，再生成 handler、routes 和 types；生成物不是第二事实源。

在 `app/backend_admin/` 目录执行：

```sh
goctl api go -api backend_admin.api -dir . --home ../../template
```

旧注释中的 `../../../template` 相对当前目录会越过本仓，不应照抄。`goctl` 与 `template/` 版本属于同一工具链，升级时需一起检查生成差异。

## 路由形状

外部路径为：

```text
/beaver-admin/api/backend/<group>/v1/<action>
```

`service backend` 与 group 共同决定路由，不另造 manager 私有协议。新增 group 时同步总入口 import、路由生成物、网关公开/保护配置与调用方。

## 契约规则

- 每个接口使用独立、语义明确的 Req/Res，不用万能 DTO 掩盖差异。
- handler 只做接入与参数转换；权限、状态变化和跨域编排放 logic。
- 列表接口明确分页、筛选与排序语义；响应不夹带无关大字段。
- 错误沿用服务统一响应语义，不把内部 SQL、DSN、堆栈返回客户端。
- 契约改动后检查 manager 的请求类型、路径与错误处理，避免只改一端。

[返回本章](README.md) · [全书目录](../README.md)
