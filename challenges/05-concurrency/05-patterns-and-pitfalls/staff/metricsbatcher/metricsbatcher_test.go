package metricsbatcher

import (
	"sync"
	"testing"
)

const sampleCount = 100_000

// sink records everything the batcher flushes, and the shape of each batch.
type sink struct {
	mu      sync.Mutex
	samples []int
	batches []int
}

func (s *sink) flush(batch []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples = append(s.samples, batch...)
	s.batches = append(s.batches, len(batch))
}

func TestBatcherFlushesEverySample(t *testing.T) {
	cases := []struct {
		name        string
		size        int
		samples     int
		wantBatches []int
	}{
		{"exact_multiple", 4, 8, []int{4, 4}},
		{"partial_tail", 4, 9, []int{4, 4, 1}},
		{"single_sample", 4, 1, []int{1}},
		{"no_samples", 4, 0, nil},
		{"size_one", 1, 3, []int{1, 1, 1}},
		{"size_larger_than_input", 16, 5, []int{5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &sink{}
			b := NewBatcher(tc.size, s.flush)
			for i := 0; i < tc.samples; i++ {
				b.Add(i)
			}
			b.Close()

			if len(s.samples) != tc.samples {
				t.Fatalf("backend received %d samples, want %d — the shutdown drain dropped %d", len(s.samples), tc.samples, tc.samples-len(s.samples))
			}
			for i, got := range s.samples {
				if got != i {
					t.Fatalf("sample %d = %d, want %d", i, got, i)
				}
			}
			if len(s.batches) != len(tc.wantBatches) {
				t.Fatalf("batch shape = %v, want %v", s.batches, tc.wantBatches)
			}
			for i, want := range tc.wantBatches {
				if s.batches[i] != want {
					t.Errorf("batch %d held %d samples, want %d", i, s.batches[i], want)
				}
			}
		})
	}
}

func TestBatcherAtScale(t *testing.T) {
	const size = 7

	s := &sink{}
	b := NewBatcher(size, s.flush)
	for i := 0; i < sampleCount; i++ {
		b.Add(i)
	}
	b.Close()

	if len(s.samples) != sampleCount {
		t.Fatalf("backend received %d samples, want %d", len(s.samples), sampleCount)
	}
	full, partial := 0, 0
	for _, n := range s.batches {
		switch {
		case n == size:
			full++
		case n > 0 && n < size:
			partial++
		default:
			t.Fatalf("batch of %d samples, want between 1 and %d", n, size)
		}
	}
	if wantFull := sampleCount / size; full != wantFull {
		t.Errorf("%d full batches, want %d", full, wantFull)
	}
	if wantPartial := 1; sampleCount%size != 0 && partial != wantPartial {
		t.Errorf("%d partial batches, want %d — the remainder must still reach the backend", partial, wantPartial)
	}
}
