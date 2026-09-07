# Queue Drainer

**Level:** senior
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The queue drainer empties every partition of the work queue at shutdown and reports how many messages were drained in total. The number goes into the shutdown log.

The code in [queuedrainer.go](queuedrainer.go) compiles, reads plausibly, and is wrong: the collector blocks forever after the last queue has reported. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DrainQueues` so that:

1. Start one goroutine per queue; each sends exactly one value.
2. The collector takes exactly as many values as were sent, then returns the sum.
3. The function must return for every input, including a single queue.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
DrainQueues([]string{"aa", "b"}, length) => 3
```

**Example 2:**

```
DrainQueues([]string{"x"}, length)       => 1
```

**Example 3:**

```
DrainQueues(nil, length)                 => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Counted receive** | When the producers are counted, the collector's loop bound must be that same count — no more. |
| 2 | **Off-by-one on a channel** | One extra receive from a channel with no remaining sender blocks forever. |
| 3 | **Deadlock vs slowness** | A receive with no possible sender never becomes ready; waiting longer does not help. |
| 4 | **`close` as an alternative** | Ranging over a closed channel ends on its own, which removes the counting problem entirely. |

## Hint

Count the sends and the receives for an input of one queue.

## Validate

```bash
make verify
go test -race ./...
```
