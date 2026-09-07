# Queue Close

## Intuition

Closing a channel means "no more values will be sent". It is a statement about the *sending* side, so only the sending side is in a position to make it. When a receiver closes its input channel to stop the senders, every producer that is mid-`select` on that channel panics with `send on closed channel` — in its own goroutine, where the consumer's `recover` cannot reach, and the process dies.

The idiom that actually expresses "stop sending" is a second channel that the receiver owns. Closing it wakes every sender at once — a closed channel is permanently ready, so it works as a broadcast to any number of them — and each sender leaves its loop of its own accord. The queue is then closed, as always, by the party that knows the senders are done: the `wg.Wait()` goroutine that is already there.

## Approach

1. The `done` channel already exists and the producers already `select` on it.
2. Close `done` instead of `queue`.
3. Producers take the `<-done` branch and return; `wg.Wait()` unblocks; the closer goroutine closes `queue`; nothing panics and nothing leaks.

## Solution

```go
// Package queueclose — Gopher Workplace challenge.
package queueclose

import "sync"

// IngestBatch feeds records from workers producer goroutines into one consumer
// that offers each record to the sink. When the sink refuses a record the whole
// ingest winds down: the producers stop sending and the consumer returns what
// it managed to accept.
//
// It returns the number of records accepted and whether the sink refused one.
//
// Examples:
//
//	IngestBatch(records, 4, alwaysAccepts) => len(records), false
//	IngestBatch(records, 4, refusesAt10)   => 9, true
//	IngestBatch(nil, 4, alwaysAccepts)     => 0, false
func IngestBatch(records []string, workers int, accept func(string) bool) (int, bool) {
	if len(records) == 0 || workers <= 0 {
		return 0, false
	}

	queue := make(chan string)
	done := make(chan struct{})
	var wg sync.WaitGroup

	chunk := (len(records) + workers - 1) / workers
	for start := 0; start < len(records); start += chunk {
		end := start + chunk
		if end > len(records) {
			end = len(records)
		}

		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			for _, record := range part {
				select {
				case queue <- record:
				case <-done:
					return
				}
			}
		}(records[start:end])
	}
	go func() {
		wg.Wait()
		close(queue)
	}()

	accepted := 0
	refused := false
	for record := range queue {
		if !accept(record) {
			refused = true
			close(done)
			break
		}
		accepted++
	}

	return accepted, refused
}
```

## Walkthrough

- `accepts_everything` passes with the bug in place: nothing is ever refused, so the bad `close` never executes and the ordinary `wg.Wait()` shutdown runs.
- The moment a record is refused with producers still sending, the process panics. Even the single-producer cases fail, because the producer is blocked on a send into the channel the consumer just closed.
- `TestIngestBatchStopsProducers` is the production shape: 50,000 records, 32 producers, a refusal a thousand records in. It also polls `runtime.NumGoroutine()` with a bounded wait afterwards, so a fix that stops the panic but strands the producers still fails.
- After the fix the accepted count is exact — the consumer is a single goroutine, so it counts exactly the records the sink took before the refusal — and every producer exits through the `<-done` branch.

## Pitfalls

- Signalling with `done <- struct{}{}` instead of `close(done)`: that wakes exactly one producer, and the other 31 stay blocked forever.
- Closing `done` twice, if a second refusal can happen. Here the loop breaks immediately; if it did not, `sync.Once` around the close is the standard guard.
- Draining the queue after the break "to let the producers finish". It works, and it means reading 49,000 records you have already decided to throw away.
- Removing the `select` and having producers check a flag between sends. A producer blocked *in* a send never reaches the check.
- Assuming the consumer can recover a producer's panic. Every goroutine needs its own `recover`, and none is warranted here — the fix is not to panic.
