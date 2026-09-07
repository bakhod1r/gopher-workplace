# Fleet Health Snapshot

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

`/healthz` answers by taking an instantaneous snapshot of every registered probe. Each probe publishes its latest status on a one-slot channel; a probe that has not reported yet simply has nothing there. Because this runs on the request path, the poller is not allowed to wait for anyone.

Right now a single silent probe hangs the endpoint.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [healthpoller.go](healthpoller.go) so that:

1. A probe with a status waiting reports that status.
2. A probe with nothing waiting reports `"unknown"`.
3. `PollHealth` returns immediately, whatever the probes are doing.
4. An empty probe set returns an empty (non-nil) map.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  probes web=[ok], db=[]
Output: {web:ok db:unknown}
```

**Example 2:**

```
Input:  probes web=[degraded]
Output: {web:degraded}
```

**Example 3:**

```
Input:  no probes
Output: {}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `select` without `default` blocks | A one-case `select` is exactly a bare receive; the `default` arm is what makes it a poll. |
| 2 | Non-blocking receive | `default` runs when no other arm is ready — "nothing there right now" becomes a value you can report. |
| 3 | Snapshot semantics | Reading consumes the status; the snapshot is of this moment, not a subscription. |
| 4 | Latency on the request path | Any unbounded wait inside a health endpoint turns one stuck probe into a stuck service. |

## Hint

What does a `select` with a single case and no other arm do when that case is not ready?

## Validate

```bash
make verify
```
