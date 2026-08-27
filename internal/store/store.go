// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"dataarchiving/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// archive_policy 归档策略
	CreateArchivePolicy(p *model.ArchivePolicy) error
	GetArchivePolicy(id string) (*model.ArchivePolicy, error)
	ListArchivePolicies() []*model.ArchivePolicy
	UpdateArchivePolicy(p *model.ArchivePolicy) error
	DeleteArchivePolicy(id string) error

	// storage_bucket 存储位置
	CreateStorageBucket(b *model.StorageBucket) error
	GetStorageBucket(id string) (*model.StorageBucket, error)
	ListStorageBuckets() []*model.StorageBucket
	UpdateStorageBucket(b *model.StorageBucket) error
	DeleteStorageBucket(id string) error

	// archive_task 归档任务
	CreateArchiveTask(t *model.ArchiveTask) error
	GetArchiveTask(id string) (*model.ArchiveTask, error)
	ListArchiveTasks() []*model.ArchiveTask
	UpdateArchiveTask(t *model.ArchiveTask) error
	DeleteArchiveTask(id string) error

	// archive_record 归档记录
	CreateArchiveRecord(r *model.ArchiveRecord) error
	GetArchiveRecord(id string) (*model.ArchiveRecord, error)
	ListArchiveRecords() []*model.ArchiveRecord
	DeleteArchiveRecord(id string) error

	// restore_task 恢复任务
	CreateRestoreTask(t *model.RestoreTask) error
	GetRestoreTask(id string) (*model.RestoreTask, error)
	ListRestoreTasks() []*model.RestoreTask
	UpdateRestoreTask(t *model.RestoreTask) error
	DeleteRestoreTask(id string) error

	// retention_rule 保留规则
	CreateRetentionRule(r *model.RetentionRule) error
	GetRetentionRule(id string) (*model.RetentionRule, error)
	ListRetentionRules() []*model.RetentionRule
	UpdateRetentionRule(r *model.RetentionRule) error
	DeleteRetentionRule(id string) error
}
