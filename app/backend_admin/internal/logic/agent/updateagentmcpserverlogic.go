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

type UpdateAgentMcpServerLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateAgentMcpServerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAgentMcpServerLogic {
	return &UpdateAgentMcpServerLogic{logger: beaverlog.New("update_agent_mcp_server", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateAgentMcpServerLogic) UpdateAgentMcpServer(req *types.UpdateAgentMcpServerReq) (resp *types.UpdateAgentMcpServerRes, err error) {
	_, err = agent.UpdateAgentMcpServer(l.ctx, nil, &agenttype.UpdateAgentMcpServerReq{
		McpServerId: req.McpServerID,
		Name:        req.Name,
		Status:      int32(req.Status),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新MCP服务失败", Data: map[string]any{"mcpServerId": req.McpServerID, "err": err.Error()}})
		return nil, err
	}
	return &types.UpdateAgentMcpServerRes{}, nil
}
