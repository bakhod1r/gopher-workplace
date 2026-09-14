# The Spin Loop Has No Way Out

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A readiness flag is waited on with a spin loop. When the event it waits for never arrives — the producer failed, the connection dropped — the waiter burns a whole core forever, and the caller that was promised a `false` never gets an answer. There is no budget and no yield: the loop's only exit is success.

## Task

Fix the single planted bug in [spinbackoffbug.go](spinbackoffbug.go):

1. Find and fix the one bug so `Wait` gives up after `budget` checks and returns `false`.
2. The loop must yield the processor between checks, so a setter sharing the core can run.
3. A flag that is already set, or that is set concurrently, must still report `true`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Set(); Wait(10)
Output: true
```

**Example 2:**

```
Input:  Wait(100) with nobody setting
Output: false, at most 100 checks
```

**Example 3:**

```
Input:  Wait(0)
Output: false, exactly 1 check
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every wait needs a bound** | A spin, a retry, a poll — all of them need a budget or a deadline, or a failure upstream becomes a hang here. |
| 2 | **`runtime.Gosched`** | Hands the processor to another goroutine; without it a spinner can monopolise its core. |
| 3 | **Spin then block** | Spinning pays off only for very short waits; past that, a channel or a condition variable costs less than the core. |

## Hint

Count the loop's exits. There is one, and it is the happy path.

## Validate

```bash
make verify
```
