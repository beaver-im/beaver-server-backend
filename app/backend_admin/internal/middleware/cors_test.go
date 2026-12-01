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

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zeromicro/go-zero/rest"
)

// TestNoSelfCors 回归测试：管理端跨域头只能由网关一家设置。
//
// gateway_api 已经对所有路由写入 Access-Control-*，并在 OPTIONS 预检时直接返回。
// 若本服务再启用 rest.WithCors()，网关透传上游响应头是 Add 语义，最终会下发两个
// Access-Control-Allow-Origin（"*, *"），浏览器会以
// "The 'Access-Control-Allow-Origin' header contains multiple values" 拦截请求。
func TestNoSelfCors(t *testing.T) {
	server := rest.MustNewServer(rest.RestConf{Host: "127.0.0.1", Port: 0})
	defer server.Stop()

	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/admin/backend/auth_public/v1/login",
			Handler: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) },
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/admin/backend/auth_public/v1/login", nil)
	req.Header.Set("Origin", "http://localhost:3333")
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	for _, h := range []string{
		"Access-Control-Allow-Origin",
		"Access-Control-Allow-Methods",
		"Access-Control-Allow-Headers",
		"Access-Control-Allow-Credentials",
	} {
		if values := rec.Header().Values(h); len(values) > 0 {
			t.Fatalf("本服务不应自行设置 %s（CORS 由 gateway_api 统一负责），实际 %v", h, values)
		}
	}
}
