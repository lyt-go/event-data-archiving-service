package model

import (
	"strings"
	"time"
)

const (
	ArchiveTaskPending = "pending"
	ArchiveTaskRunning = "running"
	ArchiveTaskSuccess = "success"
	ArchiveTaskFailed  = "failed"
)

var archiveTaskTransitions = map[string]map[string]bool{
	ArchiveTaskPending: {ArchiveTaskRunning: true, ArchiveTaskFailed: true},
	ArchiveTaskRunning: {ArchiveTaskSuccess: true, ArchiveTaskFailed: true},
	ArchiveTaskSuccess: {},
	ArchiveTaskFailed:  {},
}

// ArchiveTask 表示一次归档任务的执行。
type ArchiveTask struct {
	ID              string     `json:"id"`
	PolicyID        string     `json:"policy_id"`
	Status          string     `json:"status"`
	TotalRecords    int        `json:"total_records"`
	ArchivedRecords int        `json:"archived_records"`
	StartedAt       *time.Time `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CanTransition(from, to string) bool {
	if m, ok := archiveTaskTransitions[from]; ok {
		return m[to]
	}
	return false
}

func (t *ArchiveTask) Validate() error {
	t.PolicyID = strings.TrimSpace(t.PolicyID)
	if t.PolicyID == "" {
		return NewValidationError("policy_id", "归档策略 ID 不能为空")
	}
	if t.Status == "" {
		t.Status = ArchiveTaskPending
	}
	if t.Status != ArchiveTaskPending && t.Status != ArchiveTaskRunning &&
		t.Status != ArchiveTaskSuccess && t.Status != ArchiveTaskFailed {
		return NewValidationError("status", "归档任务状态不合法")
	}
	if t.TotalRecords < 0 || t.ArchivedRecords < 0 {
		return NewValidationError("total_records", "记录数不能为负")
	}
	return nil
}

type ArchiveTaskFilter struct {
	PolicyID string
	Status   string
}

func (f ArchiveTaskFilter) Match(t *ArchiveTask) bool {
	if f.PolicyID != "" && t.PolicyID != f.PolicyID {
		return false
	}
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	return true
}
