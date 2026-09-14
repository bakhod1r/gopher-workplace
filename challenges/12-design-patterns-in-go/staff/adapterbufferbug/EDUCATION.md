# One Buffer, Every Caller

## Intuition

The scratch buffer is per-*call* state stored on a per-*process* object. Every
handler goroutine calls `Render` on the same `Adapter`, so every goroutine hands the
encoder the same 256 bytes, and the string is built from whatever happened to be
there when `string(a.buf[:n])` ran.

The corruption is length-dependent, which is why it looks so strange: a longer
record from another goroutine overwrites the start of the buffer, and the shorter
`n` then slices a mixture of both.

Note that the "optimisation" bought very little. A 256-byte array declared inside
`Render` costs nothing when it does not escape, and even when it does the allocation
is one small object per call — far cheaper than a mutex, and correct.

## Approach

1. Move the buffer into `Render` as a local.
2. Drop the struct field, so the `Adapter` becomes immutable and safely shareable.
3. Keep passing a 256-byte slice, so truncation behaviour is unchanged.

## Solution

```go
type Adapter struct {
	E Encoder
}

func (a *Adapter) Render(record string) string {
	var buf [256]byte
	n := a.E.Encode(buf[:], record)
	return string(buf[:n])
}
```

## Walkthrough

With the bug, 16 goroutines write into `a.buf` concurrently; the detector reports the
write/read pair, and the assertion catches worker 1 receiving 15 bytes of worker 15's
record. With a local array each goroutine encodes into its own frame, and the shared
`Adapter` is then read-only — no synchronisation needed at all.

Truncation is unaffected: `buf[:]` is still 256 bytes, so `UpperEncoder`'s `copy`
still stops there and a 300-byte record still yields 256.

## Pitfalls

- Adding a `sync.Mutex` around the shared buffer: correct, and it serialises every
  render in the process to protect state that did not need to exist.
- Switching to `sync.Pool` for the buffer — defensible under real allocation
  pressure, and far more machinery than a stack array needs.
- Making `Render` a value receiver and assuming that copies the array — it does, but
  the encoder is still handed `a.buf[:]` from a copy whose lifetime is the call, which
  works by accident and hides the intent.
- Sizing the local buffer from `len(record)`, quietly changing the truncation contract.
- Concluding the adapter is fine because every single-goroutine test passes.
