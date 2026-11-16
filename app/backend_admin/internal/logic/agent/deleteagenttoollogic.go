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

type DeleteAgentToolLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentToolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentToolLogic {
	return &DeleteAgentToolLogic{logger: beaverlog.New("delete_agent_tool", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentToolLogic) DeleteAgentTool(req *types.DeleteAgentToolReq) (resp *types.DeleteAgentToolRes, err error) {
	_, err = ai.DeleteAgentTool(l.ctx, nil, &aitype.DeleteAgentToolReq{
		ToolId: req.ToolID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除工具失败", Data: map[string]any{"toolId": req.ToolID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentToolRes{}, nil
}
