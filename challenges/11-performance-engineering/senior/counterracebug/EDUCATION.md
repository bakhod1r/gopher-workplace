# The Counter Locks Correctly And Still Counts Nothing

## Intuition

A value receiver gives the method its own copy of the struct. Every `Inc` locks a fresh copy of the mutex, increments a fresh copy of `n`, and discards both when it returns. `Value`, which takes a pointer, reads the original — still zero.

## Approach

1. Take the receiver by pointer.

## Solution

```go
func (c *Counter) Inc() {
```

## Walkthrough

Even the single-threaded test fails: one `Inc` leaves `Value` at 0. The concurrency in `CountAll` is a red herring — and a dangerous one, because the copied mutex means `-race` sees no shared write at all and reports nothing. The two symptoms together (clean under `-race`, value never changes) point at copying rather than at synchronisation.

Note that copying a `sync.Mutex` is itself a bug independent of the counter: `go vet`'s copylocks check flags the pattern wherever it appears.

## Pitfalls

- Mixing receiver kinds on one type; keep them consistent so a method set is not accidentally split.
- Storing `Counter` values in a map or slice and calling mutating methods on the elements — the same copy problem, with no vet warning at the call site.
- Reaching for `sync/atomic` because "the mutex is not working"; the mutex is fine, the receiver is not.
