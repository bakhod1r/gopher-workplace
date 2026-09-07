package schemaregistry

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSchema(t *testing.T) {
	cases := []struct {
		name  string
		calls int
	}{
		{"first_call", 1},
		{"second_call", 2},
		{"many_sequential_calls", 5},
		{"long_run", 50},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				r     Registry
				loads int64
				want  = &Schema{Subject: "orders-value", Version: 3}
			)

			for i := 0; i < tc.calls; i++ {
				got := r.Schema(func() *Schema {
					atomic.AddInt64(&loads, 1)
					return want
				})
				if got != want {
					t.Fatalf("call %d returned %v, want the compiled schema", i, got)
				}
			}
			if loads != 1 {
				t.Errorf("load called %d times, want exactly 1", loads)
			}
		})
	}
}

// TestSecondArrivalDoesNotRecompile pins the ordering that the missing check
// exposes: goroutine A is inside load while goroutine B waits on the mutex.
// When A finishes, B must see the stored schema instead of compiling again.
func TestSecondArrivalDoesNotRecompile(t *testing.T) {
	var (
		r       Registry
		arrived = make(chan struct{}, 4)
		release = make(chan struct{})
		schema  = &Schema{Subject: "payments-value", Version: 1}
	)

	load := func() *Schema {
		arrived <- struct{}{}
		<-release
		return schema
	}

	done := make(chan *Schema, 2)
	go func() { done <- r.Schema(load) }()

	select {
	case <-arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("the first caller never reached load")
	}

	// The second caller passes the fast path (nothing stored yet) and blocks
	// on the mutex held by the first.
	go func() { done <- r.Schema(load) }()
	runtime.Gosched()

	close(release)

	for i := 0; i < 2; i++ {
		select {
		case got := <-done:
			if got != schema {
				t.Fatalf("caller %d got %v, want the compiled schema", i, got)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("a caller never returned")
		}
	}

	select {
	case <-arrived:
		t.Fatal("load was called a second time: the schema was recompiled after it had been stored")
	case <-time.After(200 * time.Millisecond):
	}
}

// TestConcurrentCallersCompileOnce is the pressure test: every core hammers
// the registry 100_000 times in total and exactly one compilation happens.
func TestConcurrentCallersCompileOnce(t *testing.T) {
	const total = 100_000

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := total / workers

	var (
		r      Registry
		loads  int64
		schema = &Schema{Subject: "clicks-value", Version: 9}
	)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				if got := r.Schema(func() *Schema {
					atomic.AddInt64(&loads, 1)
					return schema
				}); got != schema {
					t.Error("Schema returned a schema that was not the compiled one")
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	if loads != 1 {
		t.Fatalf("load called %d times under contention, want exactly 1", loads)
	}
}
