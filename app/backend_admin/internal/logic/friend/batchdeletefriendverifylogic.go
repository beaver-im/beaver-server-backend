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

type BatchDeleteFriendVerifyLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBatchDeleteFriendVerifyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchDeleteFriendVerifyLogic {
	return &BatchDeleteFriendVerifyLogic{logger: beaverlog.New("batch_delete_friend_verify", ctx), ctx: ctx, svcCtx: svcCtx}
}

// BatchDeleteFriendVerify 管理后台：批量删除好友验证记录。
// admin 职责：校验 ids 非空，映射为 UpdateFriendVerifies 批量删除。
// RPC 职责：UpdateFriendVerifies 统一处理，可复用于其他服务。
func (l *BatchDeleteFriendVerifyLogic) BatchDeleteFriendVerify(req *types.BatchDeleteFriendVerifyReq) (resp *types.BatchDeleteFriendVerifyRes, err error) {
	if len(req.Ids) == 0 {
		return nil, errors.New("请选择要删除的验证记录")
	}

	_, err = server.UpdateFriendVerifies(l.ctx, nil, &servertype.UpdateFriendVerifiesReq{
		VerifyIDs: req.Ids,
		Action:    friendVerifyActionDelete,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "批量删除好友验证失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.BatchDeleteFriendVerifyRes{}, nil
}
