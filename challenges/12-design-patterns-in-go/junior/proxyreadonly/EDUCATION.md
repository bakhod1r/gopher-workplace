# Read-Only Proxy

## Intuition

A protection proxy is a doorman. It looks exactly like the thing behind it — same
interface, same method set — so callers cannot route around it, and it applies a
policy per method: reads go through, writes stop here.

The important detail is *where* the refusal happens. The proxy does not call the
subject and then repair the damage; it never calls the subject at all. That is
what makes the guarantee absolute rather than best-effort.

## Approach

1. Give `ReadOnly` one field: the wrapped `Store`.
2. `Get` is pure delegation — return the subject's two results directly.
3. `Set` and `Delete` are one line each: `return ErrReadOnly`.
4. Keep the field a `Store` (an interface), not a `*MapStore`, so any subject fits.

## Solution

```go
type ReadOnly struct {
	next Store
}

func NewReadOnly(next Store) *ReadOnly { return &ReadOnly{next: next} }

func (p *ReadOnly) Get(key string) (string, bool) { return p.next.Get(key) }

func (p *ReadOnly) Set(key, value string) error { return ErrReadOnly }

func (p *ReadOnly) Delete(key string) error { return ErrReadOnly }
```

## Walkthrough

`p.Set("a", "9")` returns `ErrReadOnly` immediately; `p.next` is never touched, so
`s.Get("a")` still reports `"1", true` in
`TestSubjectIsUntouchedByRefusedWrites` — and the new key `"c"` never appears.

`TestWritesThroughTheSubjectAreStillVisible` pins the other half of the contract:
`s.Set("a", "updated")` goes straight to the subject, and because the proxy holds
a reference rather than a copy, the very next `p.Get("a")` returns `"updated"`.
A proxy that snapshotted the map in its constructor would return the stale `"1"`.

`TestProxySatisfiesStore` assigns the proxy to a `Store` variable — it compiles
only because the refusing methods are still implemented with the exact signatures.

## Pitfalls

- Omitting `Set`/`Delete` because "they do nothing": the type then fails to
  satisfy `Store` and the assignment does not compile.
- Returning `nil` from `Set` to "silently ignore" the write — callers believe the
  write landed, which is worse than refusing.
- Calling `p.next.Set(...)` and then restoring the old value: racy, lossy, and it
  still requires write access the proxy was supposed to deny.
- Building the error with `errors.New` inside the method, so `errors.Is(err,
  ErrReadOnly)` fails — a sentinel must be one shared value.
- Copying the subject's map into the proxy, which freezes a snapshot and breaks
  the live-read requirement.
- Refusing `Delete` only when the key exists — the policy is about the operation,
  not the outcome.
