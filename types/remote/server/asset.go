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

// A 主体（beaver-server）核心能力 S2S 出入参类型（asset 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type BatchDeleteFilesReq struct {
	Ids []uint64 `json:"ids,omitempty"`
}

type BatchDeleteFilesRes struct {
	Paths []string `json:"paths,omitempty"`
}

type DeleteFileReq struct {
	Id uint64 `json:"id,omitempty"`
}

type DeleteFileRes struct {
	Path string `json:"path,omitempty"`
}

type EmojiCollectItem struct {
	CollectId    string `json:"collect_id,omitempty"`
	UserId       string `json:"user_id,omitempty"`
	EmojiId      string `json:"emoji_id,omitempty"`
	EmojiTitle   string `json:"emoji_title,omitempty"`
	EmojiFileKey string `json:"emoji_file_key,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

type EmojiInfoMsg struct {
	Width  int32 `json:"width,omitempty"`
	Height int32 `json:"height,omitempty"`
}

type EmojiItem struct {
	EmojiId   string        `json:"emoji_id,omitempty"`
	FileKey   string        `json:"file_key,omitempty"`
	Title     string        `json:"title,omitempty"`
	EmojiInfo *EmojiInfoMsg `json:"emoji_info,omitempty"`
	Status    int32         `json:"status,omitempty"`
	CreatedAt string        `json:"created_at,omitempty"`
	UpdatedAt string        `json:"updated_at,omitempty"`
}

type EmojiPackageItem struct {
	PackageId   string `json:"package_id,omitempty"`
	Title       string `json:"title,omitempty"`
	CoverFile   string `json:"cover_file,omitempty"`
	UserId      string `json:"user_id,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	Status      int32  `json:"status,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type FileItem struct {
	Id           uint64 `json:"id,omitempty"`
	FileKey      string `json:"file_key,omitempty"`
	OriginalName string `json:"original_name,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Path         string `json:"path,omitempty"`
	Md5          string `json:"md5,omitempty"`
	Type         string `json:"type,omitempty"`
	Source       string `json:"source,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

type GetFileByIdReq struct {
	Id uint64 `json:"id,omitempty"`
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

type GetQiniuUploadTokenReq struct{}

type GetQiniuUploadTokenRes struct {
	UploadToken string `json:"uploadToken,omitempty"`
	ExpiresIn   int64  `json:"expiresIn,omitempty"`
}

type ListEmojiCollectsReq struct {
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"page_size,omitempty"`
	UserId    string `json:"user_id,omitempty"`
	EmojiId   string `json:"emoji_id,omitempty"`
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time,omitempty"`
}

type ListEmojiCollectsRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*EmojiCollectItem `json:"list,omitempty"`
}

type ListEmojiPackagesReq struct {
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"page_size,omitempty"`
	UserId    string `json:"user_id,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Title     string `json:"title,omitempty"`
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time,omitempty"`
	PackageId string `json:"package_id,omitempty"`
}

type ListEmojiPackagesRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*EmojiPackageItem `json:"list,omitempty"`
}

type ListEmojisReq struct {
	Page      int32  `json:"page,omitempty"`
	PageSize  int32  `json:"page_size,omitempty"`
	Title     string `json:"title,omitempty"`
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time,omitempty"`
	EmojiId   string `json:"emoji_id,omitempty"`
	PackageId string `json:"package_id,omitempty"`
}

type ListEmojisRes struct {
	Total int64        `json:"total,omitempty"`
	List  []*EmojiItem `json:"list,omitempty"`
}

type ListFilesReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
	Type     string `json:"type,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

type ListFilesRes struct {
	Total int64       `json:"total,omitempty"`
	List  []*FileItem `json:"list,omitempty"`
}

type SaveEmojiPackageReq struct {
	PackageId        string  `json:"package_id,omitempty"`
	Title            string  `json:"title,omitempty"`
	CoverFile        string  `json:"cover_file,omitempty"`
	UserId           string  `json:"user_id,omitempty"`
	Description      string  `json:"description,omitempty"`
	Type             string  `json:"type,omitempty"`
	PatchTitle       *string `json:"patch_title,omitempty"`
	PatchCoverFile   *string `json:"patch_cover_file,omitempty"`
	PatchDescription *string `json:"patch_description,omitempty"`
	PatchType        *string `json:"patch_type,omitempty"`
	PatchStatus      *int32  `json:"patch_status,omitempty"`
	Delete           *bool   `json:"delete,omitempty"`
}

type SaveEmojiPackageRes struct {
	PackageId string `json:"package_id,omitempty"`
}

type SaveEmojiReq struct {
	EmojiId      string        `json:"emoji_id,omitempty"`
	FileKey      string        `json:"file_key,omitempty"`
	Title        string        `json:"title,omitempty"`
	EmojiInfo    *EmojiInfoMsg `json:"emoji_info,omitempty"`
	PatchFileKey *string       `json:"patch_file_key,omitempty"`
	PatchTitle   *string       `json:"patch_title,omitempty"`
	Delete       *bool         `json:"delete,omitempty"`
}

type SaveEmojiRes struct {
	EmojiId string `json:"emoji_id,omitempty"`
}

type SaveFileReq struct {
	OriginalName string `json:"original_name,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Path         string `json:"path,omitempty"`
	Md5          string `json:"md5,omitempty"`
	Type         string `json:"type,omitempty"`
	Source       string `json:"source,omitempty"`
	FileInfoJson string `json:"file_info_json,omitempty"`
}

type SaveFileRes struct {
	FileKey string `json:"file_key,omitempty"`
}

type UpdateEmojiPackageContentReq struct {
	PackageId string        `json:"package_id,omitempty"`
	Action    int32         `json:"action,omitempty"`
	EmojiId   string        `json:"emoji_id,omitempty"`
	FileKey   string        `json:"file_key,omitempty"`
	Title     string        `json:"title,omitempty"`
	EmojiInfo *EmojiInfoMsg `json:"emoji_info,omitempty"`
}

type UpdateEmojiPackageContentRes struct {
	RelationId string `json:"relation_id,omitempty"`
	EmojiId    string `json:"emoji_id,omitempty"`
}
