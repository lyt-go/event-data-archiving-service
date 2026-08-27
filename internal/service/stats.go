package service

// StatsOverview 汇总数据归档服务的统计指标。
type StatsOverview struct {
	TotalPolicies       int            `json:"total_policies"`
	TotalBuckets        int            `json:"total_buckets"`
	TotalBucketBytes    int64          `json:"total_bucket_bytes"`
	TotalArchiveTasks   int            `json:"total_archive_tasks"`
	TasksByStatus       map[string]int `json:"tasks_by_status"`
	TotalArchiveRecords int            `json:"total_archive_records"`
	TotalRestoreTasks   int            `json:"total_restore_tasks"`
	RestoresByStatus    map[string]int `json:"restores_by_status"`
	TotalRetentionRules int            `json:"total_retention_rules"`
}

// Stats 计算全局统计指标。
func (s *Service) Stats() *StatsOverview {
	policies := s.store.ListArchivePolicies()
	buckets := s.store.ListStorageBuckets()
	tasks := s.store.ListArchiveTasks()
	records := s.store.ListArchiveRecords()
	restores := s.store.ListRestoreTasks()
	rules := s.store.ListRetentionRules()

	ov := &StatsOverview{
		TotalPolicies:       len(policies),
		TotalBuckets:        len(buckets),
		TotalArchiveTasks:   len(tasks),
		TasksByStatus:       make(map[string]int),
		TotalArchiveRecords: len(records),
		TotalRestoreTasks:   len(restores),
		RestoresByStatus:    make(map[string]int),
		TotalRetentionRules: len(rules),
	}
	for _, b := range buckets {
		ov.TotalBucketBytes += b.CapacityBytes
	}
	for _, t := range tasks {
		ov.TasksByStatus[t.Status]++
	}
	for _, r := range restores {
		ov.RestoresByStatus[r.Status]++
	}
	return ov
}
