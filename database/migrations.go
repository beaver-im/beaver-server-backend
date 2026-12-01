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

// Package database 独立仓自建库迁移：建库 + 后台域本地表 AutoMigrate。
// 拆分前该逻辑在 beaver-server main.go 的 beaver_backend 迁移块中，随仓拆出归位。
package database

import (
	"fmt"
	"regexp"

	"github.com/beaver-im/beaver-server-backend/app/backend_models"
	"github.com/beaver-im/beaver-server-backend/core/coregorm"
)

const backendDBName = "beaver_backend"

// RunMigrations 从 yaml 的 Mysql.DataSource 解析连接信息，
// 建 beaver_backend 库并迁移后台域全部本地表。
func RunMigrations(dataSource string) error {
	m := regexp.MustCompile(`([^@/\s]+@tcp\([^)]+\))/[^?]*`).FindStringSubmatch(dataSource)
	if m == nil {
		return fmt.Errorf("database: 无法解析 Mysql.DataSource: %s", dataSource)
	}
	base := m[1]

	// 连实例建库
	serverDB := coregorm.InitGorm(base + "/?charset=utf8mb4&parseTime=True&loc=Local")
	if err := serverDB.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		backendDBName,
	)).Error; err != nil {
		return fmt.Errorf("database: 创建 %s 失败: %w", backendDBName, err)
	}
	if sqlDB, err := serverDB.DB(); err == nil {
		_ = sqlDB.Close()
	}

	// 迁移后台域本地表
	db := coregorm.InitGorm(base + "/" + backendDBName + "?charset=utf8mb4&parseTime=True&loc=Local")
	return db.AutoMigrate(
		&backend_models.AdminUser{},
		&backend_models.AdminSystemAuthority{},
		&backend_models.AdminSystemAuthorityMenu{},
		&backend_models.AdminSystemAuthorityUser{},
		&backend_models.AdminSystemMenu{},
		&backend_models.AgentKnowledgeSource{},
		&backend_models.AdminModerationCase{},
		&backend_models.AdminOperationLog{},
		&backend_models.AdminSensitiveWord{},
	)
}
