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

type GetFriendDetailLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendDetailLogic {
	return &GetFriendDetailLogic{logger: beaverlog.New("get_friend_detail", ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetFriendDetail 管理后台：好友关系详情。
// admin 职责：校验 relationId，复用 ListFriends 查单条，UserRpc 组装双方昵称与头像。
// RPC 职责：ListFriends(relation_id) 精确查询，不单独暴露 GetFriend RPC。
func (l *GetFriendDetailLogic) GetFriendDetail(req *types.GetFriendDetailReq) (resp *types.GetFriendDetailRes, err error) {
	if req.FriendID == "" {
		return nil, errors.New("好友关系ID不能为空")
	}

	rpcRes, err := server.ListFriends(l.ctx, nil, &servertype.ListFriendsReq{
		RelationID: req.FriendID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取好友详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if len(rpcRes.List) == 0 {
		return nil, errors.New("好友关系不存在")
	}

	f := rpcRes.List[0]
	users := map[string]*servertype.UserInfo{}
	if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: []string{f.SendUserID, f.RevUserID}}); err == nil && res != nil {
		users = res.UserInfo
	}

	sendName, sendAvatar, revName, revAvatar := "", "", "", ""
	if u, ok := users[f.SendUserID]; ok && u != nil {
		sendName, sendAvatar = u.NickName, u.Avatar
	}
	if u, ok := users[f.RevUserID]; ok && u != nil {
		revName, revAvatar = u.NickName, u.Avatar
	}

	return &types.GetFriendDetailRes{
		Id:               f.FriendID,
		SendUserId:       f.SendUserID,
		SendUserName:     sendName,
		SendUserFileName: sendAvatar,
		RevUserId:        f.RevUserID,
		RevUserName:      revName,
		RevUserFileName:  revAvatar,
		SendUserNotice:   f.SendUserNotice,
		RevUserNotice:    f.RevUserNotice,
		IsDeleted:        f.IsDeleted,
		CreateTime:       f.CreatedAt,
		UpdateTime:       f.UpdatedAt,
	}, nil
}
