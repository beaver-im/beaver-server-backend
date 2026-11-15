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

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

type DeleteAgentAppLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteAgentAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteAgentAppLogic {
	return &DeleteAgentAppLogic{logger: beaverlog.New("delete_agent_app", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteAgentAppLogic) DeleteAgentApp(req *types.DeleteAgentAppReq) (resp *types.DeleteAgentAppRes, err error) {
	_, err = ai.DeleteAgentApp(l.ctx, nil, &aitype.DeleteAgentAppReq{
		AppId: req.AppID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除AI应用失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, err
	}
	return &types.DeleteAgentAppRes{}, nil
}
