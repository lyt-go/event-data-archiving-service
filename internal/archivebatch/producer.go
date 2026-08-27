package archivebatch

import (
	"context"
	"errors"
)

var ErrSourceRejected = errors.New("archive source rejected")

func Produce(ctx context.Context, sourceIDs []string, out chan<- string, errCh chan<- error) {
	for _, id := range sourceIDs {
		if id == "bad-source" {
			// 拒绝也要响应 ctx 取消，避免发送无人接收时 goroutine 泄漏。
			select {
			case errCh <- ErrSourceRejected:
			case <-ctx.Done():
			}
			return
		}
		select {
		case out <- id:
		case <-ctx.Done():
			return
		}
	}
	close(out)
}
