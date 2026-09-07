# Shard Reader Fan-In Close

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The sampler reads from every storage shard concurrently and merges the samples into one channel for the report writer. Shards are discovered at run time, so a launcher goroutine walks the shard map and starts a reader for each one.

The code in [shardfaninclose.go](shardfaninclose.go) compiles and looks like a textbook fan-in — right down to the closer goroutine — and it crashes under load with `send on closed channel`. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `CollectSamples` so that:

1. The merged channel is closed only after every reader has finished sending.
2. Every sample from every shard appears in the result, sorted.
3. No goroutine sends on a closed channel, and none is left blocked.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
CollectSamples({"a": [1 2]}, render) => ["a=1" "a=2"]
```

**Example 2:**

```
CollectSamples({"a": [1], "b": [2]}, render) => ["a=1" "b=2"]
```

**Example 3:**

```
CollectSamples(nil, render) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What the closer waits for** | The channel may close when the last *writer* finishes — not when the last writer was *started*. |
| 2 | **Two WaitGroups, two meanings** | `launched` tracks the discovery loop; `readers` tracks the work. Confusing them is the defect. |
| 3 | **`Add` before the goroutine** | `readers.Add(1)` runs in the launcher, before `go`, so the counter is never observed too low. |
| 4 | **Send on closed channel** | Unrecoverable in practice: it panics the sending goroutine and takes the process with it. |

## Hint

Read the two `Wait`-able counters and ask which one reaches zero first.

## Validate

```bash
make verify
go test -race ./...
```
