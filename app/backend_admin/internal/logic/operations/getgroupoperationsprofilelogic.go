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
	"fmt"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type GetGroupOperationsProfileLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetGroupOperationsProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupOperationsProfileLogic {
	return &GetGroupOperationsProfileLogic{logger: beaverlog.New("get_group_operations_profile", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetGroupOperationsProfileLogic) GetGroupOperationsProfile(req *types.GetGroupOperationsProfileReq) (resp *types.GetGroupOperationsProfileRes, err error) {
	if req.GroupID == "" {
		return nil, errors.New("群组ID不能为空")
	}

	groupRes, err := server.ListGroups(l.ctx, nil, &servertype.ListGroupsReq{
		GroupID: req.GroupID, Page: 1, PageSize: 1,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询群组失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if len(groupRes.List) == 0 {
		return nil, errors.New("群组不存在")
	}
	g := groupRes.List[0]

	resp = &types.GetGroupOperationsProfileRes{
		Profile: types.GroupOpsProfileInfo{
			GroupID: g.GroupID, Title: g.Title, Avatar: g.Avatar, CreatorID: g.CreatorID,
			Notice: g.Notice, Status: int(g.Status), MuteAll: g.MuteAll, CreatedAt: g.CreatedAt,
		},
		Members:  []types.GroupOpsMemberItem{},
		Messages: []types.GroupOpsMessageItem{},
		Reports:  []types.GroupOpsReportItem{},
	}

	memberRes, err := server.ListGroupMembers(l.ctx, nil, &servertype.ListGroupMembersReq{
		GroupID: req.GroupID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询群成员失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.MemberTotal = memberRes.Total
		resp.Members = l.mapMembers(memberRes.List)
	}

	convIDs := []string{fmt.Sprintf("group_%s", req.GroupID), req.GroupID}
	for _, convID := range convIDs {
		msgRes, msgErr := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{
			ConversationID: convID, Page: 1, PageSize: opsPreviewLimit, Order: 2,
		})
		if msgErr != nil || len(msgRes.List) == 0 {
			continue
		}
		resp.MessageTotal = msgRes.Total
		resp.Messages = l.mapMessages(msgRes.List)
		break
	}

	reportRes, err := server.ListContentReports(l.ctx, nil, &servertype.ListContentReportsReq{
		TargetType: 4, TargetID: req.GroupID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询群举报失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.ReportTotal = reportRes.Total
		resp.Reports = l.mapGroupReports(reportRes.List)
	}

	return resp, nil
}

func (l *GetGroupOperationsProfileLogic) mapMembers(list []*servertype.GroupMemberItem) []types.GroupOpsMemberItem {
	userIDs := make([]string, 0, len(list))
	seen := map[string]struct{}{}
	for _, m := range list {
		if m.UserID == "" {
			continue
		}
		if _, ok := seen[m.UserID]; ok {
			continue
		}
		seen[m.UserID] = struct{}{}
		userIDs = append(userIDs, m.UserID)
	}
	users := map[string]*servertype.UserInfo{}
	if len(userIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}
	out := make([]types.GroupOpsMemberItem, 0, len(list))
	for _, m := range list {
		name := m.UserID
		if u, ok := users[m.UserID]; ok && u != nil && u.NickName != "" {
			name = u.NickName
		}
		out = append(out, types.GroupOpsMemberItem{
			UserID: m.UserID, NickName: name, Role: int(m.Role),
			Status: int(m.Status), JoinTime: m.CreatedAt,
		})
	}
	return out
}

func (l *GetGroupOperationsProfileLogic) mapMessages(list []*servertype.ChatMessageItem) []types.GroupOpsMessageItem {
	userIDs := make([]string, 0, len(list))
	seen := map[string]struct{}{}
	for _, m := range list {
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
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}
	const deletedStatus int32 = 4
	out := make([]types.GroupOpsMessageItem, 0, len(list))
	for _, m := range list {
		name := m.SendUserID
		if u, ok := users[m.SendUserID]; ok && u != nil {
			name = u.NickName
		}
		out = append(out, types.GroupOpsMessageItem{
			MessageID: m.MessageID, SendUserID: m.SendUserID, SendName: name,
			MsgPreview: m.MsgPreview, IsDeleted: m.Status == deletedStatus, CreateTime: m.CreatedAt,
		})
	}
	return out
}

func (l *GetGroupOperationsProfileLogic) mapGroupReports(list []*servertype.ContentReportItem) []types.GroupOpsReportItem {
	reporterIDs := make([]string, 0, len(list))
	seen := map[string]struct{}{}
	for _, r := range list {
		if r.ReporterUserID == "" {
			continue
		}
		if _, ok := seen[r.ReporterUserID]; ok {
			continue
		}
		seen[r.ReporterUserID] = struct{}{}
		reporterIDs = append(reporterIDs, r.ReporterUserID)
	}
	users := map[string]*servertype.UserInfo{}
	if len(reporterIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: reporterIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}
	out := make([]types.GroupOpsReportItem, 0, len(list))
	for _, r := range list {
		name := ""
		if u, ok := users[r.ReporterUserID]; ok && u != nil {
			name = u.NickName
		}
		out = append(out, types.GroupOpsReportItem{
			ID: r.ID, ReporterUserID: r.ReporterUserID, ReporterName: name,
			ReasonType: int(r.ReasonType), Status: int(r.Status), CreatedAt: r.CreatedAt,
		})
	}
	return out
}
