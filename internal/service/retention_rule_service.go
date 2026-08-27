package service

import (
	"sort"
	"time"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/idgen"
)

func (s *Service) CreateRetentionRule(in model.RetentionRule) (*model.RetentionRule, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateRetentionRule(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetRetentionRule(id string) (*model.RetentionRule, error) {
	return s.store.GetRetentionRule(id)
}

func (s *Service) ListRetentionRules(filter model.RetentionRuleFilter, page, size int) ([]*model.RetentionRule, int, error) {
	all := s.store.ListRetentionRules()
	matched := make([]*model.RetentionRule, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.RetentionRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRetentionRule(id string, in model.RetentionRule) (*model.RetentionRule, error) {
	exist, err := s.store.GetRetentionRule(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.MaxAgeDays = in.MaxAgeDays
	exist.Action = in.Action
	exist.Enabled = in.Enabled
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateRetentionRule(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteRetentionRule(id string) error {
	if _, err := s.store.GetRetentionRule(id); err != nil {
		return err
	}
	return s.store.DeleteRetentionRule(id)
}
