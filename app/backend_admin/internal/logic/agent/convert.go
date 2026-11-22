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

// toAgentInfo aitype.AgentItem → 后台 types.AgentInfo
func toAgentInfo(a *aitype.AgentItem) types.AgentInfo {
	return types.AgentInfo{
		AgentID:          a.AgentID,
		Name:             a.Name,
		Description:      a.Description,
		OwnerUserID:      a.OwnerUserId,
		Source:           a.Source,
		Runtime:          a.Runtime,
		SystemPrompt:     a.SystemPrompt,
		LLMModelID:       a.LlmModelId,
		ModelParams:      a.ModelParams,
		Tools:            a.Tools,
		McpServerIDs:     a.McpServerIds,
		KnowledgeIDs:     a.KnowledgeIds,
		OpeningMessage:   a.OpeningMessage,
		OpeningQuestions: a.OpeningQuestions,
		CategoryId:       a.CategoryId,
		Profession:       a.Profession,
		Avatar:           a.Avatar,
		Tags:             a.Tags,
		NameI18n:         a.NameI18n,
		DescriptionI18n:  a.DescriptionI18n,
		ExpertType:       a.ExpertType,
		Variables:        a.Variables,
		WorkflowConfig:   a.WorkflowConfig,
		Status:           int(a.Status),
		Sort:             int(a.Sort),
		Version:          a.Version,
		CreatedBy:        a.CreatedBy,
	}
}

// toAgentToolInfo aitype.AgentToolItem → 后台 types.AgentToolInfo
func toAgentToolInfo(t *aitype.AgentToolItem) types.AgentToolInfo {
	return types.AgentToolInfo{
		ToolID:      t.ToolId,
		Name:        t.Name,
		Description: t.Description,
		Version:     t.Version,
		SkillMD:     t.SkillMd,
		FileName:    t.FileName,
		ToolType:    t.ToolType,
		Config:      t.Config,
		Status:      int(t.Status),
		Sort:        int(t.Sort),
	}
}

// toAgentMcpServerInfo aitype.AgentMcpServerItem → 后台 types.AgentMcpServerInfo
func toAgentMcpServerInfo(s *aitype.AgentMcpServerItem) types.AgentMcpServerInfo {
	return types.AgentMcpServerInfo{
		McpServerID: s.McpServerId,
		Name:        s.Name,
		ServerName:  s.ServerName,
		Transport:   s.Transport,
		Config:      s.Config,
		Tools:       s.Tools,
		Status:      int(s.Status),
	}
}
