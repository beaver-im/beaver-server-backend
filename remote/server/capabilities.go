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

package server

import (
	"context"
	"errors"

	accttypes "beaver/app/account/account_rpc/types"
	chat_rpc "beaver/app/message/message_rpc/types/chat_rpc"
	"beaver/app/relation/relation_rpc/types"
	notification_rpc "beaver/app/notification/notification_rpc/types/notification_rpc"
)

// 以下方法把 A 主体核心能力映射成 /internal/<Module>.<Method> 出站调用，
// 入参/出参与原 gRPC 客户端逐字段一致（同一套 proto 类型），logic 调用行无需改动。
// Client 为 nil（未配置 Server 端点）时调用即报错，绝不悄悄退化成本地空实现。

func (c *Client) UserListInfo(ctx context.Context, in *accttypes.UserListInfoReq) (*accttypes.UserListInfoRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.ListInfo")
	}
	var out accttypes.UserListInfoRes
	if err := c.call(ctx, "/internal/User.ListInfo", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) InitializeConversation(ctx context.Context, in *chat_rpc.InitializeConversationReq) (*chat_rpc.InitializeConversationRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.InitializeConversation")
	}
	var out chat_rpc.InitializeConversationRes
	if err := c.call(ctx, "/internal/Chat.InitializeConversation", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SendNotificationMessage(ctx context.Context, in *chat_rpc.SendNotificationMessageReq) (*chat_rpc.SendNotificationMessageRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.SendNotificationMessage")
	}
	var out chat_rpc.SendNotificationMessageRes
	if err := c.call(ctx, "/internal/Chat.SendNotificationMessage", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PushEvent(ctx context.Context, in *notification_rpc.PushEventReq) (*notification_rpc.PushEventRes, error) {
	if c == nil {
		return nil, errNotConfigured("Notification.PushEvent")
	}
	var out notification_rpc.PushEventRes
	if err := c.call(ctx, "/internal/Notification.PushEvent", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetFriendIds(ctx context.Context, in *types.GetFriendIdsRequest) (*types.GetFriendIdsResponse, error) {
	if c == nil {
		return nil, errNotConfigured("Friend.GetFriendIds")
	}
	var out types.GetFriendIdsResponse
	if err := c.call(ctx, "/internal/Friend.GetFriendIds", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func errNotConfigured(capability string) error {
	return errors.New("A 主体端点未配置（Server.BaseURL 为空），无法调用 " + capability)
}

// UserInfo A 主体用户信息查询（通话发起人/被邀请人资料展示）。
func (c *Client) UserInfo(ctx context.Context, in *accttypes.UserInfoReq) (*accttypes.UserInfoRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.UserInfo")
	}
	var out accttypes.UserInfoRes
	if err := c.call(ctx, "/internal/User.UserInfo", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendMsg A 主体消息发送（通话挂断后往会话投递通话消息）。
func (c *Client) SendMsg(ctx context.Context, in *chat_rpc.SendMsgReq) (*chat_rpc.SendMsgRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.SendMsg")
	}
	var out chat_rpc.SendMsgRes
	if err := c.call(ctx, "/internal/Chat.SendMsg", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SearchUser A 主体用户搜索。
func (c *Client) SearchUser(ctx context.Context, in *accttypes.SearchUserReq) (*accttypes.SearchUserRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.SearchUser")
	}
	var out accttypes.SearchUserRes
	if err := c.call(ctx, "/internal/User.SearchUser", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteUsers A 主体删除用户。
func (c *Client) DeleteUsers(ctx context.Context, in *accttypes.DeleteUsersReq) (*accttypes.DeleteUsersRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.DeleteUsers")
	}
	var out accttypes.DeleteUsersRes
	if err := c.call(ctx, "/internal/User.DeleteUsers", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateUsers A 主体更新用户。
func (c *Client) UpdateUsers(ctx context.Context, in *accttypes.UpdateUsersReq) (*accttypes.UpdateUsersRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.UpdateUsers")
	}
	var out accttypes.UpdateUsersRes
	if err := c.call(ctx, "/internal/User.UpdateUsers", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UserUpdateDisplay A 主体更新用户展示信息。
func (c *Client) UserUpdateDisplay(ctx context.Context, in *accttypes.UserUpdateDisplayReq) (*accttypes.UserUpdateDisplayRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.UserUpdateDisplay")
	}
	var out accttypes.UserUpdateDisplayRes
	if err := c.call(ctx, "/internal/User.UserUpdateDisplay", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetChatMessage A 主体取单条消息。
func (c *Client) GetChatMessage(ctx context.Context, in *chat_rpc.GetChatMessageReq) (*chat_rpc.GetChatMessageRes, error) {
	if c == nil {
		return nil, errNotConfigured("Chat.GetChatMessage")
	}
	var out chat_rpc.GetChatMessageRes
	if err := c.call(ctx, "/internal/Chat.GetChatMessage", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddGroupMember A 主体群加人。
func (c *Client) AddGroupMember(ctx context.Context, in *types.AddGroupMemberReq) (*types.AddGroupMemberRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.AddGroupMember")
	}
	var out types.AddGroupMemberRes
	if err := c.call(ctx, "/internal/Group.AddGroupMember", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetGroupsListByIds A 主体按 ID 批量取群。
func (c *Client) GetGroupsListByIds(ctx context.Context, in *types.GetGroupsListByIdsReq) (*types.GetGroupsListByIdsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.GetGroupsListByIds")
	}
	var out types.GetGroupsListByIdsRes
	if err := c.call(ctx, "/internal/Group.GetGroupsListByIds", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUserGroupIDs A 主体取用户群 ID 列表。
func (c *Client) GetUserGroupIDs(ctx context.Context, in *types.GetUserGroupIDsReq) (*types.GetUserGroupIDsRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.GetUserGroupIDs")
	}
	var out types.GetUserGroupIDsRes
	if err := c.call(ctx, "/internal/Group.GetUserGroupIDs", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveGroupMember A 主体群踢人。
func (c *Client) RemoveGroupMember(ctx context.Context, in *types.RemoveGroupMemberReq) (*types.RemoveGroupMemberRes, error) {
	if c == nil {
		return nil, errNotConfigured("Group.RemoveGroupMember")
	}
	var out types.RemoveGroupMemberRes
	if err := c.call(ctx, "/internal/Group.RemoveGroupMember", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifyPassword A 主体密码校验。
func (c *Client) VerifyPassword(ctx context.Context, in *accttypes.VerifyPasswordReq) (*accttypes.VerifyPasswordRes, error) {
	if c == nil {
		return nil, errNotConfigured("Auth.VerifyPassword")
	}
	var out accttypes.VerifyPasswordRes
	if err := c.call(ctx, "/internal/Auth.VerifyPassword", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UserCreate A 主体创建用户。
func (c *Client) UserCreate(ctx context.Context, in *accttypes.UserCreateReq) (*accttypes.UserCreateRes, error) {
	if c == nil {
		return nil, errNotConfigured("User.UserCreate")
	}
	var out accttypes.UserCreateRes
	if err := c.call(ctx, "/internal/User.UserCreate", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}


// CreateAgentMcpServer A 主体平台能力（知识库/工具目录/Agent MCP）。


// UpdateAgentMcpServer A 主体平台能力（知识库/工具目录/Agent MCP）。


// DeleteAgentMcpServer A 主体平台能力（知识库/工具目录/Agent MCP）。


// ListAgentMcpServers A 主体平台能力（知识库/工具目录/Agent MCP）。


// ListAgentTools A 主体平台能力（知识库/工具目录/Agent MCP）。


// CreateCollection A 主体平台能力（知识库/工具目录/Agent MCP）。


// RetrieveCollection A 主体平台能力（知识库/工具目录/Agent MCP）。


// CreateDocument A 主体平台能力（知识库/工具目录/Agent MCP）。


// DeleteDocument A 主体平台能力（知识库/工具目录/Agent MCP）。


// ListDocuments A 主体平台能力（知识库/工具目录/Agent MCP）。
