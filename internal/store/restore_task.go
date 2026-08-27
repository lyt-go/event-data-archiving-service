package store

import (
	"dataarchiving/internal/model"
)

func (s *MemoryStore) CreateRestoreTask(t *model.RestoreTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restoreTasks[t.ID] = t
	return nil
}

func (s *MemoryStore) GetRestoreTask(id string) (*model.RestoreTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.restoreTasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) ListRestoreTasks() []*model.RestoreTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.RestoreTask, 0, len(s.restoreTasks))
	for _, t := range s.restoreTasks {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateRestoreTask(t *model.RestoreTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.restoreTasks[t.ID]; !ok {
		return ErrNotFound
	}
	s.restoreTasks[t.ID] = t
	return nil
}

func (s *MemoryStore) DeleteRestoreTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.restoreTasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.restoreTasks, id)
	return nil
}
