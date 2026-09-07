# Commit Watermark

## Intuition

`atomic.Value` is a box for arbitrary values, and the box is an interface. Every `Store(int64)` converts a machine word into an interface, and that conversion needs somewhere to keep the word — the heap, for anything outside the runtime's tiny cached-integer range. Correct, atomic, and one allocation per appended record.

## Approach

1. Note the field type: `atomic.Value` holds `any`.
2. The value being stored is a single `int64`.
3. Use `atomic.Int64`, whose `Store`/`Load` operate on the word directly, and drop the nil check and type assertion.

## Solution

```go
type Watermark struct {
	// CHANGE CODE BELOW THIS LINE
	offset atomic.Int64
}

func (w *Watermark) Set(offset int64) {
	w.offset.Store(offset)
}

func (w *Watermark) Get() int64 {
	return w.offset.Load()
}

// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

`AllocsPerRun` pins the difference: the boxed version allocates once per `Set` for offsets above the cached-integer range, so a log doing 200k appends a second produces 200k garbage objects a second, purely to publish a number. `atomic.Int64` stores the 8 bytes in place — zero allocations, no `any`, no type assertion — and the zero value is already 0, so the "nothing published yet" case needs no special handling. The concurrency guarantees are identical; only the machinery underneath changes.

## Pitfalls

- Keeping `atomic.Value` and storing a `*int64` instead: the pointer is a fresh allocation per update as well.
- Assuming small values are free: the runtime caches only a narrow range of small integers, so the behaviour changes with the data.
- `atomic.Value` also panics if a later `Store` has a different concrete type — a footgun the typed atomics remove entirely.
- Reaching for a mutex to avoid the box: correct, and now the replication loop contends with every append.
