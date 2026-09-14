# Configuration Singleton

## Intuition

Two things have to be true: the loader runs once, and nobody sees a half-built
configuration. `sync.Once` gives both. `Do` guarantees the function runs exactly
once *and* that every other caller blocks until it has returned, so the assignment
to `instance` happens-before every read of it.

That second guarantee is why `Once` beats a hand-rolled boolean flag: the flag would
need its own synchronisation to publish the instance safely.

## Approach

1. `Get` calls `once.Do` with a closure that assigns `instance = load()`.
2. It then returns `instance`.
3. `Env` calls `Get()` and reads the field, so it inherits the same guarantee.

## Solution

```go
func Get() *Config {
	once.Do(func() {
		instance = load()
	})
	return instance
}

func Env() string { return Get().Env }
```

## Walkthrough

Thirty-two goroutines call `Get`. One of them wins `once.Do` and runs `load`; the
other thirty-one block inside `Do` until it returns, then read the same `instance`.
`Loads()` is 1 and every pointer is identical — no locking written by hand, and no
window where a caller could observe a nil instance.

`Env` deliberately goes through `Get` rather than reading `instance` directly: a
direct read could see nil if `Env` is the very first call into the package.

## Pitfalls

- `if instance == nil { instance = load() }`: a data race, and under load it builds
  several configurations.
- Guarding that check with a mutex taken only around the assignment — the read is
  still unsynchronised.
- Building in `init()`: it works, but it costs start-up time even for programs that
  never read the config, and it makes ordering between packages implicit.
- Returning `*instance` (a copy), which breaks the "everyone shares one config"
  property the last test pins down.
- Calling `once.Do(load)` — the signature does not match, and the result would be
  discarded.
- Resetting the `Once` to re-initialise: a `sync.Once` is not reusable, and copying
  one is a bug in itself.
