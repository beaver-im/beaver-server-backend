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

type CreateAgentMcpServerLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateAgentMcpServerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAgentMcpServerLogic {
	return &CreateAgentMcpServerLogic{logger: beaverlog.New("create_agent_mcp_server", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateAgentMcpServerLogic) CreateAgentMcpServer(req *types.CreateAgentMcpServerReq) (resp *types.CreateAgentMcpServerRes, err error) {
	rpcRes, err := ai.CreateAgentMcpServer(l.ctx, nil, &aitype.CreateAgentMcpServerReq{
		Name:       req.Name,
		ServerName: req.ServerName,
		Transport:  req.Transport,
		Config:     req.Config,
		Tools:      req.Tools,
		Status:     int32(req.Status),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建MCP服务失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateAgentMcpServerRes{McpServerID: rpcRes.McpServerId}, nil
}
