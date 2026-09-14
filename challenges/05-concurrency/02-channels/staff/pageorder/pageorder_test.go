package pageorder

import (
	"runtime"
	"strconv"
	"testing"
	"time"
)

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "page-" + strconv.Itoa(i)
	}
	return out
}

// render does uneven work so a concurrent renderer finishes pages out of order.
func render(name string) Page {
	acc := 0
	for i := 0; i < len(name)*17%40; i++ {
		acc += i
		runtime.Gosched()
	}
	return Page{Body: "body:" + name + ":" + strconv.Itoa(acc)}
}

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

// collect drains out with a bounded wait.
func collect(t *testing.T, out <-chan Page) []Page {
	t.Helper()
	var got []Page
	done := make(chan struct{})
	go func() {
		defer close(done)
		for p := range out {
			got = append(got, p)
		}
	}()
	select {
	case <-done:
		return got
	case <-time.After(20 * time.Second):
		t.Fatal("out was never closed")
		return nil
	}
}

func TestRenderInOrder(t *testing.T) {
	cases := []struct {
		name    string
		n       int
		workers int
		buf     int
	}{
		{"single_page", 1, 4, 0},
		{"one_worker", 50, 1, 0},
		{"four_workers", 200, 4, 0},
		{"buffered_output", 200, 8, 16},
		{"more_workers_than_pages", 3, 32, 0},
		{"workers_clamped", 20, 0, 4},
		{"no_pages", 0, 4, 0},
		{"many_pages", 3000, 8, 32},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			pages := names(tc.n)
			out := make(chan Page, tc.buf)
			go Render(pages, render, out, tc.workers)

			got := collect(t, out)
			if len(got) != tc.n {
				t.Fatalf("received %d pages, want %d", len(got), tc.n)
			}
			for i, p := range got {
				if p.Index != i {
					t.Fatalf("page %d arrived at position %d — pages must be emitted in input order", p.Index, i)
				}
				if want := render(pages[i]).Body; p.Body != want {
					t.Errorf("page %d: Body = %q, want %q", i, p.Body, want)
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestOrderHoldsUnderUnevenWork is the contract under the conditions that break
// it: wildly uneven render times across many workers.
func TestOrderHoldsUnderUnevenWork(t *testing.T) {
	const n, workers = 2000, 8
	base := runtime.NumGoroutine()
	pages := names(n)
	out := make(chan Page, 4)

	uneven := func(name string) Page {
		// Later pages are much cheaper, so a direct-send renderer emits them
		// long before the early ones are finished.
		idx, _ := strconv.Atoi(name[len("page-"):])
		spin := (n - idx) % 97
		acc := 0
		for i := 0; i < spin; i++ {
			acc += i
			runtime.Gosched()
		}
		return Page{Body: "body:" + name}
	}

	go Render(pages, uneven, out, workers)
	got := collect(t, out)

	if len(got) != n {
		t.Fatalf("received %d pages, want %d", len(got), n)
	}
	for i, p := range got {
		if p.Index != i {
			t.Fatalf("page %d arrived at position %d — order was lost", p.Index, i)
		}
		if want := "body:page-" + strconv.Itoa(i); p.Body != want {
			t.Errorf("position %d: Body = %q, want %q", i, p.Body, want)
		}
	}
	waitGoroutines(t, base+2)
}

// TestScaleAndGoroutineCeiling renders 100k pages through a fixed pool: the
// goroutine count must track the pool, not the page count.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n, workers = 100_000, 8
	base := runtime.NumGoroutine()
	pages := names(n)
	out := make(chan Page, 64)

	cheap := func(name string) Page { return Page{Body: "body:" + name} }
	go Render(pages, cheap, out, workers)

	count, peak, i := 0, 0, 0
	for p := range out {
		if p.Index != count {
			t.Fatalf("page %d arrived at position %d — order was lost", p.Index, count)
		}
		count++
		if i%4096 == 0 {
			if g := runtime.NumGoroutine(); g > peak {
				peak = g
			}
		}
		i++
	}

	if count != n {
		t.Errorf("received %d pages, want %d", count, n)
	}
	if limit := base + workers + 6; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d — one goroutine per page is not a pool", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestParallelismIsUsed checks the fix did not simply serialise everything: the
// pool must render concurrently even though it emits in order.
func TestParallelismIsUsed(t *testing.T) {
	const n, workers = 400, 8
	base := runtime.NumGoroutine()
	pages := names(n)
	out := make(chan Page, 16)

	inFlight := make(chan struct{}, workers)
	peak := 0
	seen := make(chan int, n)

	tracked := func(name string) Page {
		inFlight <- struct{}{}
		seen <- len(inFlight)
		runtime.Gosched()
		<-inFlight
		return Page{Body: "body:" + name}
	}

	go Render(pages, tracked, out, workers)
	got := collect(t, out)
	close(seen)

	for v := range seen {
		if v > peak {
			peak = v
		}
	}
	if len(got) != n {
		t.Fatalf("received %d pages, want %d", len(got), n)
	}
	for i, p := range got {
		if p.Index != i {
			t.Fatalf("page %d arrived at position %d", p.Index, i)
		}
	}
	if peak < 2 {
		t.Errorf("peak concurrent renders = %d, want at least 2 — rendering must still be parallel", peak)
	}
	waitGoroutines(t, base+2)
}
