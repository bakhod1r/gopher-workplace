# The Walk That Outlived Its Caller

**Level:** staff  
**Topic:** 12-design-patterns-in-go — chain of responsibility

## Context

Payments are routed past eight rails in priority order. Each rail is a
third-party integration that takes tens of milliseconds and — being legacy code —
never looks at the context it is handed. The gateway in front of the chain gives
up after 90 ms and returns a timeout to the client.

The client sees its timeout. The process does not stop: it keeps walking the
remaining rails for another few hundred milliseconds, for a request nobody is
waiting for any more. Under load the pool fills with work whose callers are long
gone, and the timeout that was meant to shed load makes the queue longer.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[chaincontextbug.go](chaincontextbug.go). Find it and fix it.

Required behaviour of `Handle`:

- the first handler that claims the request decides the response, and handlers
  behind it are never consulted;
- nil entries are skipped and a handler error ends the walk;
- the walk is **cancellable**: because handlers are not context-aware, the chain
  is the only place cancellation can be observed, so it must abandon the walk with
  `ctx.Err()` as soon as the caller has given up — at most the handler already
  running is paid for;
- a live context must still run the whole chain.

**Difficulty dial (wall-clock ceiling).** The graded test builds 8 handlers that
each sleep 60 ms and decline, and cancels the caller's context at 90 ms. The
correct chain returns in roughly 120 ms — the handler already in flight finishes,
and the walk stops — and must come back under **260 ms**. The buggy chain runs all
eight, measured at **~487 ms**.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
8 handlers × 60ms, caller's deadline fires at 90ms

Want: ~120ms, (Response{}, false, context.DeadlineExceeded)
Got:  487ms,   (Response{}, false, nil)      // all 8 rails ran
```

**Example 2:**

```
ctx already cancelled; New(traced, cash≤100).Handle(ctx, {Amount: 10})

Output: {}, false, context.Canceled — 0 handlers run      // already correct
```

**Example 3:**

```
live ctx; New(cash≤100, wire≤10000).Handle(ctx, {Amount: 5000})
Output: {wire 5000}, true, nil      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Chain of responsibility** | Every hop is a decision point, and cancellation is a decision the chain must re-make at each one. |
| 2 | **context.Context** | `ctx.Err()` is a cheap, race-free poll of "has the caller given up"; the context is not a signal that arrives, it is a state you sample. |
| 3 | **Cooperative cancellation** | Go cannot preempt a running handler, so the granularity of cancellation is exactly the granularity of your checks. |
| 4 | **Guard placement** | A check before the loop is checked once; the property you need is an invariant across the loop, which means it belongs at the top of the body. |
| 5 | **Load shedding** | Work whose caller has timed out is pure loss — continuing it converts a client-side timeout into server-side amplification. |
| 6 | **Latency-graded tests** | Cancelling mid-walk and measuring the wall clock turns "ignores the context" from a code-review opinion into a failing assertion. |

## Hint

The context is checked exactly once, and by the time the deadline fires that check
is already in the past.

## Validate

```bash
make verify
```
