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
	"strings"

	"beaver/utils/jwts"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
)

// UserIDHeader 管理员身份头：由本中间件解析 JWT 后写入，下游 logic 通过 header tag 读取。
const UserIDHeader = "Beaver-User-Id"

// TokenHeader 访问令牌头（与管理端前端 axios 拦截器约定一致）。
const TokenHeader = "Token"

// redisTokenPrefix 登录态在 Redis 中的键前缀，与登录逻辑写入时的键保持一致。
const redisTokenPrefix = "admin_login_"

// AdminAuth 管理端鉴权中间件。
//
// 原先由独立的管理端网关（gateway_admin）承担，现在收敛到服务自身：
//  1. 白名单路径（登录 / 认证）直接放行；
//  2. 从 Token 头或 token 查询参数取访问令牌，解析 JWT；
//  3. 用 Redis 中的登录态做二次校验（token 被撤销 / 换发后立即失效）；
//  4. 校验通过后把管理员 ID 写入 Beaver-User-Id 头，供下游 logic 取用。
type AdminAuth struct {
	secret    string
	whiteList []string
	redis     *redis.Client
}

// NewAdminAuthMiddleware 构造管理端鉴权中间件。
// secret 为 JWT 签名密钥（与登录时签发用的一致）；whiteList 为免鉴权路径前缀；
// redis 客户端用于校验登录态，为 nil 时跳过二次校验（仅验 JWT 签名与有效期）。
func NewAdminAuthMiddleware(secret string, whiteList []string, rdb *redis.Client) rest.Middleware {
	m := &AdminAuth{
		secret:    secret,
		whiteList: whiteList,
		redis:     rdb,
	}
	return m.Handle
}

// Handle 返回带鉴权的处理器。
func (m *AdminAuth) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m.isWhiteList(r.URL.Path) {
			next(w, r)
			return
		}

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

		if !m.sessionValid(claims.UserID, token) {
			writeUnauthorized(w, "访问令牌已失效，请重新登录")
			return
		}

		// 管理员身份下传给下游（下游通过 header tag 读取，不再重复认证）。
		r.Header.Set(UserIDHeader, claims.UserID)

		next(w, r)
	}
}

// isWhiteList 判断路径是否命中免鉴权白名单（前缀匹配）。
func (m *AdminAuth) isWhiteList(path string) bool {
	for _, item := range m.whiteList {
		if item == "" {
			continue
		}
		if strings.HasPrefix(path, item) {
			return true
		}
	}
	return false
}

// sessionValid 校验 Redis 中的登录态与请求令牌是否一致。
// Redis 不可用时按 fail-closed 处理：管理端登录态无法确认即视为无效。
func (m *AdminAuth) sessionValid(userID string, token string) bool {
	if m.redis == nil {
		return true
	}
	stored, err := m.redis.Get(redisTokenPrefix + userID).Result()
	if err != nil {
		return false
	}
	return stored == token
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
