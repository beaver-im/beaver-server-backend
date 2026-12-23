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

type GetAgentMcpServerListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentMcpServerListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentMcpServerListLogic {
	return &GetAgentMcpServerListLogic{logger: beaverlog.New("get_agent_mcp_server_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAgentMcpServerListLogic) GetAgentMcpServerList(req *types.GetAgentMcpServerListReq) (resp *types.GetAgentMcpServerListRes, err error) {
	rpcRes, err := agent.ListAgentMcpServers(l.ctx, nil, &agenttype.ListAgentMcpServersReq{
		Status: int32(req.Status),
		Source: req.Source,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取MCP服务列表失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	list := make([]types.AgentMcpServerInfo, 0, len(rpcRes.Servers))
	for _, s := range rpcRes.Servers {
		list = append(list, toAgentMcpServerInfo(s))
	}
	return &types.GetAgentMcpServerListRes{List: list}, nil
}
