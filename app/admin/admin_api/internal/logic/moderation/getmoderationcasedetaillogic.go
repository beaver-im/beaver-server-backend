/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package moderation

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_models"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"

	"gorm.io/gorm"
)

type GetModerationCaseDetailLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetModerationCaseDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetModerationCaseDetailLogic {
	return &GetModerationCaseDetailLogic{logger: beaverlog.New("get_moderation_case_detail", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetModerationCaseDetailLogic) GetModerationCaseDetail(req *types.GetModerationCaseDetailReq) (resp *types.GetModerationCaseDetailRes, err error) {
	if req.CaseID == 0 {
		return nil, errors.New("工单ID不能为空")
	}

	var c admin_models.AdminModerationCase
	if err = l.svcCtx.DB.Where("id = ?", req.CaseID).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("工单不存在")
		}
		l.logger.Error(model.LogMsg{
			Text: "查询工单详情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.GetModerationCaseDetailRes{Case: formatCaseInfo(c)}, nil
}
