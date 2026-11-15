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

// A 主体（beaver-server）核心能力 S2S 出入参类型（platform 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type AdminLogItem struct {
	Id         uint64 `json:"id,omitempty"`
	Level      string `json:"level,omitempty"`
	Data       string `json:"data,omitempty"`
	BucketId   string `json:"bucket_id,omitempty"`
	BucketName string `json:"bucket_name,omitempty"`
	Timestamp  int64  `json:"timestamp,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
}

type AdminQueryLogsReq struct {
	BucketId   string `json:"bucket_id,omitempty"`
	Level      string `json:"level,omitempty"`
	StartTime  int64  `json:"start_time,omitempty"`
	EndTime    int64  `json:"end_time,omitempty"`
	Keyword    string `json:"keyword,omitempty"`
	UserFilter string `json:"user_filter,omitempty"`
	Page       int32  `json:"page,omitempty"`
	PageSize   int32  `json:"page_size,omitempty"`
}

type AdminQueryLogsRes struct {
	Total int64           `json:"total,omitempty"`
	Logs  []*AdminLogItem `json:"logs,omitempty"`
}

type AppItem struct {
	Id          uint64 `json:"id,omitempty"`
	AppId       string `json:"app_id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"is_active,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type AppVersionBrief struct {
	VersionId uint64 `json:"version_id,omitempty"`
	Version   string `json:"version,omitempty"`
}

type AppVersionsArchItem struct {
	ArchitectureId uint64             `json:"architecture_id,omitempty"`
	ArchId         uint32             `json:"arch_id,omitempty"`
	Description    string             `json:"description,omitempty"`
	Versions       []*AppVersionBrief `json:"versions,omitempty"`
}

type ArchitectureItem struct {
	Id          uint64 `json:"id,omitempty"`
	AppId       string `json:"app_id,omitempty"`
	AppName     string `json:"app_name,omitempty"`
	PlatformId  uint32 `json:"platform_id,omitempty"`
	ArchId      uint32 `json:"arch_id,omitempty"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"is_active,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type ContentReportItem struct {
	Id             uint64   `json:"id,omitempty"`
	ReporterUserId string   `json:"reporter_user_id,omitempty"`
	TargetType     int32    `json:"target_type,omitempty"`
	TargetId       string   `json:"target_id,omitempty"`
	ReasonType     int32    `json:"reason_type,omitempty"`
	Content        string   `json:"content,omitempty"`
	FileNames      []string `json:"file_names,omitempty"`
	Status         int32    `json:"status,omitempty"`
	CaseId         uint64   `json:"case_id,omitempty"`
	HandlerId      string   `json:"handler_id,omitempty"`
	HandleRemark   string   `json:"handle_remark,omitempty"`
	CreatedAt      string   `json:"created_at,omitempty"`
}

type CreateAppReq struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type CreateAppRes struct {
	Id    uint64 `json:"id,omitempty"`
	AppId string `json:"app_id,omitempty"`
}

type CreateArchitectureReq struct {
	AppId       string `json:"app_id,omitempty"`
	PlatformId  uint32 `json:"platform_id,omitempty"`
	ArchId      uint32 `json:"arch_id,omitempty"`
	Description string `json:"description,omitempty"`
}

type CreateArchitectureRes struct {
	Id uint64 `json:"id,omitempty"`
}

type CreateVersionReq struct {
	ArchitectureId uint64 `json:"architecture_id,omitempty"`
	Version        string `json:"version,omitempty"`
	FileUrl        string `json:"file_url,omitempty"`
	Description    string `json:"description,omitempty"`
	ReleaseNotes   string `json:"release_notes,omitempty"`
}

type CreateVersionRes struct {
	VersionId uint64 `json:"version_id,omitempty"`
}

type CreateWorkbenchAppReq struct {
	Name        string                `json:"name,omitempty"`
	Description string                `json:"description,omitempty"`
	Icon        string                `json:"icon,omitempty"`
	AppType     int32                 `json:"app_type,omitempty"`
	ClientScope int32                 `json:"client_scope,omitempty"`
	EntryConfig *WorkbenchEntryConfig `json:"entry_config,omitempty"`
	Category    int32                 `json:"category,omitempty"`
	Sort        int32                 `json:"sort,omitempty"`
	Status      int32                 `json:"status,omitempty"`
	Remark      string                `json:"remark,omitempty"`
	OperatorId  string                `json:"operator_id,omitempty"`
	OpenMode    int32                 `json:"open_mode,omitempty"`
}

type CreateWorkbenchAppRes struct {
	WorkbenchAppId string `json:"workbench_app_id,omitempty"`
}

type DeleteFeedbackReq struct {
	Id uint64 `json:"id,omitempty"`
}

type DeleteFeedbackRes struct{}

type DeleteVersionReq struct {
	VersionId uint64 `json:"version_id,omitempty"`
}

type DeleteVersionRes struct{}

type DeleteWorkbenchAppReq struct {
	WorkbenchAppId string `json:"workbench_app_id,omitempty"`
}

type DeleteWorkbenchAppRes struct{}

type FeedbackItem struct {
	Id           uint64   `json:"id,omitempty"`
	UserId       string   `json:"user_id,omitempty"`
	Content      string   `json:"content,omitempty"`
	Type         int32    `json:"type,omitempty"`
	Status       int32    `json:"status,omitempty"`
	FileNames    []string `json:"file_names,omitempty"`
	HandlerId    int64    `json:"handler_id,omitempty"`
	HandleTime   string   `json:"handle_time,omitempty"`
	HandleResult string   `json:"handle_result,omitempty"`
	CreatedAt    string   `json:"created_at,omitempty"`
	UpdatedAt    string   `json:"updated_at,omitempty"`
}

type GetContentReportReq struct {
	Id uint64 `json:"id,omitempty"`
}

type GetContentReportRes struct {
	Report *ContentReportItem `json:"report,omitempty"`
}

type GetFeedbackReq struct {
	Id uint64 `json:"id,omitempty"`
}

type GetFeedbackRes struct {
	Feedback *FeedbackItem `json:"feedback,omitempty"`
}

type GetWorkbenchAppReq struct {
	WorkbenchAppId string `json:"workbench_app_id,omitempty"`
}

type GetWorkbenchAppRes struct {
	App *WorkbenchAppItem `json:"app,omitempty"`
}

type HandleFeedbackReq struct {
	Id           uint64 `json:"id,omitempty"`
	Status       int32  `json:"status,omitempty"`
	HandleResult string `json:"handle_result,omitempty"`
	HandlerId    string `json:"handler_id,omitempty"`
}

type HandleFeedbackRes struct{}

type ListAppVersionsReq struct {
	AppId    string `json:"app_id,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
}

