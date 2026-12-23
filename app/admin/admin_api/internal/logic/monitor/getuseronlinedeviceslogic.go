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

package monitor

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	server "github.com/beaver-im/beaver-server-admin/remote/server"
	servertype "github.com/beaver-im/beaver-server-admin/types/remote/server"
)

type GetUserOnlineDevicesLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserOnlineDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserOnlineDevicesLogic {
	return &GetUserOnlineDevicesLogic{
		logger: beaverlog.New("get_user_online_devices", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserOnlineDevicesLogic) GetUserOnlineDevices(req *types.GetUserOnlineDevicesReq) (*types.GetUserOnlineDevicesRes, error) {
	res, err := server.ListUserDevices(l.ctx, nil, &servertype.ListUserDevicesReq{
		UserID: req.UserID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户设备失败",
			Data: map[string]interface{}{"userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}

	list := make([]types.UserOnlineDeviceItem, 0, len(res.List))
	for _, d := range res.List {
		list = append(list, types.UserOnlineDeviceItem{
			DeviceID:        d.DeviceID,
			DeviceType:      d.DeviceType,
			DeviceName:      d.DeviceName,
			DeviceOs:        d.DeviceOS,
			DeviceModel:     d.DeviceModel,
			DeviceOsVersion: d.DeviceOSVersion,
			LastLoginTime:   d.LastLoginTime,
			LastLoginIp:     d.LastLoginIP,
			IsOnline:        d.IsOnline,
		})
	}

	return &types.GetUserOnlineDevicesRes{List: list}, nil
}
