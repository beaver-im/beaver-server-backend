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

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"
)

type GetContentReportListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetContentReportListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetContentReportListLogic {
	return &GetContentReportListLogic{logger: beaverlog.New("get_content_report_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetContentReportListLogic) GetContentReportList(req *types.GetContentReportListReq) (resp *types.GetContentReportListRes, err error) {
	rpcRes, err := server.ListContentReports(l.ctx, nil, &servertype.ListContentReportsReq{
		Page:       int32(req.Page),
		PageSize:   int32(req.PageSize),
		Status:     int32(req.Status),
		TargetType: int32(req.TargetType),
		TargetID:   req.TargetID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取内容举报列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	users := map[string]*servertype.UserInfo{}
	seen := map[string]struct{}{}
	userIDs := make([]string, 0, len(rpcRes.List))
	for _, r := range rpcRes.List {
		if r.ReporterUserID == "" {
			continue
		}
		if _, ok := seen[r.ReporterUserID]; ok {
			continue
		}
		seen[r.ReporterUserID] = struct{}{}
		userIDs = append(userIDs, r.ReporterUserID)
	}
	if len(userIDs) > 0 {
		if res, err := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs}); err == nil && res != nil {
			users = res.UserInfo
		}
	}

	list := make([]types.ContentReportInfo, 0, len(rpcRes.List))
	for _, r := range rpcRes.List {
		reporterName := ""
		if u, ok := users[r.ReporterUserID]; ok && u != nil {
			reporterName = u.NickName
		}
		list = append(list, types.ContentReportInfo{
			ID:             r.ID,
			ReporterUserID: r.ReporterUserID,
			ReporterName:   reporterName,
			TargetType:     int(r.TargetType),
			TargetID:       r.TargetID,
			ReasonType:     int(r.ReasonType),
			Content:        r.Content,
			Status:         int(r.Status),
			CaseID:         r.CaseID,
			CreatedAt:      r.CreatedAt,
		})
	}
	return &types.GetContentReportListRes{List: list, Total: rpcRes.Total}, nil
}
