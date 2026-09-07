# Correct Per Window, Twice the Rate at the Edge

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The public API admits a fixed number of requests per second per client. The counter is checked against the aligned second and the dashboards agree it is never exceeded. Upstream still falls over roughly once a second: a client that saves its requests for the boundary lands two seconds' worth of traffic in a few milliseconds.

The code in [apiratelimiter.go](apiratelimiter.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*Limiter).Allow` so that:

1. Allowance is never restored in one jump: no short span may receive a whole window's worth.
2. Allowance is restored continuously as time passes, not in one jump.
3. A full window of idling restores the full allowance, and no more.
4. Half a window restores half the allowance.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  rate 5/s, 8 immediate calls
Output: 5 allowed
```

**Example 2:**

```
Input:  drain, then advance half a window, 5 calls
Output: 2 allowed
```

_Explanation:_ allowance accrues with time.

**Example 3:**

```
Input:  a client always ready to send, over ten windows
Output: no short span gets more than its fair share
```

_Explanation:_ the allowance arrives continuously, not in a jump.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fixed vs sliding window** | A counter that resets on a boundary permits `2*rate` in a span straddling it. |
| 2 | **Token bucket refill** | Adding `elapsed/window * rate` tokens, capped at `rate`, makes the guarantee hold for every span. |
| 3 | **Choosing the measurement** | The aligned-window metric is exactly the one the defect satisfies; short spans expose it. |

## Hint

Draw the timeline: spend the allowance just before the reset and again just after. Which spans does the aligned counter never look at?

## Validate

```bash
make verify
go test -race ./...
```
