package configloader

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestLoad(t *testing.T) {
	cases := []struct {
		name   string
		source func() Config
		want   Config
	}{
		{"live_config", func() Config { return Config{Region: "eu-west", Replicas: 3} },
			Config{Region: "eu-west", Replicas: 3}},
		{"single_replica", func() Config { return Config{Region: "us-east", Replicas: 1} },
			Config{Region: "us-east", Replicas: 1}},
		{"zero_replicas_is_reported_as_is", func() Config { return Config{Region: "ap", Replicas: 0} },
			Config{Region: "ap", Replicas: 0}},
		{"no_source_uses_fallback", nil, Config{Region: "unset", Replicas: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLoader(tc.source)
			got := l.Load()
			if got != tc.want {
				t.Fatalf("Load() = %+v, want %+v", got, tc.want)
			}
			if again := l.Load(); again != tc.want {
				t.Fatalf("second Load() = %+v, want %+v", again, tc.want)
			}
		})
	}
}

// TestLoadFetchesOnce checks the once-ness: many concurrent handlers, exactly
// one call to the control plane, and everybody sees the live snapshot.
func TestLoadFetchesOnce(t *testing.T) {
	const workers = 32
	var calls int64
	l := NewLoader(func() Config {
		atomic.AddInt64(&calls, 1)
		return Config{Region: "eu-west", Replicas: 3}
	})

	start := make(chan struct{})
	got := make([]Config, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			got[i] = l.Load()
		}(i)
	}
	close(start)
	wg.Wait()

	want := Config{Region: "eu-west", Replicas: 3}
	for i, c := range got {
		if c != want {
			t.Fatalf("worker %d saw %+v, want %+v", i, c, want)
		}
	}
	if calls != 1 {
		t.Errorf("control plane called %d times, want exactly 1", calls)
	}
	if l.Fetches() != 1 {
		t.Errorf("Fetches() = %d, want 1", l.Fetches())
	}
}
