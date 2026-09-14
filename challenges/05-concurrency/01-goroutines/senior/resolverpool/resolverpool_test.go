package resolverpool

import (
	"fmt"
	"testing"
	"time"
)

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%0*d", i+1, 0)
	}
	return out
}

func length(item string) int {
	return len(item)
}

func want(in []string) int {
	total := 0
	for _, item := range in {
		total += len(item)
	}
	return total
}

// call runs the function under test with a bounded wait, so a collector that
// blocks forever is reported as a failure instead of hanging the test binary.
func call(t *testing.T, in []string) int {
	t.Helper()
	out := make(chan int, 1)
	go func() { out <- ResolveHosts(in, length) }()
	select {
	case v := <-out:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("did not return: the collector is waiting for a value nobody will send")
		return 0
	}
}

func TestResolveHosts(t *testing.T) {
	cases := []struct {
		name  string
		items []string
	}{
		{"empty", nil},
		{"single", items(1)},
		{"pair", items(2)},
		{"small", items(5)},
		{"medium", items(16)},
		{"large", items(48)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, tc.items)
			if w := want(tc.items); got != w {
				t.Errorf("total = %d, want %d", got, w)
			}
		})
	}
}
