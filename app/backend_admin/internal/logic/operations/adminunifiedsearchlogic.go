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

package operations

import (
	"context"
	"errors"
	"strings"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type AdminUnifiedSearchLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUnifiedSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUnifiedSearchLogic {
	return &AdminUnifiedSearchLogic{logger: beaverlog.New("admin_unified_search", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AdminUnifiedSearchLogic) AdminUnifiedSearch(req *types.AdminUnifiedSearchReq) (resp *types.AdminUnifiedSearchRes, err error) {
	keyword := strings.TrimSpace(req.Keyword)
	if keyword == "" {
		return nil, errors.New("请输入检索关键词")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 30 {
		limit = 30
	}

	resp = &types.AdminUnifiedSearchRes{
		Users:         []types.SearchUserHit{},
		Groups:        []types.SearchGroupHit{},
		Messages:      []types.SearchMessageHit{},
		Conversations: []types.SearchConversationHit{},
	}

	userReq := &servertype.ListUsersReq{Keyword: keyword, UserID: keyword, Page: 1, PageSize: int32(limit)}
	if strings.Contains(keyword, "@") {
		userReq.Email = keyword
	}
	userRes, err := server.ListUsers(l.ctx, nil, userReq)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "检索用户失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		for _, u := range userRes.List {
			resp.Users = append(resp.Users, types.SearchUserHit{
				UserID: u.UserID, NickName: u.NickName, Email: u.Email, Status: int(u.Status),
			})
		}
	}

	groupRes, err := server.ListGroups(l.ctx, nil, &servertype.ListGroupsReq{
		Keywords: keyword, GroupID: keyword, Page: 1, PageSize: int32(limit),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "检索群组失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		for _, g := range groupRes.List {
			resp.Groups = append(resp.Groups, types.SearchGroupHit{
				GroupID: g.GroupID, Title: g.Title, Status: int(g.Status),
			})
		}
	}

	var msgList []*servertype.ChatMessageItem
	msgRes, err := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{
		MessageID: keyword, Page: 1, PageSize: int32(limit), WithContent: false,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "检索消息失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		msgList = msgRes.List
		for _, m := range msgList {
			resp.Messages = append(resp.Messages, types.SearchMessageHit{
				MessageID: m.MessageID, ConversationID: m.ConversationID,
				SendUserID: m.SendUserID, MsgPreview: m.MsgPreview, CreateTime: m.CreatedAt,
			})
		}
	}

	if len(msgList) == 0 {
		convRes, convErr := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{
			ConversationID: keyword, Page: 1, PageSize: 1,
		})
		if convErr == nil && len(convRes.List) > 0 {
			m := convRes.List[0]
			resp.Conversations = append(resp.Conversations, types.SearchConversationHit{
				ConversationID: m.ConversationID, Title: m.ConversationID, LastMessage: m.MsgPreview,
			})
		}
	}

	return resp, nil
}
