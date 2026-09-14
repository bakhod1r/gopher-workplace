# Dead-Letter Ring Spool

## Intuition

A ring buffer is a fixed array plus two numbers: where the oldest live element sits (`head`), and how many live elements there are (`size`). Every index is `(head + i) % capacity`. Nothing is ever moved; the array is reused forever.

Under concurrency that trio — array slot, `head`, `size` — is a single logical value. If another goroutine can observe them mid-update, it sees a spool that holds a message that was half-overwritten, or drains from a `head` that no longer matches its `size`. So the whole `Push` is one critical section, and so is the whole `Drain`.

The counters are different. `Pushed` and `Dropped` are read by metrics code that does not hold the lock, so they must be atomics — but they are *updated* inside the lock anyway, which keeps them consistent with the buffer state.

## Approach

1. `NewSpool`: clamp capacity to at least 1; `make([]Message, capacity)` so every slot exists from the start.
2. `Push`: `Lock`/`defer Unlock`; `pushed.Add(1)`; if `size == capacity`, write at `head`, `head = (head+1) % capacity`, `dropped.Add(1)`, return `false`.
3. Otherwise write at `(head + size) % capacity`, `size++`, return `true`.
4. `Drain`: `Lock`/`defer Unlock`; allocate `out` of length `size`; copy `buf[(head+i)%capacity]` into `out[i]`; reset `head = 0`, `size = 0`; return `out`.

## Solution

```go
func NewSpool(capacity int) *Spool {
	if capacity <= 0 {
		capacity = 1
	}
	return &Spool{buf: make([]Message, capacity), capacity: capacity}
}

func (s *Spool) Push(m Message) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pushed.Add(1)
	if s.size == s.capacity {
		s.buf[s.head] = m
		s.head = (s.head + 1) % s.capacity
		s.dropped.Add(1)
		return false
	}
	s.buf[(s.head+s.size)%s.capacity] = m
	s.size++
	return true
}

func (s *Spool) Drain() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Message, s.size)
	for i := 0; i < s.size; i++ {
		out[i] = s.buf[(s.head+i)%s.capacity]
	}
	s.head = 0
	s.size = 0
	return out
}
```

## Walkthrough

Capacity 3, pushing a, b, c, d:

- `a`: not full, writes at `(0+0)%3 = 0`, size 1. `b` → index 1, size 2. `c` → index 2, size 3. The ring is now full.
- `d`: full, so it overwrites index `head = 0` — where `a` lived — and advances `head` to 1. `size` stays 3, `dropped` becomes 1.
- `Drain` reads indices `1, 2, 0` → `b, c, d`. Oldest first, with the wrap handled by the modulo.

The concurrent test pushes a thousand messages through a spool of eight. Every `Push` is serialised, so `Pushed()` is exactly 1000 and `Dropped()` is exactly 992 — and the eight survivors are eight *distinct*, fully-written messages. A implementation that computes the index outside the lock would put two messages in the same slot and leave another slot holding the zero value, which the test checks for explicitly.

`TestSpoolConcurrentPushAndDrain` asserts the conservation law: drained + still held + dropped equals offered. Every message has exactly one fate, and that only holds if each `Push` decides its fate atomically.

## Pitfalls

- **Computing the write index before taking the lock.** Two goroutines get the same index, one message is lost silently and a slot stays empty — the "zero-value message" the test hunts for.
- **`append`-ing and trimming with `s.buf = s.buf[1:]`** instead of a ring. It reallocates, the capacity drifts, and the backing array grows without bound under load.
- **Advancing `head` when the ring is *not* full**, or `size` when it is. Either one desynchronises the pair and `Drain` returns the wrong window.
- **Returning `s.buf` directly** from `Drain`. The caller then holds the live array that the next `Push` overwrites.
- **Forgetting to reset `head` in `Drain`.** Leaving `head` where it was is actually harmless *only* if `size` is zero and every index is recomputed from it — but resetting both is the version you can reason about, and the reuse test checks the ring works again afterwards.
- **Making `pushed`/`dropped` plain ints** because "they are only touched under the lock". `Pushed()` and `Dropped()` read them without it; `-race` will say so.
