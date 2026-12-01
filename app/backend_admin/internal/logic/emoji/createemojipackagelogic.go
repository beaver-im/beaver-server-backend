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

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type CreateEmojiPackageLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateEmojiPackageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateEmojiPackageLogic {
	return &CreateEmojiPackageLogic{logger: beaverlog.New("create_emoji_package", ctx), ctx: ctx, svcCtx: svcCtx}
}

// CreateEmojiPackage 管理后台：创建表情包。
// admin 职责：校验运营必填项，从 header 取操作者/归属用户，映射创建请求。
// RPC 职责：SaveEmojiPackage 创建分支（同名检测、版本号、落库）。
func (l *CreateEmojiPackageLogic) CreateEmojiPackage(req *types.CreateEmojiPackageReq) (resp *types.CreateEmojiPackageRes, err error) {
	if req.Title == "" {
		return nil, errors.New("表情包名称不能为空")
	}
	if req.AdminID == "" {
		return nil, errors.New("用户ID不能为空")
	}

	coverFile := ""
	if req.CoverFile != nil {
		coverFile = *req.CoverFile
	}

	rpcRes, err := server.SaveEmojiPackage(l.ctx, nil, &servertype.SaveEmojiPackageReq{
		Title:       req.Title,
		CoverFile:   coverFile,
		UserID:      req.AdminID,
		Description: req.Description,
		Type:        req.Type,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "创建表情包失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.CreateEmojiPackageRes{PackageId: rpcRes.PackageID}, nil
}
