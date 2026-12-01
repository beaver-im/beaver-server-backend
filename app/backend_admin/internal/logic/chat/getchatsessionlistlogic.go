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
	"fmt"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type GetChatSessionListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// GetChatSessionList 管理后台：按用户列出会话（运营审计入口）。
// admin 职责：校验 userId、UserRpc 组装参与方昵称与会话展示标题。
// RPC 职责：ListConversations 领域查询，不与本 HTTP 接口 1:1。
func NewGetChatSessionListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChatSessionListLogic {
	return &GetChatSessionListLogic{
		logger: beaverlog.New("get_chat_session_list", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetChatSessionListLogic) GetChatSessionList(req *types.GetChatSessionListReq) (resp *types.GetChatSessionListRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("请先选择或搜索用户")
	}

	rpcRes, err := server.ListConversations(l.ctx, nil, &servertype.ListConversationsReq{
		UserID:           req.UserID,
		ConversationType: int32(req.ConversationType),
		Page:             int32(req.Page),
		PageSize:         int32(req.PageSize),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取用户会话列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	for _, item := range rpcRes.List {
		for _, uid := range item.ParticipantIDs {
			if uid == "" {
				continue
			}
			if _, ok := seen[uid]; ok {
				continue
			}
			seen[uid] = struct{}{}
		}
	}
	userIDs := make([]string, 0, len(seen))
	for uid := range seen {
		userIDs = append(userIDs, uid)
	}
	if len(userIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}

	list := make([]types.GetChatSessionListItem, 0, len(rpcRes.List))
	for _, item := range rpcRes.List {
		names := make([]string, 0, len(item.ParticipantIDs))
		for _, uid := range item.ParticipantIDs {
			name := uid
			if u, ok := users[uid]; ok && u != nil && u.NickName != "" {
				name = u.NickName
			}
			names = append(names, name)
		}

		peerID := ""
		peerName := ""
		title := item.ConversationID
		if item.Type == 1 {
			for _, uid := range item.ParticipantIDs {
				if uid != req.UserID {
					peerID = uid
					if u, ok := users[uid]; ok && u != nil {
						peerName = u.NickName
					}
					if peerName == "" {
						peerName = uid
					}
					title = peerName
					break
				}
			}
		} else if item.Type == 2 {
			title = fmt.Sprintf("群聊 · %s", shortenID(item.ConversationID))
		}

		list = append(list, types.GetChatSessionListItem{
			ConversationID:   item.ConversationID,
			ConversationType: int(item.Type),
			Title:            title,
			PeerUserID:       peerID,
			PeerUserName:     peerName,
			ParticipantIDs:   item.ParticipantIDs,
			ParticipantNames: names,
			LastMessage:      item.LastMessage,
			LastMessageTime:  item.LastMessageTime,
			MessageCount:     item.MessageCount,
		})
	}

	return &types.GetChatSessionListRes{List: list, Total: rpcRes.Total}, nil
}

func shortenID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:6] + "…" + id[len(id)-4:]
}
