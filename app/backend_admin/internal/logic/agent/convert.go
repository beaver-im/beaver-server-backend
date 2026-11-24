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
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

// toAITypeConfigDetail 产品 API configDetail → AI 侧 config_detail。
// 两者同构（type + prompt/workflow 原始 JSON），字段直接拷贝，不做任何字段级映射。
func toAITypeConfigDetail(d *types.AgentConfigDetail) *aitype.AgentConfigDetail {
	if d == nil {
		return nil
	}
	return &aitype.AgentConfigDetail{
		Type:     d.Type,
		Prompt:   d.Prompt,
		Workflow: d.Workflow,
	}
}

// toAgentInfo aitype.AgentItem → 后台 types.AgentInfo（config/configDetail 同构透传）。
func toAgentInfo(a *aitype.AgentItem) types.AgentInfo {
	info := types.AgentInfo{
		AgentID:      a.AgentID,
		Name:         a.Name,
		Description:  a.Description,
		OwnerUserID:  a.OwnerUserId,
		Source:       a.Source,
		Avatar:       a.Avatar,
		Config:       a.Config,
		KnowledgeIDs: a.KnowledgeIds,
		Status:       int(a.Status),
		Sort:         int(a.Sort),
	}
	if a.ConfigDetail != nil {
		info.ConfigDetail = &types.AgentConfigDetail{
			Type:     a.ConfigDetail.Type,
			Prompt:   a.ConfigDetail.Prompt,
			Workflow: a.ConfigDetail.Workflow,
		}
	}
	return info
}

// toAgentToolInfo aitype.AgentToolItem → 后台 types.AgentToolInfo
func toAgentToolInfo(t *aitype.AgentToolItem) types.AgentToolInfo {
	return types.AgentToolInfo{
		ToolID:      t.ToolId,
		Name:        t.Name,
		Description: t.Description,
		Status:      int(t.Status),
		Sort:        int(t.Sort),
	}
}

// toAgentMcpServerInfo aitype.AgentMcpServerItem → 后台 types.AgentMcpServerInfo
func toAgentMcpServerInfo(s *aitype.AgentMcpServerItem) types.AgentMcpServerInfo {
	return types.AgentMcpServerInfo{
		McpServerID: s.McpServerId,
		Name:        s.Name,
		Status:      int(s.Status),
	}
}
