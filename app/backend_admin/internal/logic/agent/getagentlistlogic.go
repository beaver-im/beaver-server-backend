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
	"strings"

	agent "github.com/beaver-im/beaver-server-backend/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	agenttype "github.com/beaver-im/beaver-server-backend/types/remote/agent"
)

type GetAgentListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAgentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAgentListLogic {
	return &GetAgentListLogic{logger: beaverlog.New("get_agent_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetAgentListLogic) GetAgentList(req *types.GetAgentListReq) (resp *types.GetAgentListRes, err error) {
	// scene 入口：先经 ai_assistant 解析出 agent_id，再单查 Agent。
	// 这样 scene 归属只存在绑定表，Agent 表不再复制 scene 字段。
	if strings.TrimSpace(req.Scene) != "" {
		assistantRes, err := agent.GetAiAssistant(l.ctx, nil, &agenttype.GetAiAssistantReq{Scene: req.Scene})
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "按场景获取 Agent 绑定失败", Data: map[string]any{"err": err.Error()}})
			return nil, err
		}
		if assistantRes.Assistant == nil || strings.TrimSpace(assistantRes.Assistant.AgentID) == "" {
			return &types.GetAgentListRes{}, nil
		}
		agentRes, err := agent.GetAgent(l.ctx, nil, &agenttype.GetAgentReq{AgentID: assistantRes.Assistant.AgentID})
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "按场景获取 Agent 失败", Data: map[string]any{"err": err.Error()}})
			return nil, err
		}
		res := &types.GetAgentListRes{}
		if agentRes.Agent != nil {
			res.Total = 1
			res.List = []types.AgentInfo{toAgentInfo(agentRes.Agent)}
		}
		return res, nil
	}

	rpcRes, err := agent.ListAgents(l.ctx, nil, &agenttype.ListAgentsReq{
		Source:   req.Source,
		Config:   req.Config,
		Status:   int32(req.Status),
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取 Agent 列表失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}

	list := make([]types.AgentInfo, 0, len(rpcRes.Agents))
	for _, a := range rpcRes.Agents {
		list = append(list, toAgentInfo(a))
	}
	return &types.GetAgentListRes{Total: rpcRes.Total, List: list}, nil
}
