# Tenant Usage Meter

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Each tenant has a metering goroutine that adds up usage units for the billing period. Usage arrives in bursts — a batch of API calls, then nothing for a while — and the period ends either when the stream closes or when the biller closes `done`.

Invoices come out at a fraction of the real usage: the meter stops counting almost immediately.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [quotameter.go](quotameter.go) so that:

1. Every unit sent before the end of the period is counted.
2. A quiet gap in the stream does not end the period.
3. Closing `usage` or closing `done` both end the meter and return the total.
4. An empty stream totals zero.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  usage 1,2,3 then closed
Output: 6
```

**Example 2:**

```
Input:  usage 5, then done closed
Output: 5
```

**Example 3:**

```
Input:  usage closed and empty
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `default` means "right now" | It fires whenever no other arm is *instantly* ready — which, on a bursty stream, is almost always. |
| 2 | Blocking is the point here | A meter is supposed to wait; removing `default` restores the blocking `select` the design needs. |
| 3 | Empty is not closed | An open channel with nothing in it says nothing about the future; only comma-ok reports the end. |
| 4 | Starving the data arm | The default arm wins every race the data arm has not already won, so the data arm effectively never runs. |

## Hint

Which arm runs when the tenant is simply idle for a millisecond?

## Validate

```bash
make verify
```
