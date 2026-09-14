# One Read Is Not a Record

## Intuition

`p.R.Read(buf)` is a request, not a guarantee. The reader may hand back one byte,
half the buffer, or everything — all with a nil error. The code treats "this single
call filled the buffer" as "a record arrived", so any reader that fragments its
output produces zero records, silently.

`strings.Reader` and `os.File` almost always fill the buffer, which is why the bug
survives every local test and only appears against a network socket.

`io.ReadFull` is the loop that turns a stream into fixed-size records: it keeps
reading until the buffer is full, and distinguishes the two end conditions —
`io.EOF` for "nothing at all was left", `io.ErrUnexpectedEOF` for "a partial record
was left".

## Approach

1. Replace the single `Read` with `io.ReadFull`.
2. Map `io.ErrUnexpectedEOF` to `io.EOF`, since a partial tail is a normal stop here.
3. Leave the rest: the `n == p.RecordSize` guard already prevents handing over a
   partial record, and the outer error handling already reports real failures.

## Solution

```go
n, err := io.ReadFull(p.R, buf)
if err == io.ErrUnexpectedEOF {
	err = io.EOF
}
if n == p.RecordSize {
	if perr := p.S.Put(buf); perr != nil {
		return count, perr
	}
	count++
}
```

## Walkthrough

With `iotest.OneByteReader` and `RecordSize: 2`, the buggy loop asks for 2 bytes,
receives 1, sees `n != 2`, and discards it — then does the same for every byte until
`io.EOF`. Six bytes in, zero records out, no error. `io.ReadFull` instead calls
`Read` twice per record and returns `n == 2`, so all three records reach the sink.

`"aabbc"` shows the tail rule: the third `ReadFull` gets one byte and returns
`io.ErrUnexpectedEOF`; `n != RecordSize` so nothing is handed over, and translating
the error ends the run cleanly with a count of 2.

## Pitfalls

- Looping manually with `Read` and forgetting that `n > 0` can accompany an error.
- Passing the partially filled `buf` to the sink, which corrupts the record with
  leftovers from the previous one — `buf` is reused.
- Letting `io.ErrUnexpectedEOF` reach the caller as a failure, so every stream whose
  length is not a multiple of `RecordSize` "fails".
- Treating `io.EOF` from `ReadFull` as an error: with a full record it never happens,
  and with none it is the normal end.
- Allocating a fresh `buf` per record to dodge the reuse hazard, and paying an
  allocation per record on a hot path.
- Concluding the pump is correct because the file-backed test passes.
