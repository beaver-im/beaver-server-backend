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

type GetExpertLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetExpertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetExpertLogic {
	return &GetExpertLogic{logger: beaverlog.New("get_expert", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetExpertLogic) GetExpert(req *types.GetExpertReq) (resp *types.GetExpertRes, err error) {
	rpcRes, err := agent.GetExpert(l.ctx, expertHeader(req.AdminID), &agenttype.GetExpertReq{AgentID: req.AgentID})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取专家详情失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	out := types.GetExpertRes{}
	if rpcRes.Agent != nil {
		out.Expert = toAgentInfo(rpcRes.Agent)
	}
	return &out, nil
}
