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

type GetFriendVerifyDetailLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendVerifyDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendVerifyDetailLogic {
	return &GetFriendVerifyDetailLogic{logger: beaverlog.New("get_friend_verify_detail", ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetFriendVerifyDetail 管理后台：好友验证详情。
// admin 职责：校验 verifyId，复用 ListFriendVerifies 查单条，UserRpc 组装双方信息。
// RPC 职责：ListFriendVerifies(verify_id) 精确查询，不单独暴露 GetFriendVerify RPC。
func (l *GetFriendVerifyDetailLogic) GetFriendVerifyDetail(req *types.GetFriendVerifyDetailReq) (resp *types.GetFriendVerifyDetailRes, err error) {
	if req.VerifyID == "" {
		return nil, errors.New("验证记录ID不能为空")
	}

	rpcRes, err := server.ListFriendVerifies(l.ctx, nil, &servertype.ListFriendVerifiesReq{
		VerifyID: req.VerifyID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取好友验证详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if len(rpcRes.List) == 0 {
		return nil, errors.New("验证记录不存在")
	}

	v := rpcRes.List[0]
	users := map[string]*servertype.UserInfo{}
	if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: []string{v.SendUserID, v.RevUserID}}); err == nil && res != nil {
		users = res.UserInfo
	}

	sendName, sendAvatar, revName, revAvatar := "", "", "", ""
	if u, ok := users[v.SendUserID]; ok && u != nil {
		sendName, sendAvatar = u.NickName, u.Avatar
	}
	if u, ok := users[v.RevUserID]; ok && u != nil {
		revName, revAvatar = u.NickName, u.Avatar
	}

	return &types.GetFriendVerifyDetailRes{
		Id:               v.VerifyID,
		SendUserId:       v.SendUserID,
		SendUserName:     sendName,
		SendUserFileName: sendAvatar,
		RevUserId:        v.RevUserID,
		RevUserName:      revName,
		RevUserFileName:  revAvatar,
		SendStatus:       int(v.SendStatus),
		RevStatus:        int(v.RevStatus),
		Message:          v.Message,
		CreateTime:       v.CreatedAt,
		UpdateTime:       v.UpdatedAt,
	}, nil
}
