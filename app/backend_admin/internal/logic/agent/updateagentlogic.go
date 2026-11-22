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
	_, err = ai.UpdateAgent(l.ctx, nil, &aitype.UpdateAgentReq{
		AgentID:          req.AgentID,
		Name:             req.Name,
		Description:      req.Description,
		Source:           req.Source,
		Runtime:          req.Runtime,
		SystemPrompt:     req.SystemPrompt,
		LlmModelId:       req.LLMModelID,
		ModelParams:      req.ModelParams,
		Tools:            req.Tools,
		McpServerIds:     req.McpServerIDs,
		KnowledgeIds:     req.KnowledgeIDs,
		OpeningMessage:   req.OpeningMessage,
		OpeningQuestions: req.OpeningQuestions,
		CategoryId:       req.CategoryId,
		Profession:       req.Profession,
		Avatar:           req.Avatar,
		Tags:             req.Tags,
		NameI18n:         req.NameI18n,
		DescriptionI18n:  req.DescriptionI18n,
		ExpertType:       req.ExpertType,
		Variables:        req.Variables,
		WorkflowConfig:   req.WorkflowConfig,
		Status:           int32(req.Status),
		Sort:             int32(req.Sort),
		Version:          req.Version,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新AI应用失败", Data: map[string]any{"agentId": req.AgentID, "err": err.Error()}})
		return nil, err
	}
	return &types.UpdateAgentRes{}, nil
}
