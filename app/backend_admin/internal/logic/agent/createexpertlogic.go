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

type CreateExpertLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateExpertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateExpertLogic {
	return &CreateExpertLogic{logger: beaverlog.New("create_expert", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateExpertLogic) CreateExpert(req *types.CreateExpertReq) (resp *types.CreateExpertRes, err error) {
	rpcRes, err := ai.CreateExpert(l.ctx, expertHeader(req.AdminID), &aitype.CreateExpertReq{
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
		l.logger.Error(model.LogMsg{Text: "创建专家失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.CreateExpertRes{AgentID: rpcRes.AgentID}, nil
}
