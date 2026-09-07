# Trade Ledger Merge

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

Two matching engines, east and west, each publish trades in ascending sequence order. The ledger writer needs one ascending stream so it can append to the journal without sorting. Neither feed knows about the other, and either can end first.

## Task

Implement the stubbed function in [tradeledger.go](tradeledger.go) so that:

1. The output is ascending, given two ascending inputs.
2. Every value from both feeds appears — duplicates are kept, not collapsed.
3. When one feed ends, the remainder of the other is forwarded.
4. The returned channel is closed exactly once, after both feeds are drained.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  east: 1,4,9  west: 2,3
Output: 1 2 3 4 9
```

**Example 2:**

```
Input:  east: 1,2  west: (closed, empty)
Output: 1 2
```

**Example 3:**

```
Input:  east: 5  west: 5
Output: 5 5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Comma-ok receive | `v, ok := <-ch` is the only way to tell a real zero value from a closed channel. |
| 2 | One value of lookahead | An ordered merge needs the current head of each feed held in a local variable. |
| 3 | Close ownership | The single merging goroutine owns `out`; `defer close(out)` is its contract with the consumer. |
| 4 | Exhausted feed | Once `ok` is false for a feed, its arm must never be chosen again — track it with a bool. |

## Hint

Prime `e, eok := <-east` and `w, wok := <-west` before the loop. Loop while either `ok` is still true, emit the smaller head, and refill only the feed you emitted from.

## Validate

```bash
make verify
```
