# Rows to io.WriterTo

## Intuition

`io.WriterTo` inverts the usual direction: instead of the consumer pulling bytes,
the source pushes them. That suits a `Rows` perfectly — it already only knows how to
walk forwards — and it lets `io.Copy` skip allocating a transfer buffer.

The accounting is the part worth care. `WriteTo` returns `int64` because the caller
uses it to know how much of the stream landed, so the count has to come from the
writer's own reports, and the walk has to stop at the first failure: a `Rows` cannot
be rewound, so a row consumed after a failed write is a row nobody will ever see.

`Reader` then needs no knowledge of rows at all. It renders once into a buffer via
`WriteTo` and becomes a plain byte source.

## Approach

1. `WriteTo`: return early on a nil `Rows`.
2. Loop `Next`, write `row + "\n"`, add the reported `n` to the total.
3. Return on any error; convert a short write with no error into `io.ErrShortWrite`.
4. `Read`: on first call, render into `r.buf` with `WriteTo` into a `bytes.Buffer`;
   then `copy` out of `r.buf` and reslice, reporting `io.EOF` when empty.

## Solution

```go
func (d Dump) WriteTo(w io.Writer) (int64, error) {
	if d.R == nil {
		return 0, nil
	}
	var total int64
	for {
		row, ok := d.R.Next()
		if !ok {
			return total, nil
		}
		line := row + "\n"
		n, err := io.WriteString(w, line)
		total += int64(n)
		if err != nil {
			return total, err
		}
		if n < len(line) {
			return total, io.ErrShortWrite
		}
	}
}

func (r *Reader) Read(p []byte) (int, error) {
	if !r.done {
		var buf bytes.Buffer
		if _, err := r.D.WriteTo(&buf); err != nil {
			return 0, err
		}
		r.buf = buf.Bytes()
		r.done = true
	}
	if len(r.buf) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}
```

## Walkthrough

The short-write test uses a writer that accepts three bytes in total. `"aa\n"` fits
exactly; `"bb\n"` gets one byte and reports `io.ErrShortWrite`. `WriteTo` returns
`4` — three plus the one that landed — which matches what the writer actually holds,
and stops rather than pulling the next row into a writer that cannot take it.

`TestReaderRendersOnce` checks the other half: two full `ReadAll` passes consume the
`Rows` exactly twice-over-once — `rows.i` stays at 2, because the second pass reads
from the rendered buffer and never touches the result set.

## Pitfalls

- Adding `len(line)` to the total instead of the returned `n`, over-reporting on a
  short write.
- Continuing the loop after an error and consuming rows that are then dropped.
- Returning `(0, err)` on failure: the caller loses the count of what did land.
- Rendering in `Reader.Read` on every call, walking an already-exhausted `Rows` and
  producing an empty second read.
- Forgetting that an empty row still contributes its `"\n"`.
- Using `fmt.Fprintln(w, row)`, which is fine for the bytes but hides the `n`
  bookkeeping the contract needs.
