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

package moderation

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/beaver-im/beaver-server-backend/app/backend_models"
	momentcli "github.com/beaver-im/beaver-server-backend/remote/moment"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	momenttype "github.com/beaver-im/beaver-server-backend/types/remote/moment"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"gorm.io/gorm"
)

type GetModerationCaseContextLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetModerationCaseContextLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetModerationCaseContextLogic {
	return &GetModerationCaseContextLogic{logger: beaverlog.New("get_moderation_case_context", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetModerationCaseContextLogic) GetModerationCaseContext(req *types.GetModerationCaseContextReq) (resp *types.GetModerationCaseContextRes, err error) {
	if req.CaseID == 0 {
		return nil, errors.New("工单ID不能为空")
	}

	var c backend_models.AdminModerationCase
	if err = l.svcCtx.DB.Where("id = ?", req.CaseID).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("工单不存在")
		}
		l.logger.Error(model.LogMsg{
			Text: "查询工单失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	res := &types.GetModerationCaseContextRes{
		Case:           formatCaseInfo(c),
		RelatedReports: []types.ContentReportInfo{},
		RecentMessages: []types.CaseContextMessage{},
	}

	switch c.TargetType {
	case backend_models.CaseTargetUser:
		res.TargetUser = l.loadUser(c.TargetID)
	case backend_models.CaseTargetMessage:
		msg := l.loadMessage(c.TargetID)
		res.TargetMessage = msg
		if msg != nil && msg.ConversationID != "" {
			res.RecentMessages = l.loadRecentMessages(msg.ConversationID)
		}
	case backend_models.CaseTargetMoment:
		res.TargetMoment = l.loadMoment(c.TargetID)
	case backend_models.CaseTargetGroup:
		res.TargetGroup = l.loadGroup(c.TargetID)
	}

	reportRes, err := server.ListContentReports(l.ctx, nil, &servertype.ListContentReportsReq{
		Page:       1,
		PageSize:   20,
		TargetType: int32(c.TargetType),
		TargetID:   c.TargetID,
	})
	if err == nil && reportRes != nil {
		userIDs := make([]string, 0)
		seen := map[string]struct{}{}
		for _, r := range reportRes.List {
			if r.ReporterUserID == "" {
				continue
			}
			if _, ok := seen[r.ReporterUserID]; ok {
				continue
			}
			seen[r.ReporterUserID] = struct{}{}
			userIDs = append(userIDs, r.ReporterUserID)
		}
		users := map[string]*servertype.UserInfo{}
		if len(userIDs) > 0 {
			if uRes, uErr := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); uErr == nil && uRes != nil {
				users = uRes.UserInfo
			}
		}
		for _, r := range reportRes.List {
			name := ""
			if u, ok := users[r.ReporterUserID]; ok && u != nil {
				name = u.NickName
			}
			res.RelatedReports = append(res.RelatedReports, types.ContentReportInfo{
				ID:             r.ID,
				ReporterUserID: r.ReporterUserID,
				ReporterName:   name,
				TargetType:     int(r.TargetType),
				TargetID:       r.TargetID,
				ReasonType:     int(r.ReasonType),
				Content:        r.Content,
				Status:         int(r.Status),
				CaseID:         r.CaseID,
				CreatedAt:      r.CreatedAt,
			})
		}
	}

	return res, nil
}

func (l *GetModerationCaseContextLogic) loadUser(userID string) *types.CaseContextUser {
	if userID == "" {
		return nil
	}
	res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: []string{userID}})
	if err != nil || res == nil {
		return nil
	}
	u, ok := res.UserInfo[userID]
	if !ok || u == nil {
		return nil
	}
	return &types.CaseContextUser{
		UserID:   u.UserID,
		NickName: u.NickName,
		Email:    u.Email,
		Status:   int(u.Status),
	}
}

func (l *GetModerationCaseContextLogic) loadMessage(messageID string) *types.CaseContextMessage {
	if messageID == "" {
		return nil
	}
	msgRes, err := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{
		MessageID:   messageID,
		WithContent: true,
		Page:        1,
		PageSize:    1,
	})
	if err != nil || len(msgRes.List) == 0 {
		return nil
	}
	m := msgRes.List[0]
	sendName := ""
	if m.SendUserID != "" {
		if uRes, uErr := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: []string{m.SendUserID}}); uErr == nil && uRes != nil {
			if u, ok := uRes.UserInfo[m.SendUserID]; ok && u != nil {
				sendName = u.NickName
			}
		}
	}
	return &types.CaseContextMessage{
		MessageID:      m.MessageID,
		ConversationID: m.ConversationID,
		SendUserID:     m.SendUserID,
		SendUserName:   sendName,
		MsgPreview:     m.MsgPreview,
		IsDeleted:      m.Status == chatMessageStatusDeleted,
		CreateTime:     m.CreatedAt,
	}
}

func (l *GetModerationCaseContextLogic) loadRecentMessages(conversationID string) []types.CaseContextMessage {
	msgRes, err := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{
		ConversationID: conversationID,
		WithContent:    true,
		Order:          2,
		Page:           1,
		PageSize:       30,
	})
	if err != nil || len(msgRes.List) == 0 {
		return nil
	}

	userIDs := make([]string, 0)
	seen := map[string]struct{}{}
	for _, m := range msgRes.List {
		if m.SendUserID == "" {
			continue
		}
		if _, ok := seen[m.SendUserID]; ok {
			continue
		}
		seen[m.SendUserID] = struct{}{}
		userIDs = append(userIDs, m.SendUserID)
	}
	users := map[string]*servertype.UserInfo{}
	if len(userIDs) > 0 {
		if uRes, uErr := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); uErr == nil && uRes != nil {
			users = uRes.UserInfo
		}
	}

	list := make([]types.CaseContextMessage, 0, len(msgRes.List))
	for _, m := range msgRes.List {
		sendName := ""
		if u, ok := users[m.SendUserID]; ok && u != nil {
			sendName = u.NickName
		}
		list = append(list, types.CaseContextMessage{
			MessageID:      m.MessageID,
			ConversationID: m.ConversationID,
			SendUserID:     m.SendUserID,
			SendUserName:   sendName,
			MsgPreview:     m.MsgPreview,
			IsDeleted:      m.Status == chatMessageStatusDeleted,
			CreateTime:     m.CreatedAt,
		})
	}
	return list
}

func (l *GetModerationCaseContextLogic) loadMoment(momentID string) *types.CaseContextMoment {
	if momentID == "" {
		return nil
	}
	res, err := momentcli.ListMoments(l.ctx, nil, &momenttype.ListMomentsReq{
		MomentId: momentID,
		Page:     1,
		PageSize: 1,
	})
	if err != nil || len(res.List) == 0 {
		return nil
	}
	m := res.List[0]
	return &types.CaseContextMoment{
		MomentID: m.MomentId,
		UserID:   m.UserId,
		Content:  m.Content,
	}
}

func (l *GetModerationCaseContextLogic) loadGroup(groupID string) *types.CaseContextGroup {
	if groupID == "" {
		return nil
	}
	res, err := server.ListGroups(l.ctx, nil, &servertype.ListGroupsReq{
		GroupID:  groupID,
		Page:     1,
		PageSize: 1,
	})
	if err != nil || len(res.List) == 0 {
		return nil
	}
	g := res.List[0]
	return &types.CaseContextGroup{
		GroupID: g.GroupID,
		Title:   g.Title,
		Status:  int(g.Status),
	}
}
