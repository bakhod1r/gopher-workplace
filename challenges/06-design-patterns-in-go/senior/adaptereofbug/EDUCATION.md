# The Stream That Never Ends

## Intuition

The two protocols signal exhaustion differently. `Frames` says it with `ok == false`;
`io.Reader` says it with the error value `io.EOF`. Translating the *data* is only
half the adapter's job — the termination signal has to be translated as well.

`(0, nil)` is a legal `Read` result meaning "nothing right now, ask again". That is
precisely what `io.ReadAll` and `io.Copy` do, forever, at full speed.

## Approach

1. When `Next` reports no more frames and nothing is buffered, return `io.EOF`.
2. Nothing else needs to change: the buffered-tail logic already reports data first,
   so `io.EOF` is only reached once everything has been handed over.

## Solution

```go
frame, ok := a.F.Next()
if !ok {
	return 0, io.EOF
}
```

The termination is naturally sticky: once `SliceFrames` is exhausted it keeps
returning `false`, so every later `Read` takes the same branch. An adapter over a
transport that is *not* idempotent at the end would need a `done` flag to guarantee
the same.

## Walkthrough

`NewAdapter(&SliceFrames{Data: []string{"a"}})`: the first `Read` copies `"a"` and
returns `(1, nil)`. The second finds `rest` empty, gets `ok == false`, and — with the
bug — returns `(0, nil)`. The caller sees no error and no data, so it tries again,
gets the same, and never stops. With `io.EOF` the loop terminates and `ReadAll`
returns the bytes it collected.

Note the test harness reads with a bounded loop instead of `io.ReadAll`: a reader
with this bug would hang the test process rather than fail it.

## Pitfalls

- Returning a custom `errors.New("end of frames")`: `io.ReadAll` stops, but it
  reports that as a real failure instead of a clean end.
- Wrapping it as `fmt.Errorf("frames: %w", io.EOF)` — `errors.Is` matches, but many
  readers compare `err == io.EOF` directly, and the standard library documents the
  bare value.
- Returning `io.EOF` together with the last bytes: legal for a reader, but then the
  buffered-tail path has to guarantee the tail really is empty.
- Setting a `done` flag but still returning `nil`, which changes nothing.
- "Fixing" the consumer with a retry limit instead of the adapter.
