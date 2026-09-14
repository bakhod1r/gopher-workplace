# Snapshot Pair

## Intuition

Locking is not about protecting individual fields; it is about defining the moments at which shared state may be observed. Two short critical sections observe *two different moments*, and the gap between them belongs to the writers.

Here `served` is read first, the lock is released, several thousand failing requests are recorded, and then `failed` is read. Both numbers are individually accurate for the instant they were taken — and together they describe a service that failed more requests than it received. The status page renders an error rate over 100%, and the alert fires for a state that never existed.

"Hold the lock as briefly as possible" is good advice about *work*, not about consistency. The correct rule is to hold it across everything that must be true together.

## Approach

1. Take the lock once.
2. Read both counters inside that one critical section.
3. Release with `defer` and return the pair.

## Solution

```go
s.mu.Lock()
defer s.mu.Unlock()

return s.served, s.failed
```

## Walkthrough

- `TestSnapshotCountsSequentially` passes with the bug — with no concurrent writers the gap is empty.
- `TestSnapshotIsInternallyConsistent` runs a reader in a tight loop against 400_000 failing records; the buggy version violates `failed <= served` within milliseconds and the message shows the impossible pair.
- The reader uses `t.Errorf` and returns rather than `Fatalf`, because it runs on a non-test goroutine.
- `TestSuccessesAndFailuresMix` re-checks the invariant with a realistic mix and pins both final totals, so a fix that keeps the counters consistent but miscounts is still caught.
- Under `-race` the buggy version is clean: every access is under the mutex. The defect is the *scope* of the critical section, not its presence.

## Pitfalls

- Splitting one logical read into several critical sections — the defect here.
- Replacing the counters with two `atomic.Int64` and reading them separately: exactly the same inconsistency, now without a lock to fix it.
- Publishing the pair as a single immutable struct through `atomic.Value` (or `atomic.Pointer`): that works, and it is the lock-free version of the same idea — one publication per consistent state.
- Copying `Stats` by value to "take a snapshot": copying a `sync.Mutex` is a bug in itself, and `go vet` reports it.