type ListAppVersionsRes struct {
	Total         int64                  `json:"total,omitempty"`
	Architectures []*AppVersionsArchItem `json:"architectures,omitempty"`
}

type ListAppsReq struct {
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"page_size,omitempty"`
	IsActive *bool `json:"is_active,omitempty"`
}

type ListAppsRes struct {
	Total int64      `json:"total,omitempty"`
	Apps  []*AppItem `json:"apps,omitempty"`
}

type ListArchitecturesReq struct {
	AppId    string `json:"app_id,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
	IsActive *bool  `json:"is_active,omitempty"`
}

type ListArchitecturesRes struct {
	Total         int64               `json:"total,omitempty"`
	Architectures []*ArchitectureItem `json:"architectures,omitempty"`
}

type ListContentReportsReq struct {
	Page           int32  `json:"page,omitempty"`
	PageSize       int32  `json:"page_size,omitempty"`
	Status         int32  `json:"status,omitempty"`
	TargetType     int32  `json:"target_type,omitempty"`
	TargetId       string `json:"target_id,omitempty"`
	ReporterUserId string `json:"reporter_user_id,omitempty"`
}

type ListContentReportsRes struct {
	Total int64                `json:"total,omitempty"`
	List  []*ContentReportItem `json:"list,omitempty"`
}

type ListFeedbackReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Type     int32  `json:"type,omitempty"`
	UserId   string `json:"user_id,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

type ListFeedbackRes struct {
	Total int64           `json:"total,omitempty"`
	List  []*FeedbackItem `json:"list,omitempty"`
}

type ListReleasePoliciesReq struct {
	AppId string `json:"app_id,omitempty"`
}

type ListReleasePoliciesRes struct {
	Policies []*ReleasePolicyItem `json:"policies,omitempty"`
}

type ListVersionsReq struct {
	ArchitectureId uint64 `json:"architecture_id,omitempty"`
	Page           int32  `json:"page,omitempty"`
	PageSize       int32  `json:"page_size,omitempty"`
}

type ListVersionsRes struct {
	Total    int64          `json:"total,omitempty"`
	Versions []*VersionItem `json:"versions,omitempty"`
}

type ListWorkbenchAppsReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"page_size,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Category *int32 `json:"category,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

type ListWorkbenchAppsRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*WorkbenchAppItem `json:"list,omitempty"`
}

