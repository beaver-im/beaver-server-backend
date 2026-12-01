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

package circle

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	circlecli "github.com/beaver-im/beaver-server-backend/remote/circle"
	circletype "github.com/beaver-im/beaver-server-backend/types/remote/circle"
)

type GetCircleListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCircleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCircleListLogic {
	return &GetCircleListLogic{
		logger: beaverlog.New("get_circle_list", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCircleListLogic) GetCircleList(req *types.GetCircleListReq) (resp *types.GetCircleListRes, err error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	rpcRes, err := circlecli.GetCircleList(l.ctx, nil, &circletype.GetCircleListReq{
		Page:     int32(page),
		PageSize: int32(limit),
		UserId:   req.UserId,
		Keywords: req.Keywords,
		CircleId: req.CircleId,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取圈子列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.GetCircleListItem, 0, len(rpcRes.List))
	for _, c := range rpcRes.List {
		list = append(list, mapCircleItem(c))
	}
	return &types.GetCircleListRes{List: list, Total: rpcRes.Total}, nil
}

func mapCircleItem(c *circletype.CircleItem) types.GetCircleListItem {
	if c == nil {
		return types.GetCircleListItem{}
	}
	return types.GetCircleListItem{
		CircleId:    c.CircleId,
		Name:        c.Name,
		Description: c.Description,
		Avatar:      c.Avatar,
		CreatorId:   c.CreatorId,
		JoinType:    int(c.JoinType),
		MemberCount: c.MemberCount,
		PostCount:   c.PostCount,
		IsDeleted:   c.IsDeleted,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}
