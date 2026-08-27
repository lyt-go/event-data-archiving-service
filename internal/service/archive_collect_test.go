package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"dataarchiving/internal/archivebatch"
)

func TestRejectedSourceTerminatesCollector(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	started := time.Now()
	items, err := CollectArchiveSources(ctx, []string{"source-a", "bad-source", "source-c"})
	if !errors.Is(err, archivebatch.ErrSourceRejected) {
		t.Fatalf("source rejection was replaced or lost: %v", err)
	}
	if elapsed := time.Since(started); elapsed >= 100*time.Millisecond {
		t.Fatalf("collector waited for timeout after producer failure: %v", elapsed)
	}
	if len(items) != 1 || items[0] != "source-a" {
		t.Fatalf("collector returned unexpected partial sources: %v", items)
	}
}
