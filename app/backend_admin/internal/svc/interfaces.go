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

// Code generated; DO NOT EDIT BY HAND.
//
// 核心依赖窄接口：backend_admin 对 A 主体各核心服务的实际用量集合。
// remote/server.Client 单实例（S2S 出站）即可满足全部接口，logic 调用点零改动。

package svc

import (
	"context"

	accttypes "beaver/app/account/account_rpc/types"
	chat_rpc "beaver/app/message/message_rpc/types/chat_rpc"
	assettypes "beaver/app/asset/asset_rpc/types"
	"beaver/app/relation/relation_rpc/types"
	platform_rpc "beaver/app/platform/platform_rpc/types/platform_rpc"
)

// coreUser 是 backend_admin 对 UserRpc 的窄依赖。
type coreUser interface {
	DeleteUsers(ctx context.Context, in *accttypes.DeleteUsersReq) (*accttypes.DeleteUsersRes, error)
	ListUsers(ctx context.Context, in *accttypes.ListUsersReq) (*accttypes.ListUsersRes, error)
	UpdateUsers(ctx context.Context, in *accttypes.UpdateUsersReq) (*accttypes.UpdateUsersRes, error)
	UpdateUsersStatus(ctx context.Context, in *accttypes.UpdateUsersStatusReq) (*accttypes.UpdateUsersStatusRes, error)
	UserCreate(ctx context.Context, in *accttypes.UserCreateReq) (*accttypes.UserCreateRes, error)
	UserListInfo(ctx context.Context, in *accttypes.UserListInfoReq) (*accttypes.UserListInfoRes, error)
}

// coreAuth 是 backend_admin 对 AuthRpc 的窄依赖。
type coreAuth interface {
	CreateCredential(ctx context.Context, in *accttypes.CreateCredentialReq) (*accttypes.CreateCredentialRes, error)
	ListUserDevices(ctx context.Context, in *accttypes.ListUserDevicesReq) (*accttypes.ListUserDevicesRes, error)
	ResetPassword(ctx context.Context, in *accttypes.ResetPasswordReq) (*accttypes.ResetPasswordRes, error)
}

// coreFile 是 backend_admin 对 FileRpc 的窄依赖。
type coreFile interface {
	BatchDeleteFiles(ctx context.Context, in *assettypes.BatchDeleteFilesReq) (*assettypes.BatchDeleteFilesRes, error)
	DeleteFile(ctx context.Context, in *assettypes.DeleteFileReq) (*assettypes.DeleteFileRes, error)
	GetFileById(ctx context.Context, in *assettypes.GetFileByIdReq) (*assettypes.GetFileByIdRes, error)
	GetFileByMd5(ctx context.Context, in *assettypes.GetFileByMd5Req) (*assettypes.GetFileByMd5Res, error)
	GetFileDetail(ctx context.Context, in *assettypes.GetFileDetailReq) (*assettypes.GetFileDetailRes, error)
	GetQiniuUploadToken(ctx context.Context, in *assettypes.GetQiniuUploadTokenReq) (*assettypes.GetQiniuUploadTokenRes, error)
	ListFiles(ctx context.Context, in *assettypes.ListFilesReq) (*assettypes.ListFilesRes, error)
	SaveFile(ctx context.Context, in *assettypes.SaveFileReq) (*assettypes.SaveFileRes, error)
}

// corePlatform 是 backend_admin 对 PlatformRpc 的窄依赖。
type corePlatform interface {
	AdminQueryLogs(ctx context.Context, in *platform_rpc.AdminQueryLogsReq) (*platform_rpc.AdminQueryLogsRes, error)
	CreateApp(ctx context.Context, in *platform_rpc.CreateAppReq) (*platform_rpc.CreateAppRes, error)
	CreateArchitecture(ctx context.Context, in *platform_rpc.CreateArchitectureReq) (*platform_rpc.CreateArchitectureRes, error)
	CreateVersion(ctx context.Context, in *platform_rpc.CreateVersionReq) (*platform_rpc.CreateVersionRes, error)
	CreateWorkbenchApp(ctx context.Context, in *platform_rpc.CreateWorkbenchAppReq) (*platform_rpc.CreateWorkbenchAppRes, error)
	DeleteFeedback(ctx context.Context, in *platform_rpc.DeleteFeedbackReq) (*platform_rpc.DeleteFeedbackRes, error)
	DeleteVersion(ctx context.Context, in *platform_rpc.DeleteVersionReq) (*platform_rpc.DeleteVersionRes, error)
	DeleteWorkbenchApp(ctx context.Context, in *platform_rpc.DeleteWorkbenchAppReq) (*platform_rpc.DeleteWorkbenchAppRes, error)
	GetContentReport(ctx context.Context, in *platform_rpc.GetContentReportReq) (*platform_rpc.GetContentReportRes, error)
	GetFeedback(ctx context.Context, in *platform_rpc.GetFeedbackReq) (*platform_rpc.GetFeedbackRes, error)
	GetWorkbenchApp(ctx context.Context, in *platform_rpc.GetWorkbenchAppReq) (*platform_rpc.GetWorkbenchAppRes, error)
	HandleFeedback(ctx context.Context, in *platform_rpc.HandleFeedbackReq) (*platform_rpc.HandleFeedbackRes, error)
	ListAppVersions(ctx context.Context, in *platform_rpc.ListAppVersionsReq) (*platform_rpc.ListAppVersionsRes, error)
	ListApps(ctx context.Context, in *platform_rpc.ListAppsReq) (*platform_rpc.ListAppsRes, error)
	ListArchitectures(ctx context.Context, in *platform_rpc.ListArchitecturesReq) (*platform_rpc.ListArchitecturesRes, error)
	ListContentReports(ctx context.Context, in *platform_rpc.ListContentReportsReq) (*platform_rpc.ListContentReportsRes, error)
	ListFeedback(ctx context.Context, in *platform_rpc.ListFeedbackReq) (*platform_rpc.ListFeedbackRes, error)
	ListReleasePolicies(ctx context.Context, in *platform_rpc.ListReleasePoliciesReq) (*platform_rpc.ListReleasePoliciesRes, error)
	ListVersions(ctx context.Context, in *platform_rpc.ListVersionsReq) (*platform_rpc.ListVersionsRes, error)
	ListWorkbenchApps(ctx context.Context, in *platform_rpc.ListWorkbenchAppsReq) (*platform_rpc.ListWorkbenchAppsRes, error)
	UpdateArchitecture(ctx context.Context, in *platform_rpc.UpdateArchitectureReq) (*platform_rpc.UpdateArchitectureRes, error)
	UpdateContentReports(ctx context.Context, in *platform_rpc.UpdateContentReportsReq) (*platform_rpc.UpdateContentReportsRes, error)
	UpdateWorkbenchApp(ctx context.Context, in *platform_rpc.UpdateWorkbenchAppReq) (*platform_rpc.UpdateWorkbenchAppRes, error)
	UpsertReleasePolicy(ctx context.Context, in *platform_rpc.UpsertReleasePolicyReq) (*platform_rpc.UpsertReleasePolicyRes, error)
}

