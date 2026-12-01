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

type GetUserDetailLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserDetailLogic {
	return &GetUserDetailLogic{logger: beaverlog.New("get_user_detail", ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetUserDetail 管理后台：用户详情。
// admin 职责：校验 userId，复用 ListUsers 查单条并映射响应。
// RPC 职责：ListUsers(user_id) 精确查询，admin 不单独依赖 UserInfo RPC。
func (l *GetUserDetailLogic) GetUserDetail(req *types.GetUserDetailReq) (resp *types.GetUserDetailRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}

	rpcRes, err := server.ListUsers(l.ctx, nil, &servertype.ListUsersReq{UserID: req.UserID})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取用户详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if len(rpcRes.List) == 0 {
		return nil, errors.New("用户不存在")
	}

	u := rpcRes.List[0]
	return &types.GetUserDetailRes{
		Id: u.UserID, NickName: u.NickName, Avatar: u.Avatar, Email: u.Email,
		Abstract: u.Abstract, Status: int(u.Status), Source: int(u.Source), UserType: int(u.UserType),
		CreateTime: u.CreatedAt, UpdateTime: u.UpdatedAt,
	}, nil
}
