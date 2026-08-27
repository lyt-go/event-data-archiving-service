package model

import (
	"strings"
	"time"
)

// ArchiveRecord 表示一条被归档的数据记录。
type ArchiveRecord struct {
	ID          string    `json:"id"`
	TaskID      string    `json:"task_id"`
	SourceID    string    `json:"source_id"`
	DataSummary string    `json:"data_summary"`
	ArchivedAt  time.Time `json:"archived_at"`
}

func (r *ArchiveRecord) Validate() error {
	r.TaskID = strings.TrimSpace(r.TaskID)
	r.SourceID = strings.TrimSpace(r.SourceID)
	r.DataSummary = strings.TrimSpace(r.DataSummary)
	if r.TaskID == "" {
		return NewValidationError("task_id", "归档任务 ID 不能为空")
	}
	if r.SourceID == "" {
		return NewValidationError("source_id", "源记录 ID 不能为空")
	}
	return nil
}

type ArchiveRecordFilter struct {
	TaskID   string
	SourceID string
}

func (f ArchiveRecordFilter) Match(r *ArchiveRecord) bool {
	if f.TaskID != "" && r.TaskID != f.TaskID {
		return false
	}
	if f.SourceID != "" && r.SourceID != f.SourceID {
		return false
	}
	return true
}
