// Package jobdedupe — Gopher Workplace challenge.
package jobdedupe

import (
	"sync"
	"sync/atomic"
)

// job is one in-flight execution. Late callers wait on done and read the same
// result the first caller computed.
type job struct {
	done   chan struct{}
	result string
}

// Runner collapses duplicate work: when several callers ask for the same job
// ID at once, the expensive function runs once and everybody shares the
// result. Report generation is billed per run, so a duplicate is a real cost.
type Runner struct {
	inflight sync.Map // id -> *job
	runs     atomic.Int64
}

// NewRunner returns an empty runner.
func NewRunner() *Runner {
	return &Runner{}
}

// Run executes work for id, or joins the execution already in flight for it,
// and returns the result.
//
// Examples:
//
//	r.Run("report-1", build)  => "report-1.pdf"
func (r *Runner) Run(id string, work func() string) string {
	mine := &job{done: make(chan struct{})}
	// CHANGE CODE BELOW THIS LINE
	v, loaded := r.inflight.Load(id)
	if !loaded {
		r.inflight.Store(id, mine)
	}
	// CHANGE CODE ABOVE THIS LINE
	if loaded {
		existing := v.(*job)
		<-existing.done
		return existing.result
	}

	r.runs.Add(1)
	mine.result = work()
	close(mine.done)
	return mine.result
}

// Forget drops a finished job so the next caller runs it again.
func (r *Runner) Forget(id string) {
	r.inflight.Delete(id)
}

// Runs reports how many times work was actually executed.
func (r *Runner) Runs() int64 { return r.runs.Load() }
