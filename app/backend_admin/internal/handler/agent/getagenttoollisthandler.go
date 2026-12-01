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
	"net/http"

	agentLogic "github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/logic/agent"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/beaver-im/beaver-server-backend/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetAgentToolListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetAgentToolListReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		l := agentLogic.NewGetAgentToolListLogic(r.Context(), svcCtx)
		resp, err := l.GetAgentToolList(&req)
		response.Response(r, w, resp, err)
	}
}
