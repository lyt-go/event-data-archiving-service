package service

import (
	"reflect"
	"testing"
)

func TestTwoBatchSourceIsolation(t *testing.T) {
	exporter := NewBatchExporter()
	want := []string{"source-alpha", "source-beta"}
	first := exporter.Submit("batch-one", "source-alpha,source-beta")
	ready := make(chan struct{})
	release := make(chan struct{})
	done := make(chan []string, 1)
	go func() { done <- exporter.Export("batch-one", ready, release) }()
	<-ready
	exporter.Submit("batch-two", "second-one_,second-two_")
	close(release)
	exported := <-done
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("first response changed after the next batch: got %v want %v", first, want)
	}
	if !reflect.DeepEqual(exported, want) {
		t.Fatalf("delayed export mixed in the next batch: got %v want %v", exported, want)
	}
	if cached := exporter.Cached("batch-one"); !reflect.DeepEqual(cached, want) {
		t.Fatalf("cached first batch changed after the next request: got %v want %v", cached, want)
	}
}