type ReleasePolicyItem struct {
	Id              uint64 `json:"id,omitempty"`
	AppId           string `json:"app_id,omitempty"`
	ArchitectureId  uint64 `json:"architecture_id,omitempty"`
	StableVersionId uint64 `json:"stable_version_id,omitempty"`
	GrayVersionId   uint64 `json:"gray_version_id,omitempty"`
	RolloutPercent  uint32 `json:"rollout_percent,omitempty"`
	MinVersion      string `json:"min_version,omitempty"`
	ForceUpdate     bool   `json:"force_update,omitempty"`
	IsActive        bool   `json:"is_active,omitempty"`
	StableVersion   string `json:"stable_version,omitempty"`
	GrayVersion     string `json:"gray_version,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
	UpdatedAt       string `json:"updated_at,omitempty"`
}

type UpdateArchitectureReq struct {
	Id          uint64 `json:"id,omitempty"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"is_active,omitempty"`
}

type UpdateArchitectureRes struct{}

type UpdateContentReportsReq struct {
	Ids          []uint64 `json:"ids,omitempty"`
	Action       int32    `json:"action,omitempty"`
	HandlerId    string   `json:"handler_id,omitempty"`
	HandleRemark string   `json:"handle_remark,omitempty"`
	CaseId       uint64   `json:"case_id,omitempty"`
}

type UpdateContentReportsRes struct {
	AffectedCount int64 `json:"affected_count,omitempty"`
}

type UpdateWorkbenchAppReq struct {
	WorkbenchAppId string                `json:"workbench_app_id,omitempty"`
	Name           string                `json:"name,omitempty"`
	Description    string                `json:"description,omitempty"`
	Icon           string                `json:"icon,omitempty"`
	AppType        *int32                `json:"app_type,omitempty"`
	ClientScope    *int32                `json:"client_scope,omitempty"`
	EntryConfig    *WorkbenchEntryConfig `json:"entry_config,omitempty"`
	Category       *int32                `json:"category,omitempty"`
	Sort           *int32                `json:"sort,omitempty"`
	Status         *int32                `json:"status,omitempty"`
	Remark         string                `json:"remark,omitempty"`
	OperatorId     string                `json:"operator_id,omitempty"`
	OpenMode       *int32                `json:"open_mode,omitempty"`
}

type UpdateWorkbenchAppRes struct{}

type UpsertReleasePolicyReq struct {
	AppId           string `json:"app_id,omitempty"`
	ArchitectureId  uint64 `json:"architecture_id,omitempty"`
	StableVersionId uint64 `json:"stable_version_id,omitempty"`
	GrayVersionId   uint64 `json:"gray_version_id,omitempty"`
	RolloutPercent  uint32 `json:"rollout_percent,omitempty"`
	MinVersion      string `json:"min_version,omitempty"`
	ForceUpdate     bool   `json:"force_update,omitempty"`
	IsActive        bool   `json:"is_active,omitempty"`
}

type UpsertReleasePolicyRes struct {
	Id uint64 `json:"id,omitempty"`
}

type VersionItem struct {
	VersionId      uint64 `json:"version_id,omitempty"`
	ArchitectureId uint64 `json:"architecture_id,omitempty"`
	Version        string `json:"version,omitempty"`
	FileUrl        string `json:"file_url,omitempty"`
	Description    string `json:"description,omitempty"`
	ReleaseNotes   string `json:"release_notes,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type WorkbenchAppItem struct {
	Id             uint64                `json:"id,omitempty"`
	WorkbenchAppId string                `json:"workbench_app_id,omitempty"`
	Name           string                `json:"name,omitempty"`
	Description    string                `json:"description,omitempty"`
	Icon           string                `json:"icon,omitempty"`
	AppType        int32                 `json:"app_type,omitempty"`
	ClientScope    int32                 `json:"client_scope,omitempty"`
	EntryConfig    *WorkbenchEntryConfig `json:"entry_config,omitempty"`
	Category       int32                 `json:"category,omitempty"`
	Sort           int32                 `json:"sort,omitempty"`
	Status         int32                 `json:"status,omitempty"`
	CreatedBy      string                `json:"created_by,omitempty"`
	LastModifiedBy string                `json:"last_modified_by,omitempty"`
	Remark         string                `json:"remark,omitempty"`
	CreatedAt      string                `json:"created_at,omitempty"`
	UpdatedAt      string                `json:"updated_at,omitempty"`
	OpenMode       int32                 `json:"open_mode,omitempty"`
}

type WorkbenchEntryConfig struct {
	Type   int32  `json:"type,omitempty"`
	Pc     string `json:"pc,omitempty"`
	Mobile string `json:"mobile,omitempty"`
}
