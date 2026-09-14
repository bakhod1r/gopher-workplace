# Connection Token Pool

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The connection pool is a buffered channel of tokens: taking a value out *is* borrowing a connection, putting it back *is* releasing it. There is no counter to get wrong and no lock to forget — the channel is the pool.

Which means every path out of the borrow must put the token back. A failing query is not an exceptional case; it is the normal case during an incident, when timeouts and resets arrive by the thousand. A pool that loses a token per error shrinks silently, one connection at a time, until it holds nothing and every caller blocks forever — a total outage caused by the error handling rather than the errors.

The code in [dbtokenpool.go](dbtokenpool.go) compiles, returns the caller's error faithfully, and works perfectly while queries succeed. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `With` so that:

1. The connection is returned to the pool on **every** path — success, error, and panic.
2. `f`'s error is still returned to the caller unchanged.
3. Five hundred consecutive failing queries leave the pool at full capacity.
4. Under concurrent load, at most `size` connections are ever in use at once and no caller deadlocks.
5. No goroutine is left blocked waiting for a connection that was never given back.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
p.With(func(Conn) error { return nil }) => nil, connection returned
```

**Example 2:**

```
p.With(func(Conn) error { return errQuery }) => errQuery, connection returned
```

**Example 3:**

```
500 failing queries on a pool of 4 => Available() == 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Buffered channel as a resource pool** | Receive to acquire, send to release; the buffer is the capacity. |
| 2 | **Every exit path releases** | Early `return` on error is the classic place a resource is leaked. |
| 3 | **`defer` is the tool** | It runs on the error return and on a panic unwinding through the frame. |
| 4 | **Leaks are cumulative and silent** | Each lost token is invisible; the failure appears only when the last one goes. |
| 5 | **Correlated failure** | Errors arrive in bursts, so the pool empties fastest exactly when it is needed most. |

## Hint

Trace the connection value on the path where `f` returns an error. Ask which statement puts it back — and whether that statement is reached.

## Validate

```bash
make verify
go test -race ./...
```
