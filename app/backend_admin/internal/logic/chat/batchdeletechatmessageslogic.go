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
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type BatchDeleteChatMessagesLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBatchDeleteChatMessagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchDeleteChatMessagesLogic {
	return &BatchDeleteChatMessagesLogic{logger: beaverlog.New("batch_delete_chat_messages", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BatchDeleteChatMessagesLogic) BatchDeleteChatMessages(req *types.BatchDeleteChatMessagesReq) (resp *types.BatchDeleteChatMessagesRes, err error) {
	if len(req.Ids) == 0 {
		return nil, errors.New("消息ID列表不能为空")
	}

	_, err = server.UpdateChatMessages(l.ctx, nil, &servertype.UpdateChatMessagesReq{
		MessageIDs: req.Ids,
		Status:     chatMessageStatusDeleted,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "批量删除聊天消息失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.BatchDeleteChatMessagesRes{}, nil
}
