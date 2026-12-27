/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package auth_public

import (
	"context"
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"
	"github.com/beaver-im/beaver-server-admin/utils/jwts"

	server "github.com/beaver-im/beaver-server-admin/remote/server"
	servertype "github.com/beaver-im/beaver-server-admin/types/remote/server"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_models"
)

type AuthenticationLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 管理员 Token 认证：用 auth 公钥验签，再以票内 sid 查鉴权中心会话真源。
func NewAuthenticationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuthenticationLogic {
	return &AuthenticationLogic{
		logger: beaverlog.New("authentication", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AuthenticationLogic) Authentication(req *types.AuthenticationReq) (resp *types.AuthenticationRes, err error) {
	claims, err := l.svcCtx.TicketVerifier.Verify(jwts.AudienceAdmin, req.Token)
	if err != nil {
		return nil, errors.New("认证失败")
	}
	verify, err := server.VerifySession(l.ctx, nil, &servertype.VerifySessionReq{
		SID:      claims.SID,
		Audience: jwts.AudienceAdmin,
		UserID:   claims.UserID,
	})
	if err != nil || verify == nil || !verify.Valid {
		l.logger.Warn(model.LogMsg{Text: "管理员会话已失效", Data: map[string]interface{}{"userId": claims.UserID}})
		return nil, errors.New("token已失效")
	}

	var adminUser admin_models.AdminUser
	err = l.svcCtx.DB.Take(&adminUser, "user_id = ? AND status = ?", claims.UserID, 1).Error
	if err != nil {
		return nil, errors.New("管理员用户不存在或已被禁用")
	}

	return &types.AuthenticationRes{
		UserID: claims.UserID,
	}, nil
}
