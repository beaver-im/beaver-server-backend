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

package svc

import (
	"github.com/wsrh8888/beaver-server-backend/pkg/core/coregorm"
	"github.com/wsrh8888/beaver-server-backend/pkg/core/coreredis"
	versionPkg "github.com/wsrh8888/beaver-server-backend/pkg/core/version"
	circlecli "github.com/wsrh8888/beaver-server-backend/remote/circle"
	doccli "github.com/wsrh8888/beaver-server-backend/remote/doc"
	momentcli "github.com/wsrh8888/beaver-server-backend/remote/moment"
	opencli "github.com/wsrh8888/beaver-server-backend/remote/open"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/config"
	"github.com/wsrh8888/beaver-server-backend/app/backend_admin/internal/middleware"
	"github.com/wsrh8888/beaver-server-backend/app/backend_models"
	"github.com/wsrh8888/beaver-server-backend/commonconfig"
	aicli "github.com/wsrh8888/beaver-server-backend/remote/ai"
	"github.com/wsrh8888/beaver-server-backend/remote/server"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config     config.Config
	DB         *gorm.DB
	Redis      *redis.Client
	VersionGen *versionPkg.VersionGenerator
	// JwtS2s 由 .api 的 `@server middleware: JwtS2s` 声明接线，goctl 生成 WithMiddlewares 注入。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)

	// 出站 S2S：Load 灌域名，各 remote 包 Init 只灌凭据。
	// logic 直接用包级函数（server.UserListInfo / ai.CreateAgent），svc 不持有任何客户端。
	// fail-closed：A 主体唯一入口没配就别启动，避免运行时把请求打到空地址。
	if c.RemoteProxy.Beaver.BaseURL == "" {
		panic("backend_admin RemoteProxy.Beaver.BaseURL 未配置（A 主体 gateway_api 唯一入口）")
	}

	commonconfig.Load(c.RemoteProxy)
	server.Init(c.RemoteProxy.Beaver.ClientID, c.RemoteProxy.Beaver.ClientSecret)
	aicli.Init(c.RemoteProxy.Ai.ClientID, c.RemoteProxy.Ai.ClientSecret)

	// 装配跨仓对端的 S2S 出站客户端（域名与凭据来自本服务 yaml 的 RemoteProxy 段）：
	// open=开放平台，moment=圈子动态，circle=圈子，doc=在线文档。
	opencli.Init(c.RemoteProxy.Open.ClientID, c.RemoteProxy.Open.ClientSecret)
	momentcli.Init(c.RemoteProxy.Social.ClientID, c.RemoteProxy.Social.ClientSecret)
	circlecli.Init(c.RemoteProxy.Social.ClientID, c.RemoteProxy.Social.ClientSecret)
	doccli.Init(c.RemoteProxy.Doc.ClientID, c.RemoteProxy.Doc.ClientSecret)

	return &ServiceContext{
		Config:     c,
		DB:         mysqlDb,
		Redis:      client,
		VersionGen: versionPkg.NewVersionGenerator(client, mysqlDb),
		JwtS2s:     middleware.NewJwtS2sMiddleware(c).Handle,
	}
}

// RecordOperation 写入管理员操作审计日志（后台域本地表）
func (s *ServiceContext) RecordOperation(operatorID, action, targetType, targetID string, caseID uint64, detail, result, errMsg string) {
	_ = s.DB.Create(&backend_models.AdminOperationLog{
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
