package model

import (
	"strings"
	"time"
)

const (
	RestoreTaskPending = "pending"
	RestoreTaskRunning = "running"
	RestoreTaskSuccess = "success"
	RestoreTaskFailed  = "failed"
)

var restoreTaskTransitions = map[string]map[string]bool{
	RestoreTaskPending: {RestoreTaskRunning: true, RestoreTaskFailed: true},
	RestoreTaskRunning: {RestoreTaskSuccess: true, RestoreTaskFailed: true},
	RestoreTaskSuccess: {},
	RestoreTaskFailed:  {},
}

// RestoreTask 表示一次从归档中恢复数据的任务。
type RestoreTask struct {
	ID            string     `json:"id"`
	ArchiveTaskID string     `json:"archive_task_id"`
	Status        string     `json:"status"`
	RequestedBy   string     `json:"requested_by"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func CanTransitionRestore(from, to string) bool {
	if m, ok := restoreTaskTransitions[from]; ok {
		return m[to]
	}
	return false
}

func (t *RestoreTask) Validate() error {
	t.ArchiveTaskID = strings.TrimSpace(t.ArchiveTaskID)
	t.RequestedBy = strings.TrimSpace(t.RequestedBy)
	if t.ArchiveTaskID == "" {
		return NewValidationError("archive_task_id", "归档任务 ID 不能为空")
	}
	if t.Status == "" {
		t.Status = RestoreTaskPending
	}
	if t.Status != RestoreTaskPending && t.Status != RestoreTaskRunning &&
		t.Status != RestoreTaskSuccess && t.Status != RestoreTaskFailed {
		return NewValidationError("status", "恢复任务状态不合法")
	}
	return nil
}

type RestoreTaskFilter struct {
	ArchiveTaskID string
	Status        string
}

func (f RestoreTaskFilter) Match(t *RestoreTask) bool {
	if f.ArchiveTaskID != "" && t.ArchiveTaskID != f.ArchiveTaskID {
		return false
	}
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	return true
}
