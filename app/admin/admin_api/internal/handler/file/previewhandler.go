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
 */

package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	"github.com/beaver-im/beaver-server-admin/common/response"
	"github.com/beaver-im/beaver-server-admin/commonconfig"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// PreviewHandler 预览全部委托 asset：302 到 asset 的 file_public/v1/preview。
// asset 按文件来源输出本地文件流 / 七牛私有签名 URL / MinIO 预签名 URL。
// admin 不持有 Qiniu/Domain 等存储配置。
func PreviewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PreviewReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		fileKey := strings.TrimSpace(req.FileName)
		if fileKey == "" {
			response.Response(r, w, nil, fmt.Errorf("fileName 不能为空"))
			return
		}
		base := strings.TrimRight(commonconfig.BeaverAssetUrl, "/")
		if base == "" {
			response.Response(r, w, nil, fmt.Errorf("asset 地址未配置"))
			return
		}
		http.Redirect(w, r, base+"/beaver/api/asset/file_public/v1/preview?fileKey="+fileKey, http.StatusFound)
	}
}
