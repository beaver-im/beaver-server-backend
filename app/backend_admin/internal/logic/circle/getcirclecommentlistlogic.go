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
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	circlecli "github.com/beaver-im/beaver-server-backend/remote/circle"
	circletype "github.com/beaver-im/beaver-server-backend/types/remote/circle"
)

type GetCircleCommentListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCircleCommentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCircleCommentListLogic {
	return &GetCircleCommentListLogic{
		logger: beaverlog.New("get_circle_comment_list", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCircleCommentListLogic) GetCircleCommentList(req *types.GetCircleCommentListReq) (resp *types.GetCircleCommentListRes, err error) {
	if req.PostId == "" {
		return nil, errors.New("帖子ID不能为空")
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	rpcRes, err := circlecli.ListComments(l.ctx, nil, &circletype.ListCommentsReq{
		PostId:   req.PostId,
		Page:     int32(page),
		PageSize: int32(limit),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取帖子评论列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.GetCircleCommentListItem, 0, len(rpcRes.List))
	for _, c := range rpcRes.List {
		list = append(list, types.GetCircleCommentListItem{
			CommentId: c.CommentId,
			PostId:    c.PostId,
			UserId:    c.UserId,
			Content:   c.Content,
			IsDeleted: c.IsDeleted,
			CreatedAt: c.CreatedAt,
		})
	}
	return &types.GetCircleCommentListRes{List: list, Total: rpcRes.Total}, nil
}
