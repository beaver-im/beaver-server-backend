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

const emojiPackageContentActionRemove int32 = 2

type RemoveEmojiFromPackageLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveEmojiFromPackageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveEmojiFromPackageLogic {
	return &RemoveEmojiFromPackageLogic{logger: beaverlog.New("remove_emoji_from_package", ctx), ctx: ctx, svcCtx: svcCtx}
}

// RemoveEmojiFromPackage 管理后台：从表情包移除表情。
// admin 职责：校验 packageId/emojiId，映射 action=移除。
// RPC 职责：UpdateEmojiPackageContent 维护包-表情关联，不与 HTTP 路由 1:1。
func (l *RemoveEmojiFromPackageLogic) RemoveEmojiFromPackage(req *types.RemoveEmojiFromPackageReq) (resp *types.RemoveEmojiFromPackageRes, err error) {
	if req.PackageId == "" {
		return nil, errors.New("表情包ID不能为空")
	}
	if req.EmojiId == "" {
		return nil, errors.New("表情ID不能为空")
	}

	_, err = server.UpdateEmojiPackageContent(l.ctx, nil, &servertype.UpdateEmojiPackageContentReq{
		PackageID: req.PackageId,
		Action:    emojiPackageContentActionRemove,
		EmojiID:   req.EmojiId,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "从表情包移除表情失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}
	return &types.RemoveEmojiFromPackageRes{}, nil
}
