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

type UpdateEmojiLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateEmojiLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateEmojiLogic {
	return &UpdateEmojiLogic{logger: beaverlog.New("update_emoji", ctx), ctx: ctx, svcCtx: svcCtx}
}

// UpdateEmoji 管理后台：更新表情。
// admin 职责：校验路径参数 emojiId，将可选更新字段组装为 patch 语义（只传有值的字段）。
// RPC 职责：SaveEmoji 更新分支，处理版本递增与同名冲突等领域规则。
func (l *UpdateEmojiLogic) UpdateEmoji(req *types.UpdateEmojiReq) (resp *types.UpdateEmojiRes, err error) {
	if req.EmojiId == "" {
		return nil, errors.New("表情ID不能为空")
	}

	rpcReq := &servertype.SaveEmojiReq{EmojiID: req.EmojiId}
	if req.FileUrl != nil {
		rpcReq.PatchFileKey = req.FileUrl
	}
	if req.Title != nil {
		rpcReq.PatchTitle = req.Title
	}

	_, err = server.SaveEmoji(l.ctx, nil, rpcReq)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "更新表情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.UpdateEmojiRes{}, nil
}
