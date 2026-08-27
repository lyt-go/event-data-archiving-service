package archivecache

import "sync"

type BatchCache struct {
	mu      sync.RWMutex
	batches map[string][]string
}

func NewBatchCache() *BatchCache {
	return &BatchCache{batches: make(map[string][]string)}
}

func (c *BatchCache) Put(id string, sourceIDs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.batches[id] = sourceIDs
}

func (c *BatchCache) Get(id string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.batches[id]
}
