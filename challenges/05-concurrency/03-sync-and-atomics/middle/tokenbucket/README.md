# Tenant Token-Bucket Limiter

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

An API gateway limits each tenant with a token bucket: requests spend tokens, and tokens trickle back at a fixed rate. Under a burst, dozens of gateway goroutines hit the same tenant's bucket in the same instant, and every one of them wants to do the same three things — refill for elapsed time, check the balance, spend.

Those three steps are one *decision*. Split them across separate lock scopes and two goroutines both pass the check before either spends, which is exactly how a "hard" limit turns into a soft suggestion. Time arrives as a logical tick from the gateway's scheduler, so the limiter never reads a clock and stays fully deterministic.

## Task

Implement the exported function(s) in [tokenbucket.go](tokenbucket.go) so that `Allow`:

1. Takes the mutex for the whole decision — refill, check, and spend in one critical section.
2. Refills only when `nowTick` is strictly greater than `lastTick`: add `(nowTick - lastTick) * perTick`, clamp to `capacity`, and set `lastTick = nowTick`.
3. Rejects a `cost` that is not positive, and rejects any request the remaining tokens cannot cover — without changing the balance.
4. Otherwise subtracts `cost` and reports `true`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  b := NewBucket(10, 2); b.Allow(3, 0); b.Tokens()
Output: true, 7
```

**Example 2:**

```
Input:  b := NewBucket(10, 2); b.Allow(11, 0)
Output: false   // one request cannot exceed the capacity
```

**Example 3:**

```
Input:  b := NewBucket(10, 2); b.Allow(10, 0); b.Allow(1, 1); b.Tokens()
Output: true, 1   // one tick refilled 2, then 1 was spent
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-and-act atomicity** | Refill, test, and spend belong in the *same* `Lock`/`Unlock` — a limiter is a decision, not three reads. |
| 2 | **`defer mu.Unlock()`** | One unlock covering every return path, including the rejection branches. |
| 3 | **Lazy refill** | No background goroutine and no timer: the next caller credits the elapsed ticks. |
| 4 | **Monotonic guard** | `nowTick > lastTick` keeps a rewound clock from ever draining or double-crediting. |
| 5 | **Clamping** | Tokens never exceed `capacity`, so an idle tenant cannot bank an unlimited burst. |

## Hint

Refilling *before* the check is what makes the limiter work with no background goroutine. Advance `lastTick` inside the same `if` that adds the tokens — otherwise the next caller credits the same elapsed ticks all over again.

## Validate

```bash
make verify
go test -race ./...
```
