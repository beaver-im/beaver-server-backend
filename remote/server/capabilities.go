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

// Beaver（RemoteProxy.Beaver 各域内网直连）核心能力 S2S 出站调用。
//
// 每个能力一个包级函数：Post 换票 + 带票 POST /api/... 正常业务路由，
// 信封 result 解成 servertype 里手写的 DTO。业务侧直接调本包函数，不经 svc 持有客户端。
package server

import (
	"context"
	"net/http"

	"github.com/wsrh8888/beaver-server-backend/commonconfig"
	servertype "github.com/wsrh8888/beaver-server-backend/types/remote/server"
)

func UserListInfo(ctx context.Context, header http.Header, in *servertype.UserListInfoReq) (*servertype.UserListInfoRes, error) {
	return Post[servertype.UserListInfoRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/list_info", header, in)
}

func InitializeConversation(ctx context.Context, header http.Header, in *servertype.InitializeConversationReq) (*servertype.InitializeConversationRes, error) {
	return Post[servertype.InitializeConversationRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/initialize_conversation", header, in)
}

func SendNotificationMessage(ctx context.Context, header http.Header, in *servertype.SendNotificationMessageReq) (*servertype.SendNotificationMessageRes, error) {
	return Post[servertype.SendNotificationMessageRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/send_notification_message", header, in)
}

func PushEvent(ctx context.Context, header http.Header, in *servertype.PushEventReq) (*servertype.PushEventRes, error) {
	return Post[servertype.PushEventRes](ctx, commonconfig.BeaverNotificationUrl+"/beaver/api/notification/push/v1/push_event", header, in)
}

func GetFriendIds(ctx context.Context, header http.Header, in *servertype.GetFriendIdsRequest) (*servertype.GetFriendIdsResponse, error) {
	return Post[servertype.GetFriendIdsResponse](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/ids", header, in)
}

// UserInfo A 主体用户信息查询（通话发起人/被邀请人资料展示）。
//
// 走 machine/v1/info 而不是 user/profile/v1/user_info：后者是用户面自助接口，
// UserID 取自网关注入的 Beaver-User-Id 头、且只允许 GET，机器票调用会 405。
func UserInfo(ctx context.Context, header http.Header, in *servertype.UserInfoReq) (*servertype.UserInfoRes, error) {
	return Post[servertype.UserInfoRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/info", header, in)
}

// SendMsg A 主体消息发送（通话挂断后往会话投递通话消息）。
func SendMsg(ctx context.Context, header http.Header, in *servertype.SendMsgReq) (*servertype.SendMsgRes, error) {
	return Post[servertype.SendMsgRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/send", header, in)
}

// SearchUser A 主体用户搜索。
func SearchUser(ctx context.Context, header http.Header, in *servertype.SearchUserReq) (*servertype.SearchUserRes, error) {
	return Post[servertype.SearchUserRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/search", header, in)
}

// DeleteUsers A 主体删除用户。
func DeleteUsers(ctx context.Context, header http.Header, in *servertype.DeleteUsersReq) (*servertype.DeleteUsersRes, error) {
	return Post[servertype.DeleteUsersRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/delete", header, in)
}

// UpdateUsers A 主体更新用户。
func UpdateUsers(ctx context.Context, header http.Header, in *servertype.UpdateUsersReq) (*servertype.UpdateUsersRes, error) {
	return Post[servertype.UpdateUsersRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/update", header, in)
}

// UserUpdateDisplay A 主体更新用户展示信息。
func UserUpdateDisplay(ctx context.Context, header http.Header, in *servertype.UserUpdateDisplayReq) (*servertype.UserUpdateDisplayRes, error) {
	return Post[servertype.UserUpdateDisplayRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/update_display", header, in)
}

// GetChatMessage A 主体取单条消息。
func GetChatMessage(ctx context.Context, header http.Header, in *servertype.GetChatMessageReq) (*servertype.GetChatMessageRes, error) {
	return Post[servertype.GetChatMessageRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/get_message", header, in)
}

// AddGroupMember A 主体群加人。
func AddGroupMember(ctx context.Context, header http.Header, in *servertype.AddGroupMemberReq) (*servertype.AddGroupMemberRes, error) {
	return Post[servertype.AddGroupMemberRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/add_member", header, in)
}

// GetGroupsListByIds A 主体按 ID 批量取群。
func GetGroupsListByIds(ctx context.Context, header http.Header, in *servertype.GetGroupsListByIdsReq) (*servertype.GetGroupsListByIdsRes, error) {
	return Post[servertype.GetGroupsListByIdsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/list_by_ids", header, in)
}

// GetUserGroupIDs A 主体取用户群 ID 列表。
func GetUserGroupIDs(ctx context.Context, header http.Header, in *servertype.GetUserGroupIDsReq) (*servertype.GetUserGroupIDsRes, error) {
	return Post[servertype.GetUserGroupIDsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/ids", header, in)
}

// RemoveGroupMember A 主体群踢人。
func RemoveGroupMember(ctx context.Context, header http.Header, in *servertype.RemoveGroupMemberReq) (*servertype.RemoveGroupMemberRes, error) {
	return Post[servertype.RemoveGroupMemberRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/remove_member", header, in)
}

// VerifyPassword A 主体密码校验。
func VerifyPassword(ctx context.Context, header http.Header, in *servertype.VerifyPasswordReq) (*servertype.VerifyPasswordRes, error) {
	return Post[servertype.VerifyPasswordRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/auth/v1/verify_password", header, in)
}

// UserCreate A 主体创建用户。
func UserCreate(ctx context.Context, header http.Header, in *servertype.UserCreateReq) (*servertype.UserCreateRes, error) {
	return Post[servertype.UserCreateRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/create", header, in)
}

func AdminQueryLogs(ctx context.Context, header http.Header, in *servertype.AdminQueryLogsReq) (*servertype.AdminQueryLogsRes, error) {
	return Post[servertype.AdminQueryLogsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/admin_query_logs", header, in)
}

func BatchDeleteFiles(ctx context.Context, header http.Header, in *servertype.BatchDeleteFilesReq) (*servertype.BatchDeleteFilesRes, error) {
	return Post[servertype.BatchDeleteFilesRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/batch_delete", header, in)
}

func CreateApp(ctx context.Context, header http.Header, in *servertype.CreateAppReq) (*servertype.CreateAppRes, error) {
	return Post[servertype.CreateAppRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/create_app", header, in)
}

func CreateArchitecture(ctx context.Context, header http.Header, in *servertype.CreateArchitectureReq) (*servertype.CreateArchitectureRes, error) {
	return Post[servertype.CreateArchitectureRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/create_architecture", header, in)
}

func CreateCredential(ctx context.Context, header http.Header, in *servertype.CreateCredentialReq) (*servertype.CreateCredentialRes, error) {
	return Post[servertype.CreateCredentialRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/auth/v1/create_credential", header, in)
}

func CreateVersion(ctx context.Context, header http.Header, in *servertype.CreateVersionReq) (*servertype.CreateVersionRes, error) {
	return Post[servertype.CreateVersionRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/create_version", header, in)
}

func CreateWorkbenchApp(ctx context.Context, header http.Header, in *servertype.CreateWorkbenchAppReq) (*servertype.CreateWorkbenchAppRes, error) {
	return Post[servertype.CreateWorkbenchAppRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/create_workbench_app", header, in)
}

func DeleteFeedback(ctx context.Context, header http.Header, in *servertype.DeleteFeedbackReq) (*servertype.DeleteFeedbackRes, error) {
	return Post[servertype.DeleteFeedbackRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/delete_feedback", header, in)
}

func DeleteFile(ctx context.Context, header http.Header, in *servertype.DeleteFileReq) (*servertype.DeleteFileRes, error) {
	return Post[servertype.DeleteFileRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/delete", header, in)
}

func DeleteVersion(ctx context.Context, header http.Header, in *servertype.DeleteVersionReq) (*servertype.DeleteVersionRes, error) {
	return Post[servertype.DeleteVersionRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/delete_version", header, in)
}

func DeleteWorkbenchApp(ctx context.Context, header http.Header, in *servertype.DeleteWorkbenchAppReq) (*servertype.DeleteWorkbenchAppRes, error) {
	return Post[servertype.DeleteWorkbenchAppRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/delete_workbench_app", header, in)
}

func GetContentReport(ctx context.Context, header http.Header, in *servertype.GetContentReportReq) (*servertype.GetContentReportRes, error) {
	return Post[servertype.GetContentReportRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/get_content_report", header, in)
}

func GetFeedback(ctx context.Context, header http.Header, in *servertype.GetFeedbackReq) (*servertype.GetFeedbackRes, error) {
	return Post[servertype.GetFeedbackRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/get_feedback", header, in)
}

func GetFileById(ctx context.Context, header http.Header, in *servertype.GetFileByIdReq) (*servertype.GetFileByIdRes, error) {
	return Post[servertype.GetFileByIdRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/detail", header, in)
}

func GetFileByMd5(ctx context.Context, header http.Header, in *servertype.GetFileByMd5Req) (*servertype.GetFileByMd5Res, error) {
	return Post[servertype.GetFileByMd5Res](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/by_md5", header, in)
}

func GetFileDetail(ctx context.Context, header http.Header, in *servertype.GetFileDetailReq) (*servertype.GetFileDetailRes, error) {
	return Post[servertype.GetFileDetailRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/detail_by_key", header, in)
}

func GetQiniuUploadToken(ctx context.Context, header http.Header, in *servertype.GetQiniuUploadTokenReq) (*servertype.GetQiniuUploadTokenRes, error) {
	return Post[servertype.GetQiniuUploadTokenRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/qiniu_token", header, in)
}

func GetWorkbenchApp(ctx context.Context, header http.Header, in *servertype.GetWorkbenchAppReq) (*servertype.GetWorkbenchAppRes, error) {
	return Post[servertype.GetWorkbenchAppRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/get_workbench_app", header, in)
}

func HandleFeedback(ctx context.Context, header http.Header, in *servertype.HandleFeedbackReq) (*servertype.HandleFeedbackRes, error) {
	return Post[servertype.HandleFeedbackRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/handle_feedback", header, in)
}

func ListAppVersions(ctx context.Context, header http.Header, in *servertype.ListAppVersionsReq) (*servertype.ListAppVersionsRes, error) {
	return Post[servertype.ListAppVersionsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_app_versions", header, in)
}

func ListApps(ctx context.Context, header http.Header, in *servertype.ListAppsReq) (*servertype.ListAppsRes, error) {
	return Post[servertype.ListAppsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_apps", header, in)
}

func ListArchitectures(ctx context.Context, header http.Header, in *servertype.ListArchitecturesReq) (*servertype.ListArchitecturesRes, error) {
	return Post[servertype.ListArchitecturesRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_architectures", header, in)
}

func ListChatMessages(ctx context.Context, header http.Header, in *servertype.ListChatMessagesReq) (*servertype.ListChatMessagesRes, error) {
	return Post[servertype.ListChatMessagesRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/messages", header, in)
}

func ListContentReports(ctx context.Context, header http.Header, in *servertype.ListContentReportsReq) (*servertype.ListContentReportsRes, error) {
	return Post[servertype.ListContentReportsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_content_reports", header, in)
}

func ListConversations(ctx context.Context, header http.Header, in *servertype.ListConversationsReq) (*servertype.ListConversationsRes, error) {
	return Post[servertype.ListConversationsRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/conversations", header, in)
}

func ListEmojiCollects(ctx context.Context, header http.Header, in *servertype.ListEmojiCollectsReq) (*servertype.ListEmojiCollectsRes, error) {
	return Post[servertype.ListEmojiCollectsRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/emoji/v1/list_collects", header, in)
}

func ListEmojiPackages(ctx context.Context, header http.Header, in *servertype.ListEmojiPackagesReq) (*servertype.ListEmojiPackagesRes, error) {
	return Post[servertype.ListEmojiPackagesRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/emoji/v1/list_packages", header, in)
}

func ListEmojis(ctx context.Context, header http.Header, in *servertype.ListEmojisReq) (*servertype.ListEmojisRes, error) {
	return Post[servertype.ListEmojisRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/emoji/v1/list_emojis", header, in)
}

func ListFeedback(ctx context.Context, header http.Header, in *servertype.ListFeedbackReq) (*servertype.ListFeedbackRes, error) {
	return Post[servertype.ListFeedbackRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_feedback", header, in)
}

func ListFiles(ctx context.Context, header http.Header, in *servertype.ListFilesReq) (*servertype.ListFilesRes, error) {
	return Post[servertype.ListFilesRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/list", header, in)
}

func ListFriendBlocks(ctx context.Context, header http.Header, in *servertype.ListFriendBlocksReq) (*servertype.ListFriendBlocksRes, error) {
	return Post[servertype.ListFriendBlocksRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/blocks", header, in)
}

func ListFriendVerifies(ctx context.Context, header http.Header, in *servertype.ListFriendVerifiesReq) (*servertype.ListFriendVerifiesRes, error) {
	return Post[servertype.ListFriendVerifiesRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/verifies", header, in)
}

func ListFriends(ctx context.Context, header http.Header, in *servertype.ListFriendsReq) (*servertype.ListFriendsRes, error) {
	return Post[servertype.ListFriendsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/list", header, in)
}

func ListGroupMembers(ctx context.Context, header http.Header, in *servertype.ListGroupMembersReq) (*servertype.ListGroupMembersRes, error) {
	return Post[servertype.ListGroupMembersRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/member_list", header, in)
}

func ListGroups(ctx context.Context, header http.Header, in *servertype.ListGroupsReq) (*servertype.ListGroupsRes, error) {
	return Post[servertype.ListGroupsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/list", header, in)
}

func ListReleasePolicies(ctx context.Context, header http.Header, in *servertype.ListReleasePoliciesReq) (*servertype.ListReleasePoliciesRes, error) {
	return Post[servertype.ListReleasePoliciesRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_release_policies", header, in)
}

func ListUserDevices(ctx context.Context, header http.Header, in *servertype.ListUserDevicesReq) (*servertype.ListUserDevicesRes, error) {
	return Post[servertype.ListUserDevicesRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/auth/v1/devices", header, in)
}

func ListUsers(ctx context.Context, header http.Header, in *servertype.ListUsersReq) (*servertype.ListUsersRes, error) {
	return Post[servertype.ListUsersRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/list", header, in)
}

func ListVersions(ctx context.Context, header http.Header, in *servertype.ListVersionsReq) (*servertype.ListVersionsRes, error) {
	return Post[servertype.ListVersionsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_versions", header, in)
}

func ListWorkbenchApps(ctx context.Context, header http.Header, in *servertype.ListWorkbenchAppsReq) (*servertype.ListWorkbenchAppsRes, error) {
	return Post[servertype.ListWorkbenchAppsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/list_workbench_apps", header, in)
}

func ResetPassword(ctx context.Context, header http.Header, in *servertype.ResetPasswordReq) (*servertype.ResetPasswordRes, error) {
	return Post[servertype.ResetPasswordRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/auth/v1/reset_password", header, in)
}

func SaveEmoji(ctx context.Context, header http.Header, in *servertype.SaveEmojiReq) (*servertype.SaveEmojiRes, error) {
	return Post[servertype.SaveEmojiRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/emoji/v1/save", header, in)
}

func SaveEmojiPackage(ctx context.Context, header http.Header, in *servertype.SaveEmojiPackageReq) (*servertype.SaveEmojiPackageRes, error) {
	return Post[servertype.SaveEmojiPackageRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/emoji/v1/save_package", header, in)
}

func SaveFile(ctx context.Context, header http.Header, in *servertype.SaveFileReq) (*servertype.SaveFileRes, error) {
	return Post[servertype.SaveFileRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/file/v1/save", header, in)
}

func UpdateArchitecture(ctx context.Context, header http.Header, in *servertype.UpdateArchitectureReq) (*servertype.UpdateArchitectureRes, error) {
	return Post[servertype.UpdateArchitectureRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/update_architecture", header, in)
}

func UpdateChatMessages(ctx context.Context, header http.Header, in *servertype.UpdateChatMessagesReq) (*servertype.UpdateChatMessagesRes, error) {
	return Post[servertype.UpdateChatMessagesRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/update_messages", header, in)
}

func UpdateContentReports(ctx context.Context, header http.Header, in *servertype.UpdateContentReportsReq) (*servertype.UpdateContentReportsRes, error) {
	return Post[servertype.UpdateContentReportsRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/update_content_reports", header, in)
}

func UpdateEmojiPackageContent(ctx context.Context, header http.Header, in *servertype.UpdateEmojiPackageContentReq) (*servertype.UpdateEmojiPackageContentRes, error) {
	return Post[servertype.UpdateEmojiPackageContentRes](ctx, commonconfig.BeaverAssetUrl+"/beaver/api/asset/emoji/v1/update_package_content", header, in)
}

func UpdateFriendBlocks(ctx context.Context, header http.Header, in *servertype.UpdateFriendBlocksReq) (*servertype.UpdateFriendBlocksRes, error) {
	return Post[servertype.UpdateFriendBlocksRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/update_block", header, in)
}

func UpdateFriendVerifies(ctx context.Context, header http.Header, in *servertype.UpdateFriendVerifiesReq) (*servertype.UpdateFriendVerifiesRes, error) {
	return Post[servertype.UpdateFriendVerifiesRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/update_valid", header, in)
}

func UpdateFriends(ctx context.Context, header http.Header, in *servertype.UpdateFriendsReq) (*servertype.UpdateFriendsRes, error) {
	return Post[servertype.UpdateFriendsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/update", header, in)
}

func UpdateGroup(ctx context.Context, header http.Header, in *servertype.UpdateGroupReq) (*servertype.UpdateGroupRes, error) {
	return Post[servertype.UpdateGroupRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/modify", header, in)
}

func UpdateGroupMember(ctx context.Context, header http.Header, in *servertype.UpdateGroupMemberReq) (*servertype.UpdateGroupMemberRes, error) {
	return Post[servertype.UpdateGroupMemberRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/update_member", header, in)
}

func UpdateUsersStatus(ctx context.Context, header http.Header, in *servertype.UpdateUsersStatusReq) (*servertype.UpdateUsersStatusRes, error) {
	return Post[servertype.UpdateUsersStatusRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/update_status", header, in)
}

func UpdateWorkbenchApp(ctx context.Context, header http.Header, in *servertype.UpdateWorkbenchAppReq) (*servertype.UpdateWorkbenchAppRes, error) {
	return Post[servertype.UpdateWorkbenchAppRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/update_workbench_app", header, in)
}

func UpsertReleasePolicy(ctx context.Context, header http.Header, in *servertype.UpsertReleasePolicyReq) (*servertype.UpsertReleasePolicyRes, error) {
	return Post[servertype.UpsertReleasePolicyRes](ctx, commonconfig.BeaverPlatformUrl+"/beaver/api/platform/admin/v1/upsert_release_policy", header, in)
}
