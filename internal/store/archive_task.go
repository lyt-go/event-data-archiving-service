package store

import (
	"dataarchiving/internal/model"
)

func (s *MemoryStore) CreateArchiveTask(t *model.ArchiveTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.archiveTasks[t.ID] = t
	return nil
}

func (s *MemoryStore) GetArchiveTask(id string) (*model.ArchiveTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.archiveTasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) ListArchiveTasks() []*model.ArchiveTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ArchiveTask, 0, len(s.archiveTasks))
	for _, t := range s.archiveTasks {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateArchiveTask(t *model.ArchiveTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.archiveTasks[t.ID]; !ok {
		return ErrNotFound
	}
	s.archiveTasks[t.ID] = t
	return nil
}

func (s *MemoryStore) DeleteArchiveTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.archiveTasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.archiveTasks, id)
	return nil
}
