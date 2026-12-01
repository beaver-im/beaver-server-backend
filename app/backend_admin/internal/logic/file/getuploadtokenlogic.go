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

package logic

import (
	"context"
	"errors"
	"strings"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/beaver-im/beaver-server-backend/commonconfig"
	"github.com/beaver-im/beaver-server-backend/utils/ajax"
	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"
)

type GetUploadTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 代领 asset 上传能力票（第三平面：内网直连，持 asset 发给本平台的秘钥）
func NewGetUploadTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUploadTokenLogic {
	return &GetUploadTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_upload_token", ctx),
	}
}

type assetUploadTokenReq struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	UserID       string `json:"userId"`
}

type assetUploadTokenRes struct {
	UploadToken string `json:"uploadToken"`
	ExpiresIn   int64  `json:"expiresIn"`
}

func (l *GetUploadTokenLogic) GetUploadToken(req *types.GetUploadTokenReq) (*types.GetUploadTokenRes, error) {
	adminID := strings.TrimSpace(req.AdminID)
	if adminID == "" {
		return nil, errors.New("缺少管理员身份")
	}
	clientID := strings.TrimSpace(l.svcCtx.Config.Upload.ClientID)
	clientSecret := strings.TrimSpace(l.svcCtx.Config.Upload.ClientSecret)
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("asset 产品凭据未配置")
	}
	if strings.TrimSpace(commonconfig.BeaverAssetUrl) == "" {
		return nil, errors.New("asset 地址未配置")
	}

	res, err := ajax.Post[assetUploadTokenRes](l.ctx, commonconfig.BeaverAssetUrl, "/beaver/api/asset/file_public/v1/upload_token", nil, assetUploadTokenReq{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		UserID:       adminID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "向 asset 换取上传能力票失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, err
	}
	if res == nil || strings.TrimSpace(res.UploadToken) == "" {
		return nil, errors.New("asset 未返回上传能力票")
	}

	l.logger.Info(model.LogMsg{Text: "获取文件上传 token 成功", Data: map[string]interface{}{"expiresIn": res.ExpiresIn}})
	return &types.GetUploadTokenRes{UploadToken: res.UploadToken, ExpiresIn: res.ExpiresIn}, nil
}
