# Everything Comes Back

**Level:** senior  
**Topic:** 12-design-patterns-in-go — object pool

## Context

`Get` is called in one place per request; `Put` is called from a `defer` in
dozens. Defers are written before the code that could fail, so `Put` sees things
`Get` never returned: a nil pointer from a path that bailed out before borrowing,
a buffer that came from a *different* pool because two subsystems were merged, a
hand-rolled `&Buffer{}` from a test helper.

The pool takes all of it. Then a completely unrelated request picks up the
consequence: a nil dereference in the middle of a handler, or a buffer that
another pool still believes it owns.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[poolputnilbug.go](poolputnilbug.go). Find it and fix it.

Required behaviour of `Put`:

- a live buffer this pool handed out is reset and parked;
- **nil**, a buffer from another pool, and a hand-made `&Buffer{}` are refused —
  not parked, not reset, counted in `Rejected`, and never a panic;
- a refused `Put` leaves the pool exactly as it was, so `Get` still returns a
  usable, owned, clean buffer;
- an accepted buffer keeps its capacity and its owner.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
p.Put(nil); p.Get()
Output: a usable buffer — Rejected() == 1, and no panic anywhere
```

**Example 2:**

```
mine.Put(other.Get()); mine.Idle()
Output: 0 — a pool takes back only what it handed out
```

**Example 3:**

```
var b *Buffer; defer p.Put(b)   // an earlier step failed
Output: nothing parked, next Get is fine
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Object pool pattern** | The pool's invariant is "everything parked is clean, live and mine". `Put` is the only place that invariant can be broken. |
| 2 | **`defer` runs on every path** | Including the ones where the resource was never acquired. An API called from `defer` must accept the not-acquired case. |
| 3 | **Validate at the boundary** | Cheap checks at the entry point beat a nil dereference three requests later in unrelated code. |
| 4 | **Nil receivers and nil arguments** | `b.Reset()` on a nil `*Buffer` panics inside the pool — the caller's mistake, reported at the pool's address. |
| 5 | **Ownership tokens** | An `owner *Pool` field turns "is this mine?" into a comparison instead of a convention. |
| 6 | **Refuse without punishing** | Returning silently (and counting) suits a cleanup path; panicking there converts a minor mistake into an outage. |
| 7 | **Observability of refusals** | A `Rejected` counter is what turns "somebody is putting foreign buffers back" from a mystery into a metric. |

## Hint

`Owns` already exists, and already handles nil. Nothing calls it.

## Validate

```bash
make verify
```
