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

type UpdateAgentToolLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateAgentToolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAgentToolLogic {
	return &UpdateAgentToolLogic{logger: beaverlog.New("update_agent_tool", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateAgentToolLogic) UpdateAgentTool(req *types.UpdateAgentToolReq) (resp *types.UpdateAgentToolRes, err error) {
	_, err = ai.UpdateAgentTool(l.ctx, nil, &aitype.UpdateAgentToolReq{
		ToolId:      req.ToolID,
		Name:        req.Name,
		Description: req.Description,
		Version:     req.Version,
		SkillMd:     req.SkillMD,
		FileName:    req.FileName,
		ToolType:    req.ToolType,
		Config:      req.Config,
		Status:      int32(req.Status),
		Sort:        int32(req.Sort),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新工具失败", Data: map[string]any{"toolId": req.ToolID, "err": err.Error()}})
		return nil, err
	}
	return &types.UpdateAgentToolRes{}, nil
}