// coreChat 是 backend_admin 对 ChatRpc 的窄依赖。
type coreChat interface {
	ListChatMessages(ctx context.Context, in *chat_rpc.ListChatMessagesReq) (*chat_rpc.ListChatMessagesRes, error)
	ListConversations(ctx context.Context, in *chat_rpc.ListConversationsReq) (*chat_rpc.ListConversationsRes, error)
	UpdateChatMessages(ctx context.Context, in *chat_rpc.UpdateChatMessagesReq) (*chat_rpc.UpdateChatMessagesRes, error)
}

// coreFriend 是 backend_admin 对 FriendRpc 的窄依赖。
type coreFriend interface {
	ListFriendBlocks(ctx context.Context, in *types.ListFriendBlocksReq) (*types.ListFriendBlocksRes, error)
	ListFriendVerifies(ctx context.Context, in *types.ListFriendVerifiesReq) (*types.ListFriendVerifiesRes, error)
	ListFriends(ctx context.Context, in *types.ListFriendsReq) (*types.ListFriendsRes, error)
	UpdateFriendBlocks(ctx context.Context, in *types.UpdateFriendBlocksReq) (*types.UpdateFriendBlocksRes, error)
	UpdateFriendVerifies(ctx context.Context, in *types.UpdateFriendVerifiesReq) (*types.UpdateFriendVerifiesRes, error)
	UpdateFriends(ctx context.Context, in *types.UpdateFriendsReq) (*types.UpdateFriendsRes, error)
}

// coreGroup 是 backend_admin 对 GroupRpc 的窄依赖。
type coreGroup interface {
	GetGroupsListByIds(ctx context.Context, in *types.GetGroupsListByIdsReq) (*types.GetGroupsListByIdsRes, error)
	GetUserGroupIDs(ctx context.Context, in *types.GetUserGroupIDsReq) (*types.GetUserGroupIDsRes, error)
	ListGroupMembers(ctx context.Context, in *types.ListGroupMembersReq) (*types.ListGroupMembersRes, error)
	ListGroups(ctx context.Context, in *types.ListGroupsReq) (*types.ListGroupsRes, error)
	RemoveGroupMember(ctx context.Context, in *types.RemoveGroupMemberReq) (*types.RemoveGroupMemberRes, error)
	UpdateGroup(ctx context.Context, in *types.UpdateGroupReq) (*types.UpdateGroupRes, error)
	UpdateGroupMember(ctx context.Context, in *types.UpdateGroupMemberReq) (*types.UpdateGroupMemberRes, error)
}

// coreEmoji 是 backend_admin 对 EmojiRpc 的窄依赖。
type coreEmoji interface {
	ListEmojiCollects(ctx context.Context, in *assettypes.ListEmojiCollectsReq) (*assettypes.ListEmojiCollectsRes, error)
	ListEmojiPackages(ctx context.Context, in *assettypes.ListEmojiPackagesReq) (*assettypes.ListEmojiPackagesRes, error)
	ListEmojis(ctx context.Context, in *assettypes.ListEmojisReq) (*assettypes.ListEmojisRes, error)
	SaveEmoji(ctx context.Context, in *assettypes.SaveEmojiReq) (*assettypes.SaveEmojiRes, error)
	SaveEmojiPackage(ctx context.Context, in *assettypes.SaveEmojiPackageReq) (*assettypes.SaveEmojiPackageRes, error)
	UpdateEmojiPackageContent(ctx context.Context, in *assettypes.UpdateEmojiPackageContentReq) (*assettypes.UpdateEmojiPackageContentRes, error)
}

