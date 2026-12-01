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

// Package main beaver-backend 独立仓数据库初始化入口。
//
// 用法：go run main.go -db
//
// 对齐 beaver-server/main.go：本仓只负责自己的库 beaver_backend，
// 只做建库与本域表结构初始化，不承载任何业务启停逻辑。
package main

import (
	"flag"
	"fmt"

	"github.com/beaver-im/beaver-server-backend/database"
)

const backendDSN = "root:123456@tcp(127.0.0.1:3306)/beaver_backend?charset=utf8mb4&parseTime=True&loc=Local"

type Options struct {
	DB bool
}

// go run main.go -db
func main() {
	var opt Options
	flag.BoolVar(&opt.DB, "db", false, "初始化 beaver_backend 库表")
	flag.Parse()

	if !opt.DB {
		return
	}

	// 复用本仓 database.RunMigrations：建库 + 按 backend_models 全量 AutoMigrate。
	if err := database.RunMigrations(backendDSN); err != nil {
		fmt.Printf("beaver_backend 表结构生成失败: %v\n", err)
		return
	}
	fmt.Println("beaver_backend 表结构生成成功")
	fmt.Println("所有库表结构生成完成")
}
