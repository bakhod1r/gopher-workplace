# Fleet Health Snapshot

## Intuition

`select` chooses among the arms that are *ready*. If no arm is ready and there is no `default`, it waits — so a one-case `select` is a blocking receive wearing a disguise. Adding `default` is what turns "wait for a status" into "is there a status?".

## Approach

1. Read the `select`: one case, no `default`.
2. A probe that has published nothing makes that case permanently unready.
3. Add a `default` arm that records `"unknown"`.

## Solution

```go
	for name, probe := range probes {
		select {
		case status := <-probe:
			statuses[name] = status
		// CHANGE CODE BELOW THIS LINE
		default:
			statuses[name] = "unknown"
			// CHANGE CODE ABOVE THIS LINE
		}
	}
```

## Walkthrough

With `web` holding `ok` and `db` holding nothing, the buggy loop records `web:ok` and then parks forever on `db` — the endpoint never answers, and one silent probe takes the whole health check down. With the `default` arm, the `db` receive is not ready, the default runs immediately, and the snapshot reports `db:unknown` while the request returns in microseconds.

## Pitfalls

- Adding a `time.After` arm instead: it bounds the wait but still costs latency on every silent probe, and multiplies by the probe count.
- Probing with `len(probe) > 0` and then receiving — a check-then-act race with the probe's publisher.
- Putting the default *inside* the case body, where it is unreachable.
- Reporting `""` instead of `"unknown"`; callers cannot tell "no data" from "empty status".
