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
		case err, ok := <-errs:
			// 某个归档源被业务拒绝时立即结束收集，保留已收集到的数据并返回拒绝错误，
			// 而不是任由 ctx 超时把拒绝错误盖掉。
			if !ok {
				wg.Wait()
				return collected, nil
			}
			wg.Wait()
			return collected, err
		case <-ctx.Done():
			wg.Wait()
			return collected, ctx.Err()
		}
	}
}
