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
		// 等待下游可用的许可；若此时调用已因超时被取消，则放弃本次访问，
		// 不再继续触达下游。
		select {
		case <-permit:
		case <-ctx.Done():
			close(done)
			return
		}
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
