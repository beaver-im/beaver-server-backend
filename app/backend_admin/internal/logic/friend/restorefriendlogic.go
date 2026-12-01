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

const friendActionRestore int32 = 2

type RestoreFriendLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRestoreFriendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RestoreFriendLogic {
	return &RestoreFriendLogic{logger: beaverlog.New("restore_friend", ctx), ctx: ctx, svcCtx: svcCtx}
}

// RestoreFriend 管理后台：恢复软删除的好友关系。
// admin 职责：校验 friendId，映射为 UpdateFriends 恢复 action。
// RPC 职责：UpdateFriends 统一处理关系状态变更。
func (l *RestoreFriendLogic) RestoreFriend(req *types.RestoreFriendReq) (resp *types.RestoreFriendRes, err error) {
	if req.FriendID == "" {
		return nil, errors.New("好友关系ID不能为空")
	}

	_, err = server.UpdateFriends(l.ctx, nil, &servertype.UpdateFriendsReq{
		RelationIDs: []string{req.FriendID},
		Action:      friendActionRestore,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "恢复好友失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.RestoreFriendRes{}, nil
}
