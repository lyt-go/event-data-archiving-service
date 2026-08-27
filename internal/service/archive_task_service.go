package service

import (
	"sort"
	"time"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/idgen"
)

func (s *Service) CreateArchiveTask(in model.ArchiveTask) (*model.ArchiveTask, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetArchivePolicy(in.PolicyID); err != nil {
		return nil, model.NewValidationError("policy_id", "归档策略不存在")
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.Status = model.ArchiveTaskPending
	in.ArchivedRecords = 0
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateArchiveTask(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetArchiveTask(id string) (*model.ArchiveTask, error) {
	return s.store.GetArchiveTask(id)
}

func (s *Service) ListArchiveTasks(filter model.ArchiveTaskFilter, page, size int) ([]*model.ArchiveTask, int, error) {
	all := s.store.ListArchiveTasks()
	matched := make([]*model.ArchiveTask, 0, len(all))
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
		return []*model.ArchiveTask{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// TransitionArchiveTask 推进归档任务状态机（pending -> running -> success/failed）。
func (s *Service) TransitionArchiveTask(id, to string) (*model.ArchiveTask, error) {
	t, err := s.store.GetArchiveTask(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(t.Status, to) {
		return nil, model.NewValidationError("status", "非法的状态流转: "+t.Status+" -> "+to)
	}
	now := time.Now()
	t.Status = to
	if to == model.ArchiveTaskRunning {
		t.StartedAt = &now
	}
	if to == model.ArchiveTaskSuccess || to == model.ArchiveTaskFailed {
		t.FinishedAt = &now
	}
	t.UpdatedAt = now
	if err := s.store.UpdateArchiveTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// CompleteArchiveTask 将任务置为成功并写入归档记录。
func (s *Service) CompleteArchiveTask(id string, sourceIDs []string, summary string) (*model.ArchiveTask, error) {
	t, err := s.store.GetArchiveTask(id)
	if err != nil {
		return nil, err
	}
	if t.Status != model.ArchiveTaskRunning {
		return nil, model.NewValidationError("status", "仅运行中的任务可完成")
	}
	now := time.Now()
	for _, src := range sourceIDs {
		rec := &model.ArchiveRecord{
			ID:          idgen.Hex(),
			TaskID:      t.ID,
			SourceID:    src,
			DataSummary: summary,
			ArchivedAt:  now,
		}
		_ = s.store.CreateArchiveRecord(rec)
	}
	t.Status = model.ArchiveTaskSuccess
	t.ArchivedRecords += len(sourceIDs)
	t.FinishedAt = &now
	t.UpdatedAt = now
	if err := s.store.UpdateArchiveTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteArchiveTask(id string) error {
	if _, err := s.store.GetArchiveTask(id); err != nil {
		return err
	}
	return s.store.DeleteArchiveTask(id)
}
