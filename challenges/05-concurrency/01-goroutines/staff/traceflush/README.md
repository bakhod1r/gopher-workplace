# Trace Flush

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

Every shard flushes its finished spans into one stream, and the collector consumes that stream with `for range`. The close of the channel *is* the end-of-trace signal: until it arrives the collector sits in the loop holding the export buffer open, so a stream that never closes shows up as memory growth and traces that never leave the process — not as an error.

The code in [traceflush.go](traceflush.go) compiles and every span reaches the collector. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Flush` so that:

1. Every shard emits exactly `perShard` spans.
2. The stream is closed exactly once, after the last flusher has finished.
3. The degenerate shapes — zero shards, zero spans per shard — close too.
4. 500 shards × 1_000 spans complete and leave no goroutine running.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ch := Flush(4, 10); count(ch)  => 40, then the range loop ends
```

**Example 2:**

```
ch := Flush(0, 10); count(ch)  => 0, and the range loop ends immediately
```

**Example 3:**

```
ch := Flush(1, 5);  spans      => shard 0, IDs 0..4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Who closes a channel** | The sender side, and exactly once — never a receiver, never several producers. |
| 2 | **Close as a signal** | `for range ch` ends only on close; no close means a silently stuck consumer. |
| 3 | **`WaitGroup` + closer goroutine** | The standard fan-in shape: wait for all senders, then close, off the caller's path. |
| 4 | **Blocking is not failing** | The buggy version never errors — it just never finishes. |

## Hint

The closer goroutine waits for exactly the right thing. What does it do once the wait is over?

## Validate

```bash
make verify
go test -race ./...
```
