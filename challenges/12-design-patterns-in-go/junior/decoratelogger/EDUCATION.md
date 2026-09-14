# Writer Decorators

## Intuition

A decorator is a writer that happens to own another writer. Everything it does not
care about it forwards verbatim — including the error and the byte count, because
the caller is entitled to the truth about what actually landed.

`Prefixer` is the interesting half: it writes more bytes than it was given, so the
number it returns cannot be the number it wrote. `io.Writer` says `n` counts bytes
**from p**, so the prefix has to be subtracted back out.

## Approach

1. `Counter.Write` forwards, then records `n` and increments `Writes` before returning.
2. `Prefixer.Write` concatenates prefix and payload into one buffer, writes once,
   then converts the inner `n` back into "how much of `b` went out".
3. Clamp that conversion into `0..len(b)` so a short write cannot report nonsense.

## Solution

```go
func (c *Counter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.Bytes += int64(n)
	c.Writes++
	return n, err
}

func (p *Prefixer) Write(b []byte) (int, error) {
	buf := make([]byte, 0, len(p.Prefix)+len(b))
	buf = append(buf, p.Prefix...)
	buf = append(buf, b...)

	n, err := p.W.Write(buf)

	n -= len(p.Prefix)
	return min(max(n, 0), len(b)), err
}
```

## Walkthrough

`Prefixer{Prefix: "> "}.Write([]byte("hi"))` writes the four bytes `"> hi"` in one
call. The inner writer reports 4; subtracting the two-byte prefix gives 2, which is
exactly how much of `"hi"` made it. Reporting 4 would tell the caller more bytes
were written than it supplied, and `io.WriteString`-style loops would read past the
end of their own slice.

Stacking `Prefixer → Counter → buffer` shows why forwarding matters: the counter
sees four bytes because that is what its caller wrote, while the outermost writer
still reports two to the application.

## Pitfalls

- Returning `len(p)` from `Counter.Write` instead of the inner `n`, which hides
  short writes from everyone above.
- Swallowing the inner error, or "helpfully" retrying inside the decorator.
- Counting `len(p)` in `Bytes` rather than what was actually written.
- Two separate `Write` calls in `Prefixer` (prefix, then payload): another writer
  in the chain can then interleave between them, and the byte accounting gets harder.
- Value receivers on `Counter.Write` — the counts are then updated on a copy.
- Forgetting the clamp, so a short write reports a negative count.
