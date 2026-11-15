/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// Code generated from ai_rpc proto signatures; DO NOT EDIT BY HAND.

package ai

import (
	"bytes"
	"context"
	"errors"
	ai_rpc "github.com/wsrh8888/beaver-ai/app/ai_rpc/types/ai_rpc"
	"beaver/commonconfig"

	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	tokenTTL       = 30 * time.Minute
	tokenSkew      = 30 * time.Second
	requestTimeout = 10 * time.Second
)

// Ai AI 服务（beaver-ai 独立仓）能力接口；方法签名与 ai_rpc gRPC 客户端一致，logic 调用点零改动。
type Ai interface {
	GetAgentApp(ctx context.Context, in *ai_rpc.GetAgentAppReq) (*ai_rpc.GetAgentAppRes, error)
	ListAgentApps(ctx context.Context, in *ai_rpc.ListAgentAppsReq) (*ai_rpc.ListAgentAppsRes, error)
	CreateAgentApp(ctx context.Context, in *ai_rpc.CreateAgentAppReq) (*ai_rpc.CreateAgentAppRes, error)
	UpdateAgentApp(ctx context.Context, in *ai_rpc.UpdateAgentAppReq) (*ai_rpc.UpdateAgentAppRes, error)
	DeleteAgentApp(ctx context.Context, in *ai_rpc.DeleteAgentAppReq) (*ai_rpc.DeleteAgentAppRes, error)
	GetAgentModel(ctx context.Context, in *ai_rpc.GetAgentModelReq) (*ai_rpc.GetAgentModelRes, error)
	ListAgentModels(ctx context.Context, in *ai_rpc.ListAgentModelsReq) (*ai_rpc.ListAgentModelsRes, error)
	CreateAgentModel(ctx context.Context, in *ai_rpc.CreateAgentModelReq) (*ai_rpc.CreateAgentModelRes, error)
	UpdateAgentModel(ctx context.Context, in *ai_rpc.UpdateAgentModelReq) (*ai_rpc.UpdateAgentModelRes, error)
	DeleteAgentModel(ctx context.Context, in *ai_rpc.DeleteAgentModelReq) (*ai_rpc.DeleteAgentModelRes, error)
	ListAgentCredentials(ctx context.Context, in *ai_rpc.ListAgentCredentialsReq) (*ai_rpc.ListAgentCredentialsRes, error)
	CreateAgentCredential(ctx context.Context, in *ai_rpc.CreateAgentCredentialReq) (*ai_rpc.CreateAgentCredentialRes, error)
	UpdateAgentCredential(ctx context.Context, in *ai_rpc.UpdateAgentCredentialReq) (*ai_rpc.UpdateAgentCredentialRes, error)
	DeleteAgentCredential(ctx context.Context, in *ai_rpc.DeleteAgentCredentialReq) (*ai_rpc.DeleteAgentCredentialRes, error)
	GetAgentTool(ctx context.Context, in *ai_rpc.GetAgentToolReq) (*ai_rpc.GetAgentToolRes, error)
	ListAgentTools(ctx context.Context, in *ai_rpc.ListAgentToolsReq) (*ai_rpc.ListAgentToolsRes, error)
	CreateAgentTool(ctx context.Context, in *ai_rpc.CreateAgentToolReq) (*ai_rpc.CreateAgentToolRes, error)
	UpdateAgentTool(ctx context.Context, in *ai_rpc.UpdateAgentToolReq) (*ai_rpc.UpdateAgentToolRes, error)
	DeleteAgentTool(ctx context.Context, in *ai_rpc.DeleteAgentToolReq) (*ai_rpc.DeleteAgentToolRes, error)
	GetAgentMcpServer(ctx context.Context, in *ai_rpc.GetAgentMcpServerReq) (*ai_rpc.GetAgentMcpServerRes, error)
	ListAgentMcpServers(ctx context.Context, in *ai_rpc.ListAgentMcpServersReq) (*ai_rpc.ListAgentMcpServersRes, error)
	CreateAgentMcpServer(ctx context.Context, in *ai_rpc.CreateAgentMcpServerReq) (*ai_rpc.CreateAgentMcpServerRes, error)
	UpdateAgentMcpServer(ctx context.Context, in *ai_rpc.UpdateAgentMcpServerReq) (*ai_rpc.UpdateAgentMcpServerRes, error)
	DeleteAgentMcpServer(ctx context.Context, in *ai_rpc.DeleteAgentMcpServerReq) (*ai_rpc.DeleteAgentMcpServerRes, error)
	GetAiAssistant(ctx context.Context, in *ai_rpc.GetAiAssistantReq) (*ai_rpc.GetAiAssistantRes, error)
	SaveAiAssistant(ctx context.Context, in *ai_rpc.SaveAiAssistantReq) (*ai_rpc.SaveAiAssistantRes, error)
	GetLatestWorkspace(ctx context.Context, in *ai_rpc.GetLatestWorkspaceReq) (*ai_rpc.GetLatestWorkspaceRes, error)
	SaveWorkspacePath(ctx context.Context, in *ai_rpc.SaveWorkspacePathReq) (*ai_rpc.SaveWorkspacePathRes, error)
	UpsertWorkspace(ctx context.Context, in *ai_rpc.UpsertWorkspaceReq) (*ai_rpc.UpsertWorkspaceRes, error)
	ListWorkspacesByUser(ctx context.Context, in *ai_rpc.ListWorkspacesByUserReq) (*ai_rpc.ListWorkspacesByUserRes, error)
	CreateCollection(ctx context.Context, in *ai_rpc.CreateCollectionReq) (*ai_rpc.CreateCollectionRes, error)
	UpdateCollection(ctx context.Context, in *ai_rpc.UpdateCollectionReq) (*ai_rpc.UpdateCollectionRes, error)
	DeleteCollection(ctx context.Context, in *ai_rpc.DeleteCollectionReq) (*ai_rpc.DeleteCollectionRes, error)
	GetCollection(ctx context.Context, in *ai_rpc.GetCollectionReq) (*ai_rpc.GetCollectionRes, error)
	ListCollections(ctx context.Context, in *ai_rpc.ListCollectionsReq) (*ai_rpc.ListCollectionsRes, error)
	CreateDocument(ctx context.Context, in *ai_rpc.CreateDocumentReq) (*ai_rpc.CreateDocumentRes, error)
	UpdateDocument(ctx context.Context, in *ai_rpc.UpdateDocumentReq) (*ai_rpc.UpdateDocumentRes, error)
	DeleteDocument(ctx context.Context, in *ai_rpc.DeleteDocumentReq) (*ai_rpc.DeleteDocumentRes, error)
	GetDocument(ctx context.Context, in *ai_rpc.GetDocumentReq) (*ai_rpc.GetDocumentRes, error)
	ListDocuments(ctx context.Context, in *ai_rpc.ListDocumentsReq) (*ai_rpc.ListDocumentsRes, error)
	ReindexDocument(ctx context.Context, in *ai_rpc.ReindexDocumentReq) (*ai_rpc.ReindexDocumentRes, error)
	SearchKnowledge(ctx context.Context, in *ai_rpc.SearchKnowledgeReq) (*ai_rpc.SearchKnowledgeRes, error)
	RetrieveCollection(ctx context.Context, in *ai_rpc.RetrieveCollectionReq) (*ai_rpc.RetrieveCollectionRes, error)
}

