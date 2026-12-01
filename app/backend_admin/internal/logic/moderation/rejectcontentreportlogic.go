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
	"fmt"


	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"
)

type RejectContentReportLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRejectContentReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RejectContentReportLogic {
	return &RejectContentReportLogic{logger: beaverlog.New("reject_content_report", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RejectContentReportLogic) RejectContentReport(req *types.RejectContentReportReq) (resp *types.RejectContentReportRes, err error) {
	if req.ReportID == 0 {
		return nil, errors.New("举报ID不能为空")
	}

	reportRes, err := server.GetContentReport(l.ctx, nil, &servertype.GetContentReportReq{ID: req.ReportID})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取举报详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	if reportRes.Report == nil {
		return nil, errors.New("举报不存在")
	}
	report := reportRes.Report
	if report.Status != contentReportStatusPending {
		return nil, errors.New("仅待处理举报可驳回")
	}

	remark := req.HandleRemark
	if remark == "" {
		remark = "举报驳回"
	}

	_, err = server.UpdateContentReports(l.ctx, nil, &servertype.UpdateContentReportsReq{
		IDs:          []uint64{report.ID},
		Action:       2,
		HandlerID:    req.AdminID,
		HandleRemark: remark,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "驳回举报失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	l.svcCtx.RecordOperation(req.AdminID, "reject_report", "report", fmt.Sprintf("%d", report.ID), 0,
		fmt.Sprintf("驳回举报 targetType=%d targetId=%s remark=%s", report.TargetType, report.TargetID, remark), "success", "")

	return &types.RejectContentReportRes{}, nil
}
