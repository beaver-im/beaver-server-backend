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

type GetGroupMemberListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetGroupMemberListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupMemberListLogic {
	return &GetGroupMemberListLogic{logger: beaverlog.New("get_group_member_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetGroupMemberListLogic) GetGroupMemberList(req *types.GetGroupMemberListReq) (resp *types.GetGroupMemberListRes, err error) {
	if req.GroupId == "" {
		return nil, errors.New("群组ID不能为空")
	}

	rpcRes, err := server.ListGroupMembers(l.ctx, nil, &servertype.ListGroupMembersReq{
		GroupID:  req.GroupId,
		Page:     int32(req.Page),
		PageSize: int32(req.Limit),
		Role:     int32(req.Role),
		Status:   int32(req.Status),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取群成员列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	userIDs := make([]string, 0, len(rpcRes.List))
	for _, m := range rpcRes.List {
		if m.UserID == "" {
			continue
		}
		if _, ok := seen[m.UserID]; ok {
			continue
		}
		seen[m.UserID] = struct{}{}
		userIDs = append(userIDs, m.UserID)
	}
	if len(userIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}

	list := make([]types.GetGroupMemberListItem, 0, len(rpcRes.List))
	for _, m := range rpcRes.List {
		nick := ""
		if u, ok := users[m.UserID]; ok && u != nil {
			nick = u.NickName
		}
		list = append(list, types.GetGroupMemberListItem{
			Id:              uint(m.ID),
			GroupId:         m.GroupID,
			UserId:          m.UserID,
			MemberNickname:  nick,
			Role:            int(m.Role),
			ProhibitionTime: int(m.ProhibitionMinutes),
			Status:          int(m.Status),
			CreatedAt:       m.CreatedAt,
			UpdatedAt:       m.UpdatedAt,
		})
	}
	return &types.GetGroupMemberListRes{List: list, Total: rpcRes.Total}, nil
}