type defaultAi struct {
	ep commonconfig.Endpoint

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}

// NewAi 基于端点配置构造 AI 服务的 S2S 客户端；BaseURL 为空时返回 nil，调用即报错。
func NewAi(ep commonconfig.Endpoint) Ai {
	if ep.BaseURL == "" {
		return nil
	}
	return &defaultAi{ep: ep}
}

type envelope struct {
	Code   int             `json:"code"`
	Msg    string          `json:"msg"`
	Result json.RawMessage `json:"result"`
}

func (c *defaultAi) call(ctx context.Context, path string, req any, out any) error {
	bearer, err := c.bearerToken(ctx)
	if err != nil {
		return fmt.Errorf("%s：换取出站令牌失败: %w", path, err)
	}
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("%s：请求序列化失败: %w", path, err)
	}
	ctx2, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx2, http.MethodPost, c.ep.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%s：构造请求失败: %w", path, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", bearer)

	httpResp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("%s：请求失败: %w", path, err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("%s：读取响应失败: %w", path, err)
	}
	if httpResp.StatusCode == http.StatusUnauthorized {
		c.mu.Lock()
		c.bearer = ""
		c.mu.Unlock()
		return fmt.Errorf("%s：对端返回 401（令牌无效或过期）", path)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("%s：响应不是合法信封: %w", path, err)
	}
	if env.Code != 0 {
		return fmt.Errorf("%s：对端业务失败 code=%d msg=%s", path, env.Code, env.Msg)
	}
	if len(env.Result) == 0 || string(env.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Result, out); err != nil {
		return fmt.Errorf("%s：result 解码失败: %w", path, err)
	}
	return nil
}

