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

type GetAppVersionsLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAppVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAppVersionsLogic {
	return &GetAppVersionsLogic{logger: beaverlog.New("get_app_versions", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAppVersionsLogic) GetAppVersions(req *types.GetAppVersionsReq) (resp *types.GetAppVersionsRes, err error) {
	rpcRes, err := server.ListAppVersions(l.ctx, nil, &servertype.ListAppVersionsReq{
		AppID:    req.AppID,
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取应用版本失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.GetAppVersionsItem, 0, len(rpcRes.Architectures))
	for _, arch := range rpcRes.Architectures {
		versions := make([]types.GetAppVersionsVersionItem, 0, len(arch.Versions))
		for _, ver := range arch.Versions {
			versions = append(versions, types.GetAppVersionsVersionItem{
				VersionID: uint(ver.VersionID),
				Version:   ver.Version,
			})
		}
		list = append(list, types.GetAppVersionsItem{
			ArchitectureID: uint(arch.ArchitectureID),
			ArchID:         uint(arch.ArchID),
			Description:    arch.Description,
			Versions:       versions,
		})
	}

	return &types.GetAppVersionsRes{Total: rpcRes.Total, Architectures: list}, nil
}
