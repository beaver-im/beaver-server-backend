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

// A 主体（beaver-server）核心能力 S2S 出入参类型（relation 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type AddGroupMemberReq struct {
	GroupID    string `json:"groupId,omitempty"`
	UserID     string `json:"userId,omitempty"`
	OperatedBy string `json:"operatedBy,omitempty"`
}

type AddGroupMemberRes struct {
	Added         bool  `json:"added,omitempty"`
	MemberVersion int64 `json:"memberVersion,omitempty"`
}

type FriendBlockItem struct {
	BlockID       string `json:"blockId,omitempty"`
	UserID        string `json:"userId,omitempty"`
	BlockedUserID string `json:"blockedUserId,omitempty"`
	CreatedAt     string `json:"createdAt,omitempty"`
}

type FriendItem struct {
	FriendID       string `json:"friendId,omitempty"`
	SendUserID     string `json:"sendUserId,omitempty"`
	RevUserID      string `json:"revUserId,omitempty"`
	SendUserNotice string `json:"sendUserNotice,omitempty"`
	RevUserNotice  string `json:"revUserNotice,omitempty"`
	Source         string `json:"source,omitempty"`
	IsDeleted      bool   `json:"isDeleted,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
}

type FriendVerifyItem struct {
	VerifyID   string `json:"verifyId,omitempty"`
	SendUserID string `json:"sendUserId,omitempty"`
	RevUserID  string `json:"revUserId,omitempty"`
	SendStatus int32  `json:"sendStatus,omitempty"`
	RevStatus  int32  `json:"revStatus,omitempty"`
	Message    string `json:"message,omitempty"`
	Source     string `json:"source,omitempty"`
	CreatedAt  string `json:"createdAt,omitempty"`
	UpdatedAt  string `json:"updatedAt,omitempty"`
}

type GetFriendIdsRequest struct {
	UserID string `json:"UserID,omitempty"`
}

type GetFriendIdsResponse struct {
	FriendIDs []string `json:"friendIds,omitempty"`
}

type GetGroupsListByIdsReq struct {
	GroupIDs []string `json:"groupIDs,omitempty"`
	Since    int64    `json:"since,omitempty"`
}

type GetGroupsListByIdsRes struct {
	Groups []*GroupListById `json:"groups,omitempty"`
}

type GetUserGroupIDsReq struct {
	UserID string `json:"userID,omitempty"`
}

type GetUserGroupIDsRes struct {
	GroupIDs []string `json:"groupIDs,omitempty"`
}

type GroupItem struct {
	ID        uint64 `json:"id,omitempty"`
	GroupID   string `json:"groupId,omitempty"`
	Type      int32  `json:"type,omitempty"`
	Title     string `json:"title,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	CreatorID string `json:"creatorId,omitempty"`
	Notice    string `json:"notice,omitempty"`
	Status    int32  `json:"status,omitempty"`
	MuteAll   bool   `json:"muteAll,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type GroupListById struct {
	GroupID     string `json:"groupID,omitempty"`
	Name        string `json:"name,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
	Description string `json:"description,omitempty"`
	Version     int64  `json:"version,omitempty"`
	CreatedAt   int64  `json:"createdAt,omitempty"`
	UpdatedAt   int64  `json:"updatedAt,omitempty"`
}

type GroupMemberItem struct {
	ID                 uint64 `json:"id,omitempty"`
	GroupID            string `json:"groupId,omitempty"`
	UserID             string `json:"userId,omitempty"`
	Role               int32  `json:"role,omitempty"`
	Status             int32  `json:"status,omitempty"`
	ProhibitionMinutes int32  `json:"prohibitionMinutes,omitempty"`
	CreatedAt          string `json:"createdAt,omitempty"`
	UpdatedAt          string `json:"updatedAt,omitempty"`
}

type ListFriendBlocksReq struct {
	Page          int32  `json:"page,omitempty"`
	PageSize      int32  `json:"pageSize,omitempty"`
	UserID        string `json:"userId,omitempty"`
	BlockedUserID string `json:"blockedUserId,omitempty"`
	BlockID       string `json:"blockId,omitempty"`
}

