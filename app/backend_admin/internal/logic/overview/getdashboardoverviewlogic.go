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

package overview

import (
	"context"

	"github.com/beaver-im/beaver-server-backend/core/coreonline"
	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/beaver-im/beaver-server-backend/app/backend_models"
	momentcli "github.com/beaver-im/beaver-server-backend/remote/moment"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	momenttype "github.com/beaver-im/beaver-server-backend/types/remote/moment"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type GetDashboardOverviewLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDashboardOverviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDashboardOverviewLogic {
	return &GetDashboardOverviewLogic{
		logger: beaverlog.New("get_dashboard_overview", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func countRPC(l *GetDashboardOverviewLogic, name string, fn func() (int64, error)) int64 {
	total, err := fn()
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取统计失败",
			Data: map[string]interface{}{"name": name, "err": err.Error()},
		})
		return 0
	}
	return total
}

func (l *GetDashboardOverviewLogic) GetDashboardOverview(req *types.GetDashboardOverviewReq) (resp *types.GetDashboardOverviewRes, err error) {
	resp = &types.GetDashboardOverviewRes{}

	resp.UserTotal = countRPC(l, "用户", func() (int64, error) {
		res, err := server.ListUsers(l.ctx, nil, &servertype.ListUsersReq{Page: 1, PageSize: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.GroupTotal = countRPC(l, "群组", func() (int64, error) {
		res, err := server.ListGroups(l.ctx, nil, &servertype.ListGroupsReq{Page: 1, PageSize: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.FriendTotal = countRPC(l, "好友", func() (int64, error) {
		res, err := server.ListFriends(l.ctx, nil, &servertype.ListFriendsReq{Page: 1, PageSize: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.MessageTotal = countRPC(l, "消息", func() (int64, error) {
		res, err := server.ListChatMessages(l.ctx, nil, &servertype.ListChatMessagesReq{Page: 1, PageSize: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.MomentTotal = countRPC(l, "动态", func() (int64, error) {
		res, err := momentcli.ListMoments(l.ctx, nil, &momenttype.ListMomentsReq{Page: 1, PageSize: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.BlockTotal = countRPC(l, "黑名单", func() (int64, error) {
		res, err := server.ListFriendBlocks(l.ctx, nil, &servertype.ListFriendBlocksReq{Page: 1, PageSize: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.PendingFeedbackCount = countRPC(l, "待处理反馈", func() (int64, error) {
		res, err := server.ListFeedback(l.ctx, nil, &servertype.ListFeedbackReq{Page: 1, PageSize: 1, Status: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	resp.PendingReportCount = countRPC(l, "待处理举报", func() (int64, error) {
		res, err := server.ListContentReports(l.ctx, nil, &servertype.ListContentReportsReq{Page: 1, PageSize: 1, Status: 1})
		if err != nil {
			return 0, err
		}
		return res.Total, nil
	})

	var pendingCases int64
	if err := l.svcCtx.DB.Model(&backend_models.AdminModerationCase{}).Where("status = ?", backend_models.CaseStatusPending).Count(&pendingCases).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取待处理工单统计失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		resp.PendingCaseCount = pendingCases
	}

	resp.OnlineUserCount = countRPC(l, "在线用户", func() (int64, error) {
		online, err := coreonline.List(l.svcCtx.Redis)
		if err != nil {
			return 0, err
		}
		return int64(len(online)), nil
	})

	return resp, nil
}
