/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package agent

import (
	"context"

	ai "github.com/wsrh8888/beaver-server-backend/remote/ai"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

type SaveAiAssistantLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveAiAssistantLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveAiAssistantLogic {
	return &SaveAiAssistantLogic{logger: beaverlog.New("save_ai_assistant", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *SaveAiAssistantLogic) SaveAiAssistant(req *types.SaveAiAssistantReq) (resp *types.SaveAiAssistantRes, err error) {
	_, err = ai.SaveAiAssistant(l.ctx, nil, &aitype.SaveAiAssistantReq{
		Scene:          req.Scene,
		Name:           req.Name,
		SystemPrompt:   req.SystemPrompt,
		LlmModelId:     req.LLMModelID,
		ModelParams:    req.ModelParams,
		Tools:          req.Tools,
		McpServerIds:   req.McpServerIDs,
		OpeningMessage: req.OpeningMessage,
		Status:         int32(req.Status),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "保存场景智能体失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.SaveAiAssistantRes{}, nil
}
