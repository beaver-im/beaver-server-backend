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
	"strings"

	ai "github.com/wsrh8888/beaver-server-backend/remote/ai"

	beaverlog "github.com/wsrh8888/beaver-server-backend/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-backend/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

type CreateAgentLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAgentLogic {
	return &CreateAgentLogic{logger: beaverlog.New("create_agent", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateAgentLogic) CreateAgent(req *types.CreateAgentReq) (resp *types.CreateAgentRes, err error) {
	if err := validateKnowledgeBindings(l.ctx, l.svcCtx, req.KnowledgeIDs); err != nil {
		l.logger.Error(model.LogMsg{Text: "创建AI应用：知识库绑定校验失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	rpcRes, err := ai.CreateAgent(l.ctx, nil, &aitype.CreateAgentReq{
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
		CreatedBy:        req.AdminID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建 Agent 失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	// 场景入口：创建大脑后只写 scene↔agent_id 绑定，不往 Agent 上复制 scene。
	if strings.TrimSpace(req.Scene) != "" {
		if _, bindErr := ai.SaveAiAssistant(l.ctx, nil, &aitype.SaveAiAssistantReq{
			Scene: req.Scene, AgentID: rpcRes.AgentID, Status: int32(req.Status),
		}); bindErr != nil {
			l.logger.Error(model.LogMsg{Text: "绑定场景到 Agent 失败", Data: map[string]any{"err": bindErr.Error()}})
			return nil, bindErr
		}
	}
	return &types.CreateAgentRes{AgentID: rpcRes.AgentID}, nil
}
