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
	"testing"

	"beaver/utils/jwts"
)

const testSecret = "test-access-secret"

func TestAdminAuthWhiteListPassThrough(t *testing.T) {
	m := NewAdminAuthMiddleware(testSecret, []string{"/admin/backend/auth_public/v1/login"}, nil)

	called := false
	handler := m(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/admin/backend/auth_public/v1/login", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if !called {
		t.Fatal("白名单路径应直接放行")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("白名单路径状态码 = %d, 期望 200", rec.Code)
	}
}

func TestAdminAuthMissingToken(t *testing.T) {
	m := NewAdminAuthMiddleware(testSecret, nil, nil)
	handler := m(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("缺少令牌时不应进入业务处理")
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/backend/user/v1/list", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("状态码 = %d, 期望 401", rec.Code)
	}
}

func TestAdminAuthInvalidToken(t *testing.T) {
	m := NewAdminAuthMiddleware(testSecret, nil, nil)
	handler := m(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("令牌非法时不应进入业务处理")
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/backend/user/v1/list", nil)
	req.Header.Set(TokenHeader, "not-a-jwt")
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("状态码 = %d, 期望 401", rec.Code)
	}
}

func TestAdminAuthValidTokenInjectsUserID(t *testing.T) {
	token, err := jwts.GenToken(jwts.JwtPayLoad{UserID: "admin_1", NickName: "root"}, testSecret, 3600)
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}

	m := NewAdminAuthMiddleware(testSecret, nil, nil)

	var gotUserID string
	handler := m(func(w http.ResponseWriter, r *http.Request) {
		gotUserID = r.Header.Get(UserIDHeader)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/backend/user/v1/list", nil)
	req.Header.Set(TokenHeader, token)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d, 期望 200", rec.Code)
	}
	if gotUserID != "admin_1" {
		t.Fatalf("%s = %q, 期望 admin_1", UserIDHeader, gotUserID)
	}
}

func TestAdminAuthTokenFromQuery(t *testing.T) {
	token, err := jwts.GenToken(jwts.JwtPayLoad{UserID: "admin_2"}, testSecret, 3600)
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}

	m := NewAdminAuthMiddleware(testSecret, nil, nil)

	called := false
	handler := m(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/backend/user/v1/list?token="+token, nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	if !called {
		t.Fatal("查询参数中的令牌应被接受")
	}
}
