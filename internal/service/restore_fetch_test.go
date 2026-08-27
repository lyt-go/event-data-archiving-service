package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"dataarchiving/internal/restoreclient"
)

func TestRestoreRequestsKeepIndependentCancellation(t *testing.T) {
	client := &restoreclient.Client{}
	fetcher := NewRestoreFetcher(client)
	firstCtx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	firstPermit := make(chan struct{})
	if err := fetcher.Fetch(firstCtx, firstPermit); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("first blocked restore should time out: %v", err)
	}
	cancel()
	close(firstPermit)
	time.Sleep(20 * time.Millisecond)
	if calls := client.Calls(); calls != 0 {
		t.Fatalf("timed-out restore still reached downstream: %d", calls)
	}
	secondPermit := make(chan struct{})
	close(secondPermit)
	if err := fetcher.Fetch(context.Background(), secondPermit); err != nil {
		t.Fatalf("fresh restore inherited the earlier deadline: %v", err)
	}
	if calls := client.Calls(); calls != 1 {
		t.Fatalf("fresh restore downstream calls: got %d want 1", calls)
	}
}
