# Readers Waiting on the Writer

## Intuition

`mu` exists to stop two reloads from racing each other. `Get` borrows it to read one
pointer — and in doing so inherits the writer's entire critical section, including
the disk read. Every request in the process now waits for the reload it has no
interest in.

The configuration is never mutated in place; a reload publishes a *new* `*Config`.
That makes this a publication problem, not a mutual-exclusion one: readers need to
see the latest pointer, and an atomic load gives them that with no blocking and the
memory ordering needed for the pointee to be fully visible.

`sync.RWMutex` does not solve it. `RLock` still waits while a writer holds the lock,
so a 300 ms reload still stalls every reader for 300 ms.

## Approach

1. Hold the current pointer in an `atomic.Pointer[Config]`.
2. `Get` becomes a single `Load` — no lock, no blocking.
3. `store` becomes a `Store`, still called with `mu` held so reloads stay serialised.

## Solution

```go
var current atomic.Pointer[Config]

func init() {
	current.Store(&Config{Region: "eu-west", MaxConns: 100, Version: 1})
}

func store(c *Config) { current.Store(c) }

func Get() *Config { return current.Load() }
```

## Walkthrough

The graded test starts a reload whose loader signals and then sleeps 300 ms while
holding `mu`. With the bug, the eight reader goroutines queue on `mu.Lock()` and their
first `Get` returns only when the reload finishes — 302 ms. With the atomic load they
never touch `mu` at all, complete 1000 reads each in microseconds, and every one of
those reads returns the *previous* configuration, which is exactly the intended
behaviour: serve the old value until the new one is published.

`mu` still matters: it keeps two concurrent `Reload` calls from interleaving their
loads and publishing out of order.

## Pitfalls

- Switching to `sync.RWMutex` and using `RLock` in `Get`: better under read-only
  contention, still fully blocked by a slow writer.
- Dropping the writer lock as well: two reloads can then finish out of order and the
  older configuration wins.
- Storing the `Config` by value in an `atomic.Value` and returning a copy: readers
  stop sharing a snapshot, and every read copies the struct.
- Mutating fields of the published `*Config` after storing it — the snapshot promise
  breaks and readers see torn state.
- Reading `current` as a plain variable "because pointer writes are atomic on this
  architecture": that is a data race by the memory model, whatever the hardware does.
- Copying an `atomic.Pointer` — like every `sync` type, it must not be copied after
  first use.
