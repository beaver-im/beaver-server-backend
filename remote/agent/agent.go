/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// AI 服务（beaver-ai）S2S 出站调用。
//
// 每个能力一个包级函数：Post 换票 + 带票 POST /beaver-ai/api/agent/{aiconfig|aiknowledge}/v1/<action>，
// 信封 result 解成 types/remote/agent 里手写的 DTO。业务侧直接调本包函数，不经 svc 持有客户端。
package agent

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-backend/commonconfig"
	agenttype "github.com/beaver-im/beaver-server-backend/types/remote/agent"
)

func GetAgent(ctx context.Context, header http.Header, in *agenttype.GetAgentReq) (*agenttype.GetAgentRes, error) {
	return Post[agenttype.GetAgentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/get_agent", header, in)
}

func ListAgents(ctx context.Context, header http.Header, in *agenttype.ListAgentsReq) (*agenttype.ListAgentsRes, error) {
	return Post[agenttype.ListAgentsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/list_agents", header, in)
}

func CreateAgent(ctx context.Context, header http.Header, in *agenttype.CreateAgentReq) (*agenttype.CreateAgentRes, error) {
	return Post[agenttype.CreateAgentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/create_agent", header, in)
}

func UpdateAgent(ctx context.Context, header http.Header, in *agenttype.UpdateAgentReq) (*agenttype.UpdateAgentRes, error) {
	return Post[agenttype.UpdateAgentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/update_agent", header, in)
}

func DeleteAgent(ctx context.Context, header http.Header, in *agenttype.DeleteAgentReq) (*agenttype.DeleteAgentRes, error) {
	return Post[agenttype.DeleteAgentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/delete_agent", header, in)
}

func GetAgentModel(ctx context.Context, header http.Header, in *agenttype.GetAgentModelReq) (*agenttype.GetAgentModelRes, error) {
	return Post[agenttype.GetAgentModelRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/get_agent_model", header, in)
}

func ListAgentModels(ctx context.Context, header http.Header, in *agenttype.ListAgentModelsReq) (*agenttype.ListAgentModelsRes, error) {
	return Post[agenttype.ListAgentModelsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/list_agent_models", header, in)
}

func CreateAgentModel(ctx context.Context, header http.Header, in *agenttype.CreateAgentModelReq) (*agenttype.CreateAgentModelRes, error) {
	return Post[agenttype.CreateAgentModelRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/create_agent_model", header, in)
}

func UpdateAgentModel(ctx context.Context, header http.Header, in *agenttype.UpdateAgentModelReq) (*agenttype.UpdateAgentModelRes, error) {
	return Post[agenttype.UpdateAgentModelRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/update_agent_model", header, in)
}

func DeleteAgentModel(ctx context.Context, header http.Header, in *agenttype.DeleteAgentModelReq) (*agenttype.DeleteAgentModelRes, error) {
	return Post[agenttype.DeleteAgentModelRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/delete_agent_model", header, in)
}

func ListAgentCredentials(ctx context.Context, header http.Header, in *agenttype.ListAgentCredentialsReq) (*agenttype.ListAgentCredentialsRes, error) {
	return Post[agenttype.ListAgentCredentialsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/list_agent_credentials", header, in)
}

func CreateAgentCredential(ctx context.Context, header http.Header, in *agenttype.CreateAgentCredentialReq) (*agenttype.CreateAgentCredentialRes, error) {
	return Post[agenttype.CreateAgentCredentialRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/create_agent_credential", header, in)
}

func UpdateAgentCredential(ctx context.Context, header http.Header, in *agenttype.UpdateAgentCredentialReq) (*agenttype.UpdateAgentCredentialRes, error) {
	return Post[agenttype.UpdateAgentCredentialRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/update_agent_credential", header, in)
}

func DeleteAgentCredential(ctx context.Context, header http.Header, in *agenttype.DeleteAgentCredentialReq) (*agenttype.DeleteAgentCredentialRes, error) {
	return Post[agenttype.DeleteAgentCredentialRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/delete_agent_credential", header, in)
}

func GetAgentTool(ctx context.Context, header http.Header, in *agenttype.GetAgentToolReq) (*agenttype.GetAgentToolRes, error) {
	return Post[agenttype.GetAgentToolRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/get_agent_tool", header, in)
}

func ListAgentTools(ctx context.Context, header http.Header, in *agenttype.ListAgentToolsReq) (*agenttype.ListAgentToolsRes, error) {
	return Post[agenttype.ListAgentToolsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/list_agent_tools", header, in)
}

func CreateAgentTool(ctx context.Context, header http.Header, in *agenttype.CreateAgentToolReq) (*agenttype.CreateAgentToolRes, error) {
	return Post[agenttype.CreateAgentToolRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/create_agent_tool", header, in)
}

func UpdateAgentTool(ctx context.Context, header http.Header, in *agenttype.UpdateAgentToolReq) (*agenttype.UpdateAgentToolRes, error) {
	return Post[agenttype.UpdateAgentToolRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/update_agent_tool", header, in)
}

func DeleteAgentTool(ctx context.Context, header http.Header, in *agenttype.DeleteAgentToolReq) (*agenttype.DeleteAgentToolRes, error) {
	return Post[agenttype.DeleteAgentToolRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/delete_agent_tool", header, in)
}

func GetAgentMcpServer(ctx context.Context, header http.Header, in *agenttype.GetAgentMcpServerReq) (*agenttype.GetAgentMcpServerRes, error) {
	return Post[agenttype.GetAgentMcpServerRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/get_agent_mcp_server", header, in)
}

func ListAgentMcpServers(ctx context.Context, header http.Header, in *agenttype.ListAgentMcpServersReq) (*agenttype.ListAgentMcpServersRes, error) {
	return Post[agenttype.ListAgentMcpServersRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/list_agent_mcp_servers", header, in)
}

func CreateAgentMcpServer(ctx context.Context, header http.Header, in *agenttype.CreateAgentMcpServerReq) (*agenttype.CreateAgentMcpServerRes, error) {
	return Post[agenttype.CreateAgentMcpServerRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/create_agent_mcp_server", header, in)
}

func UpdateAgentMcpServer(ctx context.Context, header http.Header, in *agenttype.UpdateAgentMcpServerReq) (*agenttype.UpdateAgentMcpServerRes, error) {
	return Post[agenttype.UpdateAgentMcpServerRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/update_agent_mcp_server", header, in)
}

func DeleteAgentMcpServer(ctx context.Context, header http.Header, in *agenttype.DeleteAgentMcpServerReq) (*agenttype.DeleteAgentMcpServerRes, error) {
	return Post[agenttype.DeleteAgentMcpServerRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/delete_agent_mcp_server", header, in)
}

func GetAiAssistant(ctx context.Context, header http.Header, in *agenttype.GetAiAssistantReq) (*agenttype.GetAiAssistantRes, error) {
	return Post[agenttype.GetAiAssistantRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/get_ai_assistant", header, in)
}

func SaveAiAssistant(ctx context.Context, header http.Header, in *agenttype.SaveAiAssistantReq) (*agenttype.SaveAiAssistantRes, error) {
	return Post[agenttype.SaveAiAssistantRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/save_ai_assistant", header, in)
}

func GetLatestWorkspace(ctx context.Context, header http.Header, in *agenttype.GetLatestWorkspaceReq) (*agenttype.GetLatestWorkspaceRes, error) {
	return Post[agenttype.GetLatestWorkspaceRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/get_latest_workspace", header, in)
}

func SaveWorkspacePath(ctx context.Context, header http.Header, in *agenttype.SaveWorkspacePathReq) (*agenttype.SaveWorkspacePathRes, error) {
	return Post[agenttype.SaveWorkspacePathRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/save_workspace_path", header, in)
}

func UpsertWorkspace(ctx context.Context, header http.Header, in *agenttype.UpsertWorkspaceReq) (*agenttype.UpsertWorkspaceRes, error) {
	return Post[agenttype.UpsertWorkspaceRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/upsert_workspace", header, in)
}

func ListWorkspacesByUser(ctx context.Context, header http.Header, in *agenttype.ListWorkspacesByUserReq) (*agenttype.ListWorkspacesByUserRes, error) {
	return Post[agenttype.ListWorkspacesByUserRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiconfig/v1/list_workspaces_by_user", header, in)
}

func CreateCollection(ctx context.Context, header http.Header, in *agenttype.CreateCollectionReq) (*agenttype.CreateCollectionRes, error) {
	return Post[agenttype.CreateCollectionRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/create_collection", header, in)
}

func UpdateCollection(ctx context.Context, header http.Header, in *agenttype.UpdateCollectionReq) (*agenttype.UpdateCollectionRes, error) {
	return Post[agenttype.UpdateCollectionRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/update_collection", header, in)
}

func DeleteCollection(ctx context.Context, header http.Header, in *agenttype.DeleteCollectionReq) (*agenttype.DeleteCollectionRes, error) {
	return Post[agenttype.DeleteCollectionRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/delete_collection", header, in)
}

func GetCollection(ctx context.Context, header http.Header, in *agenttype.GetCollectionReq) (*agenttype.GetCollectionRes, error) {
	return Post[agenttype.GetCollectionRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/get_collection", header, in)
}

func ListCollections(ctx context.Context, header http.Header, in *agenttype.ListCollectionsReq) (*agenttype.ListCollectionsRes, error) {
	return Post[agenttype.ListCollectionsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/list_collections", header, in)
}

func CreateDocument(ctx context.Context, header http.Header, in *agenttype.CreateDocumentReq) (*agenttype.CreateDocumentRes, error) {
	return Post[agenttype.CreateDocumentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/create_document", header, in)
}

func UpdateDocument(ctx context.Context, header http.Header, in *agenttype.UpdateDocumentReq) (*agenttype.UpdateDocumentRes, error) {
	return Post[agenttype.UpdateDocumentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/update_document", header, in)
}

func DeleteDocument(ctx context.Context, header http.Header, in *agenttype.DeleteDocumentReq) (*agenttype.DeleteDocumentRes, error) {
	return Post[agenttype.DeleteDocumentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/delete_document", header, in)
}

func GetDocument(ctx context.Context, header http.Header, in *agenttype.GetDocumentReq) (*agenttype.GetDocumentRes, error) {
	return Post[agenttype.GetDocumentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/get_document", header, in)
}

func ListDocuments(ctx context.Context, header http.Header, in *agenttype.ListDocumentsReq) (*agenttype.ListDocumentsRes, error) {
	return Post[agenttype.ListDocumentsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/list_documents", header, in)
}

func ReindexDocument(ctx context.Context, header http.Header, in *agenttype.ReindexDocumentReq) (*agenttype.ReindexDocumentRes, error) {
	return Post[agenttype.ReindexDocumentRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/reindex_document", header, in)
}

func SearchKnowledge(ctx context.Context, header http.Header, in *agenttype.SearchKnowledgeReq) (*agenttype.SearchKnowledgeRes, error) {
	return Post[agenttype.SearchKnowledgeRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/search_knowledge", header, in)
}

func RetrieveCollection(ctx context.Context, header http.Header, in *agenttype.RetrieveCollectionReq) (*agenttype.RetrieveCollectionRes, error) {
	return Post[agenttype.RetrieveCollectionRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/aiknowledge/v1/retrieve_collection", header, in)
}
