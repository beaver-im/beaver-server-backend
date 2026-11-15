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

	"github.com/wsrh8888/beaver-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-backend/app/backend_admin/internal/types"
	platform_rpc "github.com/wsrh8888/beaver-ai/app/ai_rpc/types/ai_rpc"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type DeleteAgentMcpServerLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentMcpServerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentMcpServerLogic {
	return &DeleteAgentMcpServerLogic{logger: beaverlog.New("delete_agent_mcp_server", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentMcpServerLogic) DeleteAgentMcpServer(req *types.DeleteAgentMcpServerReq) (resp *types.DeleteAgentMcpServerRes, err error) {
	_, err = l.svcCtx.AiRpc.DeleteAgentMcpServer(l.ctx, &platform_rpc.DeleteAgentMcpServerReq{
		McpServerId: req.McpServerID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除MCP服务失败", Data: map[string]any{"mcpServerId": req.McpServerID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentMcpServerRes{}, nil
}
