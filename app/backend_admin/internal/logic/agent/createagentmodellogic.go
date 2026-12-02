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

package agent

import (
	"context"
	"errors"

	agent "github.com/beaver-im/beaver-server-backend/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	agenttype "github.com/beaver-im/beaver-server-backend/types/remote/agent"
)

type CreateAgentModelLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateAgentModelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAgentModelLogic {
	return &CreateAgentModelLogic{logger: beaverlog.New("create_agent_model", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateAgentModelLogic) CreateAgentModel(req *types.CreateAgentModelReq) (resp *types.CreateAgentModelRes, err error) {
	if req.Source != "official" && req.Source != "custom" {
		return nil, errors.New("来源只能是官方或个人")
	}
	if req.Source == "custom" && req.UserID == "" {
		return nil, errors.New("个人模型需要用户 ID")
	}
	if req.CredentialID == "" {
		return nil, errors.New("请先选择接入通道")
	}
	rpcRes, err := agent.CreateAgentModel(l.ctx, nil, &agenttype.CreateAgentModelReq{
		Name:             req.Name,
		Source:           req.Source,
		UserId:           req.UserID,
		CredentialId:     req.CredentialID,
		ModelName:        req.ModelName,
		ContextWindow:    req.ContextWindow,
		MaxOutputTokens:  int32(req.MaxOutputTokens),
		InputModalities:  "[]",
		OutputModalities: "[]",
		ThinkingLevels:   "[]",
		SupportsTools:    req.SupportsTools,
		SupportsVision:   req.SupportsVision,
		Sort:             int32(req.Sort),
		Status:           int32(req.Status),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建模型失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	if rpcRes.ModelId == "" {
		return nil, errors.New("创建模型失败")
	}
	return &types.CreateAgentModelRes{ModelID: rpcRes.ModelId}, nil
}
