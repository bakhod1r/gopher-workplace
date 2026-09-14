# Strategy Registry

## Intuition

A registry is the strategy pattern with late binding: the algorithm is chosen by a
name that only exists at run time. The map *is* the dispatch, so adding a codec is
a `Register` call rather than a new `case`.

The error surface matters more than the lookup. Registration is the moment where a
typo, a duplicate, or a nil function can still be caught cheaply — after start-up,
the same mistake is a nil call in a request path.

## Approach

1. Store `map[string]Compress`, allocated in `NewRegistry`.
2. `Register` validates name, strategy, and absence, then writes.
3. `Get` uses the comma-ok form and returns the sentinel when missing.
4. `Names` collects keys and sorts them.
5. `Apply` calls `Get` and runs what it returns.

## Solution

```go
type Registry struct {
	strategies map[string]Compress
}

func NewRegistry() *Registry {
	return &Registry{strategies: make(map[string]Compress)}
}

func (r *Registry) Register(name string, c Compress) error {
	switch {
	case name == "":
		return ErrEmptyName
	case c == nil:
		return ErrNilStrategy
	}
	if _, ok := r.strategies[name]; ok {
		return ErrDuplicate
	}
	r.strategies[name] = c
	return nil
}

func (r *Registry) Get(name string) (Compress, error) {
	c, ok := r.strategies[name]
	if !ok {
		return nil, ErrUnknownStrategy
	}
	return c, nil
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.strategies))
	for name := range r.strategies {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (r *Registry) Apply(name string, data []byte) ([]byte, error) {
	c, err := r.Get(name)
	if err != nil {
		return nil, err
	}
	return c(data), nil
}
```

## Walkthrough

`Register("c", upper)` then `Register("c", none)`: the second call finds `"c"`
present, returns `ErrDuplicate`, and — crucially — returns *before* the assignment,
so `Apply("c", …)` still runs `upper`. Writing first and reporting afterwards would
pass a naive test and silently replace strategies in production.

`Names` sorts because map ranging is deliberately randomised in Go; an unsorted
implementation passes intermittently, which is worse than failing.

## Pitfalls

- Assigning into the map before the duplicate check, so the "rejected" registration
  still takes effect.
- Returning `r.strategies[name]` without the comma-ok form: a missing key yields a
  nil `Compress` that panics when called.
- Relying on map order in `Names`.
- Returning the internal map (or a slice aliasing it) so callers can mutate the registry.
- Reimplementing the lookup inside `Apply` and letting the two paths drift apart.
- Forgetting `make` in `NewRegistry`: reads work on a nil map, writes panic.
