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

// expertHeader 把管理员身份透传为 AI 侧 console.*_expert 需要的 Beaver-User-Id。
func expertHeader(adminID string) http.Header {
	h := http.Header{}
	if adminID != "" {
		h.Set("Beaver-User-Id", adminID)
	}
	return h
}

type GetExpertListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetExpertListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetExpertListLogic {
	return &GetExpertListLogic{logger: beaverlog.New("get_expert_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetExpertListLogic) GetExpertList(req *types.GetExpertListReq) (resp *types.GetExpertListRes, err error) {
	rpcRes, err := agent.ListExperts(l.ctx, expertHeader(req.AdminID), &agenttype.ListExpertsReq{
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
		Source:   req.Source,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取专家列表失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	list := make([]types.AgentInfo, 0, len(rpcRes.Agents))
	for _, a := range rpcRes.Agents {
		list = append(list, toAgentInfo(a))
	}
	return &types.GetExpertListRes{Total: rpcRes.Total, List: list}, nil
}
