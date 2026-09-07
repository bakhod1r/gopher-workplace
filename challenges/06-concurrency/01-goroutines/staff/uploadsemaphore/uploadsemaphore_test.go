package uploadsemaphore

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func size(file string) int { return len(file) }

func files(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("backup/%06d.tar", i)
	}
	return out
}

func want(in []string) int {
	total := 0
	for _, f := range in {
		total += len(f)
	}
	return total
}

func TestUploadAll(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		limit int
	}{
		{"empty", nil, 4},
		{"no_limit_configured", files(8), 0},
		{"single_file", files(1), 4},
		{"limit_above_file_count", files(3), 16},
		{"uneven", files(101), 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := want(tc.files)
			if tc.limit <= 0 {
				w = 0
			}
			if got := UploadAll(tc.files, tc.limit, size); got != w {
				t.Fatalf("UploadAll() = %d, want %d", got, w)
			}
		})
	}
}

// TestUploadAllRespectsLimit is the graded constraint: the uploader parks every
// caller until the configured number of uploads is in flight, so the peak it
// records is the real parallelism. A permit released before the work it guards
// bounds nothing at all.
func TestUploadAllRespectsLimit(t *testing.T) {
	const (
		n     = 5_000
		limit = 4
	)

	in := files(n)

	var inflight, peak atomic.Int64
	var once sync.Once
	gate := make(chan struct{})

	upload := func(file string) int {
		now := inflight.Add(1)
		for {
			best := peak.Load()
			if now <= best || peak.CompareAndSwap(best, now) {
				break
			}
		}

		if now >= int64(limit) {
			once.Do(func() { close(gate) })
		}
		<-gate

		inflight.Add(-1)
		return len(file)
	}

	if got := UploadAll(in, limit, upload); got != want(in) {
		t.Fatalf("UploadAll() = %d, want %d", got, want(in))
	}
	if got := peak.Load(); got > limit {
		t.Fatalf("peak concurrent uploads = %d, want at most %d — the permit is not held for the duration of the upload", got, limit)
	}
}
