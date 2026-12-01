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
	"fmt"
	"sort"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/beaver-im/beaver-server-backend/app/backend_models"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type inboxRow struct {
	item    types.DashboardInboxItem
	sortKey string
}

type GetDashboardInboxLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDashboardInboxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDashboardInboxLogic {
	return &GetDashboardInboxLogic{logger: beaverlog.New("get_dashboard_inbox", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetDashboardInboxLogic) GetDashboardInbox(req *types.GetDashboardInboxReq) (resp *types.GetDashboardInboxRes, err error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	rows := make([]inboxRow, 0, limit)
	perSource := int32(8)

	reportRes, err := server.ListContentReports(l.ctx, nil, &servertype.ListContentReportsReq{
		Status: 1, Page: 1, PageSize: perSource,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "收件箱拉取举报失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		for _, r := range reportRes.List {
			rows = append(rows, inboxRow{
				sortKey: r.CreatedAt,
				item: types.DashboardInboxItem{
					Category: "report", Title: "待处理举报",
					Summary:  fmt.Sprintf("%s 举报 %s", r.ReporterUserID, r.TargetID),
					EntityID: fmt.Sprintf("%d", r.ID), CreatedAt: r.CreatedAt,
					Action: fmt.Sprintf("/safety/cases?tab=reports&reportId=%d", r.ID),
				},
			})
		}
	}

	var cases []backend_models.AdminModerationCase
	if err := l.svcCtx.DB.Where("status = ?", backend_models.CaseStatusPending).
		Order("id DESC").Limit(int(perSource)).Find(&cases).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "收件箱拉取工单失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		for _, c := range cases {
			rows = append(rows, inboxRow{
				sortKey: c.CreatedAt.String(),
				item: types.DashboardInboxItem{
					Category: "case", Title: "待处理工单",
					Summary:  fmt.Sprintf("%s · %s", c.CaseNo, c.Title),
					EntityID: fmt.Sprintf("%d", c.ID), CreatedAt: c.CreatedAt.String(),
					Action: fmt.Sprintf("/safety/cases?tab=cases&caseId=%d", c.ID),
				},
			})
		}
	}

	feedbackRes, err := server.ListFeedback(l.ctx, nil, &servertype.ListFeedbackReq{
		Status: 1, Page: 1, PageSize: perSource,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "收件箱拉取反馈失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
	} else {
		for _, f := range feedbackRes.List {
			rows = append(rows, inboxRow{
				sortKey: f.CreatedAt,
				item: types.DashboardInboxItem{
					Category: "feedback", Title: "待处理反馈",
					Summary: f.Content, EntityID: fmt.Sprintf("%d", f.ID),
					CreatedAt: f.CreatedAt, Action: "/service/feedback",
				},
			})
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].sortKey > rows[j].sortKey
	})

	list := make([]types.DashboardInboxItem, 0, limit)
	for i := 0; i < len(rows) && i < limit; i++ {
		list = append(list, rows[i].item)
	}
	return &types.GetDashboardInboxRes{List: list, Total: int64(len(rows))}, nil
}
