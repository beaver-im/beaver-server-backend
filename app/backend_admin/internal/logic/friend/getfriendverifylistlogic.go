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

type GetFriendVerifyListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendVerifyListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendVerifyListLogic {
	return &GetFriendVerifyListLogic{logger: beaverlog.New("get_friend_verify_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetFriendVerifyList 管理后台：好友验证列表。
// admin 职责：运营筛选条件映射、UserRpc 批量组装双方昵称。
// RPC 职责：ListFriendVerifies 领域查询。
func (l *GetFriendVerifyListLogic) GetFriendVerifyList(req *types.GetFriendVerifyListReq) (resp *types.GetFriendVerifyListRes, err error) {
	rpcRes, err := server.ListFriendVerifies(l.ctx, nil, &servertype.ListFriendVerifiesReq{
		Page:       int32(req.Page),
		PageSize:   int32(req.PageSize),
		SendUserID: req.SendUserId,
		RevUserID:  req.RevUserId,
		SendStatus: int32(req.SendStatus),
		RevStatus:  int32(req.RevStatus),
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取好友验证列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	userIDs := make([]string, 0, len(rpcRes.List)*2)
	for _, v := range rpcRes.List {
		for _, id := range []string{v.SendUserID, v.RevUserID} {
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

	list := make([]types.GetFriendVerifyListItem, 0, len(rpcRes.List))
	for _, v := range rpcRes.List {
		sendName, revName := "", ""
		if u, ok := users[v.SendUserID]; ok && u != nil {
			sendName = u.NickName
		}
		if u, ok := users[v.RevUserID]; ok && u != nil {
			revName = u.NickName
		}
		list = append(list, types.GetFriendVerifyListItem{
			Id:           v.VerifyID,
			SendUserId:   v.SendUserID,
			SendUserName: sendName,
			RevUserId:    v.RevUserID,
			RevUserName:  revName,
			SendStatus:   int(v.SendStatus),
			RevStatus:    int(v.RevStatus),
			Message:      v.Message,
			CreateTime:   v.CreatedAt,
			UpdateTime:   v.UpdatedAt,
		})
	}
	return &types.GetFriendVerifyListRes{List: list, Total: rpcRes.Total}, nil
}
