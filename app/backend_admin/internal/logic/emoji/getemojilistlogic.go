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

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"
)

type GetEmojiListLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetEmojiListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetEmojiListLogic {
	return &GetEmojiListLogic{logger: beaverlog.New("get_emoji_list", ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetEmojiList 管理后台：表情列表查询。
// admin 职责：HTTP 入参校验与映射、运营筛选条件组装、响应字段适配前端协议。
// RPC 职责：表情领域数据查询（ListEmojis），不与本接口 1:1。
func (l *GetEmojiListLogic) GetEmojiList(req *types.GetEmojiListReq) (resp *types.GetEmojiListRes, err error) {
	rpcRes, err := server.ListEmojis(l.ctx, nil, &servertype.ListEmojisReq{
		Page:      int32(req.Page),
		PageSize:  int32(req.PageSize),
		Title:     req.Title,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取表情列表失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.GetEmojiListItem, 0, len(rpcRes.List))
	for _, e := range rpcRes.List {
		list = append(list, types.GetEmojiListItem{
			EmojiId:    e.EmojiID,
			FileUrl:    e.FileKey,
			Title:      e.Title,
			AuthorID:   req.AuthorID, // 领域表无 author 字段，仅回显筛选条件
			CreateTime: e.CreatedAt,
			UpdateTime: e.UpdatedAt,
		})
	}
	return &types.GetEmojiListRes{List: list, Total: rpcRes.Total}, nil
}
