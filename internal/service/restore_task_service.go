package service

import (
	"sort"
	"time"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/idgen"
)

func (s *Service) CreateRestoreTask(in model.RestoreTask) (*model.RestoreTask, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetArchiveTask(in.ArchiveTaskID); err != nil {
		return nil, model.NewValidationError("archive_task_id", "归档任务不存在")
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.Status = model.RestoreTaskPending
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateRestoreTask(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetRestoreTask(id string) (*model.RestoreTask, error) {
	return s.store.GetRestoreTask(id)
}

func (s *Service) ListRestoreTasks(filter model.RestoreTaskFilter, page, size int) ([]*model.RestoreTask, int, error) {
	all := s.store.ListRestoreTasks()
	matched := make([]*model.RestoreTask, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.RestoreTask{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// TransitionRestoreTask 推进恢复任务状态机（pending -> running -> success/failed）。
func (s *Service) TransitionRestoreTask(id, to string) (*model.RestoreTask, error) {
	t, err := s.store.GetRestoreTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionRestore(t.Status, to) {
		return nil, model.NewValidationError("status", "非法的状态流转: "+t.Status+" -> "+to)
	}
	now := time.Now()
	t.Status = to
	if to == model.RestoreTaskRunning {
		t.StartedAt = &now
	}
	if to == model.RestoreTaskSuccess || to == model.RestoreTaskFailed {
		t.FinishedAt = &now
	}
	t.UpdatedAt = now
	if err := s.store.UpdateRestoreTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteRestoreTask(id string) error {
	if _, err := s.store.GetRestoreTask(id); err != nil {
		return err
	}
	return s.store.DeleteRestoreTask(id)
}
