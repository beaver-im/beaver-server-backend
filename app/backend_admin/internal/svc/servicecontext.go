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
	"github.com/wsrh8888/beaver-backend/app/backend_admin/internal/config"
	"github.com/wsrh8888/beaver-backend/app/backend_models"
	circlecli "beaver/remote/circle"
	doccli "beaver/remote/doc"
	momentcli "beaver/remote/moment"
	opencli "beaver/remote/open"
	aicli "github.com/wsrh8888/beaver-backend/remote/ai"
	"github.com/wsrh8888/beaver-backend/remote/server"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	versionPkg "beaver/core/version"

	"github.com/go-redis/redis"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config      config.Config
	DB          *gorm.DB
	Redis       *redis.Client
	VersionGen  *versionPkg.VersionGenerator
	UserRpc     coreUser
	AuthRpc     coreAuth
	FileRpc     coreFile
	PlatformRpc corePlatform
	// AiRpc AI 服务（beaver-ai 独立仓）S2S 客户端；跨仓禁止 etcd gRPC 直连。
	AiRpc aicli.Ai
	FriendRpc   coreFriend
	GroupRpc    coreGroup
	ChatRpc     coreChat
	EmojiRpc    coreEmoji
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)

	// 对 A 主体核心能力的全部依赖统一走 S2S（datasync_api /internal/*）。
	// 单一 client 实例同时满足 coreUser/coreAuth/coreFile/corePlatform/coreFriend/
	// coreGroup/coreChat/coreEmoji 八个窄接口；未配置 Server 端点时为 nil，调用即报错。
	core := server.New(c.Server)

	// 装配跨仓对端的 S2S 出站客户端（域名与凭据来自本服务 yaml）：
	// open=开放接口服务，moment=圈子动态服务，circle=圈子服务，doc=在线文档服务。
	opencli.Init(c.Open.ClientID, c.Open.ClientSecret, c.Open.BaseURL)
	momentcli.Init(c.Moment.ClientID, c.Moment.ClientSecret, c.Moment.BaseURL)
	circlecli.Init(c.Circle.ClientID, c.Circle.ClientSecret, c.Circle.BaseURL)
	doccli.Init(c.Doc.ClientID, c.Doc.ClientSecret, c.Doc.BaseURL)

	return &ServiceContext{
		Config:      c,
		DB:          mysqlDb,
		Redis:       client,
		VersionGen:  versionPkg.NewVersionGenerator(client, mysqlDb),
		UserRpc:     core,
		AuthRpc:     core,
		FileRpc:     core,
		PlatformRpc: core,
		AiRpc:       aicli.NewAi(c.Ai),
		FriendRpc:   core,
		GroupRpc:    core,
		ChatRpc:     core,
		EmojiRpc:    core,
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
