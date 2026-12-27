/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

// A 主体（beaver-server）核心能力 S2S 出入参类型（asset 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type BatchDeleteFilesReq struct {
	IDs []uint64 `json:"ids,omitempty"`
}

type BatchDeleteFilesRes struct {
	Paths []string `json:"paths,omitempty"`
}

type DeleteFileReq struct {
	ID uint64 `json:"id,omitempty"`
}

type DeleteFileRes struct {
	Path string `json:"path,omitempty"`
}

type EmojiCollectItem struct {
	CollectID    string `json:"collectId,omitempty"`
	UserID       string `json:"userId,omitempty"`
	EmojiID      string `json:"emojiId,omitempty"`
	EmojiTitle   string `json:"emojiTitle,omitempty"`
	EmojiFileKey string `json:"emojiFileKey,omitempty"`
	CreatedAt    string `json:"createdAt,omitempty"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
}

type EmojiInfoMsg struct {
	Width  int32 `json:"width,omitempty"`
	Height int32 `json:"height,omitempty"`
}

type EmojiItem struct {
	EmojiID   string        `json:"emojiId,omitempty"`
	FileKey   string        `json:"fileKey,omitempty"`
	Title     string        `json:"title,omitempty"`
	EmojiInfo *EmojiInfoMsg `json:"emojiInfo,omitempty"`
	Status    int32         `json:"status,omitempty"`
	CreatedAt string        `json:"createdAt,omitempty"`
	UpdatedAt string        `json:"updatedAt,omitempty"`
}

type EmojiPackageItem struct {
	PackageID   string `json:"packageId,omitempty"`
	Title       string `json:"title,omitempty"`
	CoverFile   string `json:"coverFile,omitempty"`
	UserID      string `json:"userId,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	Status      int32  `json:"status,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

type FileItem struct {
	ID           uint64 `json:"id,omitempty"`
	FileKey      string `json:"fileKey,omitempty"`
	OriginalName string `json:"originalName,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Path         string `json:"path,omitempty"`
	Md5          string `json:"md5,omitempty"`
	Type         string `json:"type,omitempty"`
	Source       string `json:"source,omitempty"`
	Url          string `json:"url,omitempty"` // asset 按来源生成的完整访问 URL
	CreatedAt    string `json:"createdAt,omitempty"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
}

type GetFileByIdReq struct {
	ID uint64 `json:"id,omitempty"`
}

type GetFileByIdRes struct {
	File *FileItem `json:"file,omitempty"`
}

type GetFileByMd5Req struct {
	Md5 string `json:"md5,omitempty"`
}

type GetFileByMd5Res struct {
	File *FileItem `json:"file,omitempty"`
}

type GetFileDetailReq struct {
	FileKey string `json:"fileKey,omitempty"`
}

type GetFileDetailRes struct {
	FileKey      string `json:"fileKey,omitempty"`
	OriginalName string `json:"originalName,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Path         string `json:"path,omitempty"`
	Md5          string `json:"md5,omitempty"`
	Type         string `json:"type,omitempty"`
	CreatedAt    string `json:"createdAt,omitempty"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
}

type ListEmojiCollectsReq struct {
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"pageSize,omitempty"`
	UserID    string `json:"userId,omitempty"`
	EmojiID   string `json:"emojiId,omitempty"`
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
}

type ListEmojiCollectsRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*EmojiCollectItem `json:"list,omitempty"`
}

type ListEmojiPackagesReq struct {
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"pageSize,omitempty"`
	UserID    string `json:"userId,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Title     string `json:"title,omitempty"`
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
	PackageID string `json:"packageId,omitempty"`
}

type ListEmojiPackagesRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*EmojiPackageItem `json:"list,omitempty"`
}

type ListEmojisReq struct {
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"pageSize,omitempty"`
	Title     string `json:"title,omitempty"`
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`
	EmojiID   string `json:"emojiId,omitempty"`
	PackageID string `json:"packageId,omitempty"`
}

type ListEmojisRes struct {
	Total int64        `json:"total,omitempty"`
	List  []*EmojiItem `json:"list,omitempty"`
}

type ListFilesReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	Type     string `json:"type,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

type ListFilesRes struct {
	Total int64       `json:"total,omitempty"`
	List  []*FileItem `json:"list,omitempty"`
}

type SaveEmojiPackageReq struct {
	PackageID        string  `json:"packageId,omitempty"`
	Title            string  `json:"title,omitempty"`
	CoverFile        string  `json:"coverFile,omitempty"`
	UserID           string  `json:"userId,omitempty"`
	Description      string  `json:"description,omitempty"`
	Type             string  `json:"type,omitempty"`
	PatchTitle       *string `json:"patchTitle,omitempty"`
	PatchCoverFile   *string `json:"patchCoverFile,omitempty"`
	PatchDescription *string `json:"patchDescription,omitempty"`
	PatchType        *string `json:"patchType,omitempty"`
	PatchStatus      *int32  `json:"patchStatus,omitempty"`
	Delete           *bool   `json:"delete,omitempty"`
}

type SaveEmojiPackageRes struct {
	PackageID string `json:"packageId,omitempty"`
}

type SaveEmojiReq struct {
	EmojiID      string        `json:"emojiId,omitempty"`
	FileKey      string        `json:"fileKey,omitempty"`
	Title        string        `json:"title,omitempty"`
	EmojiInfo    *EmojiInfoMsg `json:"emojiInfo,omitempty"`
	PatchFileKey *string       `json:"patchFileKey,omitempty"`
	PatchTitle   *string       `json:"patchTitle,omitempty"`
	Delete       *bool         `json:"delete,omitempty"`
}

type SaveEmojiRes struct {
	EmojiID string `json:"emojiId,omitempty"`
}

type SaveFileReq struct {
	OriginalName string `json:"originalName,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Path         string `json:"path,omitempty"`
	Md5          string `json:"md5,omitempty"`
	Type         string `json:"type,omitempty"`
	Source       string `json:"source,omitempty"`
	FileInfoJSON string `json:"fileInfoJson,omitempty"`
}

type SaveFileRes struct {
	FileKey string `json:"fileKey,omitempty"`
}

type UpdateEmojiPackageContentReq struct {
	PackageID string        `json:"packageId,omitempty"`
	Action    int32         `json:"action,omitempty"`
	EmojiID   string        `json:"emojiId,omitempty"`
	FileKey   string        `json:"fileKey,omitempty"`
	Title     string        `json:"title,omitempty"`
	EmojiInfo *EmojiInfoMsg `json:"emojiInfo,omitempty"`
}

type UpdateEmojiPackageContentRes struct {
	RelationID string `json:"relationId,omitempty"`
	EmojiID    string `json:"emojiId,omitempty"`
}

// 代领 asset 短时上传能力票：POST /beaver/api/asset/file/v1/upload_token（S2S 保护）。
type (
	GetUploadTokenReq struct {
		UserID string `json:"userId"`
	}
	GetUploadTokenRes struct {
		UploadToken string `json:"uploadToken"`
		ExpiresIn   int64  `json:"expiresIn"`
	}
)
