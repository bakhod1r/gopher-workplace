# Acknowledged, and Still in Memory

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The publisher delivers at least once: every payload is held until the broker acknowledges it so it can be resent. Acks arrive promptly and the retry logic is correct. The publisher's resident memory nonetheless tracks the total volume it has ever sent, and a long-lived instance is eventually killed by the OOM reaper.

The code in [pendingacks.go](pendingacks.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*Publisher).Ack` so that:

1. An acknowledged message's payload is released.
2. `Pending()` returns to zero once everything is acknowledged.
3. A `Nack` resends the held payload and counts the retry.
4. Acknowledging an unknown or already-acknowledged id is harmless.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Publish 4, Ack 4
Output: Pending() == 0
```

**Example 2:**

```
Input:  Publish 4, Ack 3
Output: Pending() == 1
```

_Explanation:_ the un-acked payload is still retained on purpose.

**Example 3:**

```
Input:  Publish 100_000, acking in batches of 64
Output: peak pending set of 64
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Retention is a lifecycle** | Something must delete; a map only shrinks when told to. |
| 2 | **Steady state vs total** | The bound is what is in flight, not what has been processed. |
| 3 | **Observable invariants** | Exposing `Pending()` turns an invisible leak into an assertable bound. |

## Hint

`Ack` looks the message up and then does what with it?

## Validate

```bash
make verify
go test -race ./...
```
