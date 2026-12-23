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

package config

import (
	"github.com/beaver-im/beaver-server-admin/commonconfig"
	"github.com/beaver-im/beaver-server-admin/utils/s2s"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Etcd  commonconfig.EtcdConf
	Mysql struct {
		DataSource string
	}
	Redis struct {
		Addr     string
		Password string
		Db       int
	}
	// RemoteProxy 唯一出站注册表：Beaver 是 A 主体各域内网直连，其余为其它团队。
	// 队内多进程、etcd 不在此登记；remote/server 按域直连地址拼 /beaver/api/... 路径。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// Auth 管理员票有效期（秒），签发与验签密钥归 auth_api / 网关。
	Auth commonconfig.AuthConfigs `json:",optional"`
	// TicketVerify 外部票公钥（auth_api JWKS）：只验签，不签发。
	TicketVerify struct {
		Issuer     string `json:",optional"`
		JWKS       string `json:",optional"`
		JWKSFile   string `json:",optional"`
		JWKSURL    string `json:",optional"`
		RefreshSec int    `json:",optional"`
	} `json:",optional"`
	// Assertion 北向：用 JWKS 验网关 ES256 断言（iss + kid）。
	Assertion commonconfig.AssertionVerify `json:",optional"`
	// S2S 入站机器票：东西向本团队凭据（受众 admin:internal）。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]s2s.ClientEntry `json:",optional"`
	}
}
