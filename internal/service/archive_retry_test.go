package service

import (
	"testing"

	"dataarchiving/internal/archiveadapter"
	"dataarchiving/internal/archivejournal"
)

func TestWarmupRetryLeavesOneJournalEntry(t *testing.T) {
	client := archiveadapter.NewClient(&archiveadapter.TemporaryError{Message: "cold source is warming"}, nil)
	journal := &archivejournal.Journal{}
	fetcher := NewArchiveFetcher(client, journal)
	if err := fetcher.FetchWithRetry(); err != nil {
		t.Fatalf("temporary source failure did not recover on retry: %v", err)
	}
	if client.Calls() != 2 {
		t.Fatalf("temporary failure call count: got %d want 2", client.Calls())
	}
	if journal.Committed() != 1 {
		t.Fatalf("failed attempt polluted archive journal: got %d committed entries want 1", journal.Committed())
	}
}
