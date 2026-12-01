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

const chatMessageStatusDeleted int32 = 4

type GetChatMessageListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetChatMessageListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChatMessageListLogic {
	return &GetChatMessageListLogic{logger: beaverlog.New("get_chat_message_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetChatMessageListLogic) GetChatMessageList(req *types.GetChatMessageListReq) (resp *types.GetChatMessageListRes, err error) {
	rpcReq := &servertype.ListChatMessagesReq{
		Page:           int32(req.Page),
		PageSize:       int32(req.PageSize),
		ConversationID: req.ConversationID,
		SendUserID:     req.SendUserID,
		MsgType:        int32(req.MsgType),
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		WithContent:    req.WithContent,
	}
	if req.Order == 1 {
		rpcReq.Order = 1
	} else if req.Order == 2 {
		rpcReq.Order = 2
	}
	if req.IsDeleted {
		rpcReq.Status = chatMessageStatusDeleted
	}

	rpcRes, err := server.ListChatMessages(l.ctx, nil, rpcReq)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取聊天消息列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	userIDs := make([]string, 0, len(rpcRes.List))
	for _, m := range rpcRes.List {
		if m.SendUserID == "" {
			continue
		}
		if _, ok := seen[m.SendUserID]; ok {
			continue
		}
		seen[m.SendUserID] = struct{}{}
		userIDs = append(userIDs, m.SendUserID)
	}
	if len(userIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}

	list := make([]types.GetChatMessageListItem, 0, len(rpcRes.List))
	for _, m := range rpcRes.List {
		sendName := ""
		if u, ok := users[m.SendUserID]; ok && u != nil {
			sendName = u.NickName
		}
		list = append(list, types.GetChatMessageListItem{
			Id:               m.MessageID,
			MessageID:        m.MessageID,
			ConversationID:   m.ConversationID,
			ConversationType: int(m.ConversationType),
			SendUserID:       m.SendUserID,
			SendUserName:     sendName,
			MsgType:          int(m.MsgType),
			MsgPreview:       m.MsgPreview,
			MsgContent:       m.MsgContent,
			IsDeleted:        m.Status == chatMessageStatusDeleted,
			CreateTime:       m.CreatedAt,
			UpdateTime:       m.UpdatedAt,
		})
	}
	return &types.GetChatMessageListRes{List: list, Total: rpcRes.Total}, nil
}
