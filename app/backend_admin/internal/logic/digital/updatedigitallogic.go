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

package digital

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	opencli "github.com/beaver-im/beaver-server-backend/remote/open"
	opentype "github.com/beaver-im/beaver-server-backend/types/remote/open"
)

type UpdateDigitalLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateDigitalLogic {
	return &UpdateDigitalLogic{logger: beaverlog.New("update_digital", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateDigitalLogic) UpdateDigital(req *types.UpdateDigitalReq) (resp *types.UpdateDigitalRes, err error) {
	_, err = opencli.UpdateDigital(l.ctx, nil, &opentype.UpdateDigitalReq{
		DigitalId:    req.DigitalID,
		Name:         req.Name,
		Visibility:   req.Visibility,
		Status:       int32(req.Status),
		SystemPrompt: req.SystemPrompt,
		LlmModelId:   req.LLMModelID,
		Tools:        req.Tools,
		McpServerIds: req.McpServerIDs,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新数字伙伴失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.UpdateDigitalRes{}, nil
}
