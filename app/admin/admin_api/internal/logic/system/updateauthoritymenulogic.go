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

package system

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_models"
)

type UpdateAuthorityMenuLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新权限菜单
func NewUpdateAuthorityMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAuthorityMenuLogic {
	return &UpdateAuthorityMenuLogic{
		logger: beaverlog.New("update_authority_menu", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateAuthorityMenuLogic) UpdateAuthorityMenu(req *types.UpdateAuthorityMenuReq) (resp *types.UpdateAuthorityMenuRes, err error) {
	// 先删除该角色原有的所有菜单关联
	err = l.svcCtx.DB.Where("authority_id = ?", req.Id).Delete(&admin_models.AdminSystemAuthorityMenu{}).Error
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "删除原有的菜单关联失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, err
	}

	// 如果有新的菜单权限，则批量插入
	if len(req.Menus) > 0 {
		var authorityMenus []admin_models.AdminSystemAuthorityMenu
		for _, menu := range req.Menus {
			authorityMenus = append(authorityMenus, admin_models.AdminSystemAuthorityMenu{
				AuthorityID: req.Id,
				MenuID:      menu.Id,
			})
		}

		err = l.svcCtx.DB.Create(&authorityMenus).Error
		if err != nil {
			l.logger.Error(model.LogMsg{
				Text: "创建新的菜单关联失败",
				Data: map[string]interface{}{"err": err.Error()},
			})
			return nil, err
		}
	}

	l.logger.Info(model.LogMsg{
		Text: "权限菜单更新成功",
		Data: map[string]interface{}{"authorityId": req.Id, "menuCount": len(req.Menus)},
	})
	return &types.UpdateAuthorityMenuRes{}, nil
}
