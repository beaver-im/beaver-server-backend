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

package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/rest"
)

// TestCorsPreflight 验证管理端跨域预检：独立网关下线后 CORS 由本服务自身承担，
// 预检请求必须拿到放行头（否则浏览器会拦截管理端前端的跨域调用）。
func TestCorsPreflight(t *testing.T) {
	server := rest.MustNewServer(rest.RestConf{Host: "127.0.0.1", Port: 0},
		rest.WithCors(), rest.WithCorsHeaders("Uuid", "Deviceid"))
	defer server.Stop()

	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodGet,
			Path:    "/admin/backend/user/v1/list",
			Handler: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) },
		},
	})

	req := httptest.NewRequest(http.MethodOptions, "/admin/backend/user/v1/list", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "Token,deviceId")

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	// 允许任意来源，但回显具体 Origin（比裸 * 更安全，且不与凭据模式冲突）。
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" && got != "http://localhost:5173" {
		t.Fatalf("Access-Control-Allow-Origin = %q, 期望 * 或请求来源", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("预检响应缺少 Access-Control-Allow-Methods")
	}
	// 允许的头可能分散在多个同名响应头里（默认头 + WithCorsHeaders 追加），需要合并后判断。
	allowHeaders := strings.Join(rec.Header().Values("Access-Control-Allow-Headers"), ",")
	if allowHeaders == "" {
		t.Fatal("预检响应缺少 Access-Control-Allow-Headers")
	}
	// Token / deviceId 是管理端前端实际携带的自定义头，必须被放行。
	if !containsIgnoreCase(allowHeaders, "Token") || !containsIgnoreCase(allowHeaders, "deviceid") {
		t.Fatalf("Access-Control-Allow-Headers = %q, 未放行 Token / deviceId", allowHeaders)
	}
}

// containsIgnoreCase 判断逗号分隔的头列表中是否包含指定头（大小写不敏感）。
func containsIgnoreCase(list string, want string) bool {
	for _, item := range splitAndTrim(list) {
		if equalFold(item, want) {
			return true
		}
	}
	return false
}

func splitAndTrim(s string) []string {
	var out []string
	cur := ""
	for _, ch := range s {
		if ch == ',' {
			out = append(out, trimSpace(cur))
			cur = ""
			continue
		}
		cur += string(ch)
	}
	out = append(out, trimSpace(cur))
	return out
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
