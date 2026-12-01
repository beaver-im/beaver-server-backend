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
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type GetAppsLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAppsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAppsLogic {
	return &GetAppsLogic{logger: beaverlog.New("get_apps", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAppsLogic) GetApps(req *types.GetAppsReq) (resp *types.GetAppsRes, err error) {
	rpcReq := &servertype.ListAppsReq{
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
	}
	if req.IsActive {
		active := true
		rpcReq.IsActive = &active
	}

	rpcRes, err := server.ListApps(l.ctx, nil, rpcReq)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取应用列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	apps := make([]types.GetAppsItem, 0, len(rpcRes.Apps))
	for _, app := range rpcRes.Apps {
		apps = append(apps, types.GetAppsItem{
			Id:          uint(app.ID),
			AppID:       app.AppID,
			Name:        app.Name,
			Description: app.Description,
			IsActive:    app.IsActive,
			CreatedAt:   app.CreatedAt,
			UpdatedAt:   app.UpdatedAt,
		})
	}

	return &types.GetAppsRes{Total: rpcRes.Total, Apps: apps}, nil
}
