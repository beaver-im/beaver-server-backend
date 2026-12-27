/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://beaver-im.github.io/beaver-docs/community/license.html
 */

package agent

import (
	"context"

	agent "github.com/beaver-im/beaver-server-admin/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	agenttype "github.com/beaver-im/beaver-server-admin/types/remote/agent"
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
	rpcRes, err := agent.GetAgentMcpServer(l.ctx, nil, &agenttype.GetAgentMcpServerReq{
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
