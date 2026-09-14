# Registered Constructors

## Intuition

A `switch` factory couples the consumer to every implementation. A registry of
constructors inverts the dependency: the core keeps a `map[string]Constructor`, and
each implementation registers itself. That is how `database/sql` drivers and
`image` decoders work.

The registry itself stays dumb. It validates registrations, looks kinds up, and
forwards whatever the constructor returns. Everything it knows about a notifier is
its name.

## Approach

1. Store `map[string]Constructor`, allocated in `NewRegistry`.
2. `Register` validates kind, constructor, and absence before writing.
3. `Kinds` collects and sorts the keys.
4. `Create` looks up, reports `ErrUnknownKind`, otherwise calls the constructor and
   passes its result through.
5. `CreateAll` sorts the spec keys, calls `Create` for each, and returns
   `(built, err)` at the first failure.

## Solution

```go
type Registry struct {
	ctors map[string]Constructor
}

func NewRegistry() *Registry {
	return &Registry{ctors: make(map[string]Constructor)}
}

func (r *Registry) Register(kind string, c Constructor) error {
	switch {
	case kind == "":
		return ErrEmptyKind
	case c == nil:
		return ErrNilFactory
	}
	if _, ok := r.ctors[kind]; ok {
		return ErrDuplicate
	}
	r.ctors[kind] = c
	return nil
}

func (r *Registry) Kinds() []string {
	kinds := make([]string, 0, len(r.ctors))
	for k := range r.ctors {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	return kinds
}

func (r *Registry) Create(kind, config string) (Notifier, error) {
	c, ok := r.ctors[kind]
	if !ok {
		return nil, ErrUnknownKind
	}
	return c(config)
}

func (r *Registry) CreateAll(specs map[string]string) ([]Notifier, error) {
	kinds := make([]string, 0, len(specs))
	for k := range specs {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)

	out := make([]Notifier, 0, len(kinds))
	for _, k := range kinds {
		n, err := r.Create(k, specs[k])
		if err != nil {
			return out, err
		}
		out = append(out, n)
	}
	return out, nil
}
```

## Walkthrough

`CreateAll({"email": "a", "zzz": "b"})` sorts to `["email", "zzz"]`, builds the email
notifier, then hits an unregistered kind. It returns the one product it made together
with `ErrUnknownKind` — the caller owns that notifier and may have to shut it down,
so throwing it away would leak.

Sorting is what makes that behaviour testable at all: iterating the map directly, the
same input would sometimes fail before building anything and sometimes after.

## Pitfalls

- Writing to the map before the duplicate check, so a "rejected" registration still lands.
- Wrapping the constructor's error in a registry error, hiding the real cause from `errors.Is`.
- Returning `nil` products from `CreateAll` on failure, leaking whatever was already built.
- Iterating `specs` directly and getting order-dependent behaviour.
- Forgetting `make` in `NewRegistry`: reads work on a nil map, `Register` panics.
- Returning the internal map from `Kinds`, letting callers mutate the registry.
