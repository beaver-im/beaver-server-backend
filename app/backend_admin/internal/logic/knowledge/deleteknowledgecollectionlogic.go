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

package knowledge

import (
	"context"

	ai "github.com/wsrh8888/beaver-server-backend/remote/ai"

	beaverlog "github.com/wsrh8888/beaver-server-backend/pkg/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-backend/pkg/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/types"
	aitype "github.com/wsrh8888/beaver-server-backend/types/remote/ai"
)

type DeleteKnowledgeCollectionLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteKnowledgeCollectionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteKnowledgeCollectionLogic {
	return &DeleteKnowledgeCollectionLogic{logger: beaverlog.New("DeleteKnowledgeCollection", ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteKnowledgeCollectionLogic) DeleteKnowledgeCollection(req *types.DeleteKnowledgeCollectionReq) (resp *types.DeleteKnowledgeCollectionRes, err error) {
	_, err = ai.DeleteCollection(l.ctx, nil, &aitype.DeleteCollectionReq{
		CollectionId: req.CollectionID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "删除知识集合失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	return &types.DeleteKnowledgeCollectionRes{}, nil
}
