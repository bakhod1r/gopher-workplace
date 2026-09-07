# Job Dedupe

## Intuition

Single-flight is an election, and the map slot is the ballot box. The question is not "is this job in the map?" but "am I the one who put it there?" — and only an atomic insert-if-absent can answer that.

`Load` followed by `Store` cannot. Thirty-two callers arrive together, all read a miss, all store their own job, and thirty-two reports get built while thirty-one of those jobs are immediately orphaned by the next `Store`. Their waiters, meanwhile, are parked on a `done` channel belonging to a job nobody is left holding.

`LoadOrStore` collapses the check and the insert into one operation and returns two things: the value that is now in the map, and whether it was already there. That boolean is the election result.

## Approach

1. Build your own `job` with a fresh `done` channel.
2. `v, loaded := r.inflight.LoadOrStore(id, mine)` — one atomic operation.
3. If `loaded`, somebody else won: wait on *their* `done` and return *their* result.
4. Otherwise you won: run the work, store the result, and `close(mine.done)` to release the waiters.

## Solution

```go
func (r *Runner) Run(id string, work func() string) string {
	mine := &job{done: make(chan struct{})}
	v, loaded := r.inflight.LoadOrStore(id, mine)
	if loaded {
		existing := v.(*job)
		<-existing.done
		return existing.result
	}

	r.runs.Add(1)
	mine.result = work()
	close(mine.done)
	return mine.result
}
```

## Walkthrough

- Every sequential case passes with the bug: one caller at a time means the `Load` and the `Store` are never interleaved.
- `TestDuplicateWorkIsCollapsed` runs 100 rounds of 32 simultaneous callers. The buggy version builds the report several times within the first rounds and the test reports the count.
- `mine.result` is written before `close(mine.done)` and read only after `<-existing.done`, so the channel close is the happens-before edge that makes the result visible — no lock needed.
- `TestDistinctJobsRunIndependently` guards against an over-eager "fix" that dedupes across different IDs.

## Pitfalls

- `Load`, branch, `Store` — the bug. It is the same shape as a check-then-act on an atomic word.
- Storing the *result* instead of a job handle: late callers then find a miss and start a second execution while the first is still running.
- Forgetting to `close(done)` on the panic path, which parks every waiter forever; production single-flight implementations use `defer` for exactly that.
- Never calling `Forget`, so the map grows without bound and yesterday's report is served forever.
