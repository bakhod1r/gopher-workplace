// Package poolworker — Gopher Workplace challenge.
package poolworker

// Worker is an expensive-to-build helper that is reused rather than recreated.
type Worker struct {
	ID   int
	Jobs int
}

// Do runs one job, counts it, and reports the result as "w<ID>:<job>".
//
// Examples:
//
//	w := &Worker{ID: 2}
//	w.Do("index")  => "w2:index"   // and w.Jobs becomes 1
func (w *Worker) Do(job string) string {
	// TODO(candidate): count the job and format the result.
	panic("not implemented")
}

// WorkerPool holds a fixed set of workers and lends them out one at a time.
// The zero WorkerPool is an empty pool: Acquire always fails.
type WorkerPool struct {
	size int
	free []*Worker
}

// NewWorkerPool builds a pool of n workers with IDs 1..n, all free. An n below
// 1 gives an empty pool.
//
// Examples:
//
//	NewWorkerPool(3).Available()  => 3
//	NewWorkerPool(0).Available()  => 0
func NewWorkerPool(n int) *WorkerPool {
	// TODO(candidate): build n workers with IDs 1..n and record them as free.
	panic("not implemented")
}

// Size reports how many workers the pool owns, free or lent out.
func (p *WorkerPool) Size() int {
	// TODO(candidate): report the pool's fixed size.
	panic("not implemented")
}

// Available reports how many workers are currently free.
func (p *WorkerPool) Available() int {
	// TODO(candidate): report how many workers are free right now.
	panic("not implemented")
}

// Acquire lends out a free worker. It never blocks and never grows the pool:
// when every worker is out it returns (nil, false). The worker handed back is
// the one released most recently — the pool is last-in, first-out.
//
// Examples:
//
//	p := NewWorkerPool(1)
//	w, ok := p.Acquire()   // w.ID == 1, ok == true
//	_, ok = p.Acquire()    // nil, false — the pool is empty
func (p *WorkerPool) Acquire() (*Worker, bool) {
	// TODO(candidate): take the most recently freed worker, if there is one.
	panic("not implemented")
}

// Release returns w to the pool. A nil worker is ignored, and so is a release
// that would push the free count past the pool's size — the pool never holds
// more workers than it owns.
//
// Examples:
//
//	p := NewWorkerPool(2)
//	w, _ := p.Acquire()
//	p.Release(w)      // Available() back to 2
//	p.Release(w)      // ignored, Available() stays 2
func (p *WorkerPool) Release(w *Worker) {
	// TODO(candidate): put w back unless it is nil or the pool is already full.
	panic("not implemented")
}
