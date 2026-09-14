# Factories That Fail Well

## Intuition

A factory driven by configuration is a parser: it turns untrusted strings into
objects. Parsers report failures as values, and the failure has to say enough for
the caller to react — which kind was wrong, or which field.

Two mechanisms combine here. `ErrUnknownKind` is the *category*, matched with
`errors.Is`; `*UnknownKindError` is the *detail*, extracted with `errors.As`. One
error value provides both, because it implements `Unwrap`.

## Approach

1. `Error` formats a message containing the kind; `Unwrap` returns `ErrUnknownKind`.
2. `New` switches on `cfg.Kind` first — an unknown kind is not a config problem.
3. Inside the `"memory"` case, validate `Capacity` and wrap `ErrBadConfig` with `%w`.
4. Return `(nil, err)` on every failure path.
5. `MustNew` calls `New` and panics on error.

## Solution

```go
func (e *UnknownKindError) Error() string {
	return "factoryerr: unknown kind " + strconv.Quote(e.Kind)
}

func (e *UnknownKindError) Unwrap() error { return ErrUnknownKind }

func New(cfg Config) (Store, error) {
	switch cfg.Kind {
	case "memory":
		if cfg.Capacity <= 0 {
			return nil, fmt.Errorf("%w: memory store needs a positive capacity, got %d", ErrBadConfig, cfg.Capacity)
		}
		return &MemStore{data: make(map[string]string, cfg.Capacity), cap: cfg.Capacity}, nil
	case "null":
		return NullStore{}, nil
	default:
		return nil, &UnknownKindError{Kind: cfg.Kind}
	}
}

func MustNew(cfg Config) Store {
	s, err := New(cfg)
	if err != nil {
		panic(err)
	}
	return s
}
```

## Walkthrough

`New(Config{Kind: "sqlite"})` falls to the default branch and returns an
`*UnknownKindError{Kind: "sqlite"}`. `errors.Is(err, ErrUnknownKind)` follows
`Unwrap` and matches; `errors.As(err, &uke)` hands the caller the struct, so a
config validator can print exactly which kind was misspelled.

`New(Config{Kind: "memory"})` never reaches that branch — the kind is known, so the
failure is `ErrBadConfig`. The test asserts it does **not** also match
`ErrUnknownKind`, because "the kind is fine, the capacity is not" is a different fix.

## Pitfalls

- Validating configuration before the kind, so `Config{Kind: "sqlite"}` is reported
  as a capacity problem.
- Returning the sentinel directly and losing the kind, forcing callers to parse the message.
- Implementing `Error` on the value type and `Unwrap` on the pointer (or vice versa),
  so only one of them is in the method set that gets returned.
- `fmt.Errorf("%v: …", ErrBadConfig)`, which breaks `errors.Is`.
- Returning `(NullStore{}, err)` as a "safe default": a caller that ignores the error
  now silently drops every write.
- Sharing one `MemStore` across calls, so two components fight over one map.
- Making `MustNew` its own copy of the switch, which drifts from `New`.
