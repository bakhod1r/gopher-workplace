# Reply Window

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Lookups are serialised through one worker goroutine: a caller hands over a request carrying its own reply channel and waits for the answer, giving up after its own timeout. Timing out is normal under load — and a caller that gave up is *gone*. Nobody will ever read that reply.

The worker must survive that. If a single abandoned answer can park it, one impatient caller takes the whole broker down with it and every later lookup times out too.

The code in [replywindow.go](replywindow.go) compiles and answers healthy lookups correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Ask` so that:

1. A lookup that fits in its timeout returns the answer.
2. A lookup that times out reports failure and leaves the broker healthy.
3. 2_000 abandoned callers in a row do not wedge the worker or leak goroutines.
4. `Stop` still returns.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b.Ask(21, time.Second)      => (42, true)
```

**Example 2:**

```
b.Ask(7, time.Millisecond)  => (0, false) against 30ms of work
```

**Example 3:**

```
after that timeout, b.Ask(21, time.Second)  => (42, true)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unbuffered send needs a receiver** | The worker parks until someone receives — even if that someone left. |
| 2 | **Capacity 1 for a single reply** | One slot means the sender can always deposit exactly one answer and move on. |
| 3 | **Abandoned callers are normal** | Timeouts are routine; the protocol must be safe when the requester disappears. |
| 4 | **Head-of-line blocking** | One stuck reply in a serialised worker becomes an outage for everybody. |

## Hint

The worker's last act for a request is `r.reply <- …`. Who is on the other end of that send after the caller's timer has fired?

## Validate

```bash
make verify
go test -race ./...
```
