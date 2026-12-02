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

type DeleteAgentToolLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentToolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentToolLogic {
	return &DeleteAgentToolLogic{logger: beaverlog.New("delete_agent_tool", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentToolLogic) DeleteAgentTool(req *types.DeleteAgentToolReq) (resp *types.DeleteAgentToolRes, err error) {
	_, err = agent.DeleteAgentTool(l.ctx, nil, &agenttype.DeleteAgentToolReq{
		ToolId: req.ToolID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除工具失败", Data: map[string]any{"toolId": req.ToolID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentToolRes{}, nil
}
