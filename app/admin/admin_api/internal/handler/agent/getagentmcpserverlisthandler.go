/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://beaver-im.github.io/beaver-docs/community/license.html
 */

package agent

import (
	"net/http"

	agentLogic "github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/logic/agent"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	"github.com/beaver-im/beaver-server-admin/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetAgentMcpServerListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetAgentMcpServerListReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		l := agentLogic.NewGetAgentMcpServerListLogic(r.Context(), svcCtx)
		resp, err := l.GetAgentMcpServerList(&req)
		response.Response(r, w, resp, err)
	}
}
