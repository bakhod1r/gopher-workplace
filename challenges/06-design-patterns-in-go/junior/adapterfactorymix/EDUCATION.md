# Pick a Format, Fit a Sink

## Intuition

The factory is a lookup that returns behaviour. Its only interesting decision is
what to do with a name it does not know: returning an error rather than a default
is what makes a misspelled config value fail loudly at the moment it is read.

The adapter is where a stream meets a record API. Bytes arrive in arbitrary
chunks — `io.Copy` picks its own buffer size — so "one line" is not a unit the
caller controls. `pending` holds the part of a line that has not met its newline
yet, and `Close` is the only thing that can decide a trailing fragment is
finished.

## Approach

1. `NewEncoder`: a `switch` on the format returning `EncoderFunc` closures. CSV and
   TSV differ only in the field separator, so a small helper that takes the
   separator covers both; `list` joins fields with `"\n"` and rows with `"\n\n"`.
2. `Write`: append `p` to `w.pending`, then repeatedly find the first `'\n'`,
   hand `w.pending[:i]` to the sink, and drop through it. Return `len(p), nil`.
3. `Close`: if `len(w.pending) > 0`, write it as a line and clear it. Clearing is
   what makes a second `Close` a no-op.
4. `WriteRows`: `NewEncoder` first — returning its error before touching the sink —
   then `AsWriter`, one `io.WriteString`, and `Close`.

## Solution

```go
func NewEncoder(format string) (Encoder, error) {
	joinWith := func(sep string) Encoder {
		return EncoderFunc(func(rows [][]string) string {
			lines := make([]string, 0, len(rows))
			for _, row := range rows {
				lines = append(lines, strings.Join(row, sep))
			}
			return strings.Join(lines, "\n")
		})
	}

	switch format {
	case "csv":
		return joinWith(","), nil
	case "tsv":
		return joinWith("\t"), nil
	case "list":
		return EncoderFunc(func(rows [][]string) string {
			blocks := make([]string, 0, len(rows))
			for _, row := range rows {
				blocks = append(blocks, strings.Join(row, "\n"))
			}
			return strings.Join(blocks, "\n\n")
		}), nil
	default:
		return nil, ErrUnknownFormat
	}
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.pending = append(w.pending, p...)
	for {
		i := bytes.IndexByte(w.pending, '\n')
		if i < 0 {
			break
		}
		w.sink.WriteLine(string(w.pending[:i]))
		w.pending = w.pending[i+1:]
	}
	return len(p), nil
}

func (w *lineWriter) Close() error {
	if len(w.pending) > 0 {
		w.sink.WriteLine(string(w.pending))
		w.pending = nil
	}
	return nil
}

func WriteRows(s *Sink, format string, rows [][]string) error {
	enc, err := NewEncoder(format)
	if err != nil {
		return err
	}

	w := AsWriter(s)
	if _, err := io.WriteString(w, enc.Encode(rows)); err != nil {
		return err
	}
	return w.Close()
}
```

## Walkthrough

`w.Write([]byte("ab"))` finds no newline, so nothing reaches the sink and
`pending` holds `"ab"` — while still reporting 2 bytes written, because the
caller's bytes *were* accepted. The next `Write("cd\nef")` appends, finds the
newline at index 4, emits `"abcd"`, and keeps `"ef"`. The record boundary was
reassembled across two calls the caller knew nothing about.

`TestBlankLinesSurvive` is why the loop emits `w.pending[:i]` even when `i == 0`.
An empty line between two newlines is a line — and the `list` format depends on it
to separate rows.

`TestWriteRowsUnknownFormatWritesNothing` is the ordering rule. Encoding is pure,
writing is a side effect, and resolving the format is the only step that can fail —
so it goes first, and a bad config value cannot leave half an export in the sink.

## Pitfalls

- Returning a default encoder for an unknown format: the export succeeds in the
  wrong format and nobody is told.
- Returning `len(w.pending)` or the number of *emitted* bytes from `Write`; the
  contract is `len(p)`.
- Emitting the tail from `Write` instead of `Close`, which turns every partial
  chunk into a spurious line.
- Forgetting to clear `pending` in `Close`, so a second `Close` duplicates the
  last line.
- Using `strings.Split(string(p), "\n")` per call and writing every piece — the
  fragment at the end is not a line yet.
- Writing to the sink *before* checking the format, leaving a half-written export
  behind an error return.
- Keeping `pending` as a `string` and concatenating: correct, but it copies the
  whole buffer on every write.
