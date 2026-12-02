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

type CreateExpertLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateExpertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateExpertLogic {
	return &CreateExpertLogic{logger: beaverlog.New("create_expert", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateExpertLogic) CreateExpert(req *types.CreateExpertReq) (resp *types.CreateExpertRes, err error) {
	rpcRes, err := agent.CreateExpert(l.ctx, expertHeader(req.AdminID), &agenttype.CreateExpertReq{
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
