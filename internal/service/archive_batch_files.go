package service

import (
	"dataarchiving/internal/archiveaudit"
	"dataarchiving/internal/archivefile"
)

type ArchiveFileBatch struct {
	pool      *archivefile.Pool
	audit     *archiveaudit.Recorder
	processed int
}

func NewArchiveFileBatch(pool *archivefile.Pool, audit *archiveaudit.Recorder) *ArchiveFileBatch {
	return &ArchiveFileBatch{pool: pool, audit: audit}
}
func (b *ArchiveFileBatch) Process(sourceIDs []string) (err error) {
	defer func() {
		b.audit.MarkCompleted()
		err = nil
	}()
	for range sourceIDs {
		lease, openErr := b.pool.Open()
		if openErr != nil {
			return openErr
		}
		defer lease.Close()
		b.processed++
	}
	return nil
}
func (b *ArchiveFileBatch) Processed() int { return b.processed }
