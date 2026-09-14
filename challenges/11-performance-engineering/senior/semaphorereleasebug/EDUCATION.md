# The Permit That Never Comes Back

## Intuition

A semaphore is a fixed pile of permits. If one exit path takes a permit without putting it back, every trip down that path shrinks the pile by one — permanently. After `n` errors the pile is empty and the next `Acquire` blocks forever.

## Approach

1. Release the permit before returning the error.

## Solution

```go
s.Release()
return err
```

Better still, pair the release with the acquire so no future exit path can miss
it:

```go
s.Acquire()
defer s.Release()
```

## Walkthrough

`NewSemaphore(1)` plus one failing task leaves `Available()` at 0. The second call blocks on `<-s.tokens` with nothing to receive, and no goroutine will ever send — the deadlock is silent because the runtime only reports one when *every* goroutine is stuck. Releasing on the error path keeps the count at 1 no matter how many tasks fail.

## Pitfalls

- Releasing twice on some path, which pushes an extra token in and quietly raises the concurrency limit above `Cap`.
- Recovering from a panic in `fn` without releasing; `defer s.Release()` handles both cases at once.
- Testing only the happy path, where the accounting is trivially correct.
