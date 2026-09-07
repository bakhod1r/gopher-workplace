package renderbuffer

import (
	"fmt"
	"sync"
	"testing"
)

func TestRender(t *testing.T) {
	cases := []struct {
		name string
		rows []string
		want string
	}{
		{"single_row", []string{"INV-1  100"}, "INV-1  100\n"},
		{"two_rows", []string{"a", "b"}, "a\nb\n"},
		{"no_rows", nil, ""},
		{"empty_row", []string{""}, "\n"},
		{"many_rows", []string{"x", "y", "z"}, "x\ny\nz\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRenderer()
			if got := r.Render(tc.rows); got != tc.want {
				t.Fatalf("Render(%v) = %q, want %q", tc.rows, got, tc.want)
			}
		})
	}
}

// TestRepeatedRendersAreIndependent is the regression test: a recycled buffer
// must not leak the previous invoice into the next one.
func TestRepeatedRendersAreIndependent(t *testing.T) {
	r := NewRenderer()
	for i := 0; i < 200; i++ {
		rows := []string{fmt.Sprintf("INV-%d", i)}
		want := fmt.Sprintf("INV-%d\n", i)
		if got := r.Render(rows); got != want {
			t.Fatalf("render %d = %q, want %q (buffer carried over earlier content)", i, got, want)
		}
	}
}

// TestConcurrentRenders keeps the pool churning across goroutines.
func TestConcurrentRenders(t *testing.T) {
	const workers = 16
	r := NewRenderer()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < 50; j++ {
				want := fmt.Sprintf("w%d-%d\n", i, j)
				if got := r.Render([]string{fmt.Sprintf("w%d-%d", i, j)}); got != want {
					t.Errorf("Render = %q, want %q", got, want)
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
}
