/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// 日志可观测性独立仓机器面 DTO：lowerCamel，与 observability_api/api/log.api 逐字段对齐。
// 服务端与客户端日志同桶（beaver-logs），靠 source 区分，字段是并集。
package observability

type QueryLogsReq struct {
	Source    string `json:"source,omitempty"`
	Level     string `json:"level,omitempty"`
	Keyword   string `json:"keyword,omitempty"`
	StartTime int64  `json:"startTime,omitempty"`
	EndTime   int64  `json:"endTime,omitempty"`
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"pageSize,omitempty"`
}

type QueryLogsItem struct {
	Level       string `json:"level"`
	Message     string `json:"message"`
	Source      string `json:"source"`
	Module      string `json:"module"`
	Scene       string `json:"scene"`
	Caller      string `json:"caller"`
	TraceID     string `json:"traceId"`
	UserID      string `json:"userId"`
	DeviceID    string `json:"deviceId"`
	Platform    string `json:"platform"`
	ProjectName string `json:"projectName"`
	Version     string `json:"version"`
	Timestamp   int64  `json:"timestamp"`
	CreatedAt   string `json:"createdAt"`
}

type QueryLogsRes struct {
	Total int64           `json:"total"`
	Logs  []QueryLogsItem `json:"logs"`
}
