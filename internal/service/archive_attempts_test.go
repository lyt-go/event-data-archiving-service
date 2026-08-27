package service

import (
	"testing"

	"dataarchiving/internal/archiveeffect"
	"dataarchiving/internal/archivestate"
)

func TestDelayedAttemptCannotRegressSuccess(t *testing.T) {
	state := archivestate.NewStore()
	sink := archiveeffect.NewSink()
	flow := NewArchiveAttempts(state, sink)
	first := state.Start("archive-one")
	flow.Perform(first)
	retry := state.Retry("archive-one")
	flow.Perform(retry)
	if !flow.Finish(retry, "success") {
		t.Fatal("current retry completion was rejected")
	}
	if flow.Finish(first, "running") {
		t.Fatal("delayed first-attempt callback overwrote the retry")
	}
	if got := state.Get("archive-one").Status; got != "success" {
		t.Fatalf("archive terminal state moved backward: %s", got)
	}
	if calls := sink.Calls(); calls != 1 {
		t.Fatalf("archive side effect ran %d times, want 1", calls)
	}
}
