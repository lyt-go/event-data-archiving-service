package store

import (
	"dataarchiving/internal/model"
)

func (s *MemoryStore) CreateArchivePolicy(p *model.ArchivePolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.archivePolicies {
		if exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.archivePolicies[p.ID] = p
	return nil
}

func (s *MemoryStore) GetArchivePolicy(id string) (*model.ArchivePolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.archivePolicies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListArchivePolicies() []*model.ArchivePolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ArchivePolicy, 0, len(s.archivePolicies))
	for _, p := range s.archivePolicies {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdateArchivePolicy(p *model.ArchivePolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.archivePolicies[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.archivePolicies {
		if exist.ID != p.ID && exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.archivePolicies[p.ID] = p
	return nil
}

func (s *MemoryStore) DeleteArchivePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.archivePolicies[id]; !ok {
		return ErrNotFound
	}
	delete(s.archivePolicies, id)
	return nil
}
