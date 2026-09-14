package leaseonce

import (
	"sync"
	"testing"
)

func TestEndpoint(t *testing.T) {
	cases := []struct {
		name     string
		primary  string
		fallback string
		calls    int
		want     string
	}{
		{"resolves_primary", "eu-1", "eu-2", 1, "eu-1"},
		{"repeated_calls", "eu-1", "eu-2", 3, "eu-1"},
		{"other_region", "us-east", "us-west", 1, "us-east"},
		{"same_endpoints", "solo", "solo", 1, "solo"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLease(tc.primary, tc.fallback)
			var got string
			for i := 0; i < tc.calls; i++ {
				got = l.Endpoint()
			}
			if got != tc.want {
				t.Fatalf("Endpoint() = %q, want %q", got, tc.want)
			}
			if n := l.Resolutions(); n != 1 {
				t.Errorf("Resolutions() = %d, want 1", n)
			}
		})
	}
}

func TestFailover(t *testing.T) {
	l := NewLease("eu-1", "eu-2")
	if got := l.Endpoint(); got != "eu-1" {
		t.Fatalf("Endpoint() = %q, want eu-1", got)
	}
	l.Failover()
	if got := l.Endpoint(); got != "eu-2" {
		t.Errorf("Endpoint() after Failover = %q, want eu-2", got)
	}
	if n := l.Resolutions(); n != 1 {
		t.Errorf("Resolutions() = %d, want 1", n)
	}
}

// TestConcurrentResolution checks the once-ness: many request goroutines, one
// resolution, and everybody on the primary endpoint.
func TestConcurrentResolution(t *testing.T) {
	const workers = 32
	l := NewLease("eu-1", "eu-2")

	start := make(chan struct{})
	got := make([]string, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			got[i] = l.Endpoint()
		}(i)
	}
	close(start)
	wg.Wait()

	for i, e := range got {
		if e != "eu-1" {
			t.Fatalf("worker %d resolved to %q, want eu-1", i, e)
		}
	}
	if n := l.Resolutions(); n != 1 {
		t.Errorf("Resolutions() = %d, want exactly 1", n)
	}
}
