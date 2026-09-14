# Refill By Elapsed Time

**Level:** staff
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

An API gateway limits each client to a steady rate with a short burst. The limiter is on the hot path for every request and is hit from every worker goroutine at once, so both its arithmetic and its locking have to be right.

## Task

Implement [tokenbucket.go](tokenbucket.go):

1. Accrue `rate` tokens per second of elapsed time since the last call, capped at `burst`.
2. Consume one token and report true when at least one is available, otherwise report false.
3. Ignore a `now` that is not after the previous one, and stay correct under `-race`.

Replace the stub body in [tokenbucket.go](tokenbucket.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  New(1,3): Allow(0) four times
Output: true, true, true, false
```

_Explanation:_ The burst is spent, then refused.

**Example 2:**

```
Input:  New(1,1): Allow(t), Allow(t+0.5s)
Output: true, false
```

_Explanation:_ Half a token is not a token.

**Example 3:**

```
Input:  New(1000,2) after 10s idle
Output: only 2 more allowed
```

_Explanation:_ Refill caps at burst.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Token bucket arithmetic** | Tokens are continuous; elapsed nanoseconds times rate divided by 1e9. |
| 2 | **Saturating accumulation** | The cap is what makes an idle period not turn into an unbounded burst. |
| 3 | **Monotonic assumptions** | A caller-supplied clock can go backwards; a negative delta must add nothing. |

## Hint

Compute the delta first, add and clamp, then decide — and only advance `last` when time moved.

## Validate

```bash
make verify
```
