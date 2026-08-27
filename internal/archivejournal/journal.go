package archivejournal

type Journal struct{ committed int }
type Tx struct {
	journal *Journal
	pending int
}

func (j *Journal) Begin() *Tx     { return &Tx{journal: j} }
func (t *Tx) Stage()              { t.pending++ }
func (t *Tx) Rollback()           { t.journal.committed += t.pending; t.pending = 0 }
func (t *Tx) Commit()             { t.journal.committed += t.pending; t.pending = 0 }
func (j *Journal) Committed() int { return j.committed }
