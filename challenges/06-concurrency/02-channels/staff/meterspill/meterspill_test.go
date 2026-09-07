package meterspill

import (
	"runtime"
	"strconv"
	"testing"
	"time"
)

func feed(n, buf int) <-chan Sample {
	ch := make(chan Sample, buf)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- Sample{Account: "acct-" + strconv.Itoa(i%8), Units: int64(i + 1)}
		}
	}()
	return ch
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

// drain consumes out with a bounded wait and returns the units total and count.
func drain(t *testing.T, out <-chan Sample, slow bool) (int64, int) {
	t.Helper()
	type result struct {
		sum   int64
		count int
	}
	res := make(chan result, 1)
	go func() {
		var r result
		for s := range out {
			if slow {
				// A consumer that is slower than the producer, without sleeping.
				for i := 0; i < 50; i++ {
					runtime.Gosched()
				}
			}
			r.sum += s.Units
			r.count++
		}
		res <- r
	}()
	select {
	case r := <-res:
		return r.sum, r.count
	case <-time.After(15 * time.Second):
		t.Fatal("out was never closed")
		return 0, 0
	}
}

func TestMeterDeliversEverySample(t *testing.T) {
	cases := []struct {
		name   string
		n      int
		inBuf  int
		outBuf int
	}{
		{"single_sample", 1, 0, 0},
		{"unbuffered_both", 200, 0, 0},
		{"buffered_in", 200, 64, 0},
		{"buffered_out", 200, 0, 64},
		{"out_smaller_than_input", 5000, 32, 4},
		{"no_samples", 0, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			out := make(chan Sample, tc.outBuf)
			go Meter(feed(tc.n, tc.inBuf), out)

			sum, count := drain(t, out, false)
			if count != tc.n {
				t.Fatalf("metered %d samples, want %d — samples were dropped", count, tc.n)
			}
			want := int64(tc.n) * int64(tc.n+1) / 2
			if sum != want {
				t.Errorf("units total = %d, want %d", sum, want)
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestSlowConsumerLosesNothing is the billing invariant: when the consumer is
// slower than the producer, the meter must push back, never shed.
func TestSlowConsumerLosesNothing(t *testing.T) {
	const n = 2000
	base := runtime.NumGoroutine()
	out := make(chan Sample, 4)
	go Meter(feed(n, 16), out)

	sum, count := drain(t, out, true)
	if count != n {
		t.Fatalf("metered %d samples, want %d — a slow consumer must cause backpressure, not loss", count, n)
	}
	if want := int64(n) * int64(n+1) / 2; sum != want {
		t.Errorf("units total = %d, want %d", sum, want)
	}
	waitGoroutines(t, base+2)
}

// TestScaleAndGoroutineCeiling meters 100k samples through a four-slot output
// with a bounded goroutine count.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n = 100_000
	base := runtime.NumGoroutine()
	out := make(chan Sample, 4)
	go Meter(feed(n, 256), out)

	var sum int64
	count, peak, i := 0, 0, 0
	for s := range out {
		sum += s.Units
		count++
		if i%4096 == 0 {
			if g := runtime.NumGoroutine(); g > peak {
				peak = g
			}
		}
		i++
	}

	if count != n {
		t.Fatalf("metered %d samples, want %d", count, n)
	}
	if want := int64(n) * int64(n+1) / 2; sum != want {
		t.Errorf("units total = %d, want %d", sum, want)
	}
	if limit := base + 4; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d — the meter must not spawn per sample", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestAllocationBudget grades the meter as a pure pass-through: forwarding a
// Sample by value must add nothing to the per-message cost.
func TestAllocationBudget(t *testing.T) {
	const n = 4096
	avg := testing.AllocsPerRun(10, func() {
		in := make(chan Sample, 128)
		go func() {
			defer close(in)
			for i := 0; i < n; i++ {
				in <- Sample{Account: "acct", Units: int64(i + 1)}
			}
		}()
		out := make(chan Sample, 128)
		go Meter(in, out)
		for range out {
		}
	})
	// two channels and two goroutines per run; nothing per sample.
	if limit := 24.0; avg > limit {
		t.Errorf("%.0f allocations per run for %d samples, want <= %.0f — the meter must not allocate per sample", avg, n, limit)
	}
}
