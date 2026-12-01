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

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
)

type ExecuteUserControlLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewExecuteUserControlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExecuteUserControlLogic {
	return &ExecuteUserControlLogic{logger: beaverlog.New("execute_user_control", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ExecuteUserControlLogic) ExecuteUserControl(req *types.ExecuteUserControlReq) (resp *types.ExecuteUserControlRes, err error) {
	if req.AdminID == "" {
		return nil, errors.New("操作者ID不能为空")
	}
	if req.TargetUserID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if req.Action != "ban_user" && req.Action != "unban_user" {
		return nil, errors.New("仅支持 ban_user / unban_user")
	}

	act := types.ModerationControlAction{
		Action: req.Action,
		Target: req.TargetUserID,
		Reason: req.Reason,
	}
	if err = executeControlAction(l.ctx, l.svcCtx, req.AdminID, req.CaseID, act); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "用户管控失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	l.logger.Info(model.LogMsg{
		Text: "用户管控执行成功",
		Data: map[string]interface{}{
			"operatorId": req.AdminID,
			"userId":     req.TargetUserID,
			"action":     req.Action,
		},
	})
	return &types.ExecuteUserControlRes{}, nil
}
