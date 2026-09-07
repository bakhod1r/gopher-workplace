# Shutdown Wait

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The writer batches records to durable storage. An accepted record has already been acknowledged to the client, so losing one is data loss — not a dropped request that the client can retry.

`Stop` is what the process calls on its way out, and the caller exits as soon as it returns. It must therefore do two things: tell the in-flight flushes that the shutdown has started, and not return until they are finished.

The code in [shutdownwait.go](shutdownwait.go) compiles and signals the shutdown correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Stop` so that:

1. Stopping an idle writer returns immediately.
2. `Stop` does not return while an accepted record is still being flushed.
3. 2_000 accepted records are all flushed by the time `Stop` returns.
4. A flush watching the writer's context still learns that the shutdown started.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Accept(slowFlush); Stop(); Flushed()  => 1
```

**Example 2:**

```
Stop() on an idle writer               => returns at once
```

**Example 3:**

```
flush waits on ctx.Done(); Stop()      => the flush is told, then Stop returns
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancel then wait** | Signalling and draining are two separate steps, and shutdown needs both. |
| 2 | **`WaitGroup` as the drain** | `Add` before the goroutine, `Done` deferred inside it, `Wait` in `Stop`. |
| 3 | **Acknowledged means durable** | Work the client was promised may not be abandoned because the process is exiting. |
| 4 | **Ordering matters** | Waiting without cancelling can hang; cancelling without waiting loses work. |

## Hint

`Stop` tells the flushes to finish. What does it do about the ones that are still running when it returns?

## Validate

```bash
make verify
go test -race ./...
```
