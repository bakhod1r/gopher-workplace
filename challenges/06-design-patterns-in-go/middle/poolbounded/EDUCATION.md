# A bounded pool

## Intuition

The free list, the capacity limit and the waiting queue are the same object: a
buffered channel of capacity `size`, pre-filled with the conns. Receiving takes
one out of circulation; sending puts it back; an empty channel blocks the taker,
which is precisely the backpressure the pool exists to apply. No mutex, no
condition variable, no counter to keep in sync.

`Get` then has three things to watch — a conn arriving, the caller giving up, the
pool shutting down — and `select` watches all three in one statement. Note the
order of the guard for a cancelled context: `select` picks randomly among ready
cases, so with a conn available *and* the context already cancelled either answer
is legal. The tests only demand cancellation win when there is nothing to take.

## Approach

1. `New`: guard `size < 1`; build `free := make(chan *Conn, size)` and send
   `factory(i)` for `i` in 1..size; return the pool with `closed: make(chan struct{})`.
2. `Available`: `len(p.free)`.
3. `TryGet`: `select` receiving from `p.free`, with a `default` returning
   `nil, false`.
4. `Get`: `select` over `<-p.free` (return it), `<-p.closed` (`nil, ErrClosed`),
   and `<-ctx.Done()` (`nil, ctx.Err()`).
5. `Put`: nil check; `select` on `<-p.closed` marking `c.Closed = true` and
   returning; otherwise `p.free <- c`, which cannot block because the pool owns
   exactly `size` conns.
6. `Close`: inside `p.once.Do`, `close(p.closed)`, then drain `p.free` with a
   `for` + `select`/`default` loop, marking each conn `Closed`.

## Solution

```go
func New(size int, factory func(id int) *Conn) (*Pool, error) {
	if size < 1 {
		return nil, ErrBadSize
	}
	p := &Pool{
		free:   make(chan *Conn, size),
		size:   size,
		closed: make(chan struct{}),
	}
	for id := 1; id <= size; id++ {
		p.free <- factory(id)
	}
	return p, nil
}

func (p *Pool) Available() int { return len(p.free) }

func (p *Pool) TryGet() (*Conn, bool) {
	select {
	case c := <-p.free:
		return c, true
	default:
		return nil, false
	}
}

func (p *Pool) Get(ctx context.Context) (*Conn, error) {
	select {
	case c := <-p.free:
		return c, nil
	case <-p.closed:
		return nil, ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *Pool) Put(c *Conn) {
	if c == nil {
		return
	}
	select {
	case <-p.closed:
		c.Closed = true
	default:
		p.free <- c
	}
}

func (p *Pool) Close() {
	p.once.Do(func() {
		close(p.closed)
		for {
			select {
			case c := <-p.free:
				c.Closed = true
			default:
				return
			}
		}
	})
}
```

## Walkthrough

`TestGetBlocksUntilPut`: the pool of one is empty, so the waiting goroutine parks
inside `select` on all three channels. `Put(held)` sends the conn into `free`,
which makes the first case ready and hands that exact pointer to the waiter. No
new conn was built — the ceiling held.

`TestCloseWakesWaiters` uses the other case. The waiter is parked on the same
`select`; `close(p.closed)` makes every receive on it succeed immediately and
forever, so the waiter returns `ErrClosed` rather than hanging until some conn
that will never come back arrives.

`TestPutAfterCloseClosesTheConn` covers the conn that was out on loan during
shutdown. `Close` could not reach it — it was not in the channel — so `Put` checks
`closed` first and closes the conn instead of parking it. Without that check the
pool ends up holding a live conn nobody will ever take, and `Available` reports 1
for a closed pool.

## Pitfalls

- Allocating a new conn when `free` is empty: every test still passes except the
  ceiling ones, and production quietly loses the bound.
- Using an unbuffered channel: `New` deadlocks on the first fill.
- Tracking `available` in an `int` next to the channel — two sources of truth,
  and the counter drifts under concurrency.
- Omitting `ctx.Done()` from the `select`, so a caller's timeout cannot interrupt
  the wait.
- Returning a conn *and* an error from `Get`; the contract is `nil` on error, and
  a caller that ignores the error would otherwise use a conn it never got.
- `close(p.free)` at shutdown: a later `Put` then sends on a closed channel and
  panics. Close the separate `closed` channel instead.
- `Close` without `sync.Once`: a second call panics on `close` of a closed channel.
- Draining `free` with `for c := range p.free` — it never ends, because `free` is
  never closed.
