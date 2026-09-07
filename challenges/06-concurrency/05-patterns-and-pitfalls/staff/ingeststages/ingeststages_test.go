package ingeststages

import (
	"runtime"
	"testing"
	"time"
)

const (
	recordCount = 100_000
	payloadSize = 64
)

func enrich(rec Record) Record {
	rec.ID += 1_000_000
	return rec
}

// feed fills a source channel of the given capacity with n records and closes
// it, so the pipeline is under maximum back-pressure from the first record.
func feed(n, capacity int) <-chan Record {
	in := make(chan Record, capacity)
	go func() {
		defer close(in)
		for i := 0; i < n; i++ {
			in <- Record{ID: i, Payload: make([]byte, payloadSize)}
		}
	}()
	return in
}

func TestStartIngestQueueDepthIsBounded(t *testing.T) {
	cases := []struct {
		name      string
		records   int
		sourceCap int
	}{
		{"tiny_source", 4, 4},
		{"source_at_the_limit", 1_000, MaxStageBuffer},
		{"source_above_the_limit", 10_000, 4 * MaxStageBuffer},
		{"source_sized_from_the_workload", recordCount, recordCount},
		{"unbuffered_source", 1_000, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := StartIngest(feed(tc.records, tc.sourceCap), enrich)

			if got := cap(out); got > MaxStageBuffer {
				t.Fatalf("stage queue depth = %d, want at most %d — steady-state memory scales with the workload", got, MaxStageBuffer)
			}

			seen := 0
			for rec := range out {
				if rec.ID != seen+1_000_000 {
					t.Fatalf("record %d = %d, want %d", seen, rec.ID, seen+1_000_000)
				}
				seen++
			}
			if seen != tc.records {
				t.Errorf("pipeline delivered %d records, want %d", seen, tc.records)
			}
		})
	}
}

func TestStartIngestAtLineRate(t *testing.T) {
	before := runtime.NumGoroutine()

	out := StartIngest(feed(recordCount, MaxStageBuffer), enrich)

	sum := 0
	count := 0
	for rec := range out {
		sum += rec.ID
		count++
	}
	if count != recordCount {
		t.Fatalf("delivered %d records, want %d", count, recordCount)
	}
	want := 0
	for i := 0; i < recordCount; i++ {
		want += i + 1_000_000
	}
	if sum != want {
		t.Errorf("checksum = %d, want %d", sum, want)
	}

	if !settled(before) {
		t.Errorf("goroutines after the run = %d, started from %d — the stage leaked", runtime.NumGoroutine(), before)
	}
}

// settled waits, bounded, for the goroutine count to fall back to the baseline.
func settled(before int) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= before+1 {
			return true
		}
		runtime.Gosched()
	}
	return false
}
