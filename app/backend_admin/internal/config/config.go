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

package config

import (
	"github.com/beaver-im/beaver-server-backend/commonconfig"
	"github.com/beaver-im/beaver-server-backend/utils/s2s"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Domain string // 对外访问域名（用于生成本地文件完整 URL）
	Etcd   string
	Mysql  struct {
		DataSource string
	}
	Redis struct {
		Addr     string
		Password string
		Db       int
	}
	WhiteList []string //白名单
	BlackList []string //黑名单
	File      struct {
		WhiteList []string
		BlackList []string
		MaxSize   map[string]float64 // 文件大小限制
	}
	// RemoteProxy 唯一出站注册表：Beaver 是 A 主体各域内网直连，其余为其它团队。
	// 队内多进程、etcd 不在此登记；remote/server 按域直连地址拼 /beaver/api/... 路径。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	Auth        struct {
		AccessSecret string
		AccessExpire int
	}
	// Assertion 北向：用 JWKS 验网关 ES256 断言（iss + kid）。
	Assertion commonconfig.AssertionVerify `json:",optional"`
	// S2S 入站机器票：东西向本团队凭据（受众 admin:internal）。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]s2s.ClientEntry `json:",optional"`
	}
	Local struct {
		UploadDir   string // 本地文件上传目录
		ProjectName string // 项目名称，用于文件路径前缀
	}
	Qiniu struct {
		ProjectName string // 项目名称，用于文件路径前缀
		AK          string
		SK          string
		Bucket      string
		Domain      string
		ExpireTime  int64 // 签名URL有效期, 单位：秒
	}
	// Upload 第三平面：asset 发给本平台的产品凭据（beaver-asset_api-{本服务}_api，内网直连换票）。
	Upload struct {
		ClientID     string `json:",optional"`
		ClientSecret string `json:",optional"`
	}
}
