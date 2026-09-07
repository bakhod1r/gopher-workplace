# Batch Partial

## Intuition

The concurrent part of this function is already right: each goroutine records exactly what happened to its own record, in its own slot. The defect is a summary step afterwards that overwrites all of that with "the first error we found" — an all-or-nothing verdict on a store that offers no all-or-nothing guarantee.

The consequence is not a lost error but an invented one. Ninety-eight records were written; the caller is told all hundred failed; it retries all hundred; the store is not idempotent; ninety-eight duplicates. The one genuinely failed record gets retried too, so the batch even looks like it eventually succeeded.

Where there is no transaction, the unit of failure is the unit of work. The fix is to delete the summary.

## Approach

1. Delete the loop that overwrites the outcomes.
2. Return the per-record results the workers already produced.

## Solution

```go
// Each record's outcome is its own: the store has no transaction across
// them, so a written record stays written.
return out
```

## Walkthrough

- `TestAllRecordsSucceed` passes with the bug — with no failure there is nothing to propagate.
- `TestOnlyTheFailedRecordsAreReportedFailed` is the discriminator, and its message names the real cost: the caller writes those records a second time.
- `TestFailedRecordsKeepTheirOwnErrors` rules out a "fix" that keeps per-record failure flags but shares one error value; each cause must survive `errors.Is`.
- `TestWholeBatchFailing` keeps the all-failed case honest.
- `TestLargeBatchUnderLoad` runs 50_000 records under a 16-worker limit, checking that outcome *i* still belongs to record *i* and that exactly the multiples of seven failed.
- Writing `out[i]` from each goroutine is race-free: distinct indices, published by `wg.Wait()`.

## Pitfalls

- Collapsing per-item outcomes into a batch verdict — the defect here.
- Returning only the failures: the caller then cannot distinguish "written" from "not attempted".
- Aborting the remaining writes on the first error: for a non-transactional store that leaves the batch half-applied with no record of where it stopped.
- Reporting the batch as successful because most records worked: the opposite error, and the failed records are lost silently.
