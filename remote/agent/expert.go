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

	"github.com/beaver-im/beaver-server-backend/commonconfig"
	agenttype "github.com/beaver-im/beaver-server-backend/types/remote/agent"
)

// 专家货架：走 AI console 面 *_expert，底层仍是 Agent 表；身份头由调用方透传。
func ListExperts(ctx context.Context, header http.Header, in *agenttype.ListExpertsReq) (*agenttype.ListExpertsRes, error) {
	return Post[agenttype.ListExpertsRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/console/v1/list_experts", header, in)
}

func GetExpert(ctx context.Context, header http.Header, in *agenttype.GetExpertReq) (*agenttype.GetExpertRes, error) {
	return Post[agenttype.GetExpertRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/console/v1/get_expert", header, in)
}

func CreateExpert(ctx context.Context, header http.Header, in *agenttype.CreateExpertReq) (*agenttype.CreateExpertRes, error) {
	return Post[agenttype.CreateExpertRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/console/v1/create_expert", header, in)
}

func UpdateExpert(ctx context.Context, header http.Header, in *agenttype.UpdateExpertReq) (*agenttype.UpdateExpertRes, error) {
	return Post[agenttype.UpdateExpertRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/console/v1/update_expert", header, in)
}

func DeleteExpert(ctx context.Context, header http.Header, in *agenttype.DeleteExpertReq) (*agenttype.DeleteExpertRes, error) {
	return Post[agenttype.DeleteExpertRes](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/console/v1/delete_expert", header, in)
}
