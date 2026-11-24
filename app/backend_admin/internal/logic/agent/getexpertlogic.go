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

	beaverlog "github.com/wsrh8888/beaver-server-backend/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-backend/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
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
	rpcRes, err := ai.GetExpert(l.ctx, expertHeader(req.AdminID), &aitype.GetExpertReq{AgentID: req.AgentID})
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
