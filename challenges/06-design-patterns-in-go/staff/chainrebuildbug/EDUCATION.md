# The Chain Rebuilt a Million Times

## Intuition

There are two different things called "the chain" here, and the bug is that they were
conflated. `r.handlers` is the *configuration* — an ordered list, decided at startup.
The linked list of `*link` nodes is *derived state*: a different representation of the
same configuration, shaped for walking. Derived state has exactly one interesting
property, which is when it can go stale — and here the answer is never, because the
handler set is fixed for the lifetime of the `Router`.

Derived state that can never go stale should be derived once. `New` already does that;
it calls `build` and stores the head in `r.head`. `Route` then ignores the field and
rebuilds the identical chain from scratch on every single call.

Note that the *answers* are all correct. Rebuilt or cached, the walk visits the same
handlers in the same order and returns the same response. This is a pure cost bug — the
kind that passes every functional test, survives code review, and only shows up as a
shape in an allocation profile once the input size grows.

## Approach

1. Notice that `r.head` is written by `New` and read nowhere.
2. Notice why that is safe: `Router` exposes no mutator, so `r.handlers` cannot change
   after construction and the chain built from it cannot go stale.
3. Read the cached head instead of rebuilding it.

## Solution

```go
func (r *Router) Route(req Request) (Response, bool) {
	head := r.head

	return head.Handle(req)
}
```

(`return r.head.Handle(req)` is the same thing; the local keeps the change inside the
markers.)

## Walkthrough

`TestRoutingCostDoesNotGrowWithTheChain` measures `testing.AllocsPerRun` over 2000
iterations of `Route`, on a request that no rail but the last one will take — so the
walk always traverses the entire chain and the numbers are not hiding behind an early
claim.

With the bug, `build` runs per call and allocates one `&link` per non-nil handler.
Measured: **16.0** allocations on the 16-rail router and **64.0** on the 64-rail one.
The escape is unavoidable — the links are reachable from the returned `Handler`
interface value, so the compiler must heap-allocate them.

With the fix, `build` runs once inside `New` and `Route` allocates nothing at all:
**0.00** at both sizes. The `Handler` interface value in `r.head` already exists,
`Request` and `Response` are small structs passed and returned by value, and the walk
touches only pointers that are already on the heap.

Measuring at two sizes is the point of the dial. A single 16-allocation reading is easy
to wave away as "some fixed overhead"; seeing it become 64 when the chain quadruples
identifies the cost as linear in the handler count and pins it on the build. That is
why the second assertion compares the two figures directly rather than just capping
each one.

## Pitfalls

- "Optimising" `build` — a `sync.Pool` of links, a preallocated `[]link` backing array —
  instead of deleting the per-request call. The allocation goes down; the O(n) work per
  request does not.
- Caching lazily with `if r.head == nil { r.head = build(...) }` inside `Route`: correct
  single-threaded, but a data race the moment two goroutines route at once, and `New`
  already did the work.
- Adding a `sync.Once` to guard a lazy build — safe, but it puts an atomic load on the
  hot path to protect state that was already initialised in the constructor.
- Rebuilding only "when the handlers changed", tracked by a length or version field:
  machinery for a mutation that the type does not permit.
- Storing the built chain but keeping a defensive `slices.Clone` of the handlers per
  request, which trades N link allocations for one slice allocation and still scales
  with N.
- Concluding from the fix that building is expensive. It is not; building *per request*
  is. The same `build` call is entirely correct where `New` makes it.
