package restoreclient

import (
	"context"
	"sync"
)

type Client struct {
	mu    sync.Mutex
	calls int
}

func (c *Client) Fetch(ctx context.Context, permit <-chan struct{}) error {
	done := make(chan struct{})
	go func() {
		<-permit
		c.mu.Lock()
		c.calls++
		c.mu.Unlock()
		close(done)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

func (c *Client) Calls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.calls
}
