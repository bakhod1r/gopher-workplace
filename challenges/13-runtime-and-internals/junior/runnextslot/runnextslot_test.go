package runnextslot

import "testing"

func drain(t *testing.T, p *P) []string {
	t.Helper()
	var got []string
	for {
		g, ok := p.Run()
		if !ok {
			return got
		}
		got = append(got, g)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestRunnextWinsOverTheQueue(t *testing.T) {
	var p P
	p.Ready("g1")
	p.Ready("g2")
	if got, ok := p.Run(); got != "g2" || !ok {
		t.Errorf("Run() = %q, %v, want \"g2\", true — the newest goroutine holds runnext", got, ok)
	}
}

func TestDisplacedGoroutineGoesToTheBack(t *testing.T) {
	var p P
	p.Ready("g1")
	p.Ready("g2")
	p.Ready("g3")
	want := []string{"g3", "g1", "g2"}
	if got := drain(t, &p); !equal(got, want) {
		t.Errorf("drain = %v, want %v — displaced goroutines queue FIFO behind runnext", got, want)
	}
}

func TestQueueIsFIFOOnceRunnextIsSpent(t *testing.T) {
	var p P
	for _, g := range []string{"a", "b", "c", "d"} {
		p.Ready(g)
	}
	if got, _ := p.Run(); got != "d" {
		t.Fatalf("first Run() = %q, want \"d\"", got)
	}
	want := []string{"a", "b", "c"}
	if got := drain(t, &p); !equal(got, want) {
		t.Errorf("remaining = %v, want %v", got, want)
	}
}

func TestRunOnAnEmptyP(t *testing.T) {
	var p P
	if got, ok := p.Run(); ok || got != "" {
		t.Errorf("Run() on an empty P = %q, %v, want \"\", false", got, ok)
	}
}

func TestReadyAfterDraining(t *testing.T) {
	var p P
	p.Ready("g1")
	p.Run()
	p.Ready("g2")
	if got, ok := p.Run(); got != "g2" || !ok {
		t.Errorf("Run() = %q, %v, want \"g2\", true — the slot must be cleared when it is run", got, ok)
	}
}

func TestLenCountsRunnext(t *testing.T) {
	var p P
	if p.Len() != 0 {
		t.Errorf("Len() on an empty P = %d, want 0", p.Len())
	}
	p.Ready("g1")
	p.Ready("g2")
	p.Ready("g3")
	if p.Len() != 3 {
		t.Errorf("Len() = %d, want 3 — runnext counts as runnable", p.Len())
	}
	p.Run()
	if p.Len() != 2 {
		t.Errorf("Len() after one Run = %d, want 2", p.Len())
	}
}
