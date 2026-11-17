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
	ID         uint64 `json:"id,omitempty"`
	Level      string `json:"level,omitempty"`
	Data       string `json:"data,omitempty"`
	BucketID   string `json:"bucketId,omitempty"`
	BucketName string `json:"bucketName,omitempty"`
	Timestamp  int64  `json:"timestamp,omitempty"`
	CreatedAt  string `json:"createdAt,omitempty"`
}

type AdminQueryLogsReq struct {
	BucketID   string `json:"bucketId,omitempty"`
	Level      string `json:"level,omitempty"`
	StartTime  int64  `json:"startTime,omitempty"`
	EndTime    int64  `json:"endTime,omitempty"`
	Keyword    string `json:"keyword,omitempty"`
	UserFilter string `json:"userFilter,omitempty"`
	Page       int32  `json:"page,omitempty"`
	PageSize   int32  `json:"pageSize,omitempty"`
}

type AdminQueryLogsRes struct {
	Total int64           `json:"total,omitempty"`
	Logs  []*AdminLogItem `json:"logs,omitempty"`
}

type AppItem struct {
	ID          uint64 `json:"id,omitempty"`
	AppID       string `json:"appId,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"isActive,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

type AppVersionBrief struct {
	VersionID uint64 `json:"versionId,omitempty"`
	Version   string `json:"version,omitempty"`
}

type AppVersionsArchItem struct {
	ArchitectureID uint64             `json:"architectureId,omitempty"`
	ArchID         uint32             `json:"archId,omitempty"`
	Description    string             `json:"description,omitempty"`
	Versions       []*AppVersionBrief `json:"versions,omitempty"`
}

type ArchitectureItem struct {
	ID          uint64 `json:"id,omitempty"`
	AppID       string `json:"appId,omitempty"`
	AppName     string `json:"appName,omitempty"`
	PlatformID  uint32 `json:"platformId,omitempty"`
	ArchID      uint32 `json:"archId,omitempty"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"isActive,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

type ContentReportItem struct {
	ID             uint64   `json:"id,omitempty"`
	ReporterUserID string   `json:"reporterUserId,omitempty"`
	TargetType     int32    `json:"targetType,omitempty"`
	TargetID       string   `json:"targetId,omitempty"`
	ReasonType     int32    `json:"reasonType,omitempty"`
	Content        string   `json:"content,omitempty"`
	FileNames      []string `json:"fileNames,omitempty"`
	Status         int32    `json:"status,omitempty"`
	CaseID         uint64   `json:"caseId,omitempty"`
	HandlerID      string   `json:"handlerId,omitempty"`
	HandleRemark   string   `json:"handleRemark,omitempty"`
	CreatedAt      string   `json:"createdAt,omitempty"`
}

type CreateAppReq struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type CreateAppRes struct {
	ID    uint64 `json:"id,omitempty"`
	AppID string `json:"appId,omitempty"`
}

type CreateArchitectureReq struct {
	AppID       string `json:"appId,omitempty"`
	PlatformID  uint32 `json:"platformId,omitempty"`
	ArchID      uint32 `json:"archId,omitempty"`
	Description string `json:"description,omitempty"`
}

type CreateArchitectureRes struct {
	ID uint64 `json:"id,omitempty"`
}

type CreateVersionReq struct {
	ArchitectureID uint64 `json:"architectureId,omitempty"`
	Version        string `json:"version,omitempty"`
	FileUrl        string `json:"fileUrl,omitempty"`
	Description    string `json:"description,omitempty"`
	ReleaseNotes   string `json:"releaseNotes,omitempty"`
}

type CreateVersionRes struct {
	VersionID uint64 `json:"versionId,omitempty"`
}

type CreateWorkbenchAppReq struct {
	Name        string                `json:"name,omitempty"`
	Description string                `json:"description,omitempty"`
	Icon        string                `json:"icon,omitempty"`
	AppType     int32                 `json:"appType,omitempty"`
	ClientScope int32                 `json:"clientScope,omitempty"`
	EntryConfig *WorkbenchEntryConfig `json:"entryConfig,omitempty"`
	Category    int32                 `json:"category,omitempty"`
	Sort        int32                 `json:"sort,omitempty"`
	Status      int32                 `json:"status,omitempty"`
	Remark      string                `json:"remark,omitempty"`
	OperatorID  string                `json:"operatorId,omitempty"`
	OpenMode    int32                 `json:"openMode,omitempty"`
}

type CreateWorkbenchAppRes struct {
	WorkbenchAppID string `json:"workbenchAppId,omitempty"`
}

type DeleteFeedbackReq struct {
	ID uint64 `json:"id,omitempty"`
}

type DeleteFeedbackRes struct{}

type DeleteVersionReq struct {
	VersionID uint64 `json:"versionId,omitempty"`
}

type DeleteVersionRes struct{}

type DeleteWorkbenchAppReq struct {
	WorkbenchAppID string `json:"workbenchAppId,omitempty"`
}

type DeleteWorkbenchAppRes struct{}

type FeedbackItem struct {
	ID           uint64   `json:"id,omitempty"`
	UserID       string   `json:"userId,omitempty"`
	Content      string   `json:"content,omitempty"`
	Type         int32    `json:"type,omitempty"`
	Status       int32    `json:"status,omitempty"`
	FileNames    []string `json:"fileNames,omitempty"`
	HandlerID    int64    `json:"handlerId,omitempty"`
	HandleTime   string   `json:"handleTime,omitempty"`
	HandleResult string   `json:"handleResult,omitempty"`
	CreatedAt    string   `json:"createdAt,omitempty"`
	UpdatedAt    string   `json:"updatedAt,omitempty"`
}

type GetContentReportReq struct {
	ID uint64 `json:"id,omitempty"`
}

type GetContentReportRes struct {
	Report *ContentReportItem `json:"report,omitempty"`
}

type GetFeedbackReq struct {
	ID uint64 `json:"id,omitempty"`
}

type GetFeedbackRes struct {
	Feedback *FeedbackItem `json:"feedback,omitempty"`
}

type GetWorkbenchAppReq struct {
	WorkbenchAppID string `json:"workbenchAppId,omitempty"`
}

type GetWorkbenchAppRes struct {
	App *WorkbenchAppItem `json:"app,omitempty"`
}

type HandleFeedbackReq struct {
	ID           uint64 `json:"id,omitempty"`
	Status       int32  `json:"status,omitempty"`
	HandleResult string `json:"handleResult,omitempty"`
	HandlerID    string `json:"handlerId,omitempty"`
}

type HandleFeedbackRes struct{}

type ListAppVersionsReq struct {
	AppID    string `json:"appId,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
}

type ListAppVersionsRes struct {
	Total         int64                  `json:"total,omitempty"`
	Architectures []*AppVersionsArchItem `json:"architectures,omitempty"`
}

type ListAppsReq struct {
	Page     int32 `json:"page,omitempty"`
	PageSize int32 `json:"pageSize,omitempty"`
	IsActive *bool `json:"isActive,omitempty"`
}

type ListAppsRes struct {
	Total int64      `json:"total,omitempty"`
	Apps  []*AppItem `json:"apps,omitempty"`
}

type ListArchitecturesReq struct {
	AppID    string `json:"appId,omitempty"`
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	IsActive *bool  `json:"isActive,omitempty"`
}

type ListArchitecturesRes struct {
	Total         int64               `json:"total,omitempty"`
	Architectures []*ArchitectureItem `json:"architectures,omitempty"`
}

type ListContentReportsReq struct {
	Page           int32  `json:"page,omitempty"`
	PageSize       int32  `json:"pageSize,omitempty"`
	Status         int32  `json:"status,omitempty"`
	TargetType     int32  `json:"targetType,omitempty"`
	TargetID       string `json:"targetId,omitempty"`
	ReporterUserID string `json:"reporterUserId,omitempty"`
}

type ListContentReportsRes struct {
	Total int64                `json:"total,omitempty"`
	List  []*ContentReportItem `json:"list,omitempty"`
}

type ListFeedbackReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Type     int32  `json:"type,omitempty"`
	UserID   string `json:"userId,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

type ListFeedbackRes struct {
	Total int64           `json:"total,omitempty"`
	List  []*FeedbackItem `json:"list,omitempty"`
}

type ListReleasePoliciesReq struct {
	AppID string `json:"appId,omitempty"`
}

type ListReleasePoliciesRes struct {
	Policies []*ReleasePolicyItem `json:"policies,omitempty"`
}

type ListVersionsReq struct {
	ArchitectureID uint64 `json:"architectureId,omitempty"`
	Page           int32  `json:"page,omitempty"`
	PageSize       int32  `json:"pageSize,omitempty"`
}

type ListVersionsRes struct {
	Total    int64          `json:"total,omitempty"`
	Versions []*VersionItem `json:"versions,omitempty"`
}

type ListWorkbenchAppsReq struct {
	Page     int32  `json:"page,omitempty"`
	PageSize int32  `json:"pageSize,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Category *int32 `json:"category,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

type ListWorkbenchAppsRes struct {
	Total int64               `json:"total,omitempty"`
	List  []*WorkbenchAppItem `json:"list,omitempty"`
}

type ReleasePolicyItem struct {
	ID              uint64 `json:"id,omitempty"`
	AppID           string `json:"appId,omitempty"`
	ArchitectureID  uint64 `json:"architectureId,omitempty"`
	StableVersionID uint64 `json:"stableVersionId,omitempty"`
	GrayVersionID   uint64 `json:"grayVersionId,omitempty"`
	RolloutPercent  uint32 `json:"rolloutPercent,omitempty"`
	MinVersion      string `json:"minVersion,omitempty"`
	ForceUpdate     bool   `json:"forceUpdate,omitempty"`
	IsActive        bool   `json:"isActive,omitempty"`
	StableVersion   string `json:"stableVersion,omitempty"`
	GrayVersion     string `json:"grayVersion,omitempty"`
	CreatedAt       string `json:"createdAt,omitempty"`
	UpdatedAt       string `json:"updatedAt,omitempty"`
}

type UpdateArchitectureReq struct {
	ID          uint64 `json:"id,omitempty"`
	Description string `json:"description,omitempty"`
	IsActive    bool   `json:"isActive,omitempty"`
}

type UpdateArchitectureRes struct{}

type UpdateContentReportsReq struct {
	IDs          []uint64 `json:"ids,omitempty"`
	Action       int32    `json:"action,omitempty"`
	HandlerID    string   `json:"handlerId,omitempty"`
	HandleRemark string   `json:"handleRemark,omitempty"`
	CaseID       uint64   `json:"caseId,omitempty"`
}

type UpdateContentReportsRes struct {
	AffectedCount int64 `json:"affectedCount,omitempty"`
}

type UpdateWorkbenchAppReq struct {
	WorkbenchAppID string                `json:"workbenchAppId,omitempty"`
	Name           string                `json:"name,omitempty"`
	Description    string                `json:"description,omitempty"`
	Icon           string                `json:"icon,omitempty"`
	AppType        *int32                `json:"appType,omitempty"`
	ClientScope    *int32                `json:"clientScope,omitempty"`
	EntryConfig    *WorkbenchEntryConfig `json:"entryConfig,omitempty"`
	Category       *int32                `json:"category,omitempty"`
	Sort           *int32                `json:"sort,omitempty"`
	Status         *int32                `json:"status,omitempty"`
	Remark         string                `json:"remark,omitempty"`
	OperatorID     string                `json:"operatorId,omitempty"`
	OpenMode       *int32                `json:"openMode,omitempty"`
}

type UpdateWorkbenchAppRes struct{}

type UpsertReleasePolicyReq struct {
	AppID           string `json:"appId,omitempty"`
	ArchitectureID  uint64 `json:"architectureId,omitempty"`
	StableVersionID uint64 `json:"stableVersionId,omitempty"`
	GrayVersionID   uint64 `json:"grayVersionId,omitempty"`
	RolloutPercent  uint32 `json:"rolloutPercent,omitempty"`
	MinVersion      string `json:"minVersion,omitempty"`
	ForceUpdate     bool   `json:"forceUpdate,omitempty"`
	IsActive        bool   `json:"isActive,omitempty"`
}

type UpsertReleasePolicyRes struct {
	ID uint64 `json:"id,omitempty"`
}

type VersionItem struct {
	VersionID      uint64 `json:"versionId,omitempty"`
	ArchitectureID uint64 `json:"architectureId,omitempty"`
	Version        string `json:"version,omitempty"`
	FileUrl        string `json:"fileUrl,omitempty"`
	Description    string `json:"description,omitempty"`
	ReleaseNotes   string `json:"releaseNotes,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
}

type WorkbenchAppItem struct {
	ID             uint64                `json:"id,omitempty"`
	WorkbenchAppID string                `json:"workbenchAppId,omitempty"`
	Name           string                `json:"name,omitempty"`
	Description    string                `json:"description,omitempty"`
	Icon           string                `json:"icon,omitempty"`
	AppType        int32                 `json:"appType,omitempty"`
	ClientScope    int32                 `json:"clientScope,omitempty"`
	EntryConfig    *WorkbenchEntryConfig `json:"entryConfig,omitempty"`
	Category       int32                 `json:"category,omitempty"`
	Sort           int32                 `json:"sort,omitempty"`
	Status         int32                 `json:"status,omitempty"`
	CreatedBy      string                `json:"createdBy,omitempty"`
	LastModifiedBy string                `json:"lastModifiedBy,omitempty"`
	Remark         string                `json:"remark,omitempty"`
	CreatedAt      string                `json:"createdAt,omitempty"`
	UpdatedAt      string                `json:"updatedAt,omitempty"`
	OpenMode       int32                 `json:"openMode,omitempty"`
}

type WorkbenchEntryConfig struct {
	Type   int32  `json:"type,omitempty"`
	Pc     string `json:"pc,omitempty"`
	Mobile string `json:"mobile,omitempty"`
}
