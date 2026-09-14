# Adapting to fmt.Stringer

## Intuition

An adapter is the cheapest pattern in Go: a type whose only job is to have the
method somebody else's interface demands, forwarding to the method the adaptee
actually has. No behaviour is added, nothing is copied, and the adaptee never
learns it was adapted.

`StringerFunc` is the same idea with the receiver *being* the implementation. This
is exactly `http.HandlerFunc`: a named func type plus one method, which lets any
matching function be used where an interface is required.

## Approach

1. `MoneyString.String` returns `m.M.Display()`.
2. `StringerFunc.String` returns `f()` — calling the receiver.
3. `Labelled.String` checks for a nil `S` first, then formats label and inner value.

## Solution

```go
func (m MoneyString) String() string { return m.M.Display() }

func (f StringerFunc) String() string { return f() }

func (l Labelled) String() string {
	if l.S == nil {
		return l.Label + ": <nil>"
	}
	return l.Label + ": " + l.S.String()
}
```

## Walkthrough

`fmt.Sprintf("%v", MoneyString{Money{Cents: -5}})` finds a `String` method on the
value, calls it, and gets `Display`'s output — `-0.05 USD`. Nothing in `fmt` knows
about `Money`, and nothing in billing knows about `fmt`.

`StringerFunc(f).String()` calls `f` on every invocation rather than caching, which
is what makes the counter test see `call 1` then `call 2`. An adapter forwards; it
does not memoise unless asked to.

## Pitfalls

- Reimplementing the formatting inside the adapter instead of calling `Display`,
  so the two drift apart the moment billing changes its format.
- Pointer receivers on the adapters, which makes `MoneyString{…}` (a value) fail to
  satisfy `fmt.Stringer` at the call site.
- Recursion by accident: `func (m MoneyString) String() string { return fmt.Sprint(m) }`
  — `fmt.Sprint` calls `String`, forever.
- Calling `l.S.String()` before the nil check, panicking on the zero `Labelled`.
- Storing the computed string in the adapter at construction, which freezes a value
  the adaptee may change.
