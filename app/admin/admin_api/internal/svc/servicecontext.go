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

package svc

import (
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/config"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/middleware"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_models"
	"github.com/beaver-im/beaver-server-admin/commonconfig"
	"github.com/beaver-im/beaver-server-admin/core/coregorm"
	"github.com/beaver-im/beaver-server-admin/core/coreredis"
	versionPkg "github.com/beaver-im/beaver-server-admin/core/version"
	agentcli "github.com/beaver-im/beaver-server-admin/remote/agent"
	circlecli "github.com/beaver-im/beaver-server-admin/remote/circle"
	doccli "github.com/beaver-im/beaver-server-admin/remote/doc"
	momentcli "github.com/beaver-im/beaver-server-admin/remote/moment"
	observabilitycli "github.com/beaver-im/beaver-server-admin/remote/observability"
	opencli "github.com/beaver-im/beaver-server-admin/remote/open"
	"github.com/beaver-im/beaver-server-admin/remote/server"
	"github.com/beaver-im/beaver-server-admin/utils/jwts"

	"time"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config     config.Config
	DB         *gorm.DB
	Redis      *redis.Client
	VersionGen     *versionPkg.VersionGenerator
	TicketVerifier *jwts.Verifier
	// JwtS2s 由 .api 的 `@server middleware: JwtS2s` 声明接线，goctl 生成 WithMiddlewares 注入。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	verifier, err := jwts.NewVerifier(c.TicketVerify.Issuer, c.TicketVerify.JWKS, c.TicketVerify.JWKSFile, c.TicketVerify.JWKSURL, time.Duration(c.TicketVerify.RefreshSec)*time.Second)
	if err != nil {
		panic("外部票公钥装配失败: " + err.Error())
	}
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)

	// 出站 S2S：Load 解析层级注册表并灌各域地址，remote 包 Init 只灌密钥。
	// logic 直接用包级函数（server.UserListInfo / agent.CreateAgent），svc 不持有任何客户端。
	commonconfig.Load(c.RemoteProxy)

	// fail-closed：admin 用到 A 主体全部六域，解析后地址缺一就别启动。
	beaverAddrs := []struct{ name, addr string }{
		{"account", commonconfig.BeaverAccountUrl},
		{"relation", commonconfig.BeaverRelationUrl},
		{"message", commonconfig.BeaverMessageUrl},
		{"asset", commonconfig.BeaverAssetUrl},
		{"notification", commonconfig.BeaverNotificationUrl},
		{"platform", commonconfig.BeaverPlatformUrl},
	}
	for _, it := range beaverAddrs {
		if it.addr == "" {
			panic("admin_api RemoteProxy." + it.name + " 未配置或未发现（A 主体该域地址）")
		}
	}

	server.Init(c.Name)
	agentcli.Init(c.Name, c.RemoteProxy.Agent.ClientSecret)
	opencli.Init(c.Name, c.RemoteProxy.Open.ClientSecret)
	momentcli.Init(c.Name, c.RemoteProxy.Social.ClientSecret)
	circlecli.Init(c.Name, c.RemoteProxy.Social.ClientSecret)
	doccli.Init(c.Name, c.RemoteProxy.Doc.ClientSecret)
	observabilitycli.Init(c.Name, c.RemoteProxy.Observability.ClientSecret)

	return &ServiceContext{
		Config:     c,
		DB:         mysqlDb,
		Redis:      client,
		VersionGen:     versionPkg.NewVersionGenerator(client, mysqlDb),
		TicketVerifier: verifier,
		JwtS2s:         middleware.NewJwtS2sMiddleware(c).Handle,
	}
}

// RecordOperation 写入管理员操作审计日志（后台域本地表）
func (s *ServiceContext) RecordOperation(operatorID, action, targetType, targetID string, caseID uint64, detail, result, errMsg string) {
	_ = s.DB.Create(&admin_models.AdminOperationLog{
		OperatorID:   operatorID,
		Action:       action,
		TargetType:   targetType,
		TargetID:     targetID,
		CaseID:       caseID,
		Detail:       detail,
		Result:       result,
		ErrorMessage: errMsg,
	}).Error
}
