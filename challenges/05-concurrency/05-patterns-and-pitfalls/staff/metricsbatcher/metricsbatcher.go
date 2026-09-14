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
	// CHANGE CODE BELOW THIS LINE
	// the intake is closed, so every full batch has been flushed.
	// CHANGE CODE ABOVE THIS LINE
}

// Add hands one sample to the batcher.
func (b *Batcher) Add(sample int) { b.in <- sample }

// Close stops the intake and waits for the drain to finish.
func (b *Batcher) Close() {
	close(b.in)
	<-b.done
}
