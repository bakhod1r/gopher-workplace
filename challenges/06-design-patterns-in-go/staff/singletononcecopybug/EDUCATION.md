# The Copied Once

## Intuition

`copied := *p` duplicates the struct — including the `sync.Once`. A `Once` is not a
handle to shared state; it *is* the state. The copy starts out "not yet run", so the
first `Conn()` call on it dials a new connection, and the pool's real `Once` never
learns about it.

The result is a singleton that initialises once per *caller*: every `Lookup` hands
back a fresh pool that looks identical and shares nothing. The connection count grows
with traffic.

`go vet`'s copylocks analyser exists for exactly this. The compiler is happy to copy
the struct; `vet` reads the embedded `sync.noCopy` marker and reports the assignment.

## Approach

1. Return the pool pointer from the registry.
2. Do not dereference and re-address it.

## Solution

```go
func Lookup(name string) *Pool {
	return registry[name]
}
```

A missing name yields the zero value of `*Pool` — nil — so the explicit nil check is
not needed either.

## Walkthrough

`Lookup("b").Conn()` twice: with the bug, each call copies the pool, each copy's
`Once` is untouched, and each dials — `Opens()` reports 2 and the two `*Conn` values
differ. Returning the pointer means both calls reach the same `Once`, the second
`Do` is a no-op, and `p.conn` is returned as-is.

Under the concurrent test the damage is larger: 32 goroutines each get their own copy
and open up to 32 connections. Not a data race in the detector's sense — each
goroutine races on its own copy — which is why `vet` and the connection count are the
signals, not `-race`.

## Pitfalls

- Copying a struct that holds a `Mutex` to "return a snapshot": the copy's lock is
  unrelated to the original's, so both appear unlocked.
- Passing a `sync.WaitGroup` by value to a helper — the same bug with a different
  type.
- Silencing `vet` instead of fixing the copy.
- Making the map hold `Pool` values rather than pointers: every read from the map is
  then a copy, and the bug moves rather than disappears.
- Replacing `sync.Once` with a boolean flag to make copying "safe": the flag copies
  cleanly and the initialisation still runs per copy, now without any synchronisation.
- Registering pools without synchronisation in a concurrent program — `Register`
  writes a plain map, which is fine here only because registration happens at
  start-up, before the goroutines exist.
