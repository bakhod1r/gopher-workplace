# Chunk Source to io.Reader

## Intuition

The two protocols disagree about who chooses the size. `Source` decides — it hands
over a whole chunk. `io.Reader`'s caller decides — it offers a buffer. The adapter
absorbs the difference by keeping the unserved tail of the current chunk, so each
`Read` can hand over exactly as much as fits.

`io.EOF` then has a precise meaning: the source said "no more" *and* the tail is
empty. Reporting it while bytes are still buffered would truncate; reporting
`(0, nil)` instead of `io.EOF` would spin `io.ReadAll` forever.

## Approach

1. If `rest` is empty, pull chunks until one is non-empty or the source is done.
2. If the source is done and `rest` is empty, return `(0, io.EOF)`.
3. `copy` from `rest` into `p`, drop what was copied, return `n`.
4. Handle `len(p) == 0` before any of that: nothing to do, no error.

## Solution

```go
func NewReader(s Source) *ReaderAdapter { return &ReaderAdapter{S: s} }

func (r *ReaderAdapter) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for r.rest == "" {
		if r.done {
			return 0, io.EOF
		}
		chunk, ok := r.S.Next()
		if !ok {
			r.done = true
			return 0, io.EOF
		}
		r.rest = chunk
	}
	n := copy(p, r.rest)
	r.rest = r.rest[n:]
	return n, nil
}
```

## Walkthrough

Reading `["hello", "world"]` into a 3-byte buffer: the first call pulls `"hello"`,
copies `"hel"`, and keeps `"lo"`. The second serves `"lo"` from the tail without
touching the source. The third finds the tail empty, pulls `"world"`, and so on.
The source is asked for a chunk exactly twice — the buffer size never leaks into it.

The `for` loop rather than an `if` is what skips empty chunks: an empty string
leaves `rest` empty, so the loop pulls again instead of misreporting EOF.

## Pitfalls

- Returning `(0, nil)` when a chunk turns out to be empty — `io.ReadAll` treats no
  progress and no error as a reason to call again, forever.
- Dropping the remainder when `len(p) < len(chunk)`: silent data loss that only
  shows up with small buffers.
- Trying to fill `p` completely by pulling several chunks: legal, but it makes the
  loop and the EOF condition harder, and short reads are already allowed.
- Forgetting `r.done`, so an exhausted source is polled again on every later `Read`.
- `r.rest = r.rest[n:]` omitted, which re-serves the same bytes forever.
