# Two Atomic Operations Are Not One

## Intuition

Atomicity is a property of an operation, not of a variable. Loading 41 and storing 42 is two atomic operations with a gap in the middle — and any goroutine that also loaded 41 stores 42 as well, so two increments become one.

## Approach

1. Use a single atomic read-modify-write.

## Solution

```go
c.n.Add(1)
```

For an update `Add` cannot express, loop on compare-and-swap:

```go
for {
	old := c.n.Load()
	if c.n.CompareAndSwap(old, next(old)) {
		return
	}
}
```

## Walkthrough

With 8 goroutines × 50000 increments the correct total is 400000; the load-then-store version lands tens of thousands short, and the shortfall grows with the number of cores. Nothing here is a data race — the detector stays quiet — because both accesses go through `atomic.Int64`. `Add(1)` performs the read, the addition, and the write as one indivisible instruction, so no window exists.

## Pitfalls

- Adding a mutex around the load and store: correct, but it throws away the reason for using an atomic.
- Assuming `-race` would have caught it; it catches unsynchronised access, not lost updates through synchronised ones.
- Testing with one goroutine, the one configuration where the window never closes on anybody.
