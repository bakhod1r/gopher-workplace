# Pool Results

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

`Run` is the standard worker-pool shape: a dispatcher hands jobs to a fixed set of workers, and the caller receives a channel of results it can start reading immediately. Streaming is the point — the caller must not have to wait for the whole batch before seeing the first result, and the close of the channel is what tells it the batch is complete.

The code in [poolresults.go](poolresults.go) compiles, dispatches correctly and closes the results channel. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Run` so that:

1. `Run` returns a live channel immediately, before the work is finished.
2. Every job produces exactly one result.
3. The channel is closed once, after the last worker has finished.
4. 16 workers over 100_000 jobs complete and leave nothing running.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Run(4, []int{1,2,3}, double)  => 2, 4, 6 in some order, then close
```

**Example 2:**

```
Run(1, nil, double)            => closes immediately, no results
```

**Example 3:**

```
Run(4, 200 jobs, identity)     => the first result arrives before the batch ends
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Waiting on the caller's goroutine** | If `Run` blocks, nobody is receiving — and the workers block sending. |
| 2 | **The closer goroutine** | `go func(){ wg.Wait(); close(out) }()` is the canonical fan-in tail. |
| 3 | **Unbuffered means rendezvous** | Every worker send needs a live consumer, which only exists after `Run` returns. |
| 4 | **Close means "complete"** | Not "dispatched", not "queued" — every result has been sent. |

## Hint

The workers send to an unbuffered channel. Who is receiving from it while `Run` is still executing?

## Validate

```bash
make verify
go test -race ./...
```
