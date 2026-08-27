package archiveclient

import "sync"

type Counter struct {
	mu    sync.Mutex
	calls int
}

func (c *Counter) Call()      { c.mu.Lock(); c.calls++; c.mu.Unlock() }
func (c *Counter) Calls() int { c.mu.Lock(); defer c.mu.Unlock(); return c.calls }
