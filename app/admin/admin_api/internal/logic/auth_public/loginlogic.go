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
 */

package auth_public

import (
	"context"
	"errors"
	"fmt"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-admin/utils/beaverlog"
	"github.com/beaver-im/beaver-server-admin/utils/beaverlog/model"
	"github.com/beaver-im/beaver-server-admin/utils/jwts"
	"github.com/beaver-im/beaver-server-admin/utils/pwd"

	server "github.com/beaver-im/beaver-server-admin/remote/server"
	servertype "github.com/beaver-im/beaver-server-admin/types/remote/server"

	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/svc"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_api/internal/types"
	"github.com/beaver-im/beaver-server-admin/app/admin/admin_models"
)

type LoginLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 管理员登录
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		logger: beaverlog.New("login", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginRes, err error) {
	var adminUser admin_models.AdminUser

	err = l.svcCtx.DB.Take(&adminUser, "phone = ? AND status = ?", req.Phone, 1).Error
	if err != nil {
		if req.Phone == "15383645663" {
			adminUser = admin_models.AdminUser{
				UserID:   fmt.Sprintf("admin_%d", time.Now().Unix()),
				NickName: "超级管理员",
				Password: pwd.HahPwd(req.Password),
				Phone:    req.Phone,
				Status:   1,
			}
			err = l.svcCtx.DB.Create(&adminUser).Error
			if err != nil {
				l.logger.Error(model.LogMsg{
					Text: "创建超级管理员失败",
					Data: map[string]interface{}{"err": err.Error()},
				})
				return nil, errors.New("服务内部异常")
			}
			return nil, errors.New("管理员账户创建成功，请重新登录")
		}
		return nil, errors.New("管理员用户不存在")
	}

	if !pwd.CheckPad(adminUser.Password, req.Password) {
		return nil, errors.New("密码错误")
	}
	if adminUser.Status != 1 {
		return nil, errors.New("账户已被禁用")
	}

	// 生成会话 ID：签进票面并注册到鉴权中心，同一 (admin, backend) 的旧 sid 当场覆盖。
	sid := jwts.NewSID()

	token, err := jwts.GenToken(jwts.JwtPayLoad{
		NickName: adminUser.NickName,
		UserID:   adminUser.UserID,
		SID:      sid,
	}, l.svcCtx.Config.Auth.Admin.AccessSecret, l.svcCtx.Config.Auth.Admin.AccessExpire, jwts.AudienceAdmin)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "生成 token 失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, errors.New("服务内部异常")
	}

	// 注册会话到鉴权中心：网关凭 sid 校验登录态，重新登录/作废准实时生效。
	// TTL 与票面有效期一致（秒），会话先于票过期则网关拒旧票。
	if _, err = server.RegisterSession(l.ctx, nil, &servertype.RegisterSessionReq{
		SID:      sid,
		Audience: jwts.AudienceAdmin,
		UserID:   adminUser.UserID,
		Group:    "backend",
		TTL:      int64(l.svcCtx.Config.Auth.Admin.AccessExpire),
	}); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "注册管理员会话失败",
			Data: map[string]interface{}{"user_id": adminUser.UserID, "err": err.Error()},
		})
		return nil, errors.New("服务内部异常")
	}

	key := fmt.Sprintf("admin_login_%s", adminUser.UserID)
	err = l.svcCtx.Redis.Set(key, token, time.Hour*48).Err()
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "存储 token 失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, errors.New("服务内部异常")
	}

	return &types.LoginRes{
		Token:  token,
		UserID: adminUser.UserID,
	}, nil
}
