package cancelcascade

import (
	"fmt"
	"sync"
	"testing"
)

func TestShutdownRunsEveryStep(t *testing.T) {
	var s Stack

	var mu sync.Mutex
	var order []string
	for _, name := range []string{"exporter", "pool", "writer"} {
		s.Push(func() {
			mu.Lock()
			order = append(order, name)
			mu.Unlock()
		})
	}

	if got := s.Len(); got != 3 {
		t.Fatalf("Len() = %d, want 3", got)
	}

	s.Shutdown()

	if len(order) != 3 {
		t.Fatalf("ran %v, want 3 steps", order)
	}
	if got := s.Len(); got != 0 {
		t.Fatalf("Len() = %d after Shutdown, want 0", got)
	}
}

// TestShutdownIsReverseOfStartup is the discriminator: the writer must be
// flushed before the pool it writes through is closed.
func TestShutdownIsReverseOfStartup(t *testing.T) {
	var s Stack

	var order []string
	s.Push(func() { order = append(order, "exporter") })
	s.Push(func() { order = append(order, "pool") })
	s.Push(func() { order = append(order, "writer") })

	s.Shutdown()

	want := []string{"writer", "pool", "exporter"}
	if len(order) != len(want) {
		t.Fatalf("ran %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("shutdown order was %v, want %v — the pool was closed under the "+
				"writer and the buffered writes were lost", order, want)
		}
	}
}

// TestDeepStackUnwindsInOrder applies the same rule at depth.
func TestDeepStackUnwindsInOrder(t *testing.T) {
	const steps = 1_000

	var s Stack
	var order []int
	for i := 0; i < steps; i++ {
		s.Push(func() { order = append(order, i) })
	}

	s.Shutdown()

	if len(order) != steps {
		t.Fatalf("ran %d steps, want %d", len(order), steps)
	}
	for i, got := range order {
		if want := steps - 1 - i; got != want {
			t.Fatalf("position %d ran step %d, want %d", i, got, want)
		}
	}
}

// TestSecondShutdownIsHarmless covers the repeated call.
func TestSecondShutdownIsHarmless(t *testing.T) {
	var s Stack

	runs := 0
	s.Push(func() { runs++ })

	s.Shutdown()
	s.Shutdown()

	if runs != 1 {
		t.Fatalf("the step ran %d times, want 1", runs)
	}
}

// TestStepsRegisteredDuringShutdownStillRun covers a component that registers a
// final cleanup while shutting down.
func TestStepsRegisteredDuringShutdownStillRun(t *testing.T) {
	var s Stack

	var order []string
	s.Push(func() { order = append(order, "base") })
	s.Push(func() {
		order = append(order, "outer")
		s.Push(func() { order = append(order, "late") })
	})

	s.Shutdown()
	s.Shutdown()

	want := []string{"outer", "base", "late"}
	if fmt.Sprint(order) != fmt.Sprint(want) {
		t.Fatalf("shutdown order was %v, want %v", order, want)
	}
}
