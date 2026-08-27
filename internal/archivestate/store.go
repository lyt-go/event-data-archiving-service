package archivestate

const (
	StatusRunning = "running"
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

type Attempt struct {
	TaskID  string
	Version int
	Status  string
}
type Store struct{ current map[string]Attempt }

func NewStore() *Store { return &Store{current: make(map[string]Attempt)} }
func (s *Store) Start(taskID string) Attempt {
	a := Attempt{TaskID: taskID, Version: 1, Status: StatusRunning}
	s.current[taskID] = a
	return a
}
func (s *Store) Retry(taskID string) Attempt {
	a := s.current[taskID]
	a.Version++
	a.Status = StatusRunning
	s.current[taskID] = a
	return a
}

// isTerminal 报告给定状态是否为不可逆的终结状态。
func isTerminal(status string) bool {
	return status == StatusSuccess || status == StatusFailed
}

// Update 用回调结果更新归档尝试状态，返回是否真的生效。
//
// 两条护栏：
//  1. 版本护栏：重试后晚到的旧版本回调（Version 小于当前）直接丢弃，避免覆盖更新版本的状态。
//  2. 终结护栏：当前状态已终结（success/failed）时，任何后续回调（包括把状态改回 running）都不再生效。
func (s *Store) Update(a Attempt, status string) bool {
	cur, ok := s.current[a.TaskID]
	if !ok {
		// 尚未开始的任务不应收到回调，保守地拒绝。
		return false
	}
	if a.Version < cur.Version {
		// 旧版本回调晚到，不能覆盖更新版本的状态。
		return false
	}
	if isTerminal(cur.Status) {
		// 已终结，旧回调不能改回运行中，也不能改写最终结果。
		return false
	}
	a.Status = status
	s.current[a.TaskID] = a
	return true
}
func (s *Store) Get(taskID string) Attempt { return s.current[taskID] }
