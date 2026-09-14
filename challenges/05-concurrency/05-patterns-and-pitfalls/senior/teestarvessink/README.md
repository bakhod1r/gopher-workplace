# Receipt Tee Split

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Every point-of-sale receipt has two readers: the compliance archive, which must keep all of them, and the revenue analytics job, which scores them. A tee stage offers each receipt to both outputs and only moves on once both have taken it.

The code in [teestarvessink.go](teestarvessink.go) compiles and delivers the right number of receipts overall, and one consumer ends up with duplicates while the other is missing records. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SplitReceipts` so that:

1. Every receipt reaches **both** consumers exactly once, in receipt order.
2. Whichever consumer is ready first takes it first; the other still gets it before the tee reads the next receipt.
3. An empty till returns two empty non-nil slices.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
SplitReceipts(["r1" "r2"], archive, score) => ["arch:r1" "arch:r2"], ["score:r1" "score:r2"]
```

**Example 2:**

```
SplitReceipts(["r9"], archive, score) => ["arch:r9"], ["score:r9"]
```

**Example 3:**

```
SplitReceipts(nil, archive, score) => [], []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Disabling a `select` arm** | Setting the local channel variable to `nil` blocks that case forever — which is how you mark it "already used". |
| 2 | **Disable the arm you took** | Each case must nil out *its own* channel; nil-ing the other one lets the same consumer take the value twice. |
| 3 | **Two rounds, two sinks** | The loop runs twice so both outputs are served; the bookkeeping is what makes it two *different* outputs. |
| 4 | **Randomised `select`** | With both arms ready Go picks at random, so the defect shows up on roughly half the receipts. |

## Hint

Read the two cases side by side and compare the assignment in each.

## Validate

```bash
make verify
go test -race ./...
```
