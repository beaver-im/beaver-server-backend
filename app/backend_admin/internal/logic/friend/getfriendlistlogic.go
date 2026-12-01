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

type GetFriendListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendListLogic {
	return &GetFriendListLogic{logger: beaverlog.New("get_friend_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetFriendList 管理后台：好友关系列表。
// admin 职责：运营筛选条件映射、UserRpc 批量组装双方昵称。
// RPC 职责：ListFriends 领域查询，不与本 HTTP 接口 1:1。
func (l *GetFriendListLogic) GetFriendList(req *types.GetFriendListReq) (resp *types.GetFriendListRes, err error) {
	rpcReq := &servertype.ListFriendsReq{
		Page:       int32(req.Page),
		PageSize:   int32(req.PageSize),
		UserID:     req.UserID,
		PeerUserID: req.FriendID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	}
	if req.IsDeleted {
		deleted := true
		rpcReq.IsDeleted = &deleted
	}

	rpcRes, err := server.ListFriends(l.ctx, nil, rpcReq)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取好友列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	userIDs := make([]string, 0, len(rpcRes.List)*2)
	for _, f := range rpcRes.List {
		for _, id := range []string{f.SendUserID, f.RevUserID} {
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			userIDs = append(userIDs, id)
		}
	}
	if len(userIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}

	list := make([]types.GetFriendListItem, 0, len(rpcRes.List))
	for _, f := range rpcRes.List {
		sendName, revName := "", ""
		if u, ok := users[f.SendUserID]; ok && u != nil {
			sendName = u.NickName
		}
		if u, ok := users[f.RevUserID]; ok && u != nil {
			revName = u.NickName
		}
		list = append(list, types.GetFriendListItem{
			Id:             f.FriendID,
			SendUserId:     f.SendUserID,
			SendUserName:   sendName,
			RevUserId:      f.RevUserID,
			RevUserName:    revName,
			SendUserNotice: f.SendUserNotice,
			RevUserNotice:  f.RevUserNotice,
			IsDeleted:      f.IsDeleted,
			CreateTime:     f.CreatedAt,
			UpdateTime:     f.UpdatedAt,
		})
	}
	return &types.GetFriendListRes{List: list, Total: rpcRes.Total}, nil
}
