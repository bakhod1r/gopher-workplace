# Connection Token Pool

## Intuition

Using a buffered channel as a semaphore is idiomatic precisely because the accounting is impossible to fudge: the tokens in the channel *are* the free connections. There is no counter that can drift out of step with reality.

The flip side is that a token which is not sent back is simply gone. Nothing notices. There is no finaliser, no leak detector, no error — the pool is just permanently one connection smaller, and every subsequent borrow is that little bit more likely to block.

What makes this class of bug genuinely dangerous is that the leak is **correlated with failure**. Errors do not arrive uniformly; they arrive in bursts, when the database is struggling. A pool of four that loses a token per error is empty after four failed queries, and from then on every caller blocks forever — the service is down, the database has recovered, and the logs show only the original timeouts. `defer` exists to make this impossible to get wrong: register the release the moment you acquire, and it runs on the success return, the error return, and a panic unwinding through the frame.

## Approach

1. Acquire the token as before: `c := <-p.tokens`.
2. Immediately register the release: `defer func() { p.tokens <- c }()`.
3. Run `f(c)` and return its error directly. The deferred send executes after the return value is set, so the caller's error is untouched.
4. The send can never block: the buffer has room for exactly the tokens that were taken out of it, and this goroutine holds one of them.

## Solution

```go
// Package dbtokenpool — Gopher Workplace challenge.
package dbtokenpool

// Conn is a leased database connection.
type Conn struct {
	ID int
}

// Pool lends out a fixed set of database connections. The tokens channel *is*
// the pool: a connection is held by whoever took it out of the channel, and
// putting it back is what makes it available to the next caller.
type Pool struct {
	tokens chan Conn
	size   int
}

// NewPool returns a Pool holding size connections. A size below one collapses
// to one.
//
// Examples:
//
//	NewPool(4).Available() => 4
//	NewPool(0).Available() => 1
func NewPool(size int) *Pool {
	if size < 1 {
		size = 1
	}
	p := &Pool{tokens: make(chan Conn, size), size: size}
	for i := 0; i < size; i++ {
		p.tokens <- Conn{ID: i}
	}
	return p
}

// With borrows a connection, runs f with it, and returns it to the pool. The
// connection must go back whatever f does — a query that fails is the normal
// case, not an exceptional one, and a pool that shrinks on every error is a
// pool that stops working during exactly the incident that caused the errors.
//
// Examples:
//
//	p.With(func(Conn) error { return nil })      => nil, connection returned
//	p.With(func(Conn) error { return errQuery }) => errQuery, connection returned
func (p *Pool) With(f func(Conn) error) error {
	c := <-p.tokens

	defer func() { p.tokens <- c }()
	return f(c)
}

// Available reports how many connections are currently idle in the pool.
func (p *Pool) Available() int { return len(p.tokens) }

// Size reports the pool's capacity.
func (p *Pool) Size() int { return p.size }
```

## Walkthrough

- `single_success` passes under the planted code — the release statement is reached, the token goes back. That row is why the bug ships.
- `single_failure` is the minimal reproduction: one failing query on a pool of two, and `Available()` comes back 1 instead of 2. No concurrency, no timing, just a value that was never sent back.
- `size_one_repeated_failures` shows the escalation. The first failure empties a pool of one; the second call blocks forever on `<-p.tokens`. `withinDeadline` runs each borrow in a goroutine behind a timeout, so the test reports "With blocked — the pool has 0 of 1 connections left" instead of hanging.
- `TestPoolSurvivesAnOutage` is the production story in miniature: 500 consecutive failures, then a success. The pool must be at full capacity throughout, which only holds if the release is unconditional.
- `TestPanicStillReturnsTheConnection` covers the third exit path. A `defer` releases while the stack unwinds; an explicit send placed after `f` does not, so a driver panic would cost a connection even in code that handles errors correctly.
- `TestConcurrentBorrowersUnderErrors` runs 6,400 queries, a third of them failing, through a pool of four. It records the peak number of connections in use to confirm the pool still bounds concurrency, and reports the deadlock with a count of completed queries if tokens have gone missing.

## Pitfalls

- **Returning early on error without releasing.** The planted defect: one lost token per failed query, and the pool empties fastest during an incident.
- **Putting the release after `f(c)` without `defer`.** Correct for errors, still wrong for panics — and it reintroduces the same class of bug the moment somebody adds another `return`.
- **`defer p.tokens <- c`.** Not valid Go: `defer` takes a function call, so the send needs wrapping in a closure.
- **Deferring before acquiring.** Registering the release above `c := <-p.tokens` sends a zero-valued `Conn` the pool never issued, inflating the pool past its capacity.
- **Recreating the token instead of returning it** (`p.tokens <- Conn{}`). The count is right and the identity is wrong; any per-connection state is lost.
- **"Discarding a connection that errored, on purpose."** A reasonable policy — but then it must be replaced, or the pool must be documented as shrinking. Silent shrinkage is neither.
- **Tracking availability with a separate counter.** Two sources of truth that drift; the channel's length is already the answer.
