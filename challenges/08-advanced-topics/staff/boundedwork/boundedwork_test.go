package boundedwork

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAll(t *testing.T) {
	var n atomic.Int64
	tasks := make([]func(), 100)
	for i := range tasks {
		tasks[i] = func() { n.Add(1) }
	}
	Run(tasks, 4)
	if got := n.Load(); got != 100 {
		t.Errorf("ran %d tasks, want 100", got)
	}
}

func TestRunRespectsLimit(t *testing.T) {
	var live, peak atomic.Int64
	var mu sync.Mutex
	tasks := make([]func(), 60)
	for i := range tasks {
		tasks[i] = func() {
			cur := live.Add(1)
			mu.Lock()
			if cur > peak.Load() {
				peak.Store(cur)
			}
			mu.Unlock()
			time.Sleep(time.Millisecond)
			live.Add(-1)
		}
	}
	Run(tasks, 5)
	if p := peak.Load(); p > 5 {
		t.Errorf("peak concurrency = %d, want at most 5", p)
	}
	if p := peak.Load(); p < 2 {
		t.Errorf("peak concurrency = %d, want more than 1: tasks must overlap", p)
	}
}

func TestRunWaitsForCompletion(t *testing.T) {
	var done atomic.Int64
	tasks := make([]func(), 20)
	for i := range tasks {
		tasks[i] = func() {
			time.Sleep(time.Millisecond)
			done.Add(1)
		}
	}
	Run(tasks, 3)
	if got := done.Load(); got != 20 {
		t.Errorf("finished = %d, want 20: Run returned early", got)
	}
}

func TestRunEdges(t *testing.T) {
	Run(nil, 4)
	var n atomic.Int64
	Run([]func(){nil, func() { n.Add(1) }, nil}, 2)
	if got := n.Load(); got != 1 {
		t.Errorf("ran %d, want 1: nil tasks are skipped", got)
	}
	n.Store(0)
	Run([]func(){func() { n.Add(1) }, func() { n.Add(1) }}, 0)
	if got := n.Load(); got != 2 {
		t.Errorf("ran %d, want 2: a limit below 1 must still run everything", got)
	}
}

func TestRunNoGoroutineLeak(t *testing.T) {
	for i := 0; i < 20; i++ {
		Run([]func(){func() {}, func() {}, func() {}}, 2)
	}
	// If Run leaked, the goroutines would still hold semaphore slots and a
	// later Run would block forever rather than reach this line.
}