type ListFriendBlocksRes struct {
	Total int64              `json:"total,omitempty"`
	List  []*FriendBlockItem `json:"list,omitempty"`
}

type ListFriendVerifiesReq struct {
	Page       int32  `json:"page,omitempty"`
	PageSize   int32  `json:"pageSize,omitempty"`
	SendUserID string `json:"sendUserId,omitempty"`
	RevUserID  string `json:"revUserId,omitempty"`
	SendStatus int32  `json:"sendStatus,omitempty"`
	RevStatus  int32  `json:"revStatus,omitempty"`
	StartTime  string `json:"startTime,omitempty"`
	EndTime    string `json:"endTime,omitempty"`
	VerifyID   string `json:"verifyId,omitempty"`
}

type ListFriendVerifiesRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*FriendVerifyItem `json:"list,omitempty"`
}

type ListFriendsReq struct {
	Page       int32  `json:"page,omitempty"`
	PageSize   int32  `json:"pageSize,omitempty"`
	UserID     string `json:"userId,omitempty"`
	PeerUserID string `json:"peerUserId,omitempty"`
	IsDeleted  *bool  `json:"isDeleted,omitempty"`
	StartTime  string `json:"startTime,omitempty"`
	EndTime    string `json:"endTime,omitempty"`
	RelationID string `json:"relationId,omitempty"`
}

type ListFriendsRes struct {
	Total int64         `json:"total,omitempty"`
	List  []*FriendItem `json:"list,omitempty"`
}

type ListGroupMembersReq struct {
	GroupID  string `json:"groupId,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	Role     int32  `json:"role,omitempty"`
	Status   int32  `json:"status,omitempty"`
}

type ListGroupMembersRes struct {
	Total int64              `json:"total,omitempty"`
	List  []*GroupMemberItem `json:"list,omitempty"`
}

type ListGroupsReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Type     int32  `json:"type,omitempty"`
	Keywords string `json:"keywords,omitempty"`
	ID       uint64 `json:"id,omitempty"`
	GroupID  string `json:"groupId,omitempty"`
}

type ListGroupsRes struct {
	Total int64        `json:"total,omitempty"`
	List  []*GroupItem `json:"list,omitempty"`
}

type RemoveGroupMemberReq struct {
	GroupID    string `json:"groupId,omitempty"`
	UserID     string `json:"userId,omitempty"`
	OperatedBy string `json:"operatedBy,omitempty"`
	Kick       bool   `json:"kick,omitempty"`
}

type RemoveGroupMemberRes struct {
	MemberVersion int64 `json:"memberVersion,omitempty"`
}

type UpdateFriendBlocksReq struct {
	BlockIDs []string `json:"blockIds,omitempty"`
	Action   int32    `json:"action,omitempty"`
}

type UpdateFriendBlocksRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type UpdateFriendVerifiesReq struct {
	VerifyIDs []string `json:"verifyIds,omitempty"`
	Action    int32    `json:"action,omitempty"`
}

type UpdateFriendVerifiesRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type UpdateFriendsReq struct {
	RelationIDs []string `json:"relationIds,omitempty"`
	Action      int32    `json:"action,omitempty"`
}

type UpdateFriendsRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type UpdateGroupMemberReq struct {
	ID          uint64 `json:"id,omitempty"`
	Role        *int32 `json:"role,omitempty"`
	MuteMinutes *int32 `json:"muteMinutes,omitempty"`
}

type UpdateGroupMemberRes struct{}

type UpdateGroupReq struct {
	ID      uint64 `json:"id,omitempty"`
	Title   string `json:"title,omitempty"`
	Avatar  string `json:"avatar,omitempty"`
	Notice  string `json:"notice,omitempty"`
	Status  int32  `json:"status,omitempty"`
	MuteAll *bool  `json:"muteAll,omitempty"`
}

type UpdateGroupRes struct{}
