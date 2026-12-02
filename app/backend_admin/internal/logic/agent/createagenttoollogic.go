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

type CreateAgentToolLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateAgentToolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAgentToolLogic {
	return &CreateAgentToolLogic{logger: beaverlog.New("create_agent_tool", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateAgentToolLogic) CreateAgentTool(req *types.CreateAgentToolReq) (resp *types.CreateAgentToolRes, err error) {
	rpcRes, err := agent.CreateAgentTool(l.ctx, nil, &agenttype.CreateAgentToolReq{
		Name:        req.Name,
		Description: req.Description,
		Version:     req.Version,
		Status:      int32(req.Status),
		Sort:        int32(req.Sort),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建工具失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateAgentToolRes{ToolID: rpcRes.ToolId}, nil
}
