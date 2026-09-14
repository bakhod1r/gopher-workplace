# Stored Context

## Intuition

A context stored in a long-lived struct describes *that struct's* lifetime. It is a legitimate thing to have — the client needs to know when the process is shutting down — but it says nothing about the request whose behalf a call is made on.

Using it as the call's context silently drops the caller's cancellation. Every functional test still passes: the call runs, the result comes back, and shutdown still tears everything down. What is lost is only visible under failure — a client that hangs up, a deadline that passes, a load balancer retrying — where calls keep running for requests that no longer exist.

Both lifetimes matter, so the call's context must end when *either* ends. `context.AfterFunc` expresses that directly: derive from the request, and register a callback on the client's context that cancels the derived one. No goroutine, no select loop, and `stop()` unregisters it when the call finishes.

## Approach

1. Derive the call's context from the request's `ctx`.
2. Register `cancel` to run when the client's `base` context ends.
3. Defer both `cancel()` and the `stop()` returned by `AfterFunc`.

## Solution

```go
// The call ends when either the request or the client does.
callCtx, cancel := context.WithCancel(ctx)
defer cancel()
stop := context.AfterFunc(c.base, cancel)
defer stop()
```

## Walkthrough

- `TestFetchRunsTheCall` and `TestClientShutdownEndsInFlightCalls` both pass with the bug — the client's context does bound the call, just not the way the caller needs.
- `TestRequestCancellationEndsTheCall` and `TestRequestDeadlineEndsTheCall` are the discriminators, each bounded so an unresponsive call is reported rather than hung on.
- The shutdown test runs 200 concurrent calls and then settles the goroutine count, which rules out a "fix" that simply uses `ctx` and forgets the client's lifetime.
- `stop()` matters at scale: without it, every completed call would leave a registration on the client's context until the process exits.

## Pitfalls

- Storing a context in a struct and using it for per-call work — the defect here; the standard library's own guidance is to pass contexts as the first argument instead.
- Using only `ctx` and dropping `c.base`: in-flight calls then outlive `Close()`.
- Spawning a goroutine per call to watch `c.base.Done()`: correct, and `AfterFunc` does it without the goroutine.
- Forgetting `defer stop()`: a long-lived client accumulates one registration per completed call.
