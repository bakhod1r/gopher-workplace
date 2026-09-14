// Package metricflush — Gopher Workplace challenge.
package metricflush

import "sync"

// ExportSamples fans samples out to workers goroutines, collects them on one
// consumer and writes them to the sink in fixed-size batches. The exporter runs
// against a live metrics stream, so its memory must be bounded by batchSize,
// never by how many samples pass through.
//
// It returns the number of samples the sink accepted.
//
// Examples:
//
//	ExportSamples(make([]float64, 10), 2, 4, flush) => 10  (3 batches: 4, 4, 2)
//	ExportSamples(nil, 4, 100, flush)               => 0
//	ExportSamples(samples, 4, 0, flush)             => 0
func ExportSamples(samples []float64, workers, batchSize int, flush func([]float64) int) int {
	if len(samples) == 0 || workers <= 0 || batchSize <= 0 {
		return 0
	}

	stream := make(chan float64, workers)
	var wg sync.WaitGroup

	chunk := (len(samples) + workers - 1) / workers
	for start := 0; start < len(samples); start += chunk {
		end := start + chunk
		if end > len(samples) {
			end = len(samples)
		}

		wg.Add(1)
		go func(part []float64) {
			defer wg.Done()
			for _, sample := range part {
				stream <- sample
			}
		}(samples[start:end])
	}
	go func() {
		wg.Wait()
		close(stream)
	}()

	// CHANGE CODE BELOW THIS LINE
	pending := make([]float64, 0, len(samples))
	for sample := range stream {
		pending = append(pending, sample)
	}
	flushed := flush(pending)
	// CHANGE CODE ABOVE THIS LINE

	return flushed
}
