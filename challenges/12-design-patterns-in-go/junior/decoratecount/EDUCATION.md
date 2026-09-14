# Reader Decorators

## Intuition

Readers are harder to decorate than writers because their contract is looser: a
`Read` may return fewer bytes than requested, may return data *and* an error, and
returns `io.EOF` as a normal end-of-stream signal. A decorator's job is to leave all
of that intact and add exactly one thing.

`LimitedReader` shows the standard technique for enforcing a budget: shorten the
buffer you pass down. Trimming the result afterwards would mean the source already
consumed bytes you then throw away — invisible data loss on a stream you cannot
rewind.

## Approach

1. `CountingReader.Read` forwards, records `n` and the call, and returns both values as-is.
2. `LimitedReader.Read` returns `(0, io.EOF)` immediately when `N <= 0`.
3. Otherwise it caps `p` to the remaining budget with `p[:N]`.
4. It decrements `N` by the `n` the inner reader reported.

## Solution

```go
func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.R.Read(p)
	c.Bytes += int64(n)
	c.Reads++
	return n, err
}

func (l *LimitedReader) Read(p []byte) (int, error) {
	if l.N <= 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > l.N {
		p = p[:l.N]
	}
	n, err := l.R.Read(p)
	l.N -= int64(n)
	return n, err
}
```

## Walkthrough

`LimitedReader{N: 3}` over `"hello"`: `io.ReadAll` offers a 512-byte buffer, the
limit shortens it to 3, the source fills those three, and `N` drops to 0. The next
call short-circuits with `io.EOF`, so `ReadAll` stops with `"hel"` and no error —
`io.EOF` is how a stream ends normally, and `ReadAll` reports it as `nil`.

Stacked over a `CountingReader`, the same shortening means the counter only ever
sees five bytes: the limit is enforced on the way *down*, not on the way back.

## Pitfalls

- Translating `io.EOF` into `nil` or a custom error — `ReadAll` then loops forever
  or reports a failure that never happened.
- Reading into the full `p` and returning `p[:budget]`'s length: the source has
  already given away the extra bytes and they are gone.
- Decrementing `N` by `len(p)` instead of the returned `n`, which under-counts a
  short read and truncates the stream early.
- Reading the source when `N` is already zero: a socket read can block, and the
  test checks that no call is made.
- Value receivers, so the count and the budget update a copy.
- Assuming a reader that returns `n > 0` never also returns an error.
