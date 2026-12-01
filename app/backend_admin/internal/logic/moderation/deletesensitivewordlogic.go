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

package moderation

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	"github.com/beaver-im/beaver-server-backend/app/backend_models"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"gorm.io/gorm"
)

type DeleteSensitiveWordLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteSensitiveWordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteSensitiveWordLogic {
	return &DeleteSensitiveWordLogic{
		logger: beaverlog.New("delete_sensitive_word", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteSensitiveWordLogic) DeleteSensitiveWord(req *types.DeleteSensitiveWordReq) (resp *types.DeleteSensitiveWordRes, err error) {
	var row backend_models.AdminSensitiveWord
	if err = l.svcCtx.DB.First(&row, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("敏感词不存在")
		}
		return nil, err
	}

	if err = l.svcCtx.DB.Delete(&row).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "删除敏感词失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	l.svcCtx.RecordOperation(req.AdminID, "delete_sensitive_word", "sensitive_word", row.Word, 0, "删除敏感词", "success", "")
	return &types.DeleteSensitiveWordRes{}, nil
}
