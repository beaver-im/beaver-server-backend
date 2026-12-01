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

type GetChatMessageDetailLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetChatMessageDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChatMessageDetailLogic {
	return &GetChatMessageDetailLogic{logger: beaverlog.New("get_chat_message_detail", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetChatMessageDetailLogic) GetChatMessageDetail(req *types.GetChatMessageDetailReq) (resp *types.GetChatMessageDetailRes, err error) {
	if req.MessageID == "" {
		return nil, errors.New("消息ID不能为空")
	}

	rpcRes, err := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{
		MessageID:   req.MessageID,
		WithContent: true,
		Page:        1,
		PageSize:    1,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取聊天消息详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if len(rpcRes.List) == 0 {
		return nil, errors.New("聊天消息不存在")
	}

	m := rpcRes.List[0]
	sendName, sendAvatar := "", ""
	if m.SendUserID != "" {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: []string{m.SendUserID}}); err == nil && res != nil {
			if u, ok := res.UserInfo[m.SendUserID]; ok && u != nil {
				sendName, sendAvatar = u.NickName, u.Avatar
			}
		}
	}

	return &types.GetChatMessageDetailRes{
		Id:               m.MessageID,
		MessageID:        m.MessageID,
		ConversationID:   m.ConversationID,
		SendUserID:       m.SendUserID,
		SendUserName:     sendName,
		SendUserFileName: sendAvatar,
		MsgType:          int(m.MsgType),
		MsgPreview:       m.MsgPreview,
		MsgContent:       m.MsgContent,
		IsDeleted:        m.Status == chatMessageStatusDeleted,
		CreateTime:       m.CreatedAt,
		UpdateTime:       m.UpdatedAt,
	}, nil
}
