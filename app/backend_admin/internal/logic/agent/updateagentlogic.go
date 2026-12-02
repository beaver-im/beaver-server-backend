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

type UpdateAgentLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAgentLogic {
	return &UpdateAgentLogic{logger: beaverlog.New("update_agent", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateAgentLogic) UpdateAgent(req *types.UpdateAgentReq) (resp *types.UpdateAgentRes, err error) {
	if err := validateKnowledgeBindings(l.ctx, l.svcCtx, req.KnowledgeIDs); err != nil {
		l.logger.Error(model.LogMsg{Text: "更新AI应用：知识库绑定校验失败", Data: map[string]any{"agentId": req.AgentID, "err": err.Error()}})
		return nil, err
	}
	_, err = agent.UpdateAgent(l.ctx, nil, &agenttype.UpdateAgentReq{
		AgentID:      req.AgentID,
		Name:         req.Name,
		Description:  req.Description,
		Source:       req.Source,
		KnowledgeIds: req.KnowledgeIDs,
		Avatar:       req.Avatar,
		Config:       req.Config,
		ConfigDetail: toAITypeConfigDetail(req.ConfigDetail),
		Status:       int32(req.Status),
		Sort:         int32(req.Sort),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新AI应用失败", Data: map[string]any{"agentId": req.AgentID, "err": err.Error()}})
		return nil, err
	}
	return &types.UpdateAgentRes{}, nil
}
