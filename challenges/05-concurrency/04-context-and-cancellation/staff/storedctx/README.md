# Stored Context

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The pricing client is built once at start-up and shared by every request handler in the process. Its own context has a real job: it ends when the process shuts down and the client is closed, which is what stops the client's background work.

A *call*, though, belongs to the request that made it. When that request is cancelled or times out, the call must end — otherwise one slow backend plus a load balancer that retries turns into a pile of calls nobody is waiting for.

Both bounds apply at once: whichever ends first, ends the call.

The code in [storedctx.go](storedctx.go) compiles and ends every in-flight call when the client is closed. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Fetch` so that:

1. A call on a healthy client and a live request runs normally and returns its result.
2. Cancelling the request ends the call with `context.Canceled`.
3. A request deadline ends the call with `context.DeadlineExceeded`.
4. Closing the client still ends every call it is running.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
live client, live request      => the call runs, result returned
```

**Example 2:**

```
request cancelled mid-call     => context.Canceled
```

**Example 3:**

```
client closed mid-call         => context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Contexts are per call** | A context stored in a struct describes the struct's lifetime, never the caller's. |
| 2 | **Two bounds, one call** | The call ends when *either* the request or the client ends. |
| 3 | **`context.AfterFunc`** | Runs a function when a context ends — the tool for joining two lifetimes without a goroutine. |
| 4 | **Ignored parameters** | `ctx` is in the signature; not using it is the whole defect. |

## Hint

`Fetch` takes a `ctx`. Follow it: where is it used?

## Validate

```bash
make verify
go test -race ./...
```
