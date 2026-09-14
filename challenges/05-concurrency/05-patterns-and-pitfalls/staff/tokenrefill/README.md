# Token Refill

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Each tenant gets a token bucket: `capacity` tokens of burst, refilled at `rate` tokens per second. Those numbers are contractual — they are what the tenant bought — and a bucket that hands out more than it should is platform capacity given away to whoever hammers it hardest.

The clock is injected so the behaviour can be driven exactly.

The code in [tokenrefill.go](tokenrefill.go) compiles, is race-free, and enforces the burst correctly when no time passes. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Allow` so that:

1. A full bucket allows exactly `capacity` requests before refusing.
2. Tokens accrue in proportion to elapsed time: 50ms at 100/s is 5 tokens.
3. Refill never exceeds `capacity`, however long the bucket has been idle.
4. Over a 500ms window at 100/s with a burst of 10, about 60 requests pass.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
capacity 10, no time passes  => 10 allowed, 11th refused
```

**Example 2:**

```
empty bucket, +50ms at 100/s  => 5 allowed
```

**Example 3:**

```
empty bucket, +1 hour         => 10 allowed (the burst)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lazy refill** | Tokens are computed from elapsed time when asked for, not by a background ticker. |
| 2 | **Rate × elapsed** | The refill is a product; anything else is a different rate limiter. |
| 3 | **Clamp at capacity** | Idle time must not accumulate into an unbounded burst. |
| 4 | **Fractional tokens** | Keeping tokens as a float is what makes sub-token intervals add up correctly. |

## Hint

A request arrives one microsecond after the last one. How many tokens does this code decide have accrued?

## Validate

```bash
make verify
go test -race ./...
```
