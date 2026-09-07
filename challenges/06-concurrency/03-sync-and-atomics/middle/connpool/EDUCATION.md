# Bounded Database Connection Pool

## Intuition

Two constraints pull in opposite directions. The bound (`open <= max`) wants everything under one lock. The latency (dialling is slow) wants the lock released while the slow thing happens.

The reconciliation is a *reservation*. Under the lock you do not dial — you increment `open`, which claims a slot that does not exist yet. Now the bound already accounts for the connection you are about to create, so it is safe to unlock and dial: no other goroutine can use that slot, and none can push `open` past `max`. When you come back, you own a real connection for a slot you already reserved.

The rest is standard `Cond` work, with one rule that matters more here than usual: after you relock, re-derive everything. The pool may have been closed while you were dialling.

## Approach

1. `NewPool`: clamp `max`, allocate, `p.cond = sync.NewCond(&p.mu)`.
2. `Get`: `Lock`/`defer Unlock`, then loop forever over four cases:
   - closed → `nil, false`;
   - `len(p.idle) > 0` → pop the last one and return it;
   - `p.open < p.max` → `p.open++`, `id := int(p.dials.Add(1))`, `Unlock`, `p.dial(id)`, `Lock`; if the pool closed meanwhile, give the slot back, `Broadcast`, and report closed; otherwise return the connection;
   - else `p.cond.Wait()` and go round again.
3. `Put`: nil check; if closed, `p.open--` and `Broadcast` (a slot freed after close may be what a shutdown waiter needs); otherwise append and `Signal`.
4. `Close`: idempotent guard, set `closed`, `p.open -= len(p.idle)`, `p.idle = nil`, `Broadcast`.

## Solution

```go
func NewPool(max int, dial func(id int) *Conn) *Pool {
	if max <= 0 {
		max = 1
	}
	p := &Pool{max: max, dial: dial}
	p.cond = sync.NewCond(&p.mu)
	return p
}

func (p *Pool) Get() (*Conn, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for {
		if p.closed {
			return nil, false
		}
		if n := len(p.idle); n > 0 {
			c := p.idle[n-1]
			p.idle = p.idle[:n-1]
			return c, true
		}
		if p.open < p.max {
			p.open++
			id := int(p.dials.Add(1))

			p.mu.Unlock()
			c := p.dial(id)
			p.mu.Lock()

			if p.closed {
				p.open--
				p.cond.Broadcast()
				return nil, false
			}
			return c, true
		}
		p.cond.Wait()
	}
}

func (p *Pool) Put(c *Conn) {
	if c == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		p.open--
		p.cond.Broadcast()
		return
	}
	p.idle = append(p.idle, c)
	p.cond.Signal()
}

func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	p.open -= len(p.idle)
	p.idle = nil
	p.cond.Broadcast()
}
```

## Walkthrough

Forty goroutines, `max = 4`, each doing twenty-five checkout/checkin cycles:

- The first four `Get` calls each find `idle` empty and `open < 4`. Each reserves a slot and dials — concurrently, because each released the mutex first. `Dials()` reaches 4.
- The fifth goroutine finds `idle` empty and `open == max`, so it `Wait`s. So do the remaining thirty-five.
- The first worker calls `Put`. The connection goes on `idle` and `Signal` wakes exactly one waiter, which loops, finds an idle connection, and takes it.
- From then on the pool is a pure hand-off: one thousand checkouts served by four connections, and `Dials()` never moves past 4. The test also tracks which connection ids are checked out, proving no connection is ever handed to two callers at once.

`Close` while callers wait: `Broadcast` wakes all sixteen, each re-tests the top of the loop, sees `closed`, and returns `nil, false`. A `Signal` here would leave fifteen goroutines parked for the lifetime of the process.

## Pitfalls

- **Dialling while holding the mutex.** Every checkout in the service now queues behind one handshake, and the pool is a global bottleneck rather than a concurrency aid.
- **Incrementing `open` *after* the dial.** During the dial `open` under-counts, so `max` goroutines can each pass the `open < max` check and the pool opens far more connections than the limit — the exact failure the database cannot survive.
- **Not re-checking `closed` after relocking.** You return a connection from a pool that has already shut down, and the slot leaks.
- **`if` instead of `for` in `Get`.** After a `Signal` the woken goroutine may still find `idle` empty (another caller got there first) and would return a nil connection.
- **`Signal` in `Close`.** The other waiters never wake; the test hits the timeout rather than failing.
- **Forgetting `p.open -= len(p.idle)` in `Close`.** The accounting keeps counting connections that were thrown away, and a pool that is later reopened refuses to dial.
- **Reading `p.open` or `p.idle` outside the lock** for a stats method. `Open()` and `Idle()` take the mutex for exactly this reason.
