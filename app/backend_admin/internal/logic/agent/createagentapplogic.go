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
	"beaver/common/identity"
	"context"

	ai "github.com/wsrh8888/beaver-server-backend/remote/ai"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

type CreateAgentAppLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateAgentAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAgentAppLogic {
	return &CreateAgentAppLogic{logger: beaverlog.New("create_agent_app", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateAgentAppLogic) CreateAgentApp(req *types.CreateAgentAppReq) (resp *types.CreateAgentAppRes, err error) {
	if err := validateKnowledgeBindings(l.ctx, l.svcCtx, req.KnowledgeIDs); err != nil {
		l.logger.Error(model.LogMsg{Text: "创建AI应用：知识库绑定校验失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	rpcRes, err := ai.CreateAgentApp(l.ctx, nil, &aitype.CreateAgentAppReq{
		Name:             req.Name,
		Scene:            req.Scene,
		SystemPrompt:     req.SystemPrompt,
		LlmModelId:       req.LLMModelID,
		ModelParams:      req.ModelParams,
		Tools:            req.Tools,
		McpServerIds:     req.McpServerIDs,
		KnowledgeIds:     req.KnowledgeIDs,
		OpeningMessage:   req.OpeningMessage,
		OpeningQuestions: req.OpeningQuestions,
		Variables:        req.Variables,
		Status:           int32(req.Status),
		Sort:             int32(req.Sort),
		CreatedBy:        identity.UserID(l.ctx),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "创建AI应用失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateAgentAppRes{AppID: rpcRes.AppId}, nil
}
