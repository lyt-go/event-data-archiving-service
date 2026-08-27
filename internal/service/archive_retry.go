package service

import (
	"errors"

	"dataarchiving/internal/archiveadapter"
	"dataarchiving/internal/archivejournal"
)

type temporary interface{ Temporary() bool }
type ArchiveFetcher struct {
	client  *archiveadapter.Client
	journal *archivejournal.Journal
}

func NewArchiveFetcher(client *archiveadapter.Client, journal *archivejournal.Journal) *ArchiveFetcher {
	return &ArchiveFetcher{client: client, journal: journal}
}
func (f *ArchiveFetcher) FetchWithRetry() error {
	for attempt := 0; attempt < 2; attempt++ {
		tx := f.journal.Begin()
		tx.Stage()
		err := archiveadapter.Normalize(f.client.Fetch())
		if err == nil {
			tx.Commit()
			return nil
		}
		tx.Rollback()
		var retryable temporary
		if !errors.As(err, &retryable) || !retryable.Temporary() {
			return err
		}
	}
	return errors.New("archive source retries exhausted")
}
