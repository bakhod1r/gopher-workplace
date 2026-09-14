# The Decorator That Swallows Flush

## Intuition

A decorator implements the interface it wraps — but the wrapped value usually
implements *more* than that interface. `bufio.Writer` is an `io.Writer` and a
flusher; a `Counter` that only forwards `Write` turns it into just a writer, and the
buffered tail has no way out.

Here the forwarding was attempted. `if _, ok := c.W.(Flusher); ok` asks the right
question and throws away the answer: the branch proves a flusher exists and then
returns `nil` without calling it. Both paths return `nil`, so the method is a
no-op that reads like a delegation.

The data loss is quiet and size-dependent: everything except the final partial
buffer has already been written by earlier `Write` calls, so small payloads — and
payloads that happen to be a whole number of buffers — look perfect.

## Approach

1. Bind the asserted value, not the blank identifier.
2. Return what its `Flush` returns, so write errors surface.
3. Keep the non-flusher path returning `nil`.

## Solution

```go
func (c *Counter) Flush() error {
	if f, ok := c.W.(Flusher); ok {
		return f.Flush()
	}
	return nil
}
```

## Walkthrough

The graded test writes in 100-byte chunks through a 4096-byte buffer. Complete
buffers are pushed out by `bufio` as they fill; the remainder — 6 bytes in the 4 KiB
case — sits in the buffer until someone flushes. With the bug nobody does, so the
file ends up short by an amount that depends on how the payload size divides into
the buffer size. That is exactly the "missing the last few bytes, varying per run"
report.

Forwarding the error matters as much as forwarding the call: `bufio.Writer.Flush` is
where a failing underlying `Write` finally shows up, and a decorator that returns
`nil` there converts a hard failure into a truncated file.

## Pitfalls

- Wrapping a writer in a decorator at all when the caller needs `Close`, `ReadFrom`,
  or `Seek`: each capability must be forwarded explicitly, or the wrapper is a downgrade.
- Returning an error when the wrapped writer is not a flusher — `Flush` on an
  unbuffered writer is a legitimate no-op.
- Calling `Flush` from inside `Write` "to be safe", which defeats buffering entirely.
- Declaring `var _ Flusher = (*Counter)(nil)` and concluding the behaviour is right:
  satisfying the interface says nothing about forwarding.
- Testing with a payload that is an exact multiple of the buffer size, where nothing
  is ever left behind.
