package service

import (
	"testing"

	"dataarchiving/internal/archiveaudit"
	"dataarchiving/internal/archivefile"
)

func TestThreeFileLeaseLifecycle(t *testing.T) {
	pool := archivefile.NewPool(2)
	audit := &archiveaudit.Recorder{}
	batch := NewArchiveFileBatch(pool, audit)
	if err := batch.Process([]string{"source-a", "source-b", "source-c"}); err != nil {
		t.Fatalf("three-file archive batch failed: %v", err)
	}
	if batch.Processed() != 3 {
		t.Fatalf("batch stopped after %d files, want 3", batch.Processed())
	}
	if pool.Active() != 0 {
		t.Fatalf("archive file leases remained active: %d", pool.Active())
	}
	if !audit.Completed() {
		t.Fatal("completed archive batch was not marked complete")
	}
}
