# Writing to the Table Unguarded

## Intuition

`Create` reads the cache under `RLock`, reads the constructor table under `RLock`,
and then writes `f.cache[kind] = h` under **no lock at all**. Every other access is
guarded, which is exactly why the omission reads as correct: the surrounding code
looks careful.

A read lock is not a write lock. Several goroutines may hold `RLock` at once, so the
unguarded write can land while another goroutine is reading the same map — and Go's
runtime aborts the whole process when it detects that, rather than corrupting the map
quietly.

## Approach

1. Take the write lock around the cache store.
2. Release it before returning (or use `defer` in a small scope).
3. Optionally re-check the cache under the write lock: two goroutines racing to build
   the same kind then share one product instead of overwriting each other's.

## Solution

```go
h = ctor()

f.mu.Lock()
f.cache[kind] = h
f.mu.Unlock()

return h, nil
```

The double-checked variant, which also avoids handing out two different handlers for
one kind:

```go
f.mu.Lock()
if cached, ok := f.cache[kind]; ok {
	f.mu.Unlock()
	return cached, nil
}
h = ctor()
f.cache[kind] = h
f.mu.Unlock()
```

Note the constructor runs while the write lock is held in that version — acceptable
for cheap constructors, and worth avoiding if they do I/O.

## Walkthrough

In the graded test, 16 goroutines call `Create` on four kinds while a 17th registers
50 plugins. `Register` writes to `ctors` and `cache` under the write lock; the
unguarded `f.cache[kind] = h` collides with those and with the readers, and the
runtime kills the test binary with `concurrent map read and map write`. With the
write lock in place, the same test passes clean under `-race`.

## Pitfalls

- Upgrading `RLock` to `Lock` for the *lookups* instead: correct, and it serialises
  every request on a cache hit.
- Holding `RLock` and calling `Lock` before releasing it — `sync.RWMutex` is not
  reentrant, and that deadlocks.
- Replacing the mutex with `sync.Map` wholesale: it fixes this line and changes the
  semantics of `Register`'s "drop the cached product" step.
- Dropping the cache entirely to avoid the write: correct, and it rebuilds a handler
  on every request.
- Trusting that "the map is only written on a cache miss, which is rare" — rare is
  not never, and the failure mode is a process abort.
