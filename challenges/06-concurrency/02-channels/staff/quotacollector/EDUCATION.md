# Quota Collector

## Intuition

Returning from inside `for report := range reports` stops the only receiver on an unbuffered channel. Every shard that had not yet delivered is now parked in `reports <- ask(shard)` — forever, because nobody will ever receive again. The closer goroutine is stuck in `wg.Wait()` too, so each check leaks one goroutine per undelivered shard plus one.

The lost totals are the visible half. The quota service sees a tenant's usage as whatever happened to arrive before the first failure, which is a number decided by goroutine scheduling.

Both problems have the same fix: drain the stream to completion, remember the first error, and return it alongside the totals that did arrive. `firstErr` is already declared for exactly that.

## Approach

1. On an error report, record it if it is the first, and `continue`.
2. Keep consuming until `reports` is closed.
3. Return the accumulated totals and `firstErr`.

## Solution

```go
for report := range reports {
	if report.Err != nil {
		if firstErr == nil {
			firstErr = report.Err
		}
		continue
	}
	totals[report.Tenant] += report.Used
}
```

## Walkthrough

- The two healthy-fleet tests pass with the bug: with no error there is no early return.
- `TestFailingShardDoesNotStrandTheOthers` is the discriminator — one failure among 64 — and it asserts the total (63) as well as the error, so both symptoms are covered. The goroutine settle catches the strand.
- `TestRepeatedChecksLeakNothing` runs 300 checks with a quarter of the shards failing, which is what turns a per-check leak into an observable one.
- `TestAllShardsFailing` keeps the all-failed case exact: an error and no totals.
- Every call is bounded by `collectWithin`, because a fix that stops draining would hang rather than fail.

## Pitfalls

- Returning from the middle of a fan-in loop — the defect here; the senders have nowhere to go.
- Keeping the *last* error instead of the first: which failure you report then depends on the scheduler.
- Buffering `reports` to `shards` so the early return cannot strand anyone: it fixes the leak and still throws the healthy totals away.
- Cancelling the shards instead of draining: reasonable when `ask` is cancellable, and here it is not — the reports are already in flight.
