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

package open

import (
	"context"
	"errors"
	"fmt"

	"github.com/beaver-im/beaver-server-backend/commonconfig"
	remotetype "github.com/beaver-im/beaver-server-backend/types/remote"
	"github.com/beaver-im/beaver-server-backend/utils/ajax"
)

// GetToken 用 client_credentials 换一次出站令牌，返回 access_token 与有效期（秒，0 表示对端没给）。
//
// 换票是 beaver-open 的一个独立接口，地址和表单都在这里，调用方只管拿票。
func GetToken(ctx context.Context, clientID, clientSecret string) (string, int, error) {
	// 换票走 open 的公开面 auth_public/v1/token（client_credentials，无需入站票）：
	// JSON body 用 lowerCamel，响应套 {code,msg,result} 信封，由 ajax.Post 拆信封并判 code。
	out, err := ajax.Post[remotetype.MachineTokenRes](ctx, commonconfig.OpenUrl, "/beaver-open/api/open/auth_public/v1/token", nil,
		remotetype.MachineTokenReq{ClientID: clientID, ClientSecret: clientSecret})
	if err != nil {
		return "", 0, fmt.Errorf("换票失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("换票响应缺少 accessToken")
	}
	return out.AccessToken, out.ExpiresIn, nil
}
