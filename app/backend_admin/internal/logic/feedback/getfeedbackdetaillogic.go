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

type GetFeedbackDetailLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFeedbackDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFeedbackDetailLogic {
	return &GetFeedbackDetailLogic{logger: beaverlog.New("get_feedback_detail", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetFeedbackDetailLogic) GetFeedbackDetail(req *types.GetFeedbackDetailReq) (resp *types.GetFeedbackDetailRes, err error) {
	rpcRes, err := server.GetFeedback(l.ctx, nil, &servertype.GetFeedbackReq{ID: uint64(req.Id)})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取反馈详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	f := rpcRes.Feedback
	return &types.GetFeedbackDetailRes{
		Id:           uint(f.ID),
		UserId:       f.UserID,
		Content:      f.Content,
		Type:         int(f.Type),
		Status:       int(f.Status),
		FileNames:    f.FileNames,
		HandlerId:    f.HandlerID,
		HandleTime:   f.HandleTime,
		HandleResult: f.HandleResult,
		CreatedAt:    f.CreatedAt,
		UpdatedAt:    f.UpdatedAt,
	}, nil
}
