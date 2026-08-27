package archivebatch

import (
	"context"
	"errors"
)

var ErrSourceRejected = errors.New("archive source rejected")

func Produce(ctx context.Context, sourceIDs []string, out chan<- string, errCh chan<- error) {
	for _, id := range sourceIDs {
		if id == "bad-source" {
			errCh <- ErrSourceRejected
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
