# Compliance Audit Shipper

## Intuition

A batching stage is a loop with one line of code after it. The loop emits full batches; the line after the loop flushes the partial one. Forgetting that line is the single most common batching bug in production, and it only shows up for inputs that are not an exact multiple of the batch size — which is most of them.

## Approach

1. Return an empty slice for no events; floor `size` and `workers` at 1.
2. Compute `nBatches = (len(events)+size-1)/size` and allocate `out` with that length.
3. Batcher goroutine: accumulate events into `buf`; when `len(buf) == size`, send `AuditBatch{Seq: seq, Events: buf}` and start a fresh `buf`. After the loop, send the remainder if it is non-empty. `defer close(batches)`. Every send `select`s on `done`.
4. Pool: `workers` goroutines ranging `batches`, each writing `out[b.Seq] = ship(b)`.
5. Wait for the batcher and the pool; if `done` fired, return the empty slice, otherwise `out`.

## Solution

```go
func ShipAuditLog(done <-chan struct{}, events []string, size, workers int, ship func(AuditBatch) string) []string {
	if len(events) == 0 {
		return []string{}
	}
	if size < 1 {
		size = 1
	}
	if workers < 1 {
		workers = 1
	}

	nBatches := (len(events) + size - 1) / size
	out := make([]string, nBatches)

	batches := make(chan AuditBatch)
	var stopped bool
	var batcher sync.WaitGroup
	batcher.Add(1)
	go func() {
		defer batcher.Done()
		defer close(batches)

		seq := 0
		buf := make([]string, 0, size)
		flush := func() bool {
			if len(buf) == 0 {
				return true
			}
			b := AuditBatch{Seq: seq, Events: buf}
			seq++
			buf = make([]string, 0, size)

			// Non-blocking pre-check: with a ready worker *and* a closed
			// done, a plain select would pick an arm at random.
			select {
			case <-done:
				stopped = true
				return false
			default:
			}

			select {
			case <-done:
				stopped = true
				return false
			case batches <- b:
				return true
			}
		}

		for _, e := range events {
			buf = append(buf, e)
			if len(buf) < size {
				continue
			}
			if !flush() {
				return
			}
		}
		flush()
	}()

	var pool sync.WaitGroup
	for w := 0; w < workers; w++ {
		pool.Add(1)
		go func() {
			defer pool.Done()
			for b := range batches {
				out[b.Seq] = ship(b)
			}
		}()
	}

	batcher.Wait()
	pool.Wait()

	if stopped {
		return []string{}
	}
	return out
}
```

## Walkthrough

With 1001 events and a size of 8, the loop emits 125 full batches and the trailing `flush()` emits batch 125 holding the single event `e1000`. The receipt slice is indexed by `Seq`, so five shippers running out of order still produce a report in stream order, and the test can assert that the last receipt is the one-event tail.

`buf = make([]string, 0, size)` after each flush is not a formality: `append` reuses the backing array, so keeping the same slice would let the batcher overwrite events a shipper is still reading — a data race with silently corrupted audit records.

## Pitfalls

- No flush after the loop: the last partial batch — up to `size-1` audit events — is lost.
- Reslicing with `buf = buf[:0]` instead of allocating: every batch aliases the same memory.
- Sending `AuditBatch` without a sequence number and then sorting receipts as strings: `"10:"` sorts before `"2:"`.
- Reading `stopped` before `batcher.Wait()`: a race on a plain `bool`; the wait is what makes it safe.
- Offering the batch with a two-arm `select` and no `default` pre-check: when `done` is already closed and a shipper is ready, Go picks an arm at random and a shut-down sink still receives a batch.
