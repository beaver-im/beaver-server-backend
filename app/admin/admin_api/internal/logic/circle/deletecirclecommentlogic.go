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

package circle

import (
	"context"
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	circlecli "github.com/beaver-im/beaver-server-admin/remote/circle"
	circletype "github.com/beaver-im/beaver-server-admin/types/remote/circle"
)

type DeleteCircleCommentLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCircleCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCircleCommentLogic {
	return &DeleteCircleCommentLogic{
		logger: beaverlog.New("delete_circle_comment", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCircleCommentLogic) DeleteCircleComment(req *types.DeleteCircleCommentReq) (resp *types.DeleteCircleCommentRes, err error) {
	if req.CommentId == "" {
		return nil, errors.New("评论ID不能为空")
	}

	_, err = circlecli.DeleteComment(l.ctx, nil, &circletype.DeleteCommentReq{
		CommentId: req.CommentId,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "删除帖子评论失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.DeleteCircleCommentRes{}, nil
}
