package archiveaudit

type Recorder struct{ completed bool }

func (r *Recorder) MarkCompleted()  { r.completed = true }
func (r *Recorder) Completed() bool { return r.completed }
