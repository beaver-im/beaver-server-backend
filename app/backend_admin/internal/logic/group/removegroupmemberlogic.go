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

type RemoveGroupMemberLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveGroupMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveGroupMemberLogic {
	return &RemoveGroupMemberLogic{logger: beaverlog.New("remove_group_member", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RemoveGroupMemberLogic) RemoveGroupMember(req *types.RemoveGroupMemberReq) (resp *types.RemoveGroupMemberRes, err error) {
	if req.GroupId == "" {
		return nil, errors.New("群组ID不能为空")
	}
	if len(req.MemberIds) == 0 {
		return nil, errors.New("成员ID列表不能为空")
	}

	for _, userID := range req.MemberIds {
		if _, err = server.RemoveGroupMember(l.ctx, nil, &servertype.RemoveGroupMemberReq{
			GroupID: req.GroupId,
			UserID:  userID,
			Kick:    true,
		}); err != nil {
			l.logger.Error(model.LogMsg{
				Text: "移除群成员失败",
				Data: map[string]interface{}{"groupId": req.GroupId, "userId": userID, "err": err.Error()},
			})
			return nil, err
		}
	}
	return &types.RemoveGroupMemberRes{}, nil
}
