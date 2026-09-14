# Fan-Out Leak

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The security scanner fans out over every repository in the org and stops at the first scanner that fails. It has always returned the right answer. What it also does, once per failed run, is strand one goroutine per repository still waiting to hand over a result — invisible in the logs, visible in a heap profile taken a week later as a slow, monotonic climb in memory and goroutine count.

The code in [fanoutleak.go](fanoutleak.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ScanRepos` so that:

1. It still returns the first error and abandons the rest of the run.
2. After an abandoned run over 2,000 repositories, the goroutine count returns to its baseline — the graded constraint.
3. The results still arrive one per repository, and the total is unchanged on the success path.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ScanRepos([]string{"a", "b"}, ok)   => 2, nil
```

**Example 2:**

```
ScanRepos([]string{"bad"}, failing) => 0, errScan
```

**Example 3:**

```
ScanRepos(nil, ok)                  => 0, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unbuffered send blocks** | A send on an unbuffered channel completes only when a receiver takes the value. No receiver, no completion — forever. |
| 2 | **Goroutine leaks are silent** | A blocked goroutine is not an error, is not collected by the GC, and keeps its whole stack and every value it closed over alive. |
| 3 | **Early return abandons receivers** | The moment the collector returns, every unsent result is a permanently parked sender. |
| 4 | **Sizing the buffer to the fan-out** | With `len(repos)` slots every sender can complete unconditionally, whether or not anyone ever reads. |

## Hint

Count how many sends can complete after the collector has stopped receiving.

## Validate

```bash
make verify
go test -race ./...
```
