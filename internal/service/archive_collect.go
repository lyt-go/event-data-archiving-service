package service

import (
	"context"
	"sync"

	"dataarchiving/internal/archivebatch"
)

func CollectArchiveSources(ctx context.Context, sourceIDs []string) ([]string, error) {
	items := make(chan string)
	errs := make(chan error)
	var wg sync.WaitGroup
	go func() {
		wg.Add(1)
		defer wg.Done()
		archivebatch.Produce(ctx, sourceIDs, items, errs)
	}()
	collected := make([]string, 0, len(sourceIDs))
	for {
		select {
		case item, ok := <-items:
			if !ok {
				wg.Wait()
				return collected, nil
			}
			collected = append(collected, item)
		case <-ctx.Done():
			return collected, ctx.Err()
		}
	}
}
