# Quota Collector

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Each quota check asks every shard for its slice of a tenant's usage and sums the answers. Shards fail routinely — they are rebalanced and restarted all day — and the healthy shards' numbers are still wanted: the quota service uses them to decide whether the tenant is anywhere near its limit.

Every shard goroutine also has to be released, whatever the answers are. This runs on a schedule, forever, so a goroutine stranded per check is a process that dies overnight.

The code in [quotacollector.go](quotacollector.go) compiles and totals a healthy fleet correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Collect` so that:

1. Healthy shards' usage is summed per tenant.
2. A failing shard's error is reported, and the healthy shards still contribute their numbers.
3. Every shard goroutine is released, even when a shard fails early.
4. 300 consecutive checks leak nothing.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
3 shards report 10, 20, 30  => 60, nil
```

**Example 2:**

```
1 of 64 shards fails         => the error, and 63 counted
```

**Example 3:**

```
every shard fails            => the error, totals empty
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Returning early abandons senders** | The remaining shards are parked on a send nobody will receive. |
| 2 | **Drain, then decide** | Consume the whole stream; keep the first error aside. |
| 3 | **Partial results have value** | A failure is not a reason to discard the answers that did arrive. |
| 4 | **Per-cycle leaks compound** | Scheduled work turns "a few goroutines" into an overnight outage. |

## Hint

The loop returns on the first error. What are the other 63 shard goroutines doing at that moment?

## Validate

```bash
make verify
go test -race ./...
```
