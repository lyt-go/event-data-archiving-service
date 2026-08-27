package service

import (
	"context"
	"testing"
	"time"

	"dataarchiving/internal/archiveclient"
	"dataarchiving/internal/dispatcher"
)

func TestCanceledRestoreStopsDispatchAndShutdown(t *testing.T) {
	client := &archiveclient.Counter{}
	runner := NewRestoreRequestRunner(dispatcher.NewRestoreDispatcher(client))
	ctx, cancel := context.WithCancel(context.Background())
	permit := make(chan struct{})
	results := make(chan string)
	runner.Start(ctx, permit, results)
	cancel()
	close(permit)
	if !runner.Shutdown(150 * time.Millisecond) {
		t.Fatal("restore shutdown waited on a canceled request")
	}
	if calls := client.Calls(); calls != 0 {
		t.Fatalf("downstream restore calls continued after cancellation: %d", calls)
	}
}
