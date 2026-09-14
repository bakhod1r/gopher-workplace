# Map Init

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The registry hands out one shared upstream connection per region, built lazily on first use. Building one opens a socket and runs a TLS handshake — expensive, and worse, every duplicate that gets built and then dropped stays open on the upstream until it times out. A cold start with a thundering herd is exactly when that matters.

Two callers asking for the same region must receive the *same* `*Conn`, and the builder must run exactly once per region no matter how many callers arrive together.

The code in [mapinit.go](mapinit.go) compiles and behaves perfectly one caller at a time. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Get` so that:

1. Repeated calls for a region return the identical `*Conn`.
2. Different regions get different connections.
3. 256 callers racing on a cold region cause exactly one build, and all receive that one connection.
4. 200 regions × 32 callers cause exactly 200 builds.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Get("eu", build); r.Get("eu", build)  => same *Conn, build called once
```

**Example 2:**

```
r.Get("eu", build); r.Get("us", build)  => different *Conn
```

**Example 3:**

```
256 goroutines call r.Get("eu", build)  => one build, one shared *Conn
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-then-act on a map** | `Load` then `Store` is two operations; several callers can pass the check together. |
| 2 | **`LoadOrStore`** | One atomic operation: publish mine, or hand me the one that got there first. |
| 3 | **Cheap placeholder, expensive value** | Store a per-key entry immediately and build *inside* it, so the winner is decided before the cost is paid. |
| 4 | **`sync.Once` per key** | Exactly-once initialisation, with the losers blocking until the value is ready. |

## Hint

Two callers find nothing under "eu" at the same moment. How many handshakes happen, how many connections are stored, and which one does each caller return?

## Validate

```bash
make verify
go test -race ./...
```
