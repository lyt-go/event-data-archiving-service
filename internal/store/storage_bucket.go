package store

import (
	"dataarchiving/internal/model"
)

func (s *MemoryStore) CreateStorageBucket(b *model.StorageBucket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.storageBuckets {
		if exist.Name == b.Name {
			return ErrConflict
		}
	}
	s.storageBuckets[b.ID] = b
	return nil
}

func (s *MemoryStore) GetStorageBucket(id string) (*model.StorageBucket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.storageBuckets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) ListStorageBuckets() []*model.StorageBucket {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.StorageBucket, 0, len(s.storageBuckets))
	for _, b := range s.storageBuckets {
		list = append(list, b)
	}
	return list
}

func (s *MemoryStore) UpdateStorageBucket(b *model.StorageBucket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.storageBuckets[b.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.storageBuckets {
		if exist.ID != b.ID && exist.Name == b.Name {
			return ErrConflict
		}
	}
	s.storageBuckets[b.ID] = b
	return nil
}

func (s *MemoryStore) DeleteStorageBucket(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.storageBuckets[id]; !ok {
		return ErrNotFound
	}
	delete(s.storageBuckets, id)
	return nil
}
