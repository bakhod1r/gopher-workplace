# Payload Scratch

## Intuition

A pooled slice has two numbers, and they mean opposite things for recycling. Capacity is the thing worth keeping — that is the allocation you avoided. Length is the thing that must go, because `append` writes after the last element, and the last element belongs to somebody else's audit record.

`buf[:0]` is the one expression that keeps the first and discards the second. Skip it and the second record is `evt-0;evt-1;` — two customers' events fused into one, which is a data-integrity incident rather than a formatting bug.

## Approach

1. `Get` the scratch slice from the pool.
2. Truncate it with `buf = buf[:0]` before appending anything.
3. Build the record, snapshot it into a string, and `Put` the (grown) slice back so the capacity is reused.
4. Take the string before returning the slice to the pool — after `Put`, it belongs to whoever gets it next.

## Solution

```go
func (e *Encoder) Encode(fields []string) string {
	buf := e.pool.Get().([]byte)
	buf = buf[:0]
	for _, f := range fields {
		buf = append(buf, f...)
		buf = append(buf, ';')
	}
	out := string(buf)
	e.pool.Put(buf)
	return out
}
```

## Walkthrough

- Each table case builds a fresh `Encoder`, so the pool is empty, `New` runs, and `len(buf)` is already 0 — every one of them passes with the bug.
- `TestSuccessiveRecordsAreIndependent` encodes 200 records through one encoder: record 1 leaves `evt-0;` in the slice, record 2 appends to it, and the assertion names the cause.
- `TestConcurrentEncoders` keeps 16 goroutines cycling objects through the pool so the recycled path is hit from several Ps.
- `string(buf)` copies the bytes, which is what makes it safe to `Put` the slice immediately afterwards.

## Pitfalls

- Truncating in `Put` rather than `Get`: it only works if every return path remembers, and a `defer` added later will not.
- `e.pool.Put(buf[:0])` *and* reading `buf` afterwards — the object is back in the pool while you still hold a reference to its array.
- Putting back a slice that a huge record grew to megabytes; production pools usually drop oversized buffers instead of retaining them forever.
- Returning `buf` itself instead of `string(buf)`: the caller then holds a slice the pool is about to hand to somebody else.
