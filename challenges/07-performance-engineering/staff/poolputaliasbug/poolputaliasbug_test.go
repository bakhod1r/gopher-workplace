package poolputaliasbug

import (
	"fmt"
	"sync"
	"testing"
)

func TestSingleRenderIsCorrect(t *testing.T) {
	p := NewPool(1, 64)
	if got := string(Render(p, 7, []int{1, 2})); got != "7:1,2" {
		t.Errorf("Render = %q, want %q", got, "7:1,2")
	}
}

func TestBufferGoesBackToThePool(t *testing.T) {
	p := NewPool(1, 64)
	Render(p, 7, nil)
	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1 — the buffer was not returned", p.Idle())
	}
}

func TestEarlierRecordSurvivesTheNextRender(t *testing.T) {
	p := NewPool(1, 64)
	first := Render(p, 111, []int{9})
	Render(p, 222, []int{8})
	if got := string(first); got != "111:9" {
		t.Errorf("first record = %q, want %q — the next Render reused its memory", got, "111:9")
	}
}

func TestRenderAllRecordsAreDistinct(t *testing.T) {
	p := NewPool(1, 64)
	recs := RenderAll(p, []int{1, 2, 3, 4})
	for i, want := range []string{"1:", "2:", "3:", "4:"} {
		if got := string(recs[i]); got != want {
			t.Errorf("record %d = %q, want %q — records alias one pooled buffer", i, got, want)
		}
	}
}

// Staff dial: at scale, every concurrently held result must stay distinct and
// correct while the pool recycles buffers underneath them.
func TestConcurrentRendersStayDistinct(t *testing.T) {
	const n = 2000
	p := NewPool(8, 64)

	results := make([][]byte, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = Render(p, i, []int{i})
		}(i)
	}
	wg.Wait()

	bad := 0
	for i, r := range results {
		want := fmt.Sprintf("%d:%d", i, i)
		if string(r) != want {
			bad++
			if bad == 1 {
				t.Errorf("record %d = %q, want %q — a pooled buffer was handed out while still in use", i, r, want)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d of %d concurrent records were corrupted by buffer reuse", bad, n)
	}
}
