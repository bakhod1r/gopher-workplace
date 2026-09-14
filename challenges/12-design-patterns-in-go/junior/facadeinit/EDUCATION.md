# Booting In Dependency Order

## Intuition

Start-up is a sequence with preconditions. Every subsystem checks that the one it
depends on is already up, so the only way through is the right order. That order
is a fact about the system, not about any particular caller — which is exactly
the kind of knowledge a facade absorbs.

`Ready` is the mirror image: the facade also answers "is this thing usable?", so
callers do not have to know the list of subsystems either.

## Approach

1. `Ready` checks each of the four names against the started list.
2. `Boot` allocates a `System`.
3. It calls the four starters in dependency order, returning `(sys, err)` at the
   first failure.
4. On success it returns `(sys, nil)`.

## Solution

```go
func (s *System) Ready() bool {
	for _, name := range []string{"config", "database", "cache", "api"} {
		if !s.has(name) {
			return false
		}
	}
	return true
}

func Boot() (*System, error) {
	sys := &System{}
	for _, start := range []func() error{
		sys.StartConfig,
		sys.StartDatabase,
		sys.StartCache,
		sys.StartAPI,
	} {
		if err := start(); err != nil {
			return sys, err
		}
	}
	return sys, nil
}
```

Writing the four calls out one after another, each with its own `if err != nil`,
is equally correct — the slice of method values just says the ordering out loud.

## Walkthrough

`Boot` starts config, which has no dependency and appends `"config"`.
`StartDatabase` then finds `"config"` in the list and appends its own name, and
so on up to `api`. `Started()` is `[config database cache api]` and `Ready()`
finds all four.

Swap two calls and the failure is immediate: `StartCache` before `StartDatabase`
returns `ErrNotReady`, appends nothing, and `Boot` returns a system holding only
`["config"]` — the partial result the caller needs in order to report what came
up.

## Pitfalls

- Starting the subsystems in declaration order, alphabetical order, or whatever
  order reads nicely — the dependency order is the only correct one.
- Ignoring the returned `error` from a starter, so a failed boot reports success.
- Returning `(nil, err)` on failure and throwing away the record of what did start.
- Implementing `Ready` as `len(s.Started()) == 4`: four *successful* starts is not
  the same claim, and it silently accepts a repeated subsystem.
- Keeping the started list in a package-level variable, so two boots share state.
- Marking the system ready before the last subsystem has actually started.
