package workerpanic

import (
	"errors"
	"runtime"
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

func tasks(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestRunProcessesEveryTask(t *testing.T) {
	got := Run(4, tasks(100), func(task int) int { return task * 2 })

	if len(got) != 100 {
		t.Fatalf("got %d results, want 100", len(got))
	}
	for i, r := range got {
		if r.Err != nil {
			t.Fatalf("task %d: unexpected error %v", i, r.Err)
		}
		if r.Task != i || r.Val != i*2 {
			t.Fatalf("result %d = %+v, want task %d value %d", i, r, i, i*2)
		}
	}
}

// TestOnePanickingTaskDoesNotKillTheBatch is the discriminator: a customer
// template blows up, and every other customer's work must survive.
func TestOnePanickingTaskDoesNotKillTheBatch(t *testing.T) {
	const n = 200

	base := runtime.NumGoroutine()

	got := Run(4, tasks(n), func(task int) int {
		if task == 42 {
			panic("nil map write")
		}
		return task * 2
	})

	if len(got) != n {
		t.Fatalf("got %d results, want %d", len(got), n)
	}
	if got[42].Err == nil {
		t.Fatalf("task 42 reported no error, want the panic recorded as one")
	}
	for i, r := range got {
		if i == 42 {
			continue
		}
		if r.Err != nil {
			t.Fatalf("task %d failed because another task panicked: %v", i, r.Err)
		}
		if r.Val != i*2 {
			t.Fatalf("task %d = %d, want %d", i, r.Val, i*2)
		}
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestManyPanicsStillCompleteTheBatch keeps the pool alive under a batch that is
// mostly broken.
func TestManyPanicsStillCompleteTheBatch(t *testing.T) {
	const n = 5_000

	done := make(chan []Result, 1)
	go func() {
		done <- Run(8, tasks(n), func(task int) int {
			if task%3 == 0 {
				panic(errors.New("template error"))
			}
			return task
		})
	}()

	var got []Result
	select {
	case got = <-done:
	case <-time.After(waitLimit):
		t.Fatal("the batch never finished")
	}

	failed := 0
	for i, r := range got {
		if i%3 == 0 {
			if r.Err == nil {
				t.Fatalf("task %d reported no error", i)
			}
			failed++
			continue
		}
		if r.Err != nil || r.Val != i {
			t.Fatalf("task %d = %+v, want value %d and no error", i, r, i)
		}
	}
	if want := (n + 2) / 3; failed != want {
		t.Fatalf("%d tasks failed, want %d", failed, want)
	}
}

// TestPanicValueIsReported keeps the failure diagnosable.
func TestPanicValueIsReported(t *testing.T) {
	sentinel := errors.New("template blew up")

	got := Run(2, tasks(4), func(task int) int {
		if task == 1 {
			panic(sentinel)
		}
		return task
	})

	if got[1].Err == nil {
		t.Fatal("the panicking task reported no error")
	}
	if !errors.Is(got[1].Err, sentinel) {
		t.Fatalf("task 1 error = %v, want it to wrap %v", got[1].Err, sentinel)
	}
}
