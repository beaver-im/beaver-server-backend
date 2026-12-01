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

package logic

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	observability "github.com/beaver-im/beaver-server-backend/remote/observability"
	obstype "github.com/beaver-im/beaver-server-backend/types/remote/observability"
)

type QueryLogsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 查询日志
func NewQueryLogsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryLogsLogic {
	return &QueryLogsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("QueryLogs", ctx),
	}
}

// QueryLogs 查询日志（beaver-logs 单索引，source 可选过滤 server/client）。
// 后台不直连 OpenSearch，统一走可观测性仓的机器面；日志的采集、写入与索引由该仓负责。
func (l *QueryLogsLogic) QueryLogs(req *types.QueryLogsReq) (resp *types.QueryLogsRes, err error) {
	rpcRes, err := observability.QueryLogs(l.ctx, nil, &obstype.QueryLogsReq{
		Source:    req.Source,
		Level:     req.Level,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Keyword:   req.Keyword,
		Page:      int32(req.Page),
		PageSize:  int32(req.PageSize),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询日志失败",
			Data: map[string]interface{}{"source": req.Source, "err": err.Error()},
		})
		return nil, err
	}

	logs := make([]types.QueryLogsItem, 0, len(rpcRes.Logs))
	for _, item := range rpcRes.Logs {
		logs = append(logs, types.QueryLogsItem{
			Level:       item.Level,
			Message:     item.Message,
			Source:      item.Source,
			Module:      item.Module,
			Scene:       item.Scene,
			Caller:      item.Caller,
			TraceID:     item.TraceID,
			UserID:      item.UserID,
			DeviceID:    item.DeviceID,
			Platform:    item.Platform,
			ProjectName: item.ProjectName,
			Version:     item.Version,
			Timestamp:   item.Timestamp,
			CreatedAt:   item.CreatedAt,
		})
	}

	return &types.QueryLogsRes{
		Total: rpcRes.Total,
		Logs:  logs,
	}, nil
}
