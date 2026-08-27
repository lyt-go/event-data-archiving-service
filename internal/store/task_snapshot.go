package store

import (
	"sync"

	"dataarchiving/internal/model"
)

type TaskSnapshotBook struct {
	mu    sync.RWMutex
	tasks map[string]*model.ArchiveTask
}

func NewTaskSnapshotBook() *TaskSnapshotBook {
	return &TaskSnapshotBook{tasks: make(map[string]*model.ArchiveTask)}
}

func (b *TaskSnapshotBook) Put(task *model.ArchiveTask) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tasks[task.ID] = task
}

func (b *TaskSnapshotBook) SetStatus(id, status string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if task := b.tasks[id]; task != nil {
		task.Status = status
	}
}

func (b *TaskSnapshotBook) Snapshot() []*model.ArchiveTask {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]*model.ArchiveTask, 0, len(b.tasks))
	for _, task := range b.tasks {
		out = append(out, task)
	}
	return out
}
