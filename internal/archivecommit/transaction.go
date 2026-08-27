package archivecommit

import "errors"

var (
	ErrCommitRejected      = errors.New("archive storage rejected commit")
	ErrRollbackUnavailable = errors.New("archive rollback unavailable")
)

type Repository struct {
	committed int
}

type Tx struct {
	repo    *Repository
	pending int
}

func (r *Repository) Begin() *Tx { return &Tx{repo: r} }
func (t *Tx) Stage(count int)    { t.pending += count }
func (t *Tx) Commit(reject bool) error {
	if reject {
		return ErrCommitRejected
	}
	t.repo.committed += t.pending
	t.pending = 0
	return nil
}
func (t *Tx) Rollback(unavailable bool) error {
	t.pending = 0
	if unavailable {
		return ErrRollbackUnavailable
	}
	return nil
}
func (r *Repository) Committed() int { return r.committed }
