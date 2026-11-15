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

package main

import (
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/config"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/handler"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/middleware"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/wsrh8888/beaver-server-backend/database"
	"beaver/common/etcd"
	"beaver/utils/beaverlog"
	"flag"
	"fmt"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/backend.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	beaverlog.InitFromConf(c.RestConf.ServiceConf)

	// 自建库迁移：beaver_backend 库 + 后台域本地表（拆分前由 beaver-server 统一迁移）
	if err := database.RunMigrations(c.Mysql.DataSource); err != nil {
		panic(fmt.Sprintf("beaver_backend 迁移失败: %v", err))
	}

	// CORS：管理端前端为独立域名，需要放行自定义头（Token / deviceId / Uuid）。
	server := rest.MustNewServer(c.RestConf, rest.WithCors(), rest.WithCorsHeaders("Uuid", "Deviceid"))
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	// 管理端鉴权收敛在本服务内：原独立网关（gateway_admin）已下线，
	// 这里自行解析 JWT、校验登录态，并把管理员 ID 写入 Beaver-User-Id 头。
	server.Use(middleware.NewAdminAuthMiddleware(c.Auth.AccessSecret, c.WhiteList, ctx.Redis))

	handler.RegisterHandlers(server, ctx)

	etcd.DeliveryAddress(c.Etcd, c.Name+"_admin", fmt.Sprintf("%s:%d", c.Host, c.Port))

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
