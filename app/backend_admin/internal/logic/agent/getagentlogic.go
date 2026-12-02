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

type GetAgentLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentLogic {
	return &GetAgentLogic{logger: beaverlog.New("get_agent", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAgentLogic) GetAgent(req *types.GetAgentReq) (resp *types.GetAgentRes, err error) {
	rpcRes, err := agent.GetAgent(l.ctx, nil, &agenttype.GetAgentReq{
		AgentID: req.AgentID,
		Scene:   req.Scene,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取AI应用失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	out := types.GetAgentRes{}
	if rpcRes.Agent != nil {
		out.Agent = toAgentInfo(rpcRes.Agent)
	}
	return &out, nil
}
