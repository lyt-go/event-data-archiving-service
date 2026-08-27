package service

import (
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
// Perform 执行外部归档动作。同一任务无论重试多少次，外部动作只生效一次。
func (a *ArchiveAttempts) Perform(attempt archivestate.Attempt) {
	a.sink.Apply(attempt.TaskID)
}

// Finish 用本次回调的结果更新归档尝试状态。
// 重试后晚到的旧版本回调不能覆盖更新版本的状态，也不能把已终结（成功/失败）状态改回运行中。
func (a *ArchiveAttempts) Finish(attempt archivestate.Attempt, status string) bool {
	return a.state.Update(attempt, status)
}
