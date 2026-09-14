# Cancel Cascade

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Components register a cleanup step as they start up, and each one may depend on everything registered before it: the writer needs the connection pool, the pool needs the metrics exporter that reports its stats.

Shutdown therefore runs in the reverse of start-up order — last registered, first closed, exactly like a stack of defers. Closing the pool before the writer has flushed loses the buffered writes and produces an error log nobody can act on.

The code in [cancelcascade.go](cancelcascade.go) compiles, runs every step and clears the stack. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Shutdown` so that:

1. Every registered step runs exactly once, and the stack ends empty.
2. Steps run in reverse registration order.
3. A 1_000-step stack unwinds exactly in reverse.
4. A second `Shutdown` is harmless, and a step registered *during* shutdown still runs on the next one.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Push(exporter); Push(pool); Push(writer)  => writer, pool, exporter
```

**Example 2:**

```
Shutdown(); Shutdown()                     => each step runs once
```

**Example 3:**

```
empty stack                                => nothing happens
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Dependencies are a stack** | Start-up order is a dependency order; teardown is its reverse. |
| 2 | **LIFO unwinding** | The same rule `defer` implements, applied to a runtime-built list. |
| 3 | **Detach before running** | Taking the slice under the lock lets steps register more work safely. |
| 4 | **Order bugs are data loss** | Nothing crashes; the buffered writes simply never land. |

## Hint

The writer was registered last because it depends on everything else. Which end of the slice does the loop start at?

## Validate

```bash
make verify
go test -race ./...
```
