# The Workers Never Notice The Queue Closed

## Intuition

A receive on a closed channel does not block and does not fail — it yields the zero value straight away. For a `chan func()` that zero value is `nil`, so the worker loops forever calling nothing, and `wg.Done` is never reached.

## Approach

1. Range over the channel so the loop ends when it closes.

## Solution

```go
for job := range p.jobs {
	job()
}
```

The surrounding `for { ... }` goes with it; ranging is the loop. Writing `job, ok := <-p.jobs; if !ok { return }` is equivalent and more verbose.

## Walkthrough

Before `Stop`, the buggy loop behaves perfectly: it blocks on the receive, runs each job, comes back. The moment the channel closes it becomes a spin loop over nil values — pinning a CPU per worker as well as hanging the shutdown. In practice this presents as two symptoms at once: `Stop` never returns, and the process's CPU use jumps at exactly the moment it was asked to wind down.

## Pitfalls

- Calling the received value without checking it; a nil `func()` panics if it is ever actually invoked, which some variants of this bug do instead of spinning.
- Closing the job channel from a sender other than the one owning it, or closing it twice.
- Relying on the garbage collector to clean up goroutines — it never collects a running goroutine, however unreachable its pool object is.
