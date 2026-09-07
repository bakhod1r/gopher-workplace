# Asking the Wrong Context Who Failed

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A monitoring sweep probes each replica's lag under a short per-probe budget. A replica that misses its budget is recorded as unknown and the sweep moves on; anything else should abort the sweep loudly. Instead, replicas that refuse the probe outright are being filed as `LagUnknown`, and a broken replica looks exactly like a slow one.

The code in [replicalag.go](replicalag.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SweepLag` so that:

1. A probe that misses its own budget records `LagUnknown` and the sweep continues.
2. Any other probe error stops the sweep and is returned unchanged.
3. An abandoned sweep stops and returns `ctx.Err()`.
4. Measured lags are returned for every replica probed before the stop.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SweepLag(ctx, 3 replicas, time.Second, ok probe)
Output: a lag per replica, nil
```

**Example 2:**

```
Input:  SweepLag(ctx, 2 replicas, 0, probe honouring its context)
Output: LagUnknown per replica, nil
```

_Explanation:_ the per-probe budget expired, not the sweep.

**Example 3:**

```
Input:  SweepLag(ctx, 3 replicas, time.Second, replica-1 refusing)
Output: {replica-0: 9}, errProbeRefused
```

_Explanation:_ a refusal is not a timeout.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Which context failed** | The probe's error tells you about the probe; `ctx.Err()` tells you about the sweep. |
| 2 | **Derived deadlines** | A `WithTimeout` child expiring leaves the parent perfectly healthy. |
| 3 | **Classifying failures** | "Continue" and "abort" must be decided from the error you actually got. |

## Hint

The error from the probe is right there, and the code never looks at it.

## Validate

```bash
make verify
go test -race ./...
```
