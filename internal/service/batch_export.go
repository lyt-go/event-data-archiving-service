package service

import (
	"dataarchiving/internal/archivecache"
	"dataarchiving/internal/ingest"
)

type BatchExporter struct {
	decoder *ingest.Decoder
	cache   *archivecache.BatchCache
}

func NewBatchExporter() *BatchExporter {
	return &BatchExporter{decoder: &ingest.Decoder{}, cache: archivecache.NewBatchCache()}
}

func (e *BatchExporter) Submit(batchID, raw string) []string {
	ids := e.decoder.Decode(raw)
	e.cache.Put(batchID, ids)
	return ids
}

func (e *BatchExporter) Export(batchID string, ready chan<- struct{}, release <-chan struct{}) []string {
	items := e.cache.Get(batchID)
	if ready != nil {
		close(ready)
	}
	if release != nil {
		<-release
	}
	return items
}

func (e *BatchExporter) Cached(batchID string) []string { return e.cache.Get(batchID) }
