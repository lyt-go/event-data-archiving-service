package service

import (
	"sort"

	"dataarchiving/internal/model"
)

func (s *Service) GetArchiveRecord(id string) (*model.ArchiveRecord, error) {
	return s.store.GetArchiveRecord(id)
}

func (s *Service) ListArchiveRecords(filter model.ArchiveRecordFilter, page, size int) ([]*model.ArchiveRecord, int, error) {
	all := s.store.ListArchiveRecords()
	matched := make([]*model.ArchiveRecord, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].ArchivedAt.After(matched[b].ArchivedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ArchiveRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteArchiveRecord(id string) error {
	if _, err := s.store.GetArchiveRecord(id); err != nil {
		return err
	}
	return s.store.DeleteArchiveRecord(id)
}
