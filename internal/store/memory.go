package store

import (
	"sync"

	"dataarchiving/internal/model"
)

type MemoryStore struct {
	mu              sync.RWMutex
	archivePolicies map[string]*model.ArchivePolicy
	storageBuckets  map[string]*model.StorageBucket
	archiveTasks    map[string]*model.ArchiveTask
	archiveRecords  map[string]*model.ArchiveRecord
	restoreTasks    map[string]*model.RestoreTask
	retentionRules  map[string]*model.RetentionRule
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		archivePolicies: make(map[string]*model.ArchivePolicy),
		storageBuckets:  make(map[string]*model.StorageBucket),
		archiveTasks:    make(map[string]*model.ArchiveTask),
		archiveRecords:  make(map[string]*model.ArchiveRecord),
		restoreTasks:    make(map[string]*model.RestoreTask),
		retentionRules:  make(map[string]*model.RetentionRule),
	}
}

var _ Store = (*MemoryStore)(nil)
