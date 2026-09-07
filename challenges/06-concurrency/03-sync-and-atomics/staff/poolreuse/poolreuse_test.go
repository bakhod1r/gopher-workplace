package poolreuse

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func want(rows []int) string {
	parts := make([]string, len(rows))
	for i, r := range rows {
		parts[i] = fmt.Sprint(r)
	}
	return strings.Join(parts, "|")
}

func TestRenderProducesTheWireFormat(t *testing.T) {
	r := NewRenderer()

	for _, rows := range [][]int{nil, {7}, {1, 2, 3}, {10, 20}} {
		b := r.Render(rows)
		if string(b) != want(rows) {
			t.Fatalf("Render(%v) = %q, want %q", rows, b, want(rows))
		}
		r.Release(b)
	}
}

// TestRenderedBytesSurviveTheNextRender is the discriminator: the first batch is
// still on its way to the socket when the next one is rendered.
func TestRenderedBytesSurviveTheNextRender(t *testing.T) {
	r := NewRenderer()

	first := r.Render([]int{1, 2, 3})
	second := r.Render([]int{9, 8, 7})

	if string(first) != "1|2|3" {
		t.Fatalf("the first batch became %q while it was still being written — the "+
			"buffer went back to the pool with a reader still holding it", first)
	}
	if string(second) != "9|8|7" {
		t.Fatalf("the second batch = %q, want %q", second, "9|8|7")
	}

	r.Release(first)
	r.Release(second)
}

// TestConcurrentRendersDoNotShareMemory is the same rule under load: two
// requests must never end up looking at one buffer.
func TestConcurrentRendersDoNotShareMemory(t *testing.T) {
	const workers, batches = 32, 2_000

	base := runtime.NumGoroutine()

	r := NewRenderer()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rows := []int{w, w * 2, w * 3}
			expected := want(rows)

			for i := 0; i < batches; i++ {
				b := r.Render(rows)
				runtime.Gosched()
				if string(b) != expected {
					t.Errorf("worker %d: rendered %q, want %q — another request "+
						"overwrote this buffer", w, b, expected)
					r.Release(b)
					return
				}
				r.Release(b)
			}
		}()
	}
	wg.Wait()

	settle(t, "the renderers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestBuffersAreActuallyReused keeps the pooling worthwhile: a released buffer's
// capacity comes back.
func TestBuffersAreActuallyReused(t *testing.T) {
	r := NewRenderer()

	rows := make([]int, 200)
	for i := range rows {
		rows[i] = i
	}

	b := r.Render(rows)
	grown := cap(b)
	r.Release(b)

	b2 := r.Render([]int{1})
	defer r.Release(b2)

	if cap(b2) < grown {
		t.Fatalf("a released buffer with capacity %d came back with capacity %d — the "+
			"pool is not reusing them", grown, cap(b2))
	}
}
