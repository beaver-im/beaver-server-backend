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

package svc

import (
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/config"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/middleware"
	"github.com/beaver-im/beaver-server-backend/app/backend_models"
	"github.com/beaver-im/beaver-server-backend/commonconfig"
	"github.com/beaver-im/beaver-server-backend/core/coregorm"
	"github.com/beaver-im/beaver-server-backend/core/coreredis"
	versionPkg "github.com/beaver-im/beaver-server-backend/core/version"
	aicli "github.com/beaver-im/beaver-server-backend/remote/ai"
	circlecli "github.com/beaver-im/beaver-server-backend/remote/circle"
	doccli "github.com/beaver-im/beaver-server-backend/remote/doc"
	momentcli "github.com/beaver-im/beaver-server-backend/remote/moment"
	observabilitycli "github.com/beaver-im/beaver-server-backend/remote/observability"
	opencli "github.com/beaver-im/beaver-server-backend/remote/open"
	"github.com/beaver-im/beaver-server-backend/remote/server"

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

	// 出站 S2S：Load 解析层级注册表并灌各域地址，remote 包 Init 只灌密钥。
	// logic 直接用包级函数（server.UserListInfo / ai.CreateAgent），svc 不持有任何客户端。
	commonconfig.Load(c.RemoteProxy)

	// fail-closed：backend 用到 A 主体全部六域，解析后地址缺一就别启动。
	// 在 Load 之后校验：出站地址由 Load 从 RemoteProxy 显式配置灌入。
	beaverAddrs := []struct{ name, addr string }{
		{"Account", commonconfig.BeaverAccountUrl},
		{"Relation", commonconfig.BeaverRelationUrl},
		{"Message", commonconfig.BeaverMessageUrl},
		{"Asset", commonconfig.BeaverAssetUrl},
		{"Notification", commonconfig.BeaverNotificationUrl},
		{"Platform", commonconfig.BeaverPlatformUrl},
	}
	for _, it := range beaverAddrs {
		if it.addr == "" {
			panic("backend_admin RemoteProxy.Beaver.Services." + it.name + " 未配置或未发现（A 主体该域 api 地址）")
		}
	}

	server.Init(c.Name+"_api", commonconfig.TeamSecret("beaver"))
	aicli.Init(c.Name+"_api", commonconfig.TeamSecret("ai"))

	// 装配跨仓对端的 S2S 出站客户端（密钥来自本服务 yaml 的 RemoteProxy 团队子键）：
	// open=开放平台，moment=圈子动态，circle=圈子，doc=在线文档。
	opencli.Init(c.Name+"_api", commonconfig.TeamSecret("open"))
	momentcli.Init(c.Name+"_api", commonconfig.TeamSecret("social"))
	circlecli.Init(c.Name+"_api", commonconfig.TeamSecret("social"))
	doccli.Init(c.Name+"_api", commonconfig.TeamSecret("doc"))
	observabilitycli.Init(c.Name+"_api", commonconfig.TeamSecret("observability"))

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
