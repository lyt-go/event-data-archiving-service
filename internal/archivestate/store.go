package archivestate

type Attempt struct {
	TaskID  string
	Version int
	Status  string
}
type Store struct{ current map[string]Attempt }

func NewStore() *Store { return &Store{current: make(map[string]Attempt)} }
func (s *Store) Start(taskID string) Attempt {
	a := Attempt{TaskID: taskID, Version: 1, Status: "running"}
	s.current[taskID] = a
	return a
}
func (s *Store) Retry(taskID string) Attempt {
	a := s.current[taskID]
	a.Version++
	a.Status = "running"
	s.current[taskID] = a
	return a
}
func (s *Store) Update(a Attempt, status string) bool {
	a.Status = status
	s.current[a.TaskID] = a
	return true
}
func (s *Store) Get(taskID string) Attempt { return s.current[taskID] }
