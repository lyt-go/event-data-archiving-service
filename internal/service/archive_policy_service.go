package service

import (
	"sort"
	"time"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/idgen"
)

func (s *Service) CreateArchivePolicy(in model.ArchivePolicy) (*model.ArchivePolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateArchivePolicy(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetArchivePolicy(id string) (*model.ArchivePolicy, error) {
	return s.store.GetArchivePolicy(id)
}

func (s *Service) ListArchivePolicies(filter model.ArchivePolicyFilter, page, size int) ([]*model.ArchivePolicy, int, error) {
	all := s.store.ListArchivePolicies()
	matched := make([]*model.ArchivePolicy, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ArchivePolicy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateArchivePolicy(id string, in model.ArchivePolicy) (*model.ArchivePolicy, error) {
	exist, err := s.store.GetArchivePolicy(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.Source = in.Source
	exist.RetentionDays = in.RetentionDays
	exist.TargetBucketID = in.TargetBucketID
	exist.Schedule = in.Schedule
	exist.Enabled = in.Enabled
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateArchivePolicy(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteArchivePolicy(id string) error {
	if _, err := s.store.GetArchivePolicy(id); err != nil {
		return err
	}
	return s.store.DeleteArchivePolicy(id)
}
