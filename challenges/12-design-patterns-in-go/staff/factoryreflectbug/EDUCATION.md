# Reflection on the Ingest Path

## Intuition

`ctor.Call(nil)` is a general mechanism doing a specific job. It builds a
`[]reflect.Value` for the results, boxes the returned interface into a
`reflect.Value`, and hands back a slice — three allocations before the event itself
is even considered. Every one of them exists to support signatures this factory never
sees: all three constructors are `func() Event`.

Reflection earns its cost when the set of types is genuinely open — decoding into
arbitrary structs, say. Here the kinds are a closed set known at compile time, so a
`switch` produces the same values with static dispatch.

## Approach

1. Replace the reflect call with a direct `switch` on the kind.
2. Return a freshly built pointer per branch.
3. Keep the unknown-kind branch allocation-free.

## Solution

```go
func New(kind string) (Event, error) {
	switch kind {
	case "click":
		return &Click{}, nil
	case "scroll":
		return &Scroll{}, nil
	case "key":
		return &KeyPress{}, nil
	default:
		return nil, ErrUnknownKind
	}
}
```

If registration really has to stay dynamic, a `map[string]func() Event` keeps that
property with one allocation:

```go
ctor, ok := ctors[kind]
if !ok {
	return nil, ErrUnknownKind
}
return ctor(), nil
```

— typed function values, no `reflect.Value` in sight.

## Walkthrough

`AllocsPerRun` reports 3 for the reflect path and 1 for the switch. The one that
remains is `&Click{}` escaping into the returned interface, which is the product
itself and cannot be avoided. The unknown-kind path drops to 0 because nothing is
built at all.

`TestEventsAreIndependent` still passes either way: both mechanisms allocate a new
value per call, which is the part of the contract the optimisation must not break.

## Pitfalls

- Caching one `*Click` and returning it every time — zero allocations and a shared
  mutable event.
- Keeping `reflect` but hoisting `reflect.TypeOf` into a package variable: it removes
  a type lookup, not the `Call` allocations.
- `reflect.New(t).Interface()` instead of `Call`: cheaper, still reflection, and it
  reintroduces a type assertion that can fail at run time rather than compile time.
- Replacing the map with a `switch` and then forgetting the default branch, so an
  unknown kind returns `(nil, nil)`.
- Benchmarking without `ReportAllocs` and concluding the two versions are equivalent.
