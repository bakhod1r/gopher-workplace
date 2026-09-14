package scratchsharebug

import (
	"fmt"
	"sync"
	"testing"
)

func TestLabelSingleCall(t *testing.T) {
	if got := NewRenderer("req").Label(7); got != "req-7" {
		t.Errorf("Label = %q, want \"req-7\"", got)
	}
}

func TestLabelSequentialCalls(t *testing.T) {
	r := NewRenderer("req")
	for i := 0; i < 100; i++ {
		want := fmt.Sprintf("req-%d", i)
		if got := r.Label(i); got != want {
			t.Fatalf("Label = %q, want %q", got, want)
		}
	}
}

func TestLabelConcurrentCallsAreIndependent(t *testing.T) {
	r := NewRenderer("req")
	var wg sync.WaitGroup
	errs := make(chan string, 100)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				want := fmt.Sprintf("req-%d", j)
				if got := r.Label(j); got != want {
					select {
					case errs <- fmt.Sprintf("Label = %q, want %q", got, want):
					default:
					}
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	if msg, ok := <-errs; ok {
		t.Errorf("%s — concurrent calls must not share a scratch buffer", msg)
	}
}

func TestLabelNegativeId(t *testing.T) {
	if got := NewRenderer("x").Label(-3); got != "x--3" {
		t.Errorf("Label = %q, want \"x--3\"", got)
	}
}

func TestLabelEmptyPrefix(t *testing.T) {
	if got := NewRenderer("").Label(0); got != "-0" {
		t.Errorf("Label = %q, want \"-0\"", got)
	}
}
