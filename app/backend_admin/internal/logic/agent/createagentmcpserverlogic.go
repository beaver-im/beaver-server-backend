/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package agent

import (
	"context"

	agent "github.com/beaver-im/beaver-server-backend/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	agenttype "github.com/beaver-im/beaver-server-backend/types/remote/agent"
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
	rpcRes, err := agent.CreateAgentMcpServer(l.ctx, nil, &agenttype.CreateAgentMcpServerReq{
		Name:   req.Name,
		Status: int32(req.Status),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建MCP服务失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateAgentMcpServerRes{McpServerID: rpcRes.McpServerId}, nil
}
