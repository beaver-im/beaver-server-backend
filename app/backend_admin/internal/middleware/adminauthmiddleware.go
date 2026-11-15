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
	"encoding/json"
	"net/http"

	"beaver/common/identity"
	"beaver/utils/jwts"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/config"
)

// TokenHeader 访问令牌头（与管理端前端 axios 拦截器约定一致）。
const TokenHeader = "Token"

// AdminAuthMiddleware 由 .api 的 `@server middleware: AdminAuth` 声明接线。
// 只挂在需要登录的管理面分组上；auth_public 等公开组不挂本中间件，天然豁免，
// 因此这里不再做任何全局白名单路径判定。
// 验签结论写入 context（identity），下游 logic 只从 context 取身份，不再信任请求头。
type AdminAuthMiddleware struct {
	secret string
}

// NewAdminAuthMiddleware 用本服务配置装配管理端鉴权中间件。
func NewAdminAuthMiddleware(c config.Config) *AdminAuthMiddleware {
	return &AdminAuthMiddleware{secret: c.Auth.AccessSecret}
}

// Handle 校验访问令牌，并把验签得出的管理员 ID 注入 context。
func (m *AdminAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m.secret == "" {
			writeUnauthorized(w, "服务端未配置鉴权密钥")
			return
		}

		token := tokenOf(r)
		if token == "" {
			writeUnauthorized(w, "缺少访问令牌")
			return
		}

		claims, err := jwts.ParseToken(token, m.secret)
		if err != nil {
			writeUnauthorized(w, "访问令牌无效或已过期")
			return
		}

		ctx := identity.With(r.Context(), identity.Identity{
			Kind:   identity.KindUser,
			UserID: claims.UserID,
		})
		next(w, r.WithContext(ctx))
	}
}

// tokenOf 依次从 Token 头与 token 查询参数取访问令牌。
func tokenOf(r *http.Request) string {
	if token := r.Header.Get(TokenHeader); token != "" {
		return token
	}
	return r.URL.Query().Get("token")
}

// writeUnauthorized 返回 401 与统一错误体（与前端约定的 code/msg 结构一致）。
func writeUnauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	body, _ := json.Marshal(map[string]any{
		"code": 1,
		"msg":  msg,
		"data": nil,
	})
	_, _ = w.Write(body)
}
