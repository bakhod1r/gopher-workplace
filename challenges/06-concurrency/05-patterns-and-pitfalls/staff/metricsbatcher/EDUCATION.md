# The Batch That Shutdown Forgot

## Intuition

The handshake is right — `close(in)` ends the range, `close(done)` releases `Close` — and that is exactly why the bug survives review: the shutdown *sequence* is correct while the shutdown *work* is incomplete. Whatever sits in the accumulator when the intake closes has been accepted from the caller and never sent, and at a fixed batch size that is `n % size` samples on every single shutdown.

## Approach

1. After the `range` over the intake ends, look at the accumulator.
2. If it holds anything, flush it as a final short batch.
3. Keep `defer close(done)` so `Close` still waits for that final flush.
4. Full batches are unaffected: the remainder is by definition smaller than `size`.

## Solution

```go
// Package metricsbatcher — Gopher Workplace challenge.
package metricsbatcher

// Flush writes one batch of samples to the metrics backend. The backend is
// charged per request, which is why samples are batched at all.
type Flush func(batch []int)

// Batcher groups samples into fixed-size batches on a background goroutine.
// Close is the shutdown drain: it stops the intake and must not return until
// everything accepted by Add has reached the backend — including the partial
// batch that is almost always in hand when shutdown arrives.
type Batcher struct {
	size  int
	in    chan int
	done  chan struct{}
	flush Flush
}

// NewBatcher starts a batcher that flushes every size samples.
//
// Examples:
//
//	Add 9 samples, size 4, Close => batches of 4, 4 and 1
//	Add 8 samples, size 4, Close => batches of 4 and 4
//	Add 0 samples, Close         => no batch at all
func NewBatcher(size int, flush Flush) *Batcher {
	if size < 1 {
		size = 1
	}
	b := &Batcher{
		size:  size,
		in:    make(chan int, size),
		done:  make(chan struct{}),
		flush: flush,
	}
	go b.run()
	return b
}

func (b *Batcher) run() {
	defer close(b.done)

	batch := make([]int, 0, b.size)
	for sample := range b.in {
		batch = append(batch, sample)
		if len(batch) == b.size {
			b.flush(batch)
			batch = make([]int, 0, b.size)
		}
	}
	if len(batch) > 0 {
		b.flush(batch)
	}
}

// Add hands one sample to the batcher.
func (b *Batcher) Add(sample int) { b.in <- sample }

// Close stops the intake and waits for the drain to finish.
func (b *Batcher) Close() {
	close(b.in)
	<-b.done
}
```

## Walkthrough

- `partial_tail` adds nine samples with a batch size of four: two full batches go out, and one sample is left in the accumulator.
- `Close` closes the intake, the range ends, and the defect returns — dropping that sample while reporting a clean shutdown.
- The test compares the backend's ledger with what was accepted and reports the loss precisely.
- At scale, 100,000 samples in batches of seven leave a remainder of five, which the fixed drain sends as one short final batch.

## Pitfalls

- The defect: the run loop returns without flushing the accumulator, so `n % size` samples are lost on every shutdown. Fix: flush the remainder after the range.
- Flushing an empty remainder, which bills the backend for a request carrying nothing.
- Reusing the accumulator slice across flushes — the backend then sees its batch mutate underneath it.
- Making `Close` not wait for `done`, which turns a small deterministic loss into a racy one.
