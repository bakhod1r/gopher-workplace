# Bounded Database Connection Pool

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

A service must never open more database connections than the database will accept — exceeding the limit does not slow you down, it takes the database out. So the pool is hard-bounded: it dials lazily up to `max`, reuses whatever is checked in, and makes a caller that arrives when everything is checked out *wait* rather than open connection `max+1`.

The subtlety is that dialling is slow. Holding the pool's mutex across a dial would serialise every checkout in the service behind one TCP handshake. The pool has to reserve the slot under the lock, release it, dial, and then reacquire — which means every fact it read before the dial may be stale afterwards.

## Task

Implement the exported function(s) in [connpool.go](connpool.go) so that:

1. `NewPool` clamps a non-positive `max` to 1 and attaches the `Cond` to the pool's own mutex.
2. `Get` loops: return `nil, false` if closed; pop and return an idle connection if there is one; if `open < max`, reserve the slot (`open++`), take an id from `dials`, **unlock, dial, relock**, and — re-checking `closed` on the way back — return the connection; otherwise `Wait`.
3. `Put` ignores a nil connection, drops it and gives back the slot if the pool is closed, otherwise appends to `idle` and `Signal`s one waiter.
4. `Close` is idempotent: mark closed, give back the slots the idle connections held, drop them, and `Broadcast`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  p := NewPool(4, d); c, ok := p.Get(); p.Put(c); p.Idle()
Output: a connection with ok == true, then Idle() == 1
```

**Example 2:**

```
Input:  p := NewPool(4, d); 20 × { c, _ := p.Get(); p.Put(c) }; p.Dials()
Output: 1   // the same connection is reused every time
```

**Example 3:**

```
Input:  p := NewPool(2, d); p.Close(); p.Get()
Output: nil, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reserve, then work** | Increment `open` *before* unlocking, so the slot is claimed while you dial into it. |
| 2 | **Re-check after relocking** | Everything you knew before `Unlock` may be false after `Lock` — `closed` especially. |
| 3 | **sync.Cond** | `Wait` for a returned connection; `Signal` on `Put`, `Broadcast` on `Close`. |
| 4 | **Signal vs Broadcast** | One connection back means one waiter can proceed; shutdown means all of them can. |
| 5 | **Bounded resources** | The invariant `open <= max` must hold at every instant, including mid-dial. |

## Hint

The whole method body is one `for` loop with four branches, and `Wait` is the last of them. Reserving the slot with `p.open++` before you unlock is what makes the bound hold while the dial is in flight — a check that only counts *finished* connections lets `max` goroutines dial simultaneously and then a few more slip in.

## Validate

```bash
make verify
go test -race ./...
```
