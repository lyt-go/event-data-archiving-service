package service

import (
	"sort"
	"time"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/idgen"
)

func (s *Service) CreateStorageBucket(in model.StorageBucket) (*model.StorageBucket, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateStorageBucket(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetStorageBucket(id string) (*model.StorageBucket, error) {
	return s.store.GetStorageBucket(id)
}

func (s *Service) ListStorageBuckets(filter model.StorageBucketFilter, page, size int) ([]*model.StorageBucket, int, error) {
	all := s.store.ListStorageBuckets()
	matched := make([]*model.StorageBucket, 0, len(all))
	for _, b := range all {
		if filter.Match(b) {
			matched = append(matched, b)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.StorageBucket{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateStorageBucket(id string, in model.StorageBucket) (*model.StorageBucket, error) {
	exist, err := s.store.GetStorageBucket(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.Type = in.Type
	exist.Path = in.Path
	exist.CapacityBytes = in.CapacityBytes
	exist.UsedBytes = in.UsedBytes
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateStorageBucket(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteStorageBucket(id string) error {
	if _, err := s.store.GetStorageBucket(id); err != nil {
		return err
	}
	return s.store.DeleteStorageBucket(id)
}
