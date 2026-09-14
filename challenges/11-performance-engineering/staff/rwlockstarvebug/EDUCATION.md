# A Read-mostly Table That Lets One Reader In At A Time

## Intuition

`sync.RWMutex` has two locks in one: `Lock`/`Unlock` for exclusive access, `RLock`/`RUnlock` for shared. Calling `Lock` on the read path takes the exclusive one, so readers serialise against each other exactly as they would with a plain `Mutex` — plus the extra bookkeeping an `RWMutex` carries.

## Approach

1. Take the read lock on the read path.

## Solution

```go
t.mu.RLock()
defer t.mu.RUnlock()
```

## Walkthrough

The concurrency test holds the read lock in four goroutines at once and waits for all four to report; under the bug the fourth never arrives, because `Get`'s exclusive lock is not what those readers contend with — the test instead demonstrates the property directly on the mutex, and the second test shows `Get` itself blocking behind a reader that a correct `Get` would happily share with.

Worth knowing about Go's `RWMutex`: a blocked writer stops *new* readers from acquiring, which prevents writer starvation but means a long-running reader plus a waiting writer stalls the read path. That is a reason to keep read sections short, not a reason to use `Lock` for reads.

## Pitfalls

- `RLock` on a path that mutates — including one that lazily fills a cache; shared does not mean safe to write.
- Upgrading by calling `Lock` while holding `RLock`; Go's `RWMutex` deadlocks on that.
- Reaching for `RWMutex` on a write-heavy or very short critical section, where a plain `Mutex` is faster.
