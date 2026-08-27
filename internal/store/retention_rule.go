package store

import (
	"dataarchiving/internal/model"
)

func (s *MemoryStore) CreateRetentionRule(r *model.RetentionRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.retentionRules {
		if exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.retentionRules[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRetentionRule(id string) (*model.RetentionRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.retentionRules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListRetentionRules() []*model.RetentionRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.RetentionRule, 0, len(s.retentionRules))
	for _, r := range s.retentionRules {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) UpdateRetentionRule(r *model.RetentionRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.retentionRules[r.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.retentionRules {
		if exist.ID != r.ID && exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.retentionRules[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteRetentionRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.retentionRules[id]; !ok {
		return ErrNotFound
	}
	delete(s.retentionRules, id)
	return nil
}
