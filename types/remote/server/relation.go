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

// A 主体（beaver-server）核心能力 S2S 出入参类型（relation 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type AddGroupMemberReq struct {
	GroupId    string `json:"group_id,omitempty"`
	UserId     string `json:"user_id,omitempty"`
	OperatedBy string `json:"operated_by,omitempty"`
}

type AddGroupMemberRes struct {
	Added         bool  `json:"added,omitempty"`
	MemberVersion int64 `json:"member_version,omitempty"`
}

type FriendBlockItem struct {
	BlockId       string `json:"block_id,omitempty"`
	UserId        string `json:"user_id,omitempty"`
	BlockedUserId string `json:"blocked_user_id,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
}

type FriendItem struct {
	FriendId       string `json:"friend_id,omitempty"`
	SendUserId     string `json:"send_user_id,omitempty"`
	RevUserId      string `json:"rev_user_id,omitempty"`
	SendUserNotice string `json:"send_user_notice,omitempty"`
	RevUserNotice  string `json:"rev_user_notice,omitempty"`
	Source         string `json:"source,omitempty"`
	IsDeleted      bool   `json:"is_deleted,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type FriendVerifyItem struct {
	VerifyId   string `json:"verify_id,omitempty"`
	SendUserId string `json:"send_user_id,omitempty"`
	RevUserId  string `json:"rev_user_id,omitempty"`
	SendStatus int32  `json:"send_status,omitempty"`
	RevStatus  int32  `json:"rev_status,omitempty"`
	Message    string `json:"message,omitempty"`
	Source     string `json:"source,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

type GetFriendIdsRequest struct {
	UserID string `json:"UserID,omitempty"`
}

type GetFriendIdsResponse struct {
	FriendIds []string `json:"friend_ids,omitempty"`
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
	Id        uint64 `json:"id,omitempty"`
	GroupId   string `json:"group_id,omitempty"`
	Type      int32  `json:"type,omitempty"`
	Title     string `json:"title,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	CreatorId string `json:"creator_id,omitempty"`
	Notice    string `json:"notice,omitempty"`
	Status    int32  `json:"status,omitempty"`
	MuteAll   bool   `json:"mute_all,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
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
	Id                 uint64 `json:"id,omitempty"`
	GroupId            string `json:"group_id,omitempty"`
	UserId             string `json:"user_id,omitempty"`
	Role               int32  `json:"role,omitempty"`
	Status             int32  `json:"status,omitempty"`
	ProhibitionMinutes int32  `json:"prohibition_minutes,omitempty"`
	CreatedAt          string `json:"created_at,omitempty"`
	UpdatedAt          string `json:"updated_at,omitempty"`
}

type ListFriendBlocksReq struct {
	Page          int32  `json:"page,omitempty"`
	PageSize      int32  `json:"page_size,omitempty"`
	UserId        string `json:"user_id,omitempty"`
	BlockedUserId string `json:"blocked_user_id,omitempty"`
	BlockId       string `json:"block_id,omitempty"`
}

type ListFriendBlocksRes struct {
	Total int64              `json:"total,omitempty"`
	List  []*FriendBlockItem `json:"list,omitempty"`
}

type ListFriendVerifiesReq struct {
	Page       int32  `json:"page,omitempty"`
	PageSize   int32  `json:"page_size,omitempty"`
	SendUserId string `json:"send_user_id,omitempty"`
	RevUserId  string `json:"rev_user_id,omitempty"`
	SendStatus int32  `json:"send_status,omitempty"`
	RevStatus  int32  `json:"rev_status,omitempty"`
	StartTime  string `json:"start_time,omitempty"`
	EndTime    string `json:"end_time,omitempty"`
	VerifyId   string `json:"verify_id,omitempty"`
}

type ListFriendVerifiesRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*FriendVerifyItem `json:"list,omitempty"`
}

type ListFriendsReq struct {
	Page       int32  `json:"page,omitempty"`
	PageSize   int32  `json:"page_size,omitempty"`
	UserId     string `json:"user_id,omitempty"`
	PeerUserId string `json:"peer_user_id,omitempty"`
	IsDeleted  *bool  `json:"is_deleted,omitempty"`
	StartTime  string `json:"start_time,omitempty"`
	EndTime    string `json:"end_time,omitempty"`
	RelationId string `json:"relation_id,omitempty"`
}

type ListFriendsRes struct {
	Total int64         `json:"total,omitempty"`
	List  []*FriendItem `json:"list,omitempty"`
}

type ListGroupMembersReq struct {
	GroupId  string `json:"group_id,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
	Role     int32  `json:"role,omitempty"`
	Status   int32  `json:"status,omitempty"`
}

type ListGroupMembersRes struct {
	Total int64              `json:"total,omitempty"`
	List  []*GroupMemberItem `json:"list,omitempty"`
}

type ListGroupsReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Type     int32  `json:"type,omitempty"`
	Keywords string `json:"keywords,omitempty"`
	Id       uint64 `json:"id,omitempty"`
	GroupId  string `json:"group_id,omitempty"`
}

type ListGroupsRes struct {
	Total int64        `json:"total,omitempty"`
	List  []*GroupItem `json:"list,omitempty"`
}

type RemoveGroupMemberReq struct {
	GroupId    string `json:"group_id,omitempty"`
	UserId     string `json:"user_id,omitempty"`
	OperatedBy string `json:"operated_by,omitempty"`
	Kick       bool   `json:"kick,omitempty"`
}

type RemoveGroupMemberRes struct {
	MemberVersion int64 `json:"member_version,omitempty"`
}

type UpdateFriendBlocksReq struct {
	BlockIds []string `json:"block_ids,omitempty"`
	Action   int32    `json:"action,omitempty"`
}

type UpdateFriendBlocksRes struct {
	AffectedCount int64 `json:"affected_count,omitempty"`
}

type UpdateFriendVerifiesReq struct {
	VerifyIds []string `json:"verify_ids,omitempty"`
	Action    int32    `json:"action,omitempty"`
}

type UpdateFriendVerifiesRes struct {
	AffectedCount int64 `json:"affected_count,omitempty"`
}

type UpdateFriendsReq struct {
	RelationIds []string `json:"relation_ids,omitempty"`
	Action      int32    `json:"action,omitempty"`
}

type UpdateFriendsRes struct {
	AffectedCount int64 `json:"affected_count,omitempty"`
}

type UpdateGroupMemberReq struct {
	Id          uint64 `json:"id,omitempty"`
	Role        *int32 `json:"role,omitempty"`
	MuteMinutes *int32 `json:"mute_minutes,omitempty"`
}

type UpdateGroupMemberRes struct{}

type UpdateGroupReq struct {
	Id      uint64 `json:"id,omitempty"`
	Title   string `json:"title,omitempty"`
	Avatar  string `json:"avatar,omitempty"`
	Notice  string `json:"notice,omitempty"`
	Status  int32  `json:"status,omitempty"`
	MuteAll *bool  `json:"mute_all,omitempty"`
}

type UpdateGroupRes struct{}
