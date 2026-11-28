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

package logic

import (
	"context"
	"errors"
	"strings"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/wsrh8888/beaver-server-backend/remote/server"
	servertype "github.com/wsrh8888/beaver-server-backend/types/remote/server"
	beaverlog "github.com/wsrh8888/beaver-server-backend/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-backend/utils/beaverlog/model"
)

type GetUploadTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取文件上传 token
func NewGetUploadTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUploadTokenLogic {
	return &GetUploadTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_upload_token", ctx),
	}
}

func (l *GetUploadTokenLogic) GetUploadToken(req *types.GetUploadTokenReq) (*types.GetUploadTokenRes, error) {
	if strings.TrimSpace(req.AdminID) == "" {
		return nil, errors.New("缺少管理员身份")
	}

	assetResp, err := server.GetUploadTokenApi(l.ctx, nil, &servertype.GetUploadTokenApiReq{UserID: req.AdminID})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "调用 asset 获取上传 token 失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, err
	}
	if assetResp == nil || strings.TrimSpace(assetResp.UploadToken) == "" {
		return nil, errors.New("asset 未返回上传 token")
	}

	l.logger.Info(model.LogMsg{Text: "获取文件上传 token 成功", Data: map[string]interface{}{"expiresIn": assetResp.ExpiresIn}})
	return &types.GetUploadTokenRes{UploadToken: assetResp.UploadToken, ExpiresIn: assetResp.ExpiresIn}, nil
}
