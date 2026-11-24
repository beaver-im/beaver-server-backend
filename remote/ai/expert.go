/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package ai

import (
	"context"
	"net/http"

	"github.com/wsrh8888/beaver-server-backend/commonconfig"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

// 专家货架：走 AI console 面 *_expert，底层仍是 Agent 表；身份头由调用方透传。
func ListExperts(ctx context.Context, header http.Header, in *aitype.ListExpertsReq) (*aitype.ListExpertsRes, error) {
	return Post[aitype.ListExpertsRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/console/v1/list_experts", header, in)
}

func GetExpert(ctx context.Context, header http.Header, in *aitype.GetExpertReq) (*aitype.GetExpertRes, error) {
	return Post[aitype.GetExpertRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/console/v1/get_expert", header, in)
}

func CreateExpert(ctx context.Context, header http.Header, in *aitype.CreateExpertReq) (*aitype.CreateExpertRes, error) {
	return Post[aitype.CreateExpertRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/console/v1/create_expert", header, in)
}

func UpdateExpert(ctx context.Context, header http.Header, in *aitype.UpdateExpertReq) (*aitype.UpdateExpertRes, error) {
	return Post[aitype.UpdateExpertRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/console/v1/update_expert", header, in)
}

func DeleteExpert(ctx context.Context, header http.Header, in *aitype.DeleteExpertReq) (*aitype.DeleteExpertRes, error) {
	return Post[aitype.DeleteExpertRes](ctx, commonconfig.AiUrl+"/beaver-ai/api/ai/console/v1/delete_expert", header, in)
}
