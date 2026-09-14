# Resetting before reuse

## Intuition

Two opposite requirements meet in one line. The contents must go, because they
belong to the previous caller; the capacity must stay, because it is the entire
reason the pool exists. `b.Data = b.Data[:0]` is the expression that does both:
length zero, same backing array.

For the other fields there is a trick worth internalising: rather than clearing
them one by one — a list that goes stale the moment somebody adds a field —
overwrite the whole struct with its zero value and put the saved slice back.
Adding a field then resets for free.

## Approach

1. `Reset`: `data := b.Data[:0]; *b = Buffer{Data: data}`.
2. `Get`: if `len(p.free) > 0`, pop the last element (LIFO), nil out the popped
   slot so the pool stops referencing it, shrink `p.free`, return it. Otherwise
   `p.created++` and return `&Buffer{}`.
3. `Put`: return early on nil; otherwise `b.Reset()` then `p.free = append(p.free, b)`.
4. `WithBuffer`: `b := p.Get(); defer p.Put(b); fn(b)`.

## Solution

```go
func (b *Buffer) Reset() {
	data := b.Data[:0]
	*b = Buffer{Data: data}
}

func (p *Pool) Get() *Buffer {
	if n := len(p.free); n > 0 {
		b := p.free[n-1]
		p.free[n-1] = nil
		p.free = p.free[:n-1]
		return b
	}
	p.created++
	return &Buffer{}
}

func (p *Pool) Put(b *Buffer) {
	if b == nil {
		return
	}
	b.Reset()
	p.free = append(p.free, b)
}

func (p *Pool) WithBuffer(fn func(b *Buffer)) {
	b := p.Get()
	defer p.Put(b)
	fn(b)
}
```

## Walkthrough

`TestReuseKeepsCapacityAcrossTheCycle` appends 1024 bytes, notes the grown
capacity, returns the buffer and takes it back. `Reset` only moved the length, so
the same 1024-byte array comes back — the second caller writes into memory the
first one paid to allocate. That is the whole economics of the pool in one test.

`TestWithBufferReturnsOnPanic` is why `Put` is deferred and not called after
`fn(b)`. The panic unwinds through `WithBuffer`, the deferred `Put` still runs, and
the pool ends with one idle buffer. Without the `defer`, every panicking request
permanently removes a buffer from circulation, and `Created` climbs under exactly
the load the pool was added for.

Nil-ing `p.free[n-1]` before shrinking matters for a different reason than the
reset: the slice keeps its backing array, so a live pointer left in the truncated
region keeps that buffer reachable and un-collectable even after the pool has
handed it away.

## Pitfalls

- `b.Data = nil` in `Reset`: contents gone, capacity gone, pool pointless.
- `b.Data = make([]byte, 0, cap(b.Data))`: allocates a fresh array every reset —
  the same pointlessness, better disguised.
- Clearing `Data` and `Owner` but leaving `Tags` — the map is shared with the next
  caller, who now sees and can mutate the previous request's tags.
- Resetting in `Get` *and* in `Put` and calling that "belt and braces": harmless
  here, but it hides which one the contract actually promises.
- Popping from the front (`p.free[0]`) — FIFO, which cycles through every buffer
  and defeats cache locality; the test pins LIFO.
- Forgetting the nil check in `Put`, so `Get` later returns a nil `*Buffer`.
- `fn(b)` followed by `p.Put(b)` without `defer`, which loses the buffer on panic.
