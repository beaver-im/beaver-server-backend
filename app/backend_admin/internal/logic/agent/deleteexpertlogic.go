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

type DeleteExpertLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteExpertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteExpertLogic {
	return &DeleteExpertLogic{logger: beaverlog.New("delete_expert", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteExpertLogic) DeleteExpert(req *types.DeleteExpertReq) (resp *types.DeleteExpertRes, err error) {
	_, err = agent.DeleteExpert(l.ctx, expertHeader(req.AdminID), &agenttype.DeleteExpertReq{AgentID: req.AgentID})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除专家失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.DeleteExpertRes{}, nil
}
