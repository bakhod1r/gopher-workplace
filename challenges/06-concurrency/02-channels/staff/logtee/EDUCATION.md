# Log Tee

## Intuition

A producer owns every channel it sends on, and owning a channel means closing it. This tee owns two and closes one — so the remote shipper's `for range` never ends, its flush never runs, and its file is left open with the last buffer unwritten. Nothing errors; the consumer is simply waiting, and the gap is discovered when someone goes looking for logs after an incident.

The fix is a second `defer close(remote)`. Deferred calls stack, so both run on every exit path from the goroutine, including a panic.

Worth noticing what is *not* the defect: the inner `select` loop that offers the line to whichever side is ready and nils out the arm that took it. That is the correct shape for a tee — sending sequentially would make each line wait for the slower consumer twice over.

## Approach

1. Defer closing both output channels.
2. Leave the send loop alone; it already handles the uneven speeds.

## Solution

```go
defer close(local)
defer close(remote)
```

## Walkthrough

- Every drain in the tests is bounded, because the failure mode is a consumer that waits forever rather than an error.
- `TestBothConsumersSeeEveryLine` already fails on the bug — delivery is fine, the close is not.
- `TestEmptySourceClosesBoth` is the sharpest form: nothing is ever sent, so the close is the only observable behaviour.
- `TestSlowConsumerStillGetsEveryLine` keeps the `select`-based send honest with a 100µs-per-line consumer, and settles the goroutine count.
- Two `defer`s rather than one combined function is deliberate: each channel's close is independent, and the stack ordering does not matter here.

## Pitfalls

- Closing only one of several outputs — the defect here.
- Closing from the consumer side: the producer would then panic on its next send.
- Sending to both outputs sequentially instead of with a `select`: correct, and every line waits for the slower consumer before the faster one can have the next.
- Closing before the range loop ends: the next send panics with `send on closed channel`.
