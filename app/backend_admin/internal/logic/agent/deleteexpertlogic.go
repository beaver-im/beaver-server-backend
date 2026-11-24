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

type DeleteExpertLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteExpertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteExpertLogic {
	return &DeleteExpertLogic{logger: beaverlog.New("delete_expert", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteExpertLogic) DeleteExpert(req *types.DeleteExpertReq) (resp *types.DeleteExpertRes, err error) {
	_, err = ai.DeleteExpert(l.ctx, expertHeader(req.AdminID), &aitype.DeleteExpertReq{AgentID: req.AgentID})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除专家失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.DeleteExpertRes{}, nil
}
