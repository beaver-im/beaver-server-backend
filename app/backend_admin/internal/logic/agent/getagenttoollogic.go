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

type GetAgentToolLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentToolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentToolLogic {
	return &GetAgentToolLogic{logger: beaverlog.New("get_agent_tool", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAgentToolLogic) GetAgentTool(req *types.GetAgentToolReq) (resp *types.GetAgentToolRes, err error) {
	rpcRes, err := ai.GetAgentTool(l.ctx, nil, &aitype.GetAgentToolReq{
		ToolId: req.ToolID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取工具失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	out := types.GetAgentToolRes{}
	if rpcRes.Tool != nil {
		out.Tool = toAgentToolInfo(rpcRes.Tool)
	}
	return &out, nil
}
