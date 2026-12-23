/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package observability

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-admin/commonconfig"
	obstype "github.com/beaver-im/beaver-server-admin/types/remote/observability"
)

// QueryLogs 后台查询日志（beaver-logs 单索引，source 可选过滤 server/client）：
// 直连独立仓机器面，不打 A 主体 platform_rpc。
func QueryLogs(ctx context.Context, header http.Header, in *obstype.QueryLogsReq) (*obstype.QueryLogsRes, error) {
	return Post[obstype.QueryLogsRes](ctx, commonconfig.ObservabilityUrl+
		"/beaver-observability/api/observability/log/v1/query_logs", header, in)
}
