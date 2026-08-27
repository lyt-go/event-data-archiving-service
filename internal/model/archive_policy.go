package model

import (
	"strings"
	"time"
)

// ArchivePolicy 表示一条数据归档策略。
type ArchivePolicy struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Source         string    `json:"source"`
	RetentionDays  int       `json:"retention_days"`
	TargetBucketID string    `json:"target_bucket_id"`
	Schedule       string    `json:"schedule"`
	Enabled        bool      `json:"enabled"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (p *ArchivePolicy) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Source = strings.TrimSpace(p.Source)
	p.TargetBucketID = strings.TrimSpace(p.TargetBucketID)
	p.Schedule = strings.TrimSpace(p.Schedule)
	if p.Name == "" {
		return NewValidationError("name", "策略名称不能为空")
	}
	if p.Source == "" {
		return NewValidationError("source", "数据源不能为空")
	}
	if p.RetentionDays <= 0 {
		return NewValidationError("retention_days", "保留天数必须大于 0")
	}
	if p.Schedule == "" {
		p.Schedule = "0 2 * * *"
	}
	return nil
}

type ArchivePolicyFilter struct {
	Keyword string
	Enabled *bool
}

func (f ArchivePolicyFilter) Match(p *ArchivePolicy) bool {
	if f.Enabled != nil && p.Enabled != *f.Enabled {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) &&
			!strings.Contains(strings.ToLower(p.Source), k) {
			return false
		}
	}
	return true
}
