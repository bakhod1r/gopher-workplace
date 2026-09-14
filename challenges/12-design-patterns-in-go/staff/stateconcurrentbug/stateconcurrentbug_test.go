package stateconcurrentbug

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// ring is a machine every state of which accepts "go", so a concurrent fire is
// always legal and the only thing that can go wrong is the bookkeeping.
func ring(states int) *Machine {
	table := make(map[State]map[Event]State, states)
	name := func(i int) State { return State(string(rune('a' + i%26))) }
	for i := range states {
		table[name(i)] = map[Event]State{"go": name((i + 1) % states)}
	}
	return New(name(0), table)
}

func TestSingleGoroutineTransitions(t *testing.T) {
	m := ring(3)
	if err := m.Fire("go"); err != nil {
		t.Fatalf("Fire(\"go\") = %v, want nil", err)
	}
	if got := m.State(); got != "b" {
		t.Errorf("State() = %q, want \"b\"", got)
	}
	if got := m.Transitions(); got != 1 {
		t.Errorf("Transitions() = %d, want 1", got)
	}
}

func TestIllegalTransition(t *testing.T) {
	m := ring(3)
	err := m.Fire("stop")
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("Fire(\"stop\") = %v, want an error wrapping ErrInvalidTransition", err)
	}
	if got := m.State(); got != "a" {
		t.Errorf("State() = %q, want \"a\"", got)
	}
	if got := m.Transitions(); got != 0 {
		t.Errorf("Transitions() = %d, want 0: a rejected event is not a transition", got)
	}
}

func TestCycle(t *testing.T) {
	m := ring(3)
	for range 6 {
		if err := m.Fire("go"); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.State(); got != "a" {
		t.Errorf("State() = %q, want \"a\"", got)
	}
	if got := m.Transitions(); got != 6 {
		t.Errorf("Transitions() = %d, want 6", got)
	}
}

func TestTableIsCopied(t *testing.T) {
	table := map[State]map[Event]State{"a": {"go": "b"}}
	m := New("a", table)

	table["a"]["go"] = "hacked"
	delete(table, "a")

	if err := m.Fire("go"); err != nil {
		t.Fatalf("Fire(\"go\") = %v, want nil: the machine must own its table", err)
	}
	if got := m.State(); got != "b" {
		t.Errorf("State() = %q, want \"b\"", got)
	}
}

// TestConcurrentFiresAreAtomic is the graded test. Every fire is legal, so the
// transition count is fully determined: 16 goroutines x 500 events. Under the race
// detector this test also reports the unsynchronised access directly; without it,
// the lost increments and the interleaved read-modify-write of the state still show
// up as a wrong count.
func TestConcurrentFiresAreAtomic(t *testing.T) {
	const goroutines = 16
	const perGoroutine = 500

	m := ring(4)

	var wg sync.WaitGroup
	start := make(chan struct{})
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range perGoroutine {
				if err := m.Fire("go"); err != nil {
					t.Errorf("Fire(\"go\") = %v, want nil: every state accepts \"go\"", err)
					return
				}
			}
		}()
	}

	close(start)
	waitFor(t, &wg, "concurrent fires")

	want := goroutines * perGoroutine
	if got := m.Transitions(); got != want {
		t.Errorf("Transitions() = %d, want %d: %d transitions were lost to unsynchronised updates",
			got, want, want-got)
	}
	// 2000 hops around a 4-state ring lands back on the state it started in.
	if got := m.State(); got != "a" {
		t.Errorf("State() = %q, want \"a\": the fires did not compose", got)
	}
}

// TestReadersRunAlongsideFires exercises State and Transitions against a stream of
// concurrent fires — the access pattern the race detector needs to see both sides of.
func TestReadersRunAlongsideFires(t *testing.T) {
	m := ring(4)

	var wg sync.WaitGroup
	stop := make(chan struct{})

	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if s := m.State(); s == "" {
					t.Error("State() returned the zero state")
					return
				}
				_ = m.Transitions()
			}
		}()
	}

	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 2000 {
				_ = m.Fire("go")
			}
		}()
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		close(stop)
	}()

	waitFor(t, &wg, "readers alongside fires")
}

// waitFor fails the test rather than hanging the binary if wg never drains.
func waitFor(t *testing.T, wg *sync.WaitGroup, what string) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatalf("%s did not finish within 30s", what)
	}
}
