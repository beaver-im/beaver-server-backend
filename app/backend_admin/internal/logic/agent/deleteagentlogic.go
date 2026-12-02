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

type DeleteAgentLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentLogic {
	return &DeleteAgentLogic{logger: beaverlog.New("delete_agent", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentLogic) DeleteAgent(req *types.DeleteAgentReq) (resp *types.DeleteAgentRes, err error) {
	_, err = agent.DeleteAgent(l.ctx, nil, &agenttype.DeleteAgentReq{
		AgentID: req.AgentID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除AI应用失败", Data: map[string]any{"agentId": req.AgentID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentRes{}, nil
}
