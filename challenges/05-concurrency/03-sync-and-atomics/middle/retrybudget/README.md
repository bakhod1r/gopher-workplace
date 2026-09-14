# Client-Side Retry Budget

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Retrying every failed call is how a struggling dependency gets finished off. The moment it starts failing, every client doubles its load — precisely when the callee has the least capacity to absorb it. That feedback loop is the mechanism behind a large share of real outages.

A retry budget breaks the loop. Retries are permitted only as a *proportion* of the real traffic that earned them — say 10% — plus a small floor so a low-traffic client can still retry once or twice. When the dependency is healthy the budget is never the constraint; when everything is failing, retries are capped at a fraction of normal load instead of doubling it.

The decision reads the request count, the retry count and the configured ratio, and then writes the retry count. Four fields, one decision, one critical section.

## Task

Implement the exported function(s) in [retrybudget.go](retrybudget.go) so that:

1. `NewBudget` clamps a negative ratio or floor to zero.
2. `Request` increments the request count under the mutex.
3. `AllowRetry` computes `permitted := minRetries + (requests*ratio)/100` under the mutex; if `retries >= permitted` it counts a denial and returns `false`, otherwise it increments `retries`, counts the grant, and returns `true`.
4. `Roll` resets both counters, advances the epoch, and returns the new epoch. Cumulative `Allowed`/`Denied` totals survive a roll.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  b := NewBudget(10, 0); 100 × b.Request(); then 11 × b.AllowRetry()
Output: the first 10 return true, the 11th returns false
```

**Example 2:**

```
Input:  b := NewBudget(10, 1); b.AllowRetry()
Output: true   // the floor applies even with no traffic
```

**Example 3:**

```
Input:  b := NewBudget(10, 0); 9 × b.Request(); b.AllowRetry()
Output: false   // 9 × 10% rounds down to 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Read-decide-write atomicity** | The permitted figure and the consumption must not be separated, or the cap leaks. |
| 2 | **Derived limits** | The bound is computed from live state each time, not stored — so it tracks traffic automatically. |
| 3 | **Integer division** | `requests*ratio/100` truncates; multiply before dividing or small budgets vanish entirely. |
| 4 | **Windowed counters** | `Roll` resets the window while cumulative totals keep counting. |
| 5 | **Atomics for observability** | `Allowed`/`Denied` are read without the lock, so they are atomics updated inside it. |

## Hint

Recompute `permitted` on every call rather than caching it — that is what makes the budget grow with traffic. And keep the multiplication first: `(requests * ratio) / 100`, never `requests * (ratio / 100)`, which is integer-zero for every ratio below 100.

## Validate

```bash
make verify
go test -race ./...
```
