# A bounded pool

**Level:** middle  
**Topic:** 12-design-patterns-in-go — object pool

## Context

A pool that allocates whenever it is empty is not protecting anything: under load
it hands out as many connections as there are requests, which is exactly what the
database was going to complain about. A *bounded* pool owns a fixed set and makes
the caller wait. The waiting is the feature — it is backpressure, applied at the
place where the scarce resource is.

Waiting must be interruptible, though, or a stuck pool turns into a stuck process.

## Task

Implement the stubs in [poolbounded.go](poolbounded.go):

1. `New` — reject a size below 1 with `ErrBadSize`; otherwise build `size` conns
   (`factory` numbers them 1..size) and make them all available.
2. `Available` — how many are idle, without taking one.
3. `TryGet` — take an idle conn if there is one; never blocks.
4. `Get` — wait for a conn, returning `ctx.Err()` if the context finishes first
   and `ErrClosed` if the pool closes.
5. `Put` — park the conn; ignore nil; on a closed pool mark the conn `Closed`
   instead of parking it.
6. `Close` — wake every waiter, mark the idle conns closed, idempotent.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
p, _ := New(2, newConn); p.Get(ctx); p.Available()
Output: 1
```

**Example 2:**

```
// pool of 1, already checked out
p.Get(ctxWith20msTimeout)
Output: nil, context.DeadlineExceeded
```

**Example 3:**

```
p.Close(); p.Get(context.Background())
Output: nil, ErrClosed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Bounded object pool** | The ceiling is the contract. Allocating past it under load silently removes the protection. |
| 2 | **Buffered channel as a semaphore** | A `chan *Conn` of capacity `size` *is* the free list, the counter, and the waiting queue at once. |
| 3 | **`len(ch)` as a gauge** | It reports the idle count without consuming anything — a read-only view of the pool. |
| 4 | **`select` with `default`** | Turns one blocking receive into `TryGet`; the same channel serves both access modes. |
| 5 | **Cancellable waits** | Every blocking call in a server takes a `context`. `select` over the resource *and* `ctx.Done()` is the shape. |
| 6 | **Closing as a broadcast** | A closed `closed` channel makes every `select` fall through at once, which is how N waiters are released. |
| 7 | **Shutdown of checked-out resources** | The pool cannot recall what it lent, so `Put` has to handle arriving after `Close`. |

## Hint

Three channels' worth of behaviour, two channels: `free` for the conns, `closed`
for the shutdown broadcast. `Get` is one `select` over both plus `ctx.Done()`.

## Validate

```bash
make verify
```
