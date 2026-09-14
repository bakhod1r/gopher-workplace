# Payment Batch Settlement

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

The nightly settlement run pushes every payment in a batch to the processor concurrently and writes the returned references into a file, ordered by the payment's position in the batch. Each goroutine reports its result on a buffered channel tagged with its index.

The settlement file always has exactly one blank reference in it.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [batchreceiver.go](batchreceiver.go) so that:

1. Every payment gets its settlement reference.
2. References are ordered by the payment's index in the batch.
3. An empty batch returns `nil`.
4. `settle` is called exactly once per payment.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  payments p1,p2, settle = ToUpper
Output: [P1 P2]
```

**Example 2:**

```
Input:  payments p1, settle = ToUpper
Output: [P1]
```

**Example 3:**

```
Input:  no payments
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | One send, one receive | N goroutines send N values; a collector that loops fewer times leaves values — and results — behind. |
| 2 | Off-by-one in collection loops | `i := 1` in a counted receive loop is not a style choice; it silently drops a whole result. |
| 3 | Index-tagged results | Sending the index alongside the value is what allows out-of-order completion with in-order output. |
| 4 | Buffered results channel | The buffer lets the last goroutine finish even though nobody receives its value — the leak is invisible, and so is the missing reference. |

## Hint

Count the sends. Now count the receives. A zero-value reference in the output is what the difference looks like.

## Validate

```bash
make verify
```
