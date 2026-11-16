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

type GetAgentMcpServerLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentMcpServerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentMcpServerLogic {
	return &GetAgentMcpServerLogic{logger: beaverlog.New("get_agent_mcp_server", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAgentMcpServerLogic) GetAgentMcpServer(req *types.GetAgentMcpServerReq) (resp *types.GetAgentMcpServerRes, err error) {
	rpcRes, err := ai.GetAgentMcpServer(l.ctx, nil, &aitype.GetAgentMcpServerReq{
		McpServerId: req.McpServerID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取MCP服务失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	out := types.GetAgentMcpServerRes{}
	if rpcRes.Server != nil {
		out.Server = toAgentMcpServerInfo(rpcRes.Server)
	}
	return &out, nil
}
