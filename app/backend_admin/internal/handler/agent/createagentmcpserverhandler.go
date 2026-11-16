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
	"net/http"

	agentLogic "github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/logic/agent"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/wsrh8888/beaver-server-backend/pkg/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateAgentMcpServerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateAgentMcpServerReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		l := agentLogic.NewCreateAgentMcpServerLogic(r.Context(), svcCtx)
		resp, err := l.CreateAgentMcpServer(&req)
		response.Response(r, w, resp, err)
	}
}
