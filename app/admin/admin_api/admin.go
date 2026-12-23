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

package main

import (
	"flag"
	"fmt"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/config"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/handler"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/common/etcd"
	httpMiddleware "github.com/beaver-im/beaver-server-admin/common/middleware/http"
	"github.com/beaver-im/beaver-server-admin/commonconfig"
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

	// CORS 由 gateway_api 统一承担：网关对所有路由都写了 Access-Control-*，并自行短路 OPTIONS 预检。
	// 本服务若再开 rest.WithCors()，网关透传上游头时是 Add 而非 Set，响应会出现两个
	// Access-Control-Allow-Origin（"*, *"），浏览器直接判定跨域失败，故此处不再设置。
	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	server.Use(httpMiddleware.TraceMiddleware)

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	etcd.DeliveryAddress(c.Etcd.Addrs(), c.Etcd.User, c.Etcd.Pass, commonconfig.HTTPDiscoveryName(c.Name), fmt.Sprintf("%s:%d", c.Host, c.Port))

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
