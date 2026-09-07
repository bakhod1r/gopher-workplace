# Lease Once

## Intuition

`sync.OnceFunc(f)` returns a function that runs `f` at most once, no matter how many goroutines call it. The guarantee is about *how often*, never about *what*. Both candidate methods here have type `func()`, so handing over the disaster-recovery path instead of the primary one type-checks perfectly and passes every concurrency test you could write.

This is the failure mode that survives review longest: there is no race, no deadlock, no double initialisation — just an entire fleet pinned to the standby region, discovered when someone notices the cross-region egress bill.

## Approach

1. Read what the constructor's documentation promises: resolve to the primary endpoint on first use.
2. Compare that against the method handed to `sync.OnceFunc`.
3. Pass `l.usePrimary`; `Failover` remains the only path to the standby endpoint.

## Solution

```go
func NewLease(primary, fallback string) *Lease {
	l := &Lease{primary: primary, fallback: fallback}
	l.resolve = sync.OnceFunc(l.usePrimary)
	return l
}
```

## Walkthrough

- `same_endpoints` passes either way — primary and fallback are the same string, so the wrong method is indistinguishable. A suite built only from cases like that ships the bug.
- The other table cases fail immediately: `Endpoint()` returns `eu-2` where `eu-1` was promised.
- `TestConcurrentResolution` pins the other half of the contract: 32 goroutines, exactly one resolution, and it keeps a "fix" that resolves per call from passing.
- `TestFailover` proves the standby path still works after the fix, so the correction is not just "swap the two names back".

## Pitfalls

- Handing `Once` a closure that captures the wrong variable — the same defect wearing a different hat.
- Replacing `OnceFunc` with a `resolved bool` flag and a check-then-act: two goroutines then both resolve.
- Calling `sync.OnceFunc` inside `Endpoint`, which builds a *new* once-wrapper per call and resolves every time.
- Assuming a passing race detector run means the initialisation is correct; `-race` has no opinion about which function you meant to call.
