package bufferpool

import (
	"strconv"
	"sync"
	"testing"
)

func TestEncoderEncode(t *testing.T) {
	cases := []struct {
		name   string
		size   int
		route  string
		status int
		want   string
	}{
		{"typical_line", 64, "/orders", 200, "/orders 200\n"},
		{"root_route", 64, "/", 503, "/ 503\n"},
		{"empty_route", 64, "", 404, " 404\n"},
		{"zero_status", 64, "/health", 0, "/health 0\n"},
		{"negative_status", 64, "/health", -1, "/health -1\n"},
		{"size_clamped", 0, "/orders", 201, "/orders 201\n"},
		{"negative_size_clamped", -8, "/orders", 201, "/orders 201\n"},
		{"line_longer_than_buffer", 4, "/very/long/route/segment", 418, "/very/long/route/segment 418\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := NewEncoder(tc.size)
			if got := e.Allocs(); got != 0 {
				t.Errorf("Allocs() before any Encode = %d, want 0", got)
			}
			if got := e.Encode(tc.route, tc.status); got != tc.want {
				t.Errorf("Encode(%q, %d) = %q, want %q", tc.route, tc.status, got, tc.want)
			}
			if got := e.Lines(); got != 1 {
				t.Errorf("Lines() = %d, want 1", got)
			}
		})
	}
}

// TestEncoderReusesBuffers checks the pool is actually doing its job: five
// hundred sequential lines must not cost five hundred allocations.
func TestEncoderReusesBuffers(t *testing.T) {
	const n = 500
	e := NewEncoder(64)
	for i := 0; i < n; i++ {
		want := "/orders " + strconv.Itoa(200+i%3) + "\n"
		if got := e.Encode("/orders", 200+i%3); got != want {
			t.Fatalf("Encode #%d = %q, want %q", i, got, want)
		}
	}
	allocs := e.Allocs()
	if allocs < 1 {
		t.Errorf("Allocs() = %d, want at least 1", allocs)
	}
	if allocs > n/2 {
		t.Errorf("Allocs() = %d for %d lines — buffers are not being reused", allocs, n)
	}
	if got := e.Lines(); got != n {
		t.Errorf("Lines() = %d, want %d", got, n)
	}
}

// TestEncoderPreviousLinesSurvive proves the returned string does not alias
// the pooled buffer: an older line must not change when a newer one is built.
func TestEncoderPreviousLinesSurvive(t *testing.T) {
	e := NewEncoder(64)
	first := e.Encode("/checkout", 200)
	for i := 0; i < 20; i++ {
		e.Encode("/a/much/longer/route/than/the/first", 500)
	}
	if first != "/checkout 200\n" {
		t.Errorf("earlier line mutated to %q, want %q", first, "/checkout 200\n")
	}
}

// TestEncoderConcurrent has many goroutines encode distinct lines at once. A
// single shared scratch buffer would both race and interleave the output.
func TestEncoderConcurrent(t *testing.T) {
	const workers, perWorker = 64, 20
	e := NewEncoder(32)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			route := "/svc/" + strconv.Itoa(w)
			<-start
			for i := 0; i < perWorker; i++ {
				status := 200 + i
				want := route + " " + strconv.Itoa(status) + "\n"
				if got := e.Encode(route, status); got != want {
					t.Errorf("worker %d: Encode = %q, want %q", w, got, want)
					return
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()

	if got, want := e.Lines(), int64(workers*perWorker); got != want {
		t.Errorf("Lines() = %d, want %d", got, want)
	}
	if got, want := e.Allocs(), int64(workers*perWorker/2); got > want {
		t.Errorf("Allocs() = %d for %d lines, want at most %d", got, workers*perWorker, want)
	}
}
