# Write-Ahead Flush Tail

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The write-ahead spooler buffers records in a channel; the flusher drains them and writes them to disk. The producer closes the channel when its last record has been handed over, so the close is the end-of-stream marker.

The flusher was written to "drain everything that is there", using `len()` on the channel to decide when it is done. Every acceptance test passed, because in a test the producer had usually finished before the flusher was called. In production the two run concurrently — and a flush that returns early does not report an error, it reports success while acknowledged writes are still sitting in the channel.

The code in [flushtail.go](flushtail.go) compiles and returns records in the right order. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FlushAll` so that:

1. Every record the producer sends is returned, in arrival order — whatever the channel's buffer size, including unbuffered.
2. The flush ends when the channel is **closed**, not when it is momentarily empty.
3. A producer that has not started yet is still waited for.
4. 100,000 records flush with **no goroutine spawned per record** (`runtime.NumGoroutine()`).
5. The flush allocates only for the growth of the result slice (`testing.AllocsPerRun`).

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
producer sends 3 records then closes => FlushAll returns all 3
```

**Example 2:**

```
producer closes immediately => FlushAll returns an empty slice
```

**Example 3:**

```
unbuffered channel, producer still writing => FlushAll returns every record
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`len(ch)` is a snapshot** | It reports the buffer's occupancy at one instant and is stale before you can act on it — never a termination condition. |
| 2 | **Unbuffered channels always report 0** | `len` on an unbuffered channel is always zero, so the loop never runs at all. |
| 3 | **Close is the end-of-stream protocol** | Only the producer knows there is no more data, and `close` is how it says so. |
| 4 | **`for range` over a channel** | Receives until closed, yielding exactly the values that were sent — the idiom this problem is asking for. |
| 5 | **Blocking is correct here** | Waiting on the next record is the flusher doing its job, not a stall to be optimised away. |

## Hint

Work out what `len(spool)` returns at the instant `FlushAll` starts, for an unbuffered channel whose producer has not been scheduled yet. Then ask what the loop does with that answer.

## Validate

```bash
make verify
go test -race ./...
```
