package metricflush

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

type record struct {
	name string
	n    int64
}

func TestCollectorRecordFlush(t *testing.T) {
	cases := []struct {
		name         string
		records      []record
		wantFlush    map[string]int64
		wantRecorded int64
	}{
		{"single_counter", []record{{"hits", 3}}, map[string]int64{"hits": 3}, 3},
		{"accumulates", []record{{"hits", 3}, {"hits", 4}}, map[string]int64{"hits": 7}, 7},
		{"two_counters", []record{{"hits", 1}, {"errs", 2}}, map[string]int64{"hits": 1, "errs": 2}, 3},
		{"zero_ignored", []record{{"hits", 0}}, map[string]int64{}, 0},
		{"negative_ignored", []record{{"hits", -5}}, map[string]int64{}, 0},
		{"empty_name", []record{{"", 2}}, map[string]int64{"": 2}, 2},
		{"nothing_recorded", nil, map[string]int64{}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewCollector()
			for _, r := range tc.records {
				c.Record(r.name, r.n)
			}
			got := c.Flush()
			if len(got) != len(tc.wantFlush) {
				t.Fatalf("Flush() = %v, want %v", got, tc.wantFlush)
			}
			for name, want := range tc.wantFlush {
				if got[name] != want {
					t.Errorf("Flush()[%q] = %d, want %d", name, got[name], want)
				}
			}
			if got := c.Recorded(); got != tc.wantRecorded {
				t.Errorf("Recorded() = %d, want %d", got, tc.wantRecorded)
			}
			if got := c.Flushes(); got != 1 {
				t.Errorf("Flushes() = %d, want 1", got)
			}
		})
	}
}

func TestCollectorFlushEmptiesTheWindow(t *testing.T) {
	c := NewCollector()
	c.Record("hits", 5)
	if got := c.Pending(); got != 1 {
		t.Errorf("Pending() = %d, want 1", got)
	}

	first := c.Flush()
	if first["hits"] != 5 {
		t.Errorf("first Flush()[hits] = %d, want 5", first["hits"])
	}
	if got := c.Pending(); got != 0 {
		t.Errorf("Pending() after Flush = %d, want 0", got)
	}

	second := c.Flush()
	if len(second) != 0 {
		t.Errorf("second Flush() = %v, want an empty map", second)
	}

	// Recording after a flush must land in the fresh window.
	c.Record("hits", 2)
	third := c.Flush()
	if third["hits"] != 2 {
		t.Errorf("third Flush()[hits] = %d, want 2", third["hits"])
	}
	if got := c.Recorded(); got != 7 {
		t.Errorf("Recorded() = %d, want 7 (totals are cumulative)", got)
	}
}

func TestCollectorFlushedMapIsIndependent(t *testing.T) {
	c := NewCollector()
	c.Record("hits", 1)
	snap := c.Flush()
	snap["hits"] = 999
	snap["injected"] = 1

	c.Record("hits", 1)
	again := c.Flush()
	if again["hits"] != 1 {
		t.Errorf("Flush()[hits] = %d, want 1 — the returned map is not independent", again["hits"])
	}
	if _, ok := again["injected"]; ok {
		t.Error("a key added to a flushed map appeared in the collector")
	}
}

// TestCollectorConcurrentRecordAndFlush is the conservation test: with
// recorders and an exporter running together, every increment must appear in
// exactly one flushed window or in the final one. None may be lost or doubled.
func TestCollectorConcurrentRecordAndFlush(t *testing.T) {
	const workers, perWorker, names = 32, 50, 4
	c := NewCollector()

	var mu sync.Mutex
	totals := make(map[string]int64)
	absorb := func(m map[string]int64) {
		mu.Lock()
		defer mu.Unlock()
		for k, v := range m {
			totals[k] += v
		}
	}

	start := make(chan struct{})
	done := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				c.Record("m"+strconv.Itoa(i%names), 1)
			}
		}(w)
	}

	var flusher sync.WaitGroup
	flusher.Add(1)
	go func() {
		defer flusher.Done()
		<-start
		for {
			select {
			case <-done:
				return
			default:
				absorb(c.Flush())
			}
		}
	}()

	close(start)
	wg.Wait()
	close(done)
	flusher.Wait()
	absorb(c.Flush()) // final sweep

	var sum int64
	for _, v := range totals {
		sum += v
	}
	if want := int64(workers * perWorker); sum != want {
		t.Errorf("flushed increments total %d, want %d", sum, want)
	}
	if got := c.Recorded(); got != int64(workers*perWorker) {
		t.Errorf("Recorded() = %d, want %d", got, workers*perWorker)
	}
	for i := 0; i < names; i++ {
		name := "m" + strconv.Itoa(i)
		// Each worker hits counter i once per loop iteration where i%names == i.
		perWorkerHits := 0
		for j := 0; j < perWorker; j++ {
			if j%names == i {
				perWorkerHits++
			}
		}
		if want := int64(workers * perWorkerHits); totals[name] != want {
			t.Errorf("counter %q totalled %d, want %d", name, totals[name], want)
		}
	}
	if got := c.Pending(); got != 0 {
		t.Errorf("Pending() after the final flush = %d, want 0", got)
	}
}

// TestCollectorManyFlushers has several exporters rotating the window at once;
// each increment must still be counted exactly once overall.
func TestCollectorManyFlushers(t *testing.T) {
	const workers, perWorker, flushers = 16, 40, 4
	c := NewCollector()

	var mu sync.Mutex
	var collected int64
	var recorders sync.WaitGroup
	var exporters sync.WaitGroup
	start := make(chan struct{})
	stop := make(chan struct{})

	recorders.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer recorders.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				c.Record("hits", 1)
			}
		}()
	}

	exporters.Add(flushers)
	for f := 0; f < flushers; f++ {
		go func() {
			defer exporters.Done()
			<-start
			for {
				select {
				case <-stop:
					return
				default:
					m := c.Flush()
					mu.Lock()
					collected += m["hits"]
					mu.Unlock()
				}
			}
		}()
	}

	close(start)
	recorders.Wait()
	close(stop)
	exporters.Wait()
	collected += c.Flush()["hits"]

	if want := int64(workers * perWorker); collected != want {
		t.Errorf("collected %d increments, want %d", collected, want)
	}
	if got := c.Flushes(); got < 1 {
		t.Errorf("Flushes() = %d, want at least 1", got)
	}
	var counted atomic.Int64
	counted.Store(collected)
	if counted.Load() != c.Recorded() {
		t.Errorf("collected %d but Recorded() = %d", collected, c.Recorded())
	}
}
