# Gateway Concurrency Limiter

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The API gateway fans requests out to an upstream that accepts a fixed number of concurrent connections and drops everything above it. A buffered channel is used as the limiter: take a slot, make the call, give the slot back.

The code in [ratelimiterburst.go](ratelimiterburst.go) compiles, returns every response in order, and lets bursts straight through to an upstream that cannot take them. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `CallUpstream` so that:

1. At most `limit` calls are in flight at any moment (a value below 1 means 1).
2. A request with no free slot **waits** rather than proceeding without one.
3. Every slot taken is released, and responses stay in request order.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
CallUpstream(["a" "b"], 1, call) => ["resp:a" "resp:b"]
```

**Example 2:**

```
CallUpstream(["a"], 4, call) => ["resp:a"]
```

**Example 3:**

```
CallUpstream(nil, 2, call) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`default` defeats a limiter** | It turns "wait for a slot" into "carry on without one" — the opposite of the intent. |
| 2 | **Blocking is the mechanism** | A limiter works precisely because the send blocks when the buffer is full. |
| 3 | **Release only what you took** | With the acquire conditional, the release has to be too — which is a hint that the design is wrong. |
| 4 | **Correct output, wrong load** | Responses and ordering are unaffected; only a concurrency probe can see this. |

## Hint

Ask what the `default` branch means when the semaphore is full.

## Validate

```bash
make verify
go test -race ./...
```
