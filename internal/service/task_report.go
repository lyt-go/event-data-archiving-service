package service

import "dataarchiving/internal/store"

type TaskReport struct {
	book *store.TaskSnapshotBook
}

func NewTaskReport(book *store.TaskSnapshotBook) *TaskReport { return &TaskReport{book: book} }

func (r *TaskReport) CountByStatus(ready chan<- struct{}, release <-chan struct{}) map[string]int {
	snapshot := r.book.Snapshot()
	if ready != nil {
		close(ready)
	}
	if release != nil {
		<-release
	}
	counts := make(map[string]int)
	for _, task := range snapshot {
		counts[task.Status]++
	}
	return counts
}
