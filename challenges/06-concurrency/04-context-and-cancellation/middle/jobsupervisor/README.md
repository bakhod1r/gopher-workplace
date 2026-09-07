# Supervise a Nightly Close: First Failure Stops Everyone

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

The nightly close runs a handful of jobs concurrently — currency rates, invoice generation, ledger export. Finance treats the whole run as atomic: if one job dies, the output of the others is not merely useless, it is dangerous, because a half-populated close looks like a real one. So the supervisor hands every job a *derived* context, and the first job to fail cancels it. Here you build that by hand — a `WaitGroup`, a `sync.Once`, and one `context.WithCancel` — which is exactly what `errgroup.WithContext` wraps up for you.

## Task

Implement the exported function(s) in [jobsupervisor.go](jobsupervisor.go) so that:

1. Return `("", ctx.Err())` without starting anything if the run context is already finished; an empty job list returns `("", nil)`.
2. Derive `runCtx, cancel := context.WithCancel(ctx)` and `defer cancel()`.
3. Start every job in its own goroutine, passing `runCtx`, and track them with a `sync.WaitGroup`.
4. When a job returns an error, use a `sync.Once` to record the *first* failure — name and error — and cancel `runCtx` inside that same `Once`.
5. `Wait` for every goroutine, then return the recorded name and error, which are `("", nil)` when nothing failed.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  SuperviseNightlyClose(live ctx, [rates, invoices, ledger] all succeeding)
Output: "", nil
```

**Example 2:**

```
Input:  SuperviseNightlyClose(live ctx, [rates(fails), invoices, ledger])
Output: "rates", errRateFeed   (the other two observe cancellation)
```

**Example 3:**

```
Input:  SuperviseNightlyClose(cancelled ctx, jobs)
Output: "", context.Canceled   (no job started)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`WithCancel` as a broadcast** | One `cancel` closes one `Done` channel that every worker is watching — fan-out with no bookkeeping. |
| 2 | **`sync.Once` for the first error** | Recording and cancelling inside the same `Once` makes "who failed first" unambiguous without a mutex around every write. |
| 3 | **`WaitGroup` before reading results** | `wg.Wait()` establishes the happens-before edge that makes reading the recorded name race-free. |

## Hint

Cancel *inside* the `Once`, right after recording: the siblings must not wake up before the failure is written down.

## Validate

```bash
make verify
```
