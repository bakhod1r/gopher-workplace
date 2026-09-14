# The Concurrency Limiter Runs Dry After A Few Failures

## Intuition

The release is written on the success path only. Every error return leaves a token in the channel forever, and a panic does the same. Resource release must be attached to the acquisition, not to one of the ways the function can end.

## Approach

1. Release with `defer`, immediately after acquiring.

## Solution

```go
defer func() { <-s.slots }()
return fn()
```

## Walkthrough

With one slot and three failing calls, the buggy version returns `errBoom` once and `ErrRejected` twice: the first failure kept the slot. The panic test is the reason `defer` is the right tool rather than adding a second `<-s.slots` before the error return — an explicit release cannot run during a panic, and `recover` in the caller then finds a limiter permanently one slot smaller.

Note the release must sit *after* the acquire in the code, not before the `select`: deferring a release you may never have acquired would drain a token that belongs to someone else.

## Pitfalls

- `defer` placed before the acquisition, releasing a slot on the rejection path.
- Releasing in the caller instead of the holder, so any caller that forgets leaks.
- Using a `sync.WaitGroup` as though it were a semaphore; it counts, but it does not bound.
