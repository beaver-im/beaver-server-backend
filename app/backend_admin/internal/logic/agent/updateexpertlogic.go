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
	"net/http"

	agent "github.com/beaver-im/beaver-server-backend/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	agenttype "github.com/beaver-im/beaver-server-backend/types/remote/agent"
)

type UpdateExpertLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateExpertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateExpertLogic {
	return &UpdateExpertLogic{logger: beaverlog.New("update_expert", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateExpertLogic) UpdateExpert(req *types.UpdateExpertReq) (resp *types.UpdateExpertRes, err error) {
	_, err = agent.UpdateExpert(l.ctx, http.Header{}, &agenttype.UpdateExpertReq{
		AgentID:      req.AgentID,
		Name:         req.Name,
		Description:  req.Description,
		Avatar:       req.Avatar,
		Config:       req.Config,
		ConfigDetail: toAITypeConfigDetail(req.ConfigDetail),
		KnowledgeIds: req.KnowledgeIDs,
		Status:       int32(req.Status),
		Sort:         int32(req.Sort),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新专家失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.UpdateExpertRes{}, nil
}
