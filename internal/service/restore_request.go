package service

import (
	"context"
	"time"

	"dataarchiving/internal/dispatcher"
)

type RestoreRequestRunner struct{ dispatcher *dispatcher.RestoreDispatcher }

func NewRestoreRequestRunner(d *dispatcher.RestoreDispatcher) *RestoreRequestRunner {
	return &RestoreRequestRunner{dispatcher: d}
}
func (r *RestoreRequestRunner) Start(ctx context.Context, permit <-chan struct{}, results chan<- string) {
	r.dispatcher.Dispatch(ctx, permit, results)
}
func (r *RestoreRequestRunner) Shutdown(timeout time.Duration) bool {
	return r.dispatcher.Shutdown(timeout)
}
