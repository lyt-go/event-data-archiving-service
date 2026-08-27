package service

import (
	"errors"
	"testing"

	"dataarchiving/internal/archivecommit"
	"dataarchiving/internal/archiveevent"
)

func TestCommitRejectionPreservesFailureAndEvents(t *testing.T) {
	repo := &archivecommit.Repository{}
	bus := &archiveevent.Bus{}
	committer := NewArchiveCommitter(repo, bus)
	err := committer.Complete(3, true, true)
	if !errors.Is(err, archivecommit.ErrCommitRejected) {
		t.Fatalf("commit rejection was lost: %v", err)
	}
	if repo.Committed() != 0 {
		t.Fatalf("rejected transaction left committed records: %d", repo.Committed())
	}
	if events := bus.Events(); len(events) != 0 {
		t.Fatalf("success event was published before commit: %v", events)
	}
}
