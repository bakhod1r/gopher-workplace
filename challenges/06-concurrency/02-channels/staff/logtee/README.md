# Log Tee

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

One log stream feeds two consumers: the local file writer and the remote shipper. Both must see every line, and both streams must close when the source does — the writers flush and close their files on that close, so a stream that never ends is a log file that is never flushed and, after a crash, never complete.

The two consumers run at different speeds, and the tee already handles that: it offers each line to whichever side is ready first.

The code in [logtee.go](logtee.go) compiles and delivers every line to both consumers. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Tee` so that:

1. Both consumers receive every line, in order.
2. Both streams close when the source closes.
3. An empty source still closes both.
4. A consumer that is 100× slower still receives every line, and nothing is left running.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Tee(closed(a, b))  => both outputs carry a, b, then close
```

**Example 2:**

```
Tee(closed())      => both outputs close immediately
```

**Example 3:**

```
remote consumer is slow  => it still receives every line
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every output needs a close** | One producer, two streams — closing one leaves the other's consumer parked. |
| 2 | **`defer` stacks** | Two deferred closes both run, in reverse order, on every exit path. |
| 3 | **Close is the flush signal** | Downstream file writers act on it; no close means no flush. |
| 4 | **A hang is not an error** | The consumer simply waits, and the missing lines are noticed days later. |

## Hint

The source closes and the loop ends. How many of the two output streams are told about it?

## Validate

```bash
make verify
go test -race ./...
```
