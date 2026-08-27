package model

import (
	"strings"
	"time"
)

const (
	RetentionActionDelete   = "delete"
	RetentionActionArchive  = "archive"
	RetentionActionNotify   = "notify"
)

// RetentionRule 表示一条数据保留规则。
type RetentionRule struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	MaxAgeDays int       `json:"max_age_days"`
	Action     string    `json:"action"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (r *RetentionRule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Action = strings.TrimSpace(r.Action)
	if r.Name == "" {
		return NewValidationError("name", "保留规则名称不能为空")
	}
	if r.MaxAgeDays <= 0 {
		return NewValidationError("max_age_days", "最大保留天数必须大于 0")
	}
	if r.Action == "" {
		r.Action = RetentionActionArchive
	}
	if r.Action != RetentionActionDelete && r.Action != RetentionActionArchive && r.Action != RetentionActionNotify {
		return NewValidationError("action", "保留动作不合法")
	}
	return nil
}

type RetentionRuleFilter struct {
	Action  string
	Enabled *bool
}

func (f RetentionRuleFilter) Match(r *RetentionRule) bool {
	if f.Action != "" && r.Action != f.Action {
		return false
	}
	if f.Enabled != nil && r.Enabled != *f.Enabled {
		return false
	}
	return true
}
