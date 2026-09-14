# Counting Proxy

## Intuition

A proxy is a stand-in. Because it implements the very same interface as the thing
it stands in front of, callers hold a `Service` and cannot tell whether they got
the real one. That is what makes it a place to add behaviour — counting, caching,
access control — without touching either the subject or its callers.

The pass-through proxy is the degenerate, most instructive case: the only thing it
adds is bookkeeping, and the answer it returns is byte-for-byte the subject's.

## Approach

1. Store the subject in a field, plus a total counter and a per-key map.
2. Allocate the map in the constructor — writing to a nil map panics.
3. In `Get`: bump both counters, then `return p.next.Get(key)`.
4. `Calls` and `CallsFor` are plain reads; the map's zero value covers unknown keys.

## Solution

```go
type CountingProxy struct {
	next  Service
	calls int
	byKey map[string]int
}

func NewCountingProxy(next Service) *CountingProxy {
	return &CountingProxy{next: next, byKey: make(map[string]int)}
}

func (p *CountingProxy) Get(key string) string {
	p.calls++
	p.byKey[key]++
	return p.next.Get(key)
}

func (p *CountingProxy) Calls() int { return p.calls }

func (p *CountingProxy) CallsFor(key string) int { return p.byKey[key] }
```

## Walkthrough

`p.Get("a")` increments `calls` to 1 and `byKey["a"]` to 1 (the entry does not
exist yet, so `++` starts from the zero value), then calls the subject and hands
its `"v:a"` straight back. After `Get("a")`, `Get("b")`, `Get("a")`, `calls` is 3
and `byKey` is `{"a":2,"b":1}`. `CallsFor("zz")` never inserted anything, so the
map read yields `0` — no `ok` check needed.

`TestEveryCallReachesTheSubject` is the one that pins down "proxy" rather than
"cache": five calls for the same key must produce five subject calls.

## Pitfalls

- Returning `CountingProxy` by value from the constructor, or writing `Get` on a
  value receiver — the increments then land on a copy and `Calls()` stays 0.
- Forgetting `make(map[string]int)`: the first `byKey[key]++` panics with
  "assignment to entry in nil map".
- Declaring `byKey` as a package-level variable, which makes every proxy share one
  tally.
- Counting only after the subject returns, so a panicking subject loses the call —
  count first, forward second.
- Answering from a cache "since we already saw this key": that is a different
  proxy; a pass-through proxy must forward unconditionally.
- Deriving `Calls()` as `len(byKey)`, which counts distinct keys, not calls.
