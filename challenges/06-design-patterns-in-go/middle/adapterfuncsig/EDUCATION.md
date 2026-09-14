# Signature Adapters

## Intuition

Three different mismatches, one pattern:

- **shape**: a function is not an interface → give the func type a method;
- **arity**: `Fetch(bucket, key)` is not `Handle(req)` → capture the bucket in a closure;
- **policy**: two handlers are not one → wrap both and choose between them.

None of them adds domain logic. That is what makes them adapters rather than
decorators: they translate, they do not extend.

The one real decision is in `Fallback`: which errors mean "try the other one". Only
`ErrNotFound` does. Treating every error that way would send a disk failure to the
fallback and return whatever it happened to hold — a stale answer presented as fresh.

## Approach

1. `HandlerFunc.Handle` calls the receiver.
2. `BucketHandler` returns a `HandlerFunc` closing over `s` and `bucket`, with a nil guard.
3. `Fallback` returns a `HandlerFunc` that calls primary, checks `errors.Is(err, ErrNotFound)`,
   and only then calls secondary — with both handlers nil-guarded.

## Solution

```go
func (f HandlerFunc) Handle(req string) (string, error) { return f(req) }

func BucketHandler(s Store, bucket string) Handler {
	return HandlerFunc(func(req string) (string, error) {
		if s == nil {
			return "", ErrNotFound
		}
		return s.Fetch(bucket, req)
	})
}

func Fallback(primary, secondary Handler) Handler {
	call := func(h Handler, req string) (string, error) {
		if h == nil {
			return "", ErrNotFound
		}
		return h.Handle(req)
	}
	return HandlerFunc(func(req string) (string, error) {
		resp, err := call(primary, req)
		if err == nil || !errors.Is(err, ErrNotFound) {
			return resp, err
		}
		return call(secondary, req)
	})
}
```

## Walkthrough

`Fallback(cache, users).Handle("2")`: the cache bucket has no `2`, so `MapStore`
returns `ErrNotFound`; `errors.Is` matches, and the users bucket answers `"bob"`.
With key `"1"` the cache answers first and `users` is never consulted.

The disk-error test is the one that distinguishes an adapter from a swallow-and-retry
loop: `errors.Is(err, ErrNotFound)` is false, so the error is returned and the spy
handler records that it was not called.

## Pitfalls

- `if err != nil { return secondary.Handle(req) }` — masks every real failure behind
  a fallback answer.
- Comparing with `err == ErrNotFound`, which breaks as soon as a store wraps the sentinel.
- Returning `nil` from `BucketHandler` when the store is nil, moving the panic to the caller.
- Calling both handlers eagerly to "have the answer ready", doubling the load on the
  slow path.
- Declaring `HandlerFunc` with a pointer receiver, which stops a plain func value
  from satisfying `Handler`.
- Losing `resp` when the primary succeeds: return both values from the same call.
