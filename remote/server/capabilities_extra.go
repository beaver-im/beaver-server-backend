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

// Code generated from proto client signatures; DO NOT EDIT BY HAND.

package server

import (
	"context"
	accttypes "beaver/app/account/account_rpc/types"
	chat_rpc "beaver/app/message/message_rpc/types/chat_rpc"
	assettypes "beaver/app/asset/asset_rpc/types"
	"beaver/app/relation/relation_rpc/types"
	platform_rpc "beaver/app/platform/platform_rpc/types/platform_rpc"
)


func (c *Client) AdminQueryLogs(ctx context.Context, in *platform_rpc.AdminQueryLogsReq) (*platform_rpc.AdminQueryLogsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.AdminQueryLogs")
	}
	var out platform_rpc.AdminQueryLogsRes
	if err := c.call(ctx, "/internal/Platform.AdminQueryLogs", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) BatchDeleteFiles(ctx context.Context, in *assettypes.BatchDeleteFilesReq) (*assettypes.BatchDeleteFilesRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.BatchDeleteFiles")
	}
	var out assettypes.BatchDeleteFilesRes
	if err := c.call(ctx, "/internal/File.BatchDeleteFiles", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}





func (c *Client) CreateApp(ctx context.Context, in *platform_rpc.CreateAppReq) (*platform_rpc.CreateAppRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.CreateApp")
	}
	var out platform_rpc.CreateAppRes
	if err := c.call(ctx, "/internal/Platform.CreateApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateArchitecture(ctx context.Context, in *platform_rpc.CreateArchitectureReq) (*platform_rpc.CreateArchitectureRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.CreateArchitecture")
	}
	var out platform_rpc.CreateArchitectureRes
	if err := c.call(ctx, "/internal/Platform.CreateArchitecture", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateCredential(ctx context.Context, in *accttypes.CreateCredentialReq) (*accttypes.CreateCredentialRes, error) {
	if c == nil {
		return nil, errNotConfigured("Auth.CreateCredential")
	}
	var out accttypes.CreateCredentialRes
	if err := c.call(ctx, "/internal/Auth.CreateCredential", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateVersion(ctx context.Context, in *platform_rpc.CreateVersionReq) (*platform_rpc.CreateVersionRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.CreateVersion")
	}
	var out platform_rpc.CreateVersionRes
	if err := c.call(ctx, "/internal/Platform.CreateVersion", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateWorkbenchApp(ctx context.Context, in *platform_rpc.CreateWorkbenchAppReq) (*platform_rpc.CreateWorkbenchAppRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.CreateWorkbenchApp")
	}
	var out platform_rpc.CreateWorkbenchAppRes
	if err := c.call(ctx, "/internal/Platform.CreateWorkbenchApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}






func (c *Client) DeleteFeedback(ctx context.Context, in *platform_rpc.DeleteFeedbackReq) (*platform_rpc.DeleteFeedbackRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.DeleteFeedback")
	}
	var out platform_rpc.DeleteFeedbackRes
	if err := c.call(ctx, "/internal/Platform.DeleteFeedback", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteFile(ctx context.Context, in *assettypes.DeleteFileReq) (*assettypes.DeleteFileRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.DeleteFile")
	}
	var out assettypes.DeleteFileRes
	if err := c.call(ctx, "/internal/File.DeleteFile", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteVersion(ctx context.Context, in *platform_rpc.DeleteVersionReq) (*platform_rpc.DeleteVersionRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.DeleteVersion")
	}
	var out platform_rpc.DeleteVersionRes
	if err := c.call(ctx, "/internal/Platform.DeleteVersion", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteWorkbenchApp(ctx context.Context, in *platform_rpc.DeleteWorkbenchAppReq) (*platform_rpc.DeleteWorkbenchAppRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.DeleteWorkbenchApp")
	}
	var out platform_rpc.DeleteWorkbenchAppRes
	if err := c.call(ctx, "/internal/Platform.DeleteWorkbenchApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}







func (c *Client) GetContentReport(ctx context.Context, in *platform_rpc.GetContentReportReq) (*platform_rpc.GetContentReportRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.GetContentReport")
	}
	var out platform_rpc.GetContentReportRes
	if err := c.call(ctx, "/internal/Platform.GetContentReport", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (c *Client) GetFeedback(ctx context.Context, in *platform_rpc.GetFeedbackReq) (*platform_rpc.GetFeedbackRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.GetFeedback")
	}
	var out platform_rpc.GetFeedbackRes
	if err := c.call(ctx, "/internal/Platform.GetFeedback", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetFileById(ctx context.Context, in *assettypes.GetFileByIdReq) (*assettypes.GetFileByIdRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.GetFileById")
	}
	var out assettypes.GetFileByIdRes
	if err := c.call(ctx, "/internal/File.GetFileById", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetFileByMd5(ctx context.Context, in *assettypes.GetFileByMd5Req) (*assettypes.GetFileByMd5Res, error) {
	if c == nil {
		return nil, errNotConfigured("File.GetFileByMd5")
	}
	var out assettypes.GetFileByMd5Res
	if err := c.call(ctx, "/internal/File.GetFileByMd5", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetFileDetail(ctx context.Context, in *assettypes.GetFileDetailReq) (*assettypes.GetFileDetailRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.GetFileDetail")
	}
	var out assettypes.GetFileDetailRes
	if err := c.call(ctx, "/internal/File.GetFileDetail", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetQiniuUploadToken(ctx context.Context, in *assettypes.GetQiniuUploadTokenReq) (*assettypes.GetQiniuUploadTokenRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.GetQiniuUploadToken")
	}
	var out assettypes.GetQiniuUploadTokenRes
	if err := c.call(ctx, "/internal/File.GetQiniuUploadToken", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetWorkbenchApp(ctx context.Context, in *platform_rpc.GetWorkbenchAppReq) (*platform_rpc.GetWorkbenchAppRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.GetWorkbenchApp")
	}
	var out platform_rpc.GetWorkbenchAppRes
	if err := c.call(ctx, "/internal/Platform.GetWorkbenchApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) HandleFeedback(ctx context.Context, in *platform_rpc.HandleFeedbackReq) (*platform_rpc.HandleFeedbackRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.HandleFeedback")
	}
	var out platform_rpc.HandleFeedbackRes
	if err := c.call(ctx, "/internal/Platform.HandleFeedback", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}




func (c *Client) ListAppVersions(ctx context.Context, in *platform_rpc.ListAppVersionsReq) (*platform_rpc.ListAppVersionsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListAppVersions")
	}
	var out platform_rpc.ListAppVersionsRes
	if err := c.call(ctx, "/internal/Platform.ListAppVersions", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListApps(ctx context.Context, in *platform_rpc.ListAppsReq) (*platform_rpc.ListAppsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListApps")
	}
	var out platform_rpc.ListAppsRes
	if err := c.call(ctx, "/internal/Platform.ListApps", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListArchitectures(ctx context.Context, in *platform_rpc.ListArchitecturesReq) (*platform_rpc.ListArchitecturesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListArchitectures")
	}
	var out platform_rpc.ListArchitecturesRes
	if err := c.call(ctx, "/internal/Platform.ListArchitectures", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListChatMessages(ctx context.Context, in *chat_rpc.ListChatMessagesReq) (*chat_rpc.ListChatMessagesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.ListChatMessages")
	}
	var out chat_rpc.ListChatMessagesRes
	if err := c.call(ctx, "/internal/Chat.ListChatMessages", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (c *Client) ListContentReports(ctx context.Context, in *platform_rpc.ListContentReportsReq) (*platform_rpc.ListContentReportsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListContentReports")
	}
	var out platform_rpc.ListContentReportsRes
	if err := c.call(ctx, "/internal/Platform.ListContentReports", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListConversations(ctx context.Context, in *chat_rpc.ListConversationsReq) (*chat_rpc.ListConversationsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.ListConversations")
	}
	var out chat_rpc.ListConversationsRes
	if err := c.call(ctx, "/internal/Chat.ListConversations", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListEmojiCollects(ctx context.Context, in *assettypes.ListEmojiCollectsReq) (*assettypes.ListEmojiCollectsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Emoji.ListEmojiCollects")
	}
	var out assettypes.ListEmojiCollectsRes
	if err := c.call(ctx, "/internal/Emoji.ListEmojiCollects", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListEmojiPackages(ctx context.Context, in *assettypes.ListEmojiPackagesReq) (*assettypes.ListEmojiPackagesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Emoji.ListEmojiPackages")
	}
	var out assettypes.ListEmojiPackagesRes
	if err := c.call(ctx, "/internal/Emoji.ListEmojiPackages", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListEmojis(ctx context.Context, in *assettypes.ListEmojisReq) (*assettypes.ListEmojisRes, error) {
	if c == nil {
		return nil, errNotConfigured("Emoji.ListEmojis")
	}
	var out assettypes.ListEmojisRes
	if err := c.call(ctx, "/internal/Emoji.ListEmojis", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListFeedback(ctx context.Context, in *platform_rpc.ListFeedbackReq) (*platform_rpc.ListFeedbackRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListFeedback")
	}
	var out platform_rpc.ListFeedbackRes
	if err := c.call(ctx, "/internal/Platform.ListFeedback", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListFiles(ctx context.Context, in *assettypes.ListFilesReq) (*assettypes.ListFilesRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.ListFiles")
	}
	var out assettypes.ListFilesRes
	if err := c.call(ctx, "/internal/File.ListFiles", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListFriendBlocks(ctx context.Context, in *types.ListFriendBlocksReq) (*types.ListFriendBlocksRes, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.ListFriendBlocks")
	}
	var out types.ListFriendBlocksRes
	if err := c.call(ctx, "/internal/Friend.ListFriendBlocks", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListFriendVerifies(ctx context.Context, in *types.ListFriendVerifiesReq) (*types.ListFriendVerifiesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.ListFriendVerifies")
	}
	var out types.ListFriendVerifiesRes
	if err := c.call(ctx, "/internal/Friend.ListFriendVerifies", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListFriends(ctx context.Context, in *types.ListFriendsReq) (*types.ListFriendsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.ListFriends")
	}
	var out types.ListFriendsRes
	if err := c.call(ctx, "/internal/Friend.ListFriends", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListGroupMembers(ctx context.Context, in *types.ListGroupMembersReq) (*types.ListGroupMembersRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.ListGroupMembers")
	}
	var out types.ListGroupMembersRes
	if err := c.call(ctx, "/internal/Group.ListGroupMembers", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListGroups(ctx context.Context, in *types.ListGroupsReq) (*types.ListGroupsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.ListGroups")
	}
	var out types.ListGroupsRes
	if err := c.call(ctx, "/internal/Group.ListGroups", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListReleasePolicies(ctx context.Context, in *platform_rpc.ListReleasePoliciesReq) (*platform_rpc.ListReleasePoliciesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListReleasePolicies")
	}
	var out platform_rpc.ListReleasePoliciesRes
	if err := c.call(ctx, "/internal/Platform.ListReleasePolicies", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListUserDevices(ctx context.Context, in *accttypes.ListUserDevicesReq) (*accttypes.ListUserDevicesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Auth.ListUserDevices")
	}
	var out accttypes.ListUserDevicesRes
	if err := c.call(ctx, "/internal/Auth.ListUserDevices", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListUsers(ctx context.Context, in *accttypes.ListUsersReq) (*accttypes.ListUsersRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.ListUsers")
	}
	var out accttypes.ListUsersRes
	if err := c.call(ctx, "/internal/User.ListUsers", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListVersions(ctx context.Context, in *platform_rpc.ListVersionsReq) (*platform_rpc.ListVersionsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListVersions")
	}
	var out platform_rpc.ListVersionsRes
	if err := c.call(ctx, "/internal/Platform.ListVersions", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListWorkbenchApps(ctx context.Context, in *platform_rpc.ListWorkbenchAppsReq) (*platform_rpc.ListWorkbenchAppsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.ListWorkbenchApps")
	}
	var out platform_rpc.ListWorkbenchAppsRes
	if err := c.call(ctx, "/internal/Platform.ListWorkbenchApps", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (c *Client) ResetPassword(ctx context.Context, in *accttypes.ResetPasswordReq) (*accttypes.ResetPasswordRes, error) {
	if c == nil {
		return nil, errNotConfigured("Auth.ResetPassword")
	}
	var out accttypes.ResetPasswordRes
	if err := c.call(ctx, "/internal/Auth.ResetPassword", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (c *Client) SaveEmoji(ctx context.Context, in *assettypes.SaveEmojiReq) (*assettypes.SaveEmojiRes, error) {
	if c == nil {
		return nil, errNotConfigured("Emoji.SaveEmoji")
	}
	var out assettypes.SaveEmojiRes
	if err := c.call(ctx, "/internal/Emoji.SaveEmoji", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SaveEmojiPackage(ctx context.Context, in *assettypes.SaveEmojiPackageReq) (*assettypes.SaveEmojiPackageRes, error) {
	if c == nil {
		return nil, errNotConfigured("Emoji.SaveEmojiPackage")
	}
	var out assettypes.SaveEmojiPackageRes
	if err := c.call(ctx, "/internal/Emoji.SaveEmojiPackage", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SaveFile(ctx context.Context, in *assettypes.SaveFileReq) (*assettypes.SaveFileRes, error) {
	if c == nil {
		return nil, errNotConfigured("File.SaveFile")
	}
	var out assettypes.SaveFileRes
	if err := c.call(ctx, "/internal/File.SaveFile", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}





func (c *Client) UpdateArchitecture(ctx context.Context, in *platform_rpc.UpdateArchitectureReq) (*platform_rpc.UpdateArchitectureRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.UpdateArchitecture")
	}
	var out platform_rpc.UpdateArchitectureRes
	if err := c.call(ctx, "/internal/Platform.UpdateArchitecture", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateChatMessages(ctx context.Context, in *chat_rpc.UpdateChatMessagesReq) (*chat_rpc.UpdateChatMessagesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.UpdateChatMessages")
	}
	var out chat_rpc.UpdateChatMessagesRes
	if err := c.call(ctx, "/internal/Chat.UpdateChatMessages", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (c *Client) UpdateContentReports(ctx context.Context, in *platform_rpc.UpdateContentReportsReq) (*platform_rpc.UpdateContentReportsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.UpdateContentReports")
	}
	var out platform_rpc.UpdateContentReportsRes
	if err := c.call(ctx, "/internal/Platform.UpdateContentReports", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


func (c *Client) UpdateEmojiPackageContent(ctx context.Context, in *assettypes.UpdateEmojiPackageContentReq) (*assettypes.UpdateEmojiPackageContentRes, error) {
	if c == nil {
		return nil, errNotConfigured("Emoji.UpdateEmojiPackageContent")
	}
	var out assettypes.UpdateEmojiPackageContentRes
	if err := c.call(ctx, "/internal/Emoji.UpdateEmojiPackageContent", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateFriendBlocks(ctx context.Context, in *types.UpdateFriendBlocksReq) (*types.UpdateFriendBlocksRes, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.UpdateFriendBlocks")
	}
	var out types.UpdateFriendBlocksRes
	if err := c.call(ctx, "/internal/Friend.UpdateFriendBlocks", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateFriendVerifies(ctx context.Context, in *types.UpdateFriendVerifiesReq) (*types.UpdateFriendVerifiesRes, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.UpdateFriendVerifies")
	}
	var out types.UpdateFriendVerifiesRes
	if err := c.call(ctx, "/internal/Friend.UpdateFriendVerifies", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateFriends(ctx context.Context, in *types.UpdateFriendsReq) (*types.UpdateFriendsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.UpdateFriends")
	}
	var out types.UpdateFriendsRes
	if err := c.call(ctx, "/internal/Friend.UpdateFriends", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateGroup(ctx context.Context, in *types.UpdateGroupReq) (*types.UpdateGroupRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.UpdateGroup")
	}
	var out types.UpdateGroupRes
	if err := c.call(ctx, "/internal/Group.UpdateGroup", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateGroupMember(ctx context.Context, in *types.UpdateGroupMemberReq) (*types.UpdateGroupMemberRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.UpdateGroupMember")
	}
	var out types.UpdateGroupMemberRes
	if err := c.call(ctx, "/internal/Group.UpdateGroupMember", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateUsersStatus(ctx context.Context, in *accttypes.UpdateUsersStatusReq) (*accttypes.UpdateUsersStatusRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.UpdateUsersStatus")
	}
	var out accttypes.UpdateUsersStatusRes
	if err := c.call(ctx, "/internal/User.UpdateUsersStatus", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateWorkbenchApp(ctx context.Context, in *platform_rpc.UpdateWorkbenchAppReq) (*platform_rpc.UpdateWorkbenchAppRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.UpdateWorkbenchApp")
	}
	var out platform_rpc.UpdateWorkbenchAppRes
	if err := c.call(ctx, "/internal/Platform.UpdateWorkbenchApp", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpsertReleasePolicy(ctx context.Context, in *platform_rpc.UpsertReleasePolicyReq) (*platform_rpc.UpsertReleasePolicyRes, error) {
	if c == nil {
		return nil, errNotConfigured("Platform.UpsertReleasePolicy")
	}
	var out platform_rpc.UpsertReleasePolicyRes
	if err := c.call(ctx, "/internal/Platform.UpsertReleasePolicy", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
