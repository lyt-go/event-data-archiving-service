package archiveeffect

type Sink struct {
	seen  map[string]bool
	calls int
}

func NewSink() *Sink { return &Sink{seen: make(map[string]bool)} }
func (s *Sink) Apply(key string) {
	if s.seen[key] {
		return
	}
	s.seen[key] = true
	s.calls++
}
func (s *Sink) Calls() int { return s.calls }
