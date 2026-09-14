package hitcounter

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestCount(t *testing.T) {
	cases := []struct {
		name string
		hits []string
		key  string
		want int64
	}{
		{"single_hit", []string{"/api"}, "/api", 1},
		{"repeated_hits", []string{"/api", "/api", "/api"}, "/api", 3},
		{"other_key", []string{"/api", "/web"}, "/web", 1},
		{"missing_key", []string{"/api"}, "/none", 0},
		{"empty_counter", nil, "/api", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCounter()
			for _, k := range tc.hits {
				c.Hit(k)
			}
			if got := c.Count(tc.key); got != tc.want {
				t.Fatalf("Count(%q) = %d, want %d", tc.key, got, tc.want)
			}
		})
	}
}

func TestKeys(t *testing.T) {
	c := NewCounter()
	for _, k := range []string{"/z", "/a", "/z", "/m"} {
		c.Hit(k)
	}
	want := []string{"/a", "/m", "/z"}
	if got := c.Keys(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
}

// TestConcurrentHitsAreNotLost is the regression test: the edge fleet hammers
// a handful of hot keys, and every hit must be counted.
func TestConcurrentHitsAreNotLost(t *testing.T) {
	const (
		workers = 32
		perWork = 256
		keys    = 4
	)
	c := NewCounter()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWork; i++ {
				c.Hit(fmt.Sprintf("/key-%d", i%keys))
			}
		}(w)
	}
	close(start)
	wg.Wait()

	wantTotal := int64(workers * perWork)
	if got := c.Total(); got != wantTotal {
		t.Fatalf("Total() = %d, want %d — %d hits were lost", got, wantTotal, wantTotal-got)
	}
	for i := 0; i < keys; i++ {
		key := fmt.Sprintf("/key-%d", i)
		want := int64(workers * perWork / keys)
		if got := c.Count(key); got != want {
			t.Errorf("Count(%q) = %d, want %d", key, got, want)
		}
	}
}
