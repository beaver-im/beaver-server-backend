/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package agent

import (
	"context"

	ai "github.com/wsrh8888/beaver-server-backend/remote/ai"

	beaverlog "github.com/wsrh8888/beaver-server-backend/pkg/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-backend/pkg/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

type CreateAgentToolLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateAgentToolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAgentToolLogic {
	return &CreateAgentToolLogic{logger: beaverlog.New("create_agent_tool", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateAgentToolLogic) CreateAgentTool(req *types.CreateAgentToolReq) (resp *types.CreateAgentToolRes, err error) {
	rpcRes, err := ai.CreateAgentTool(l.ctx, nil, &aitype.CreateAgentToolReq{
		Name:        req.Name,
		Description: req.Description,
		Version:     req.Version,
		SkillMd:     req.SkillMD,
		FileName:    req.FileName,
		ToolType:    req.ToolType,
		Config:      req.Config,
		Status:      int32(req.Status),
		Sort:        int32(req.Sort),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建工具失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateAgentToolRes{ToolID: rpcRes.ToolId}, nil
}