func (c *defaultAi) bearerToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bearer != "" && time.Now().Before(c.expiresAt.Add(-tokenSkew)) {
		return c.bearer, nil
	}
	form := "grant_type=client_credentials&client_id=" + c.ep.ClientID + "&client_secret=" + c.ep.ClientSecret
	ctx2, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx2, http.MethodPost, c.ep.BaseURL+"/internal/token",
		bytes.NewReader([]byte(form)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("换票请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("换票响应读取失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("换票失败 status=%d", resp.StatusCode)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("换票响应解析失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", errors.New("换票响应缺少 access_token")
	}
	exp := tokenTTL
	if out.ExpiresIn > 0 {
		exp = time.Duration(out.ExpiresIn) * time.Second
	}
	c.bearer = "Bearer " + out.AccessToken
	c.expiresAt = time.Now().Add(exp)
	return c.bearer, nil
}

func truncate(b []byte) string {
	if len(b) > 200 {
		return string(b[:200]) + "..."
	}
	return string(b)
}


func (c *defaultAi) GetAgentApp(ctx context.Context, in *ai_rpc.GetAgentAppReq) (*ai_rpc.GetAgentAppRes, error) {
	var out ai_rpc.GetAgentAppRes
	if err := c.call(ctx, "/internal/Ai.GetAgentApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListAgentApps(ctx context.Context, in *ai_rpc.ListAgentAppsReq) (*ai_rpc.ListAgentAppsRes, error) {
	var out ai_rpc.ListAgentAppsRes
	if err := c.call(ctx, "/internal/Ai.ListAgentApps", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateAgentApp(ctx context.Context, in *ai_rpc.CreateAgentAppReq) (*ai_rpc.CreateAgentAppRes, error) {
	var out ai_rpc.CreateAgentAppRes
	if err := c.call(ctx, "/internal/Ai.CreateAgentApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateAgentApp(ctx context.Context, in *ai_rpc.UpdateAgentAppReq) (*ai_rpc.UpdateAgentAppRes, error) {
	var out ai_rpc.UpdateAgentAppRes
	if err := c.call(ctx, "/internal/Ai.UpdateAgentApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteAgentApp(ctx context.Context, in *ai_rpc.DeleteAgentAppReq) (*ai_rpc.DeleteAgentAppRes, error) {
	var out ai_rpc.DeleteAgentAppRes
	if err := c.call(ctx, "/internal/Ai.DeleteAgentApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetAgentModel(ctx context.Context, in *ai_rpc.GetAgentModelReq) (*ai_rpc.GetAgentModelRes, error) {
	var out ai_rpc.GetAgentModelRes
	if err := c.call(ctx, "/internal/Ai.GetAgentModel", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListAgentModels(ctx context.Context, in *ai_rpc.ListAgentModelsReq) (*ai_rpc.ListAgentModelsRes, error) {
	var out ai_rpc.ListAgentModelsRes
	if err := c.call(ctx, "/internal/Ai.ListAgentModels", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateAgentModel(ctx context.Context, in *ai_rpc.CreateAgentModelReq) (*ai_rpc.CreateAgentModelRes, error) {
	var out ai_rpc.CreateAgentModelRes
	if err := c.call(ctx, "/internal/Ai.CreateAgentModel", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateAgentModel(ctx context.Context, in *ai_rpc.UpdateAgentModelReq) (*ai_rpc.UpdateAgentModelRes, error) {
	var out ai_rpc.UpdateAgentModelRes
	if err := c.call(ctx, "/internal/Ai.UpdateAgentModel", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteAgentModel(ctx context.Context, in *ai_rpc.DeleteAgentModelReq) (*ai_rpc.DeleteAgentModelRes, error) {
	var out ai_rpc.DeleteAgentModelRes
	if err := c.call(ctx, "/internal/Ai.DeleteAgentModel", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListAgentCredentials(ctx context.Context, in *ai_rpc.ListAgentCredentialsReq) (*ai_rpc.ListAgentCredentialsRes, error) {
	var out ai_rpc.ListAgentCredentialsRes
	if err := c.call(ctx, "/internal/Ai.ListAgentCredentials", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateAgentCredential(ctx context.Context, in *ai_rpc.CreateAgentCredentialReq) (*ai_rpc.CreateAgentCredentialRes, error) {
	var out ai_rpc.CreateAgentCredentialRes
	if err := c.call(ctx, "/internal/Ai.CreateAgentCredential", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateAgentCredential(ctx context.Context, in *ai_rpc.UpdateAgentCredentialReq) (*ai_rpc.UpdateAgentCredentialRes, error) {
	var out ai_rpc.UpdateAgentCredentialRes
	if err := c.call(ctx, "/internal/Ai.UpdateAgentCredential", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteAgentCredential(ctx context.Context, in *ai_rpc.DeleteAgentCredentialReq) (*ai_rpc.DeleteAgentCredentialRes, error) {
	var out ai_rpc.DeleteAgentCredentialRes
	if err := c.call(ctx, "/internal/Ai.DeleteAgentCredential", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetAgentTool(ctx context.Context, in *ai_rpc.GetAgentToolReq) (*ai_rpc.GetAgentToolRes, error) {
	var out ai_rpc.GetAgentToolRes
	if err := c.call(ctx, "/internal/Ai.GetAgentTool", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListAgentTools(ctx context.Context, in *ai_rpc.ListAgentToolsReq) (*ai_rpc.ListAgentToolsRes, error) {
	var out ai_rpc.ListAgentToolsRes
	if err := c.call(ctx, "/internal/Ai.ListAgentTools", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateAgentTool(ctx context.Context, in *ai_rpc.CreateAgentToolReq) (*ai_rpc.CreateAgentToolRes, error) {
	var out ai_rpc.CreateAgentToolRes
	if err := c.call(ctx, "/internal/Ai.CreateAgentTool", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateAgentTool(ctx context.Context, in *ai_rpc.UpdateAgentToolReq) (*ai_rpc.UpdateAgentToolRes, error) {
	var out ai_rpc.UpdateAgentToolRes
	if err := c.call(ctx, "/internal/Ai.UpdateAgentTool", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteAgentTool(ctx context.Context, in *ai_rpc.DeleteAgentToolReq) (*ai_rpc.DeleteAgentToolRes, error) {
	var out ai_rpc.DeleteAgentToolRes
	if err := c.call(ctx, "/internal/Ai.DeleteAgentTool", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetAgentMcpServer(ctx context.Context, in *ai_rpc.GetAgentMcpServerReq) (*ai_rpc.GetAgentMcpServerRes, error) {
	var out ai_rpc.GetAgentMcpServerRes
	if err := c.call(ctx, "/internal/Ai.GetAgentMcpServer", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListAgentMcpServers(ctx context.Context, in *ai_rpc.ListAgentMcpServersReq) (*ai_rpc.ListAgentMcpServersRes, error) {
	var out ai_rpc.ListAgentMcpServersRes
	if err := c.call(ctx, "/internal/Ai.ListAgentMcpServers", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateAgentMcpServer(ctx context.Context, in *ai_rpc.CreateAgentMcpServerReq) (*ai_rpc.CreateAgentMcpServerRes, error) {
	var out ai_rpc.CreateAgentMcpServerRes
	if err := c.call(ctx, "/internal/Ai.CreateAgentMcpServer", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateAgentMcpServer(ctx context.Context, in *ai_rpc.UpdateAgentMcpServerReq) (*ai_rpc.UpdateAgentMcpServerRes, error) {
	var out ai_rpc.UpdateAgentMcpServerRes
	if err := c.call(ctx, "/internal/Ai.UpdateAgentMcpServer", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteAgentMcpServer(ctx context.Context, in *ai_rpc.DeleteAgentMcpServerReq) (*ai_rpc.DeleteAgentMcpServerRes, error) {
	var out ai_rpc.DeleteAgentMcpServerRes
	if err := c.call(ctx, "/internal/Ai.DeleteAgentMcpServer", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetAiAssistant(ctx context.Context, in *ai_rpc.GetAiAssistantReq) (*ai_rpc.GetAiAssistantRes, error) {
	var out ai_rpc.GetAiAssistantRes
	if err := c.call(ctx, "/internal/Ai.GetAiAssistant", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) SaveAiAssistant(ctx context.Context, in *ai_rpc.SaveAiAssistantReq) (*ai_rpc.SaveAiAssistantRes, error) {
	var out ai_rpc.SaveAiAssistantRes
	if err := c.call(ctx, "/internal/Ai.SaveAiAssistant", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetLatestWorkspace(ctx context.Context, in *ai_rpc.GetLatestWorkspaceReq) (*ai_rpc.GetLatestWorkspaceRes, error) {
	var out ai_rpc.GetLatestWorkspaceRes
	if err := c.call(ctx, "/internal/Ai.GetLatestWorkspace", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) SaveWorkspacePath(ctx context.Context, in *ai_rpc.SaveWorkspacePathReq) (*ai_rpc.SaveWorkspacePathRes, error) {
	var out ai_rpc.SaveWorkspacePathRes
	if err := c.call(ctx, "/internal/Ai.SaveWorkspacePath", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpsertWorkspace(ctx context.Context, in *ai_rpc.UpsertWorkspaceReq) (*ai_rpc.UpsertWorkspaceRes, error) {
	var out ai_rpc.UpsertWorkspaceRes
	if err := c.call(ctx, "/internal/Ai.UpsertWorkspace", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListWorkspacesByUser(ctx context.Context, in *ai_rpc.ListWorkspacesByUserReq) (*ai_rpc.ListWorkspacesByUserRes, error) {
	var out ai_rpc.ListWorkspacesByUserRes
	if err := c.call(ctx, "/internal/Ai.ListWorkspacesByUser", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateCollection(ctx context.Context, in *ai_rpc.CreateCollectionReq) (*ai_rpc.CreateCollectionRes, error) {
	var out ai_rpc.CreateCollectionRes
	if err := c.call(ctx, "/internal/Ai.CreateCollection", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateCollection(ctx context.Context, in *ai_rpc.UpdateCollectionReq) (*ai_rpc.UpdateCollectionRes, error) {
	var out ai_rpc.UpdateCollectionRes
	if err := c.call(ctx, "/internal/Ai.UpdateCollection", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteCollection(ctx context.Context, in *ai_rpc.DeleteCollectionReq) (*ai_rpc.DeleteCollectionRes, error) {
	var out ai_rpc.DeleteCollectionRes
	if err := c.call(ctx, "/internal/Ai.DeleteCollection", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetCollection(ctx context.Context, in *ai_rpc.GetCollectionReq) (*ai_rpc.GetCollectionRes, error) {
	var out ai_rpc.GetCollectionRes
	if err := c.call(ctx, "/internal/Ai.GetCollection", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListCollections(ctx context.Context, in *ai_rpc.ListCollectionsReq) (*ai_rpc.ListCollectionsRes, error) {
	var out ai_rpc.ListCollectionsRes
	if err := c.call(ctx, "/internal/Ai.ListCollections", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) CreateDocument(ctx context.Context, in *ai_rpc.CreateDocumentReq) (*ai_rpc.CreateDocumentRes, error) {
	var out ai_rpc.CreateDocumentRes
	if err := c.call(ctx, "/internal/Ai.CreateDocument", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) UpdateDocument(ctx context.Context, in *ai_rpc.UpdateDocumentReq) (*ai_rpc.UpdateDocumentRes, error) {
	var out ai_rpc.UpdateDocumentRes
	if err := c.call(ctx, "/internal/Ai.UpdateDocument", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) DeleteDocument(ctx context.Context, in *ai_rpc.DeleteDocumentReq) (*ai_rpc.DeleteDocumentRes, error) {
	var out ai_rpc.DeleteDocumentRes
	if err := c.call(ctx, "/internal/Ai.DeleteDocument", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) GetDocument(ctx context.Context, in *ai_rpc.GetDocumentReq) (*ai_rpc.GetDocumentRes, error) {
	var out ai_rpc.GetDocumentRes
	if err := c.call(ctx, "/internal/Ai.GetDocument", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ListDocuments(ctx context.Context, in *ai_rpc.ListDocumentsReq) (*ai_rpc.ListDocumentsRes, error) {
	var out ai_rpc.ListDocumentsRes
	if err := c.call(ctx, "/internal/Ai.ListDocuments", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) ReindexDocument(ctx context.Context, in *ai_rpc.ReindexDocumentReq) (*ai_rpc.ReindexDocumentRes, error) {
	var out ai_rpc.ReindexDocumentRes
	if err := c.call(ctx, "/internal/Ai.ReindexDocument", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) SearchKnowledge(ctx context.Context, in *ai_rpc.SearchKnowledgeReq) (*ai_rpc.SearchKnowledgeRes, error) {
	var out ai_rpc.SearchKnowledgeRes
	if err := c.call(ctx, "/internal/Ai.SearchKnowledge", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *defaultAi) RetrieveCollection(ctx context.Context, in *ai_rpc.RetrieveCollectionReq) (*ai_rpc.RetrieveCollectionRes, error) {
	var out ai_rpc.RetrieveCollectionRes
	if err := c.call(ctx, "/internal/Ai.RetrieveCollection", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
