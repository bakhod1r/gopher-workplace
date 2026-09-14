# Pooled Buffers Hand Back The Previous Record

## Intuition

`sync.Pool` gives back objects exactly as they were put in. `New` runs only when the pool is empty, so the very first call looks correct and every later one inherits the previous record's bytes.

## Approach

1. Reset the buffer as soon as it is obtained.

## Solution

```go
buf.Reset()
defer e.pool.Put(buf)
```

Resetting before `Put` instead is also common and works here, but is fragile: any early return added later, or any `Put` in another code path, reintroduces the bug. Clearing at `Get` makes the guarantee local to the code that is about to use the object.

## Walkthrough

The first `Encode` gets a fresh buffer from `New` and writes `a=1;`. It returns the string and puts the buffer back with those four bytes still in it. The second call gets that same buffer and appends, producing `a=1;b=2;`. Note `buf.String()` copies, so the returned string itself is safe — the corruption is entirely in the recycled state.

## Pitfalls

- Putting back a buffer that grew enormous on one outlier record; the pool then holds that capacity indefinitely. Drop over-large buffers instead of pooling them.
- Returning `buf.Bytes()` rather than `buf.String()`, which aliases memory that the next `Get` will overwrite.
- Assuming `New` runs per call — it runs only when the pool has nothing to hand out.
