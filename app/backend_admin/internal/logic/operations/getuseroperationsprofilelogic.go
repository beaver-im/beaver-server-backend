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

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	circlecli "github.com/beaver-im/beaver-server-backend/remote/circle"
	momentcli "github.com/beaver-im/beaver-server-backend/remote/moment"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	circletype "github.com/beaver-im/beaver-server-backend/types/remote/circle"
	momenttype "github.com/beaver-im/beaver-server-backend/types/remote/moment"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

const opsPreviewLimit int32 = 10

type GetUserOperationsProfileLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserOperationsProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserOperationsProfileLogic {
	return &GetUserOperationsProfileLogic{logger: beaverlog.New("get_user_operations_profile", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetUserOperationsProfileLogic) GetUserOperationsProfile(req *types.GetUserOperationsProfileReq) (resp *types.GetUserOperationsProfileRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}

	userRes, err := server.ListUsers(l.ctx, nil, &servertype.ListUsersReq{UserID: req.UserID})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if len(userRes.List) == 0 {
		return nil, errors.New("用户不存在")
	}
	u := userRes.List[0]

	resp = &types.GetUserOperationsProfileRes{
		Profile: types.UserOpsProfileInfo{
			UserID: u.UserID, NickName: u.NickName, Email: u.Email, Avatar: u.Avatar,
			Abstract: u.Abstract, Status: int(u.Status), Source: int(u.Source),
			CreateTime: u.CreatedAt,
		},
		Friends:  []types.UserOpsFriendItem{},
		Groups:   []types.UserOpsGroupItem{},
		Circles:  []types.UserOpsCircleItem{},
		Sessions: []types.UserOpsSessionItem{},
		Moments:  []types.UserOpsMomentItem{},
		Reports:  []types.UserOpsReportItem{},
		Blocks:   []types.UserOpsBlockItem{},
	}

	friendRes, err := server.ListFriends(l.ctx, nil, &servertype.ListFriendsReq{
		UserID: req.UserID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询好友失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.FriendTotal = friendRes.Total
		resp.Friends = l.mapFriends(friendRes.List, req.UserID)
	}

	groupIDsRes, err := server.GetUserGroupIDs(l.ctx, nil, &servertype.GetUserGroupIDsReq{UserID: req.UserID})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户群组ID失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else if groupIDsRes != nil {
		resp.GroupTotal = int64(len(groupIDsRes.GroupIDs))
		resp.Groups = l.mapGroups(groupIDsRes.GroupIDs)
	}

	circleIDsRes, err := circlecli.GetUserCircleIDs(l.ctx, nil, &circletype.GetUserCircleIDsReq{UserId: req.UserID})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户圈子ID失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else if circleIDsRes != nil {
		resp.CircleTotal = int64(len(circleIDsRes.CircleIds))
		resp.Circles = l.mapCircles(req.UserID, circleIDsRes.CircleIds)
	}

	sessionRes, err := server.ListConversations(l.ctx, nil, &servertype.ListConversationsReq{
		UserID: req.UserID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询会话失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.SessionTotal = sessionRes.Total
		resp.Sessions = l.mapSessions(sessionRes.List, req.UserID)
	}

	momentRes, err := momentcli.ListMoments(l.ctx, nil, &momenttype.ListMomentsReq{
		UserId: req.UserID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询动态失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.MomentTotal = momentRes.Total
		for _, m := range momentRes.List {
			resp.Moments = append(resp.Moments, types.UserOpsMomentItem{
				MomentID: m.MomentId, Content: m.Content, IsDeleted: m.IsDeleted, CreatedAt: m.CreatedAt,
			})
		}
	}

	reportRes, err := server.ListContentReports(l.ctx, nil, &servertype.ListContentReportsReq{
		ReporterUserID: req.UserID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询举报失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.ReportTotal = reportRes.Total
		for _, r := range reportRes.List {
			resp.Reports = append(resp.Reports, types.UserOpsReportItem{
				ID: r.ID, TargetType: int(r.TargetType), TargetID: r.TargetID,
				ReasonType: int(r.ReasonType), Status: int(r.Status), CreatedAt: r.CreatedAt,
			})
		}
	}

	blockRes, err := server.ListFriendBlocks(l.ctx, nil, &servertype.ListFriendBlocksReq{
		UserID: req.UserID, Page: 1, PageSize: opsPreviewLimit,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询黑名单失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.BlockTotal = blockRes.Total
		resp.Blocks = l.mapBlocks(blockRes.List)
	}

	return resp, nil
}

func (l *GetUserOperationsProfileLogic) mapFriends(list []*servertype.FriendItem, selfID string) []types.UserOpsFriendItem {
	users := l.loadUsers(list, selfID)
	out := make([]types.UserOpsFriendItem, 0, len(list))
	for _, f := range list {
		peerID := f.RevUserID
		if peerID == selfID {
			peerID = f.SendUserID
		}
		name := peerID
		if u, ok := users[peerID]; ok && u != nil && u.NickName != "" {
			name = u.NickName
		}
		out = append(out, types.UserOpsFriendItem{
			PeerUserID: peerID, PeerUserName: name, CreateTime: f.CreatedAt,
		})
	}
	return out
}

func (l *GetUserOperationsProfileLogic) loadUsers(list []*servertype.FriendItem, selfID string) map[string]*servertype.UserInfo {
	seen := map[string]struct{}{}
	ids := make([]string, 0, len(list))
	for _, f := range list {
		for _, uid := range []string{f.SendUserID, f.RevUserID} {
			if uid == "" || uid == selfID {
				continue
			}
			if _, ok := seen[uid]; ok {
				continue
			}
			seen[uid] = struct{}{}
			ids = append(ids, uid)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: ids})
	if err != nil || res == nil {
		return nil
	}
	return res.UserInfo
}

func (l *GetUserOperationsProfileLogic) mapGroups(groupIDs []string) []types.UserOpsGroupItem {
	if len(groupIDs) == 0 {
		return nil
	}
	limit := int(opsPreviewLimit)
	if len(groupIDs) < limit {
		limit = len(groupIDs)
	}
	ids := groupIDs[:limit]
	gRes, err := server.GetGroupsListByIds(l.ctx, nil, &servertype.GetGroupsListByIdsReq{GroupIDs: ids})
	if err != nil || gRes == nil {
		out := make([]types.UserOpsGroupItem, 0, len(ids))
		for _, gid := range ids {
			out = append(out, types.UserOpsGroupItem{GroupID: gid, Title: gid})
		}
		return out
	}
	out := make([]types.UserOpsGroupItem, 0, len(gRes.Groups))
	for _, g := range gRes.Groups {
		out = append(out, types.UserOpsGroupItem{
			GroupID: g.GroupID, Title: g.Name,
		})
	}
	return out
}

func (l *GetUserOperationsProfileLogic) mapCircles(userID string, circleIDs []string) []types.UserOpsCircleItem {
	if len(circleIDs) == 0 {
		return nil
	}
	limit := int(opsPreviewLimit)
	if len(circleIDs) < limit {
		limit = len(circleIDs)
	}
	ids := circleIDs[:limit]

	cRes, err := circlecli.GetCircleList(l.ctx, nil, &circletype.GetCircleListReq{
		UserId:   userID,
		Page:     1,
		PageSize: int32(limit),
	})
	if err != nil || cRes == nil {
		out := make([]types.UserOpsCircleItem, 0, len(ids))
		for _, cid := range ids {
			out = append(out, types.UserOpsCircleItem{CircleID: cid, Name: cid})
		}
		return out
	}

	out := make([]types.UserOpsCircleItem, 0, len(cRes.List))
	for _, c := range cRes.List {
		role := 0
		if roleRes, err := circlecli.GetUserCircleRole(l.ctx, nil, &circletype.GetUserCircleRoleReq{
			CircleId: c.CircleId,
			UserId:   userID,
		}); err == nil && roleRes != nil {
			role = int(roleRes.Role)
		}
		out = append(out, types.UserOpsCircleItem{
			CircleID:    c.CircleId,
			Name:        c.Name,
			Role:        role,
			MemberCount: c.MemberCount,
			PostCount:   c.PostCount,
			IsDeleted:   c.IsDeleted,
		})
	}
	return out
}

func (l *GetUserOperationsProfileLogic) mapSessions(list []*servertype.ConversationDetailItem, selfID string) []types.UserOpsSessionItem {
	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	for _, item := range list {
		for _, uid := range item.ParticipantIDs {
			if uid == "" || uid == selfID {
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

	out := make([]types.UserOpsSessionItem, 0, len(list))
	for _, item := range list {
		title := item.ConversationID
		if item.Type == 1 {
			for _, uid := range item.ParticipantIDs {
				if uid != selfID {
					if u, ok := users[uid]; ok && u != nil && u.NickName != "" {
						title = u.NickName
					} else {
						title = uid
					}
					break
				}
			}
		} else {
			title = item.ConversationID
		}
		out = append(out, types.UserOpsSessionItem{
			ConversationID: item.ConversationID, ConversationType: int(item.Type),
			Title: title, LastMessage: item.LastMessage, LastMessageTime: item.LastMessageTime,
			MessageCount: item.MessageCount,
		})
	}
	return out
}

func (l *GetUserOperationsProfileLogic) mapBlocks(list []*servertype.FriendBlockItem) []types.UserOpsBlockItem {
	seen := map[string]struct{}{}
	ids := make([]string, 0, len(list))
	for _, b := range list {
		if b.BlockedUserID == "" {
			continue
		}
		if _, ok := seen[b.BlockedUserID]; ok {
			continue
		}
		seen[b.BlockedUserID] = struct{}{}
		ids = append(ids, b.BlockedUserID)
	}
	users := map[string]*servertype.UserInfo{}
	if len(ids) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: ids}); err == nil && res != nil {
			users = res.UserInfo
		}
	}
	out := make([]types.UserOpsBlockItem, 0, len(list))
	for _, b := range list {
		name := b.BlockedUserID
		if u, ok := users[b.BlockedUserID]; ok && u != nil {
			name = u.NickName
		}
		out = append(out, types.UserOpsBlockItem{
			ID: b.BlockID, BlockedUserID: b.BlockedUserID, BlockedUserName: name, CreateTime: b.CreatedAt,
		})
	}
	return out
}
