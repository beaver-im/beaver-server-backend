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

// A 主体（beaver-server）核心能力 S2S 出入参类型（account 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

// 用户类型（UserCreateReq.UserType）：与核心 user 域约定值一致。
const (
	UserTypeNormal  int32 = 1 // 普通用户
	UserTypeBot     int32 = 2 // Bot 机器人（外接/推送机器人），工号前缀 B
	UserTypeDigital int32 = 3 // Agent 数字伙伴（智能体），工号前缀 A
)

type CreateCredentialReq struct {
	UserID   string `json:"userId,omitempty"`
	Password string `json:"password,omitempty"`
}

type CreateCredentialRes struct {
	Success bool `json:"success,omitempty"`
}

type DeleteUsersReq struct {
	UserIDs []string `json:"userIds,omitempty"`
}

type DeleteUsersRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type ListUserDevicesReq struct {
	UserID string `json:"userId,omitempty"`
}

type ListUserDevicesRes struct {
	List []*UserDeviceItem `json:"list,omitempty"`
}

type ListUsersReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	Email    string `json:"email,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Source   int32  `json:"source,omitempty"`
	UserID   string `json:"userId,omitempty"`
	Keyword  string `json:"keyword,omitempty"`
	UserType int32  `json:"userType,omitempty"`
}

type ListUsersRes struct {
	Total int64       `json:"total,omitempty"`
	List  []*UserInfo `json:"list,omitempty"`
}

type ResetPasswordReq struct {
	UserID      string `json:"userId,omitempty"`
	NewPassword string `json:"newPassword,omitempty"`
}

type ResetPasswordRes struct {
	Success bool `json:"success,omitempty"`
}

type SearchUserReq struct {
	Keyword string `json:"keyword,omitempty"`
	Type    string `json:"type,omitempty"`
}

type SearchUserRes struct {
	UserInfo *UserInfo `json:"userInfo,omitempty"`
}

type UpdateUsersReq struct {
	UserIDs       []string `json:"userIds,omitempty"`
	PatchNickName *string  `json:"patchNickName,omitempty"`
	PatchEmail    *string  `json:"patchEmail,omitempty"`
	PatchAvatar   *string  `json:"patchAvatar,omitempty"`
	PatchAbstract *string  `json:"patchAbstract,omitempty"`
}

type UpdateUsersRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type UpdateUsersStatusReq struct {
	UserIDs []string `json:"userIds,omitempty"`
	Status  int32    `json:"status,omitempty"`
}

type UpdateUsersStatusRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type UserCreateReq struct {
	Phone    string `json:"phone,omitempty"`
	Source   int32  `json:"source,omitempty"`
	Email    string `json:"email,omitempty"`
	NickName string `json:"nickName,omitempty"`
	UserType int32  `json:"userType,omitempty"`
	Abstract string `json:"abstract,omitempty"`
}

type UserCreateRes struct {
	UserID string `json:"userId,omitempty"`
}

type UserDeviceItem struct {
	DeviceID        string `json:"deviceId,omitempty"`
	DeviceType      string `json:"deviceType,omitempty"`
	DeviceOS        string `json:"deviceOs,omitempty"`
	DeviceModel     string `json:"deviceModel,omitempty"`
	DeviceOSVersion string `json:"deviceOsVersion,omitempty"`
	DeviceName      string `json:"deviceName,omitempty"`
	LastLoginTime   string `json:"lastLoginTime,omitempty"`
	LastLoginIP     string `json:"lastLoginIp,omitempty"`
	IsOnline        bool   `json:"isOnline,omitempty"`
}

type UserInfo struct {
	UserID    string `json:"userId,omitempty"`
	NickName  string `json:"nickName,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"userType,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type UserInfoReq struct {
	UserID string `json:"userId,omitempty"`
}

type UserInfoRes struct {
	UserInfo *UserInfo `json:"userInfo,omitempty"`
}

type UserListInfoReq struct {
	UserIDList     []string `json:"userIdList,omitempty"`
	SinceTimestamp int64    `json:"sinceTimestamp,omitempty"`
}

type UserListInfoRes struct {
	UserInfo map[string]*UserInfo `json:"userInfo,omitempty"`
}

type UserUpdateDisplayReq struct {
	UserID   string `json:"userId,omitempty"`
	NickName string `json:"nickName,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
}

type UserUpdateDisplayRes struct {
	Version int64 `json:"version,omitempty"`
}

type VerifyPasswordReq struct {
	UserID   string `json:"userId,omitempty"`
	Password string `json:"password,omitempty"`
}

type VerifyPasswordRes struct {
	Valid bool `json:"valid,omitempty"`
}
