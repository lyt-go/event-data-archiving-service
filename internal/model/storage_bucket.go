package model

import (
	"strings"
	"time"
)

const (
	BucketLocal  = "local"
	BucketRemote = "remote"
)

// StorageBucket 表示一个归档存储位置。
type StorageBucket struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Path          string    `json:"path"`
	CapacityBytes int64     `json:"capacity_bytes"`
	UsedBytes     int64     `json:"used_bytes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (b *StorageBucket) Validate() error {
	b.Name = strings.TrimSpace(b.Name)
	b.Path = strings.TrimSpace(b.Path)
	if b.Name == "" {
		return NewValidationError("name", "存储位置名称不能为空")
	}
	if b.Type == "" {
		b.Type = BucketLocal
	}
	if b.Type != BucketLocal && b.Type != BucketRemote {
		return NewValidationError("type", "存储类型不合法")
	}
	if b.Path == "" {
		return NewValidationError("path", "存储路径不能为空")
	}
	if b.CapacityBytes < 0 || b.UsedBytes < 0 {
		return NewValidationError("capacity_bytes", "容量不能为负")
	}
	return nil
}

// RemainingBytes 返回剩余可用空间。
func (b *StorageBucket) RemainingBytes() int64 {
	return b.CapacityBytes - b.UsedBytes
}

type StorageBucketFilter struct {
	Type    string
	Keyword string
}

func (f StorageBucketFilter) Match(b *StorageBucket) bool {
	if f.Type != "" && b.Type != f.Type {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(b.Name), k) {
			return false
		}
	}
	return true
}
