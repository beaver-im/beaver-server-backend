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

type DeleteAgentMcpServerLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentMcpServerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentMcpServerLogic {
	return &DeleteAgentMcpServerLogic{logger: beaverlog.New("delete_agent_mcp_server", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentMcpServerLogic) DeleteAgentMcpServer(req *types.DeleteAgentMcpServerReq) (resp *types.DeleteAgentMcpServerRes, err error) {
	_, err = ai.DeleteAgentMcpServer(l.ctx, nil, &aitype.DeleteAgentMcpServerReq{
		McpServerId: req.McpServerID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除MCP服务失败", Data: map[string]any{"mcpServerId": req.McpServerID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentMcpServerRes{}, nil
}
