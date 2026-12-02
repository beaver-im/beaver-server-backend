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

type GetAgentToolListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentToolListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentToolListLogic {
	return &GetAgentToolListLogic{logger: beaverlog.New("get_agent_tool_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAgentToolListLogic) GetAgentToolList(req *types.GetAgentToolListReq) (resp *types.GetAgentToolListRes, err error) {
	rpcRes, err := agent.ListAgentTools(l.ctx, nil, &agenttype.ListAgentToolsReq{
		Status: int32(req.Status),
		Source: req.Source,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取工具列表失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	list := make([]types.AgentToolInfo, 0, len(rpcRes.Tools))
	for _, t := range rpcRes.Tools {
		list = append(list, toAgentToolInfo(t))
	}
	return &types.GetAgentToolListRes{List: list}, nil
}
