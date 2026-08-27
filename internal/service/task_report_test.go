package service

import (
	"testing"

	"dataarchiving/internal/model"
	"dataarchiving/internal/store"
)

func TestTaskReportUsesLockedSnapshot(t *testing.T) {
	book := store.NewTaskSnapshotBook()
	book.Put(&model.ArchiveTask{ID: "task-one", Status: model.ArchiveTaskRunning})
	report := NewTaskReport(book)
	ready := make(chan struct{})
	release := make(chan struct{})
	done := make(chan map[string]int, 1)
	go func() { done <- report.CountByStatus(ready, release) }()
	<-ready
	book.SetStatus("task-one", model.ArchiveTaskSuccess)
	close(release)
	counts := <-done
	if counts[model.ArchiveTaskRunning] != 1 || counts[model.ArchiveTaskSuccess] != 0 {
		t.Fatalf("report snapshot changed after concurrent status update: %#v", counts)
	}
}
