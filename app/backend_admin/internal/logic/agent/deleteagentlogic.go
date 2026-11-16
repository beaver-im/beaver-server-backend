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

type DeleteAgentLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentLogic {
	return &DeleteAgentLogic{logger: beaverlog.New("delete_agent", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentLogic) DeleteAgent(req *types.DeleteAgentReq) (resp *types.DeleteAgentRes, err error) {
	_, err = ai.DeleteAgent(l.ctx, nil, &aitype.DeleteAgentReq{
		AgentID: req.AgentID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除AI应用失败", Data: map[string]any{"agentId": req.AgentID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentRes{}, nil
}
