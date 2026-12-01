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

type GetVersionListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetVersionListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetVersionListLogic {
	return &GetVersionListLogic{logger: beaverlog.New("get_version_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetVersionListLogic) GetVersionList(req *types.GetVersionListReq) (resp *types.GetVersionListRes, err error) {
	rpcRes, err := server.ListVersions(l.ctx, nil, &servertype.ListVersionsReq{
		ArchitectureID: uint64(req.ArchitectureID),
		Page:           int32(req.Page),
		PageSize:       int32(req.PageSize),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取版本列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.GetVersionListItem, 0, len(rpcRes.Versions))
	for _, ver := range rpcRes.Versions {
		list = append(list, types.GetVersionListItem{
			VersionID:      uint(ver.VersionID),
			ArchitectureID: uint(ver.ArchitectureID),
			Version:        ver.Version,
			FileUrl:        ver.FileUrl,
			Description:    ver.Description,
			ReleaseNotes:   ver.ReleaseNotes,
			CreatedAt:      ver.CreatedAt,
			UpdatedAt:      ver.UpdatedAt,
		})
	}

	return &types.GetVersionListRes{Total: rpcRes.Total, Versions: list}, nil
}
