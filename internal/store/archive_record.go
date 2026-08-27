package store

import (
	"dataarchiving/internal/model"
)

func (s *MemoryStore) CreateArchiveRecord(r *model.ArchiveRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.archiveRecords[r.ID] = r
	return nil
}

func (s *MemoryStore) GetArchiveRecord(id string) (*model.ArchiveRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.archiveRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListArchiveRecords() []*model.ArchiveRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ArchiveRecord, 0, len(s.archiveRecords))
	for _, r := range s.archiveRecords {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) DeleteArchiveRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.archiveRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.archiveRecords, id)
	return nil
}
