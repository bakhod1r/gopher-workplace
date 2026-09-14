# Merge Errors

## Intuition

Keeping "the last error" is arbitrary in the most literal sense: which failure survives depends on goroutine scheduling. Two shards fail for genuinely different reasons — a quota breach and a timeout — and the caller is handed exactly one of them, chosen by the runtime.

Downstream, that is not a cosmetic loss. The alert router matches on error identity, so half the failure modes in an incident silently never page anyone, and the engineer reading the error cannot tell "one shard is sick" from "the whole fleet is down".

`errors.Join` is built for this: it takes the whole slice, ignores the nils, returns nil if there are no failures at all, and produces an error that `errors.Is` matches against *every* part. Its `Unwrap() []error` lets callers walk the individual failures when they need to.

## Approach

1. Pass the whole `errs` slice to `errors.Join`.
2. Let it handle the nils and the all-nil case.

## Solution

```go
return errors.Join(errs...)
```

## Walkthrough

- `TestAllShardsSucceed` and `TestSingleFailureIsReported` pass with the bug — with at most one failure, "the last one" is also "all of them".
- `TestEveryFailureSurvives` is the discriminator: two distinct sentinels, both of which must match, and the message names the alert that would go missing.
- `TestAllShardsFailing` checks the human side — the joined message must still name individual shards, so a fix that collapses everything into one generic error fails.
- `TestErrorsUnwrapAsAList` pins the programmatic side, requiring the `Unwrap() []error` shape that `errors.Join` produces.
- Writing `errs[shard]` from each goroutine is race-free: distinct indices are distinct memory, and `wg.Wait()` publishes them all to the reader.

## Pitfalls

- Keeping only the first or last error — the defect here, and which one you keep is decided by the scheduler.
- Building a message with `fmt.Errorf("%v; %v", …)`: the text survives, the identity does not, so `errors.Is` stops matching.
- Filtering the nils before joining: harmless, and unnecessary — `Join` already does it.
- Returning a custom slice-of-errors type without `Unwrap() []error`: `errors.Is` will not look inside it.
