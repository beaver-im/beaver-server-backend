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
 */

package main

import (
	"flag"
	"fmt"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/config"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/handler"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/commonconfig"
	"github.com/beaver-im/beaver-server-admin/common/etcd"
	"github.com/beaver-im/beaver-server-admin/database"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/admin.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	beaverlog.InitFromConf(c.RestConf.ServiceConf)

	// 自建库迁移：beaver_admin 库 + 后台域本地表（拆分前由 beaver-server 统一迁移）
	if err := database.RunMigrations(c.Mysql.DataSource); err != nil {
		panic(fmt.Sprintf("beaver_admin 迁移失败: %v", err))
	}

	// CORS 由 gateway_api 统一承担：网关对所有路由都写了 Access-Control-*，并自行短路 OPTIONS 预检。
	// 本服务若再开 rest.WithCors()，网关透传上游头时是 Add 而非 Set，响应会出现两个
	// Access-Control-Allow-Origin（"*, *"），浏览器直接判定跨域失败，故此处不再设置。
	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	handler.RegisterHandlers(server, ctx)

	etcd.DeliveryAddress(c.Etcd.Addrs(), c.Etcd.User, c.Etcd.Pass, commonconfig.HTTPDiscoveryName(c.Name), fmt.Sprintf("%s:%d", c.Host, c.Port))

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
