package adapterbufferbug

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestRender(t *testing.T) {
	a := &Adapter{E: UpperEncoder{}}
	if got := a.Render("hi"); got != "HI" {
		t.Errorf("Render = %q, want \"HI\"", got)
	}
}

func TestRenderRepeated(t *testing.T) {
	a := &Adapter{E: UpperEncoder{}}
	for _, s := range []string{"one", "two", "three"} {
		if got := a.Render(s); got != strings.ToUpper(s) {
			t.Errorf("Render(%q) = %q, want %q", s, got, strings.ToUpper(s))
		}
	}
}

func TestRenderTruncatesOversizedRecords(t *testing.T) {
	a := &Adapter{E: UpperEncoder{}}
	long := strings.Repeat("a", 300)
	if got := a.Render(long); len(got) != 256 {
		t.Errorf("len = %d, want 256", len(got))
	}
}

func TestRenderEmpty(t *testing.T) {
	if got := (&Adapter{E: UpperEncoder{}}).Render(""); got != "" {
		t.Errorf("Render(\"\") = %q, want \"\"", got)
	}
}

// TestConcurrentRender is the graded test: one Adapter serves every handler, so
// concurrent calls must not share mutable state. Run under -race (make test does).
func TestConcurrentRender(t *testing.T) {
	const workers, iters = 16, 200

	a := &Adapter{E: UpperEncoder{}}

	var wg sync.WaitGroup
	errs := make(chan string, workers)

	for w := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			record := "worker-" + strconv.Itoa(id) + "-record"
			want := strings.ToUpper(record)

			for range iters {
				if got := a.Render(record); got != want {
					select {
					case errs <- "worker " + strconv.Itoa(id) + " got " + got + ", want " + want:
					default:
					}
					return
				}
			}
		}(w)
	}

	wg.Wait()
	close(errs)
	if msg, ok := <-errs; ok {
		t.Fatalf("concurrent calls interfered: %s", msg)
	}
}

func TestAdaptersAreIndependent(t *testing.T) {
	a, b := &Adapter{E: UpperEncoder{}}, &Adapter{E: UpperEncoder{}}
	if got, want := a.Render("aa"), "AA"; got != want {
		t.Errorf("a = %q, want %q", got, want)
	}
	if got, want := b.Render("bb"), "BB"; got != want {
		t.Errorf("b = %q, want %q", got, want)
	}
}
