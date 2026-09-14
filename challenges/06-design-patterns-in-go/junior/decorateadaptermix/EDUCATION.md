# Making It Fit, Then Adding to It

## Intuition

`io.Reader` is a *pull* interface with a caller-chosen buffer, and `Chunks` is a
*push* source with fixed-size pieces. The adapter's whole job is absorbing that
mismatch, and the field that does it is `rest`: whatever a part had left over
after the caller's buffer filled up.

Once the source is an `io.Reader`, decorating it is almost free. A decorator is a
reader that holds a reader: it delegates the `Read`, does something with the
result, and returns the same `(n, err)` — so it can wrap the adapter, a
`strings.Reader`, or another decorator, without knowing which.

## Approach

1. `Read`: if `r.rest` is empty, call `r.src.Next()` in a loop until it returns a
   non-empty part (skipping empty ones) or reports exhaustion — then
   `return 0, io.EOF`. Otherwise `n := copy(p, r.rest)`, `r.rest = r.rest[n:]`,
   `return n, nil`.
2. `CountingReader`: a small struct (or a `readerFunc`) that calls
   `r.Read(p)`, adds `n` to `*count`, and returns both results unchanged.
3. `UpperReader`: same shape, but walk `p[:n]` and uppercase `'a'`–`'z'` in place.
4. `ReadString`: `io.ReadAll` and convert.

The file already provides `readerFunc`, which turns a closure into an
`io.Reader` — that keeps each decorator to three lines instead of a struct.

## Solution

```go
func (r *chunkReader) Read(p []byte) (int, error) {
	for r.rest == "" {
		part, ok := r.src.Next()
		if !ok {
			return 0, io.EOF
		}
		r.rest = part
	}
	n := copy(p, r.rest)
	r.rest = r.rest[n:]
	return n, nil
}

func CountingReader(r io.Reader, n *int) io.Reader {
	return readerFunc(func(p []byte) (int, error) {
		read, err := r.Read(p)
		*n += read
		return read, err
	})
}

func UpperReader(r io.Reader) io.Reader {
	return readerFunc(func(p []byte) (int, error) {
		n, err := r.Read(p)
		for i := range n {
			if p[i] >= 'a' && p[i] <= 'z' {
				p[i] -= 'a' - 'A'
			}
		}
		return n, err
	})
}

func ReadString(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	return string(b), err
}
```

## Walkthrough

Reading `"hello"` through a 2-byte buffer: the first `Read` finds `rest` empty,
pulls the part, copies 2 bytes and keeps `"llo"`. The next two calls serve from
`rest` without touching the source, and the fourth finds `rest` empty, gets `false`
from `Next`, and reports EOF. Nothing was lost, and the caller's buffer size never
had to match anything.

The `for r.rest == ""` loop — rather than an `if` — is what skips empty parts.
With an `if`, a `""` part would produce a `(0, nil)` read, which is legal and
useless: `io.ReadAll` would spin.

`TestDecoratorsWorkOnAnyReader` is the payoff of the two patterns meeting.
`UpperReader(strings.NewReader("plain"))` works because the decorator depends on
the interface, not on the adapter — and the adapter is what let the chunk source
join that world in the first place.

## Pitfalls

- Returning `(0, nil)` at the end instead of `io.EOF`: `io.ReadAll` loops forever.
- Truncating a part that does not fit the buffer — losing everything past `len(p)`.
- Ignoring `copy`'s return value and assuming the whole part was written.
- Reporting EOF only once and then `(0, nil)`: EOF must be sticky.
- Uppercasing all of `p` rather than `p[:n]`, corrupting bytes the reader did not
  write.
- Dropping the error from the wrapped `Read` in a decorator — EOF is an error
  value, and swallowing it hangs the caller.
- Counting `len(p)` instead of `n` in `CountingReader`: that counts buffer space,
  not bytes.
