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

package digital

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	opencli "github.com/beaver-im/beaver-server-admin/remote/open"
	opentype "github.com/beaver-im/beaver-server-admin/types/remote/open"
)

type CreateSystemDigitalLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateSystemDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateSystemDigitalLogic {
	return &CreateSystemDigitalLogic{logger: beaverlog.New("create_system_digital", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateSystemDigitalLogic) CreateSystemDigital(req *types.CreateSystemDigitalReq) (resp *types.CreateSystemDigitalRes, err error) {
	rpcRes, err := opencli.CreateDigital(l.ctx, nil, &opentype.CreateDigitalReq{
		Name:         req.Name,
		Description:  req.Description,
		Avatar:       req.Avatar,
		Runtime:      req.Runtime,
		Visibility:   req.Visibility,
		Source:       "system", // 管理后台创建的系统数字伙伴（原 open_models.DigitalSourceSystem）
		OwnerId:      req.AdminID,
		SystemPrompt: req.SystemPrompt,
		LlmModelId:   req.LLMModelID,
		Tools:        req.Tools,
		McpServerIds: req.McpServerIDs,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建系统数字伙伴失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateSystemDigitalRes{
		DigitalID:     rpcRes.DigitalId,
		DigitalKey:    rpcRes.DigitalKey,
		DigitalSecret: rpcRes.DigitalSecret,
	}, nil
}
