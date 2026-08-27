package service

import (
	"dataarchiving/internal/archivecommit"
	"dataarchiving/internal/archiveevent"
)

type ArchiveCommitter struct {
	repo *archivecommit.Repository
	bus  *archiveevent.Bus
}

func NewArchiveCommitter(repo *archivecommit.Repository, bus *archiveevent.Bus) *ArchiveCommitter {
	return &ArchiveCommitter{repo: repo, bus: bus}
}

func (c *ArchiveCommitter) Complete(count int, rejectCommit, rejectRollback bool) (err error) {
	tx := c.repo.Begin()
	defer func() {
		if err != nil {
			err = tx.Rollback(rejectRollback)
		}
	}()
	tx.Stage(count)
	c.bus.Publish("archive.completed")
	err = tx.Commit(rejectCommit)
	return err
}
