# Write-Ahead Flush Tail

## Intuition

`len(ch)` answers a question nobody should be asking: *how many values happen to be sitting in this channel's buffer at this exact instant?* It is a debugging aid. As a control-flow input it is wrong in two independent ways.

First, it is **stale immediately**. By the time the comparison finishes, a producer may have added ten more values or none; there is no lock held across the check and the act.

Second, and fatally here, it says nothing about whether the stream is *finished*. An empty channel and a closed channel are entirely different states. `len(spool) == 0` is the normal condition of a healthy stream whose producer is between sends — and for an unbuffered channel it is the *only* value `len` ever returns, so the loop body never executes even once.

End-of-stream is a protocol, and the protocol is `close`. The receiver's side of that protocol is `for range` (or the two-value receive), which blocks while the producer is working and stops exactly when it says it is done.

## Approach

1. Replace the `len`-driven loop with `for r := range spool`, which receives until the channel is closed.
2. Append each record; the pre-allocated capacity of 64 keeps the early growth cheap and the result stays in arrival order.
3. Blocking inside the range is the correct behaviour — the flusher is waiting for the producer, which is exactly what a flush should do.

## Solution

```go
// Package flushtail — Gopher Workplace challenge.
package flushtail

// Record is one buffered write-ahead record waiting to be flushed to disk.
type Record struct {
	Seq  int64
	Body string
}

// FlushAll drains every record the spooler will ever produce and returns them
// in arrival order. The producer closes spool when it has written its last
// record, so the close — not the momentary emptiness of the channel — is what
// says the stream is finished.
//
// Examples:
//
//	producer sends 3 records then closes => FlushAll returns all 3
//	producer closes immediately          => FlushAll returns an empty slice
func FlushAll(spool <-chan Record) []Record {
	out := make([]Record, 0, 64)
	for r := range spool {
		out = append(out, r)
	}
	return out
}
```

## Walkthrough

- The `single_record_unbuffered` row is the smallest possible demonstration: the channel is unbuffered, so `len(spool)` is 0 the moment `FlushAll` is entered, the loop is skipped entirely, and the flush returns zero records while the producer sits blocked on its send. Deterministic, with no race required.
- `TestNoRecordIsLost` repeats the flush across buffer sizes 0, 1, 16 and 256 with 10,000 records, and checks the *sum* of the sequence numbers as well as the count — so a partial drain cannot pass by returning a plausible-looking prefix.
- `TestFlushWaitsForTheProducer` isolates the timing question. The producer is held on a `release` channel and does not send anything until `FlushAll` is already running, so the buffer is provably empty at the moment the flush starts. Correct code blocks and collects all 1,000; the planted code returns an empty slice instantly.
- `TestScaleAndGoroutineCeiling` moves 100,000 records and checks `runtime.NumGoroutine()`, ruling out "fix" attempts that spawn a receiver per record or a polling goroutine.
- `TestAllocationBudget` allows only the slice's doubling growth, so the fix cannot buffer through an intermediate structure per record.

## Pitfalls

- **`for len(ch) > 0`.** The planted defect. Correct only in the accident where the producer has already finished *and* the channel is buffered — which is precisely the shape of a passing unit test and not of production.
- **Polling: `for { if len(ch) > 0 { … } else if done { break } }`.** Burns CPU, still races, and needs a second signal to be correct — at which point the close was already that signal.
- **`for i := 0; i < cap(spool); i++`.** Capacity has nothing to do with how many records were sent.
- **Requiring the count up front.** The flusher does not know it; making it a parameter pushes the same bug onto every caller.
- **Two-value receive without a loop guard:** `r, ok := <-spool` used once, or a loop that forgets `if !ok { break }`, appends an endless stream of zero-valued records after the close.
- **Adding a timeout "so the flush cannot hang".** A flush that gives up mid-stream loses acknowledged writes; if the producer can hang, the fix belongs in the producer or in an explicit cancellation channel.
- **Assuming a buffer big enough to hold everything makes `len` safe.** It removes the unbuffered case but not the race: the producer can still be between sends when the flusher looks.
