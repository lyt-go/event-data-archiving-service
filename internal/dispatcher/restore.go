package dispatcher

import (
	"context"
	"sync"
	"time"

	"dataarchiving/internal/archiveclient"
)

type RestoreDispatcher struct {
	client *archiveclient.Counter
	wg     sync.WaitGroup
}

func NewRestoreDispatcher(client *archiveclient.Counter) *RestoreDispatcher {
	return &RestoreDispatcher{client: client}
}
func (d *RestoreDispatcher) Dispatch(ctx context.Context, permit <-chan struct{}, results chan<- string) {
	workerCtx := context.Background()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		select {
		case <-workerCtx.Done():
			return
		case <-permit:
		}
		d.client.Call()
		results <- "restored"
	}()
}
func (d *RestoreDispatcher) Shutdown(timeout time.Duration) bool {
	done := make(chan struct{})
	go func() { d.wg.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}
