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

// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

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

type GetReleasePoliciesLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetReleasePoliciesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetReleasePoliciesLogic {
	return &GetReleasePoliciesLogic{
		logger: beaverlog.New("get_release_policies", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetReleasePoliciesLogic) GetReleasePolicies(req *types.GetReleasePoliciesReq) (resp *types.GetReleasePoliciesRes, err error) {
	rpcRes, err := server.ListReleasePolicies(l.ctx, nil, &servertype.ListReleasePoliciesReq{
		AppID: req.AppID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "获取发版策略失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	policies := make([]types.ReleasePolicyItem, 0, len(rpcRes.Policies))
	for _, p := range rpcRes.Policies {
		policies = append(policies, types.ReleasePolicyItem{
			ID:              uint(p.ID),
			AppID:           p.AppID,
			ArchitectureID:  uint(p.ArchitectureID),
			StableVersionID: uint(p.StableVersionID),
			GrayVersionID:   uint(p.GrayVersionID),
			RolloutPercent:  uint(p.RolloutPercent),
			MinVersion:      p.MinVersion,
			ForceUpdate:     p.ForceUpdate,
			IsActive:        p.IsActive,
			StableVersion:   p.StableVersion,
			GrayVersion:     p.GrayVersion,
			CreatedAt:       p.CreatedAt,
			UpdatedAt:       p.UpdatedAt,
		})
	}
	return &types.GetReleasePoliciesRes{Policies: policies}, nil
}
