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

package server

// 鉴权中心（auth_api）签发/校验/作废 DTO。audience 取值与 jwts.Audience* 一致，
// 本仓只签 beaver:admin。
const AudienceAdmin = "beaver:admin"

type (
	// IssueTicketReq 唯一外部票签发口：auth 在同一次 Pipeline 内签票并注册会话。
	IssueTicketReq struct {
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
		NickName string `json:"nickName,omitempty"`
		DeviceID string `json:"deviceId,omitempty"`
		Group    string `json:"group,omitempty"` // 互踢维度：管理后台固定传 backend
		TTL      int64  `json:"ttl"`             // 秒
	}

	// IssueTicketRes 签票结果。
	IssueTicketRes struct {
		Token    string `json:"token"`
		SID      string `json:"sid"`
		ExpireAt int64  `json:"expireAt"`
	}

	// VerifySessionReq 校验会话（网关或业务服务验证外部票后调用）。
	VerifySessionReq struct {
		SID      string `json:"sid"`
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
	}

	// VerifySessionRes 会话校验结果；valid=false 即已失效。
	VerifySessionRes struct {
		Valid bool   `json:"valid"`
		Slot  string `json:"slot,omitempty"`
	}

	// RevokeSessionReq 作废会话：deviceId 非空=只踢该设备；空=该用户全端下线。
	RevokeSessionReq struct {
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
		DeviceID string `json:"deviceId,omitempty"`
	}

	// RevokeSessionRes 作废回包（无业务字段）。
	RevokeSessionRes struct{}
)
