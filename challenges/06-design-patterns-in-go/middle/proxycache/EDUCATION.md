# Caching Proxy

## Intuition

A caching proxy is a memo pad in front of an expensive subject. It works only
because it wears the subject's interface: callers keep calling `Load`, and the
decision of whether that call costs a network round trip moves entirely inside
the proxy.

Two questions decide the whole design. *What counts as "cached"?* — presence in
the map, not a non-empty value, because `""` is a legitimate result. *What is
worth caching?* — successes only. An error is a statement about right now; storing
it turns a five-second blip into a permanent one.

## Approach

1. Fields: the subject, `map[string]string` for entries, two int counters.
2. `Load` does a comma-ok lookup. Present → `hits++`, return the value and `nil`.
3. Absent → `misses++`, call the subject.
4. If the subject errored, return `"", err` and store nothing.
5. Otherwise store the value and return it.
6. `Invalidate` is `delete(c.entries, key)`.

## Solution

```go
type Cache struct {
	next    Loader
	entries map[string]string
	hits    int
	misses  int
}

func NewCache(next Loader) *Cache {
	return &Cache{next: next, entries: make(map[string]string)}
}

func (c *Cache) Load(key string) (string, error) {
	if v, ok := c.entries[key]; ok {
		c.hits++
		return v, nil
	}
	c.misses++
	v, err := c.next.Load(key)
	if err != nil {
		return "", err
	}
	c.entries[key] = v
	return v, nil
}

func (c *Cache) Hits() int { return c.hits }

func (c *Cache) Misses() int { return c.misses }

func (c *Cache) Invalidate(key string) { delete(c.entries, key) }
```

## Walkthrough

`c.Load("a")` finds nothing in `entries`, counts a miss, calls the subject, gets
`"v:a", nil`, stores it and returns it. The second `c.Load("a")` finds the entry,
counts a hit, and returns without ever mentioning `c.next` — `sub.calls` stays 1,
which is what `TestSecondLoadIsAHit` checks.

`TestErrorIsReturnedAndNotCached` runs the other branch: the subject returns
`errBoom`, the `if err != nil` returns early, the map is untouched, and the next
call misses again. `TestRecoveryAfterAnError` then shows why that matters — once
the subject heals, the very next call succeeds and *that* result is cached.

`TestHitPathDoesNotAllocate` is the graded constraint. The hit path reads a
`string` out of a map and returns it alongside a `nil` error: no interface boxing,
no new backing arrays, no key formatting. `AllocsPerRun` measures exactly 0. A
version that, say, built a `[]string` of keys, or wrapped values in a struct
literal returned by pointer, would allocate on every hit.

## Pitfalls

- Testing `if v := c.entries[key]; v != ""` — an empty cached value is then
  reloaded forever, and `TestEmptyValueIsCached` fails.
- Caching the error too (`entries[key] = ""` on failure), which serves a stale
  wrong answer once the subject recovers.
- Counting a miss *after* the subject call, so an early return skips it.
- Counting a hit and a miss for the same call, or counting `Invalidate` as either.
- Forgetting `make(map[string]string)`, so the first store panics on a nil map.
- Storing a `[]byte` or a struct pointer per hit "for flexibility" — the hit path
  starts allocating and the alloc ceiling fails.
- Assuming this proxy is concurrency-safe: the map and counters are unguarded, so
  it belongs to one goroutine unless a lock is added.
