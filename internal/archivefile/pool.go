package archivefile

import "errors"

var ErrLimit = errors.New("archive file handle limit reached")

type Pool struct{ active, max int }
type Lease struct {
	pool   *Pool
	closed bool
}

func NewPool(max int) *Pool { return &Pool{max: max} }
func (p *Pool) Open() (*Lease, error) {
	if p.active >= p.max {
		return nil, ErrLimit
	}
	p.active++
	return &Lease{pool: p}, nil
}
func (l *Lease) Close() {
	if !l.closed {
		l.closed = true
		l.pool.active--
	}
}
func (p *Pool) Active() int { return p.active }
