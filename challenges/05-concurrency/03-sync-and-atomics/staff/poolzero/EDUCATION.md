# Pool Zero

## Intuition

`sync.Pool` is not an allocator; it is a cache of *used* objects. `Get` returns whatever some earlier goroutine put back, in exactly the state it was left. Only the very first call — the one that runs `New` — sees anything fresh, which is precisely why the defect hides in a single-call test.

The buffer here comes back with its old contents and a non-zero length, so `append` continues after them. The second call renders `"1,23"`, the hundredth renders a transcript of the last hundred requests, and under concurrency those requests belong to different tenants.

Resetting with `buf := (*p)[:0]` drops the *length* while keeping the *capacity* and the backing array. That is the entire economic argument for pooling: the memory is reused, the contents are not.

## Approach

1. Take the buffer from the pool.
2. Reslice it to zero length before writing anything.
3. Store the grown slice back into the pointer so the capacity survives the round trip.

## Solution

```go
buf := (*p)[:0]
```

## Walkthrough

- `TestEncodeOneCall` builds a fresh encoder each time, so every call hits `New` and the bug is invisible — that is the shape of test this defect survives.
- `TestReusedBufferCarriesNothingOver` reuses one encoder and fails on the second call, with the previous ids visible in the message.
- The concurrency test makes the consequence explicit: 32 tenants sharing a pool, each asserting it only ever sees its own ids.
- Resetting on `Get` rather than on `Put` is deliberate: `Put` is easy to skip on an error path, and a buffer whose reset was skipped then poisons the next user.
- Storing `*p = buf` after appending keeps the grown capacity in the pool; without it the pool would slowly fill with 64-byte buffers again.

## Pitfalls

- Using a pooled object without resetting it — the defect here.
- `make([]byte, 0, cap(buf))` "to be safe": that is an allocation, which defeats the pool entirely.
- Putting the slice (not a pointer to it) into the pool: every `Put` then allocates a boxed slice header, and `go vet`'s SA6002 flags it.
- Keeping a reference to the returned buffer after `Put`: the next `Get` can hand the same array to another goroutine, and the two writers race.
