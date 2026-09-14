# The Nil That Isn't

## Intuition

An interface value is two words: a dynamic type and a pointer to data. `r == nil`
is true only when both are zero. Returning `missing`, a `*LogReporter` that happens
to be nil, fills in the type half — so the interface is *not* nil even though the
pointer inside it is.

`fmt` prints such a value as `<nil>`, which is why this bug survives being looked at.
The method call also succeeds in dispatching — a nil receiver is legal — and only
panics once `Report` touches `l.Prefix`.

## Approach

1. Delete the typed nil variable.
2. Return the untyped `nil` on the failure path.

## Solution

```go
func New(kind string) (Reporter, error) {
	switch kind {
	case "log":
		return &LogReporter{Prefix: "log: "}, nil
	case "null":
		return NullReporter{}, nil
	default:
		return nil, ErrUnknownKind
	}
}
```

## Walkthrough

With the bug, `New("syslog")` returns an interface carrying `(*LogReporter, nil)`.
The caller's `r == nil` compares against `(nil, nil)` and is false, so the guard
falls through to `r.Report("boom")`. Dispatch works, `Report` reads `l.Prefix` off a
nil pointer, and the process panics — several stack frames away from the factory
that caused it.

Returning the untyped `nil` puts `(nil, nil)` in the interface, and both the direct
comparison and `ReportAll`'s `r == nil` skip work as documented.

## Pitfalls

- Declaring the zero value as a concrete type "for clarity" — that is exactly the
  bug, and it appears most often as `var zero *T` at the top of a constructor.
- The same shape with errors: `var e *MyError; …; return e` makes `err != nil` true
  for a caller with nothing wrong.
- Making `Report` nil-safe with `if l == nil` — it stops the panic and leaves callers
  unable to detect a failed construction.
- Comparing with `reflect.ValueOf(r).IsNil()` at every call site instead of fixing
  the factory.
- Trusting `fmt.Println(r)` printing `<nil>` as proof the interface is nil.
