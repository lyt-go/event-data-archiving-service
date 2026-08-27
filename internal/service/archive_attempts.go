package service

import (
	"fmt"

	"dataarchiving/internal/archiveeffect"
	"dataarchiving/internal/archivestate"
)

type ArchiveAttempts struct {
	state *archivestate.Store
	sink  *archiveeffect.Sink
}

func NewArchiveAttempts(state *archivestate.Store, sink *archiveeffect.Sink) *ArchiveAttempts {
	return &ArchiveAttempts{state: state, sink: sink}
}
func (a *ArchiveAttempts) Perform(attempt archivestate.Attempt) {
	a.sink.Apply(fmt.Sprintf("%s-%d", attempt.TaskID, attempt.Version))
}
func (a *ArchiveAttempts) Finish(attempt archivestate.Attempt, status string) bool {
	return a.state.Update(attempt, status)
}
