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

package moderation

import (
	"context"
	"errors"
	"fmt"
	"strings"

	beaverlog "github.com/beaver-im/beaver-server-backend/utils/beaverlog"
	"github.com/beaver-im/beaver-server-backend/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/svc"
	"github.com/beaver-im/beaver-server-backend/app/backend_admin/internal/types"
	momentcli "github.com/beaver-im/beaver-server-backend/remote/moment"
	server "github.com/beaver-im/beaver-server-backend/remote/server"
	momenttype "github.com/beaver-im/beaver-server-backend/types/remote/moment"
	servertype "github.com/beaver-im/beaver-server-backend/types/remote/server"

	"encoding/json"
)

const (
	chatMessageStatusDeleted int32 = 4
)

func executeControlAction(ctx context.Context, svcCtx *svc.ServiceContext, operatorID string, caseID uint64, act types.ModerationControlAction) error {
	logger := beaverlog.New("moderation_control", ctx)

	target := strings.TrimSpace(act.Target)
	extra := strings.TrimSpace(act.Extra)
	detail, mErr := json.Marshal(act)
	if mErr != nil {
		logger.Error(model.LogMsg{Text: "序列化处置动作失败", Data: map[string]interface{}{"err": mErr.Error()}})
		return mErr
	}

	var err error
	switch act.Action {
	case "ban_user":
		if target == "" {
			return errors.New("封禁用户需要指定 userId")
		}
		_, err = server.UpdateUsersStatus(ctx, nil, &servertype.UpdateUsersStatusReq{
			UserIDs: []string{target},
			Status:  2,
		})
	case "unban_user":
		if target == "" {
			return errors.New("解封用户需要指定 userId")
		}
		_, err = server.UpdateUsersStatus(ctx, nil, &servertype.UpdateUsersStatusReq{
			UserIDs: []string{target},
			Status:  1,
		})
	case "delete_message":
		if target == "" {
			return errors.New("删除消息需要指定 messageId")
		}
		_, err = server.UpdateChatMessages(ctx, nil, &servertype.UpdateChatMessagesReq{
			MessageIDs: []string{target},
			Status:     chatMessageStatusDeleted,
		})
	case "clear_conversation":
		if target == "" {
			return errors.New("清空会话需要指定 conversationId")
		}
		_, err = server.UpdateChatMessages(ctx, nil, &servertype.UpdateChatMessagesReq{
			ConversationID: target,
			Status:         chatMessageStatusDeleted,
		})
	case "delete_moment":
		if target == "" {
			return errors.New("删除动态需要指定 momentId")
		}
		deleted := true
		_, err = momentcli.UpdateMoment(ctx, nil, &momenttype.UpdateMomentReq{
			MomentId:  target,
			IsDeleted: &deleted,
		})
	case "dissolve_group":
		if target == "" {
			return errors.New("解散群组需要指定 groupId")
		}
		res, listErr := server.ListGroups(ctx, nil, &servertype.ListGroupsReq{
			GroupID:  target,
			Page:     1,
			PageSize: 1,
		})
		if listErr != nil {
			return listErr
		}
		if len(res.List) == 0 {
			return errors.New("群组不存在")
		}
		_, err = server.UpdateGroup(ctx, nil, &servertype.UpdateGroupReq{
			ID:     res.List[0].ID,
			Status: 3,
		})
	case "kick_member":
		groupID := extra
		userID := target
		if groupID == "" || userID == "" {
			return errors.New("踢出成员需要 extra=groupId 且 target=userId")
		}
		_, err = server.RemoveGroupMember(ctx, nil, &servertype.RemoveGroupMemberReq{
			GroupID: groupID,
			UserID:  userID,
			Kick:    true,
		})
	default:
		return fmt.Errorf("不支持的管控动作: %s", act.Action)
	}

	result := "success"
	errMsg := ""
	if err != nil {
		result = "failed"
		errMsg = err.Error()
	}
	svcCtx.RecordOperation(operatorID, act.Action, "control", target, caseID, string(detail), result, errMsg)
	return err
}
