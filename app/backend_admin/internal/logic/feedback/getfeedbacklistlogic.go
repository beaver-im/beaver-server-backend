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

type GetFeedbackListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFeedbackListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFeedbackListLogic {
	return &GetFeedbackListLogic{logger: beaverlog.New("get_feedback_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetFeedbackListLogic) GetFeedbackList(req *types.GetFeedbackListReq) (resp *types.GetFeedbackListRes, err error) {
	rpcRes, err := server.ListFeedback(l.ctx, nil, &servertype.ListFeedbackReq{
		Page:     int32(req.Page),
		PageSize: int32(req.Limit),
		Status:   int32(req.Status),
		Type:     int32(req.Type),
		UserID:   req.UserID,
		Keywords: req.Keywords,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取反馈列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.GetFeedbackListItem, 0, len(rpcRes.List))
	for _, item := range rpcRes.List {
		list = append(list, types.GetFeedbackListItem{
			Id:           uint(item.ID),
			UserId:       item.UserID,
			Content:      item.Content,
			Type:         int(item.Type),
			Status:       int(item.Status),
			FileNames:    item.FileNames,
			HandlerId:    item.HandlerID,
			HandleTime:   item.HandleTime,
			HandleResult: item.HandleResult,
			CreatedAt:    item.CreatedAt,
			UpdatedAt:    item.UpdatedAt,
		})
	}

	return &types.GetFeedbackListRes{List: list, Total: rpcRes.Total}, nil
}
