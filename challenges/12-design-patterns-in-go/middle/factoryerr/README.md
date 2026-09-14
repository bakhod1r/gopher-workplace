# Factories That Fail Well

**Level:** middle  
**Topic:** 12-design-patterns-in-go — factory

## Context

The store kind comes from a config file, so "sqlite" (not built yet) and
"memory with capacity 0" both reach the factory in production. Panicking on a typo
takes the process down at boot; returning a zero-value store is worse. The factory
has to fail as data: a typed error naming the kind, distinguishable from a
configuration mistake.

## Task

Implement the stub(s) in [factoryerr.go](factoryerr.go):

1. Implement `UnknownKindError.Error` (naming the kind) and `Unwrap`, so
   `errors.Is(err, ErrUnknownKind)` and `errors.As(err, &uke)` both work.
2. Implement `New`: build a `"memory"` store (needs `Capacity > 0`) or a `"null"`
   store; report an `*UnknownKindError` for anything else and an error matching
   `ErrBadConfig` for a bad configuration. Never panic; never return a non-nil
   `Store` together with an error.
3. Implement `MustNew`, which panics when `New` fails.

A bad configuration must **not** also match `ErrUnknownKind`, and each call must
build a fresh store.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New(Config{Kind: "memory", Capacity: 8})
Output: a memory store, nil
```

**Example 2:**

```
Input:  New(Config{Kind: "sqlite"})
Output: nil, err — errors.Is(err, ErrUnknownKind), errors.As gives Kind "sqlite"
```

**Example 3:**

```
Input:  New(Config{Kind: "memory", Capacity: 0})
Output: nil, err matching ErrBadConfig (and not ErrUnknownKind)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | Construction can fail, so the factory's signature has to carry that — a constructor is not a getter. |
| 2 | **Custom error types** | A struct error carries data (`Kind`) the caller can act on, not just a message. |
| 3 | **Unwrap** | Implementing `Unwrap` is what lets a typed error also match a sentinel. |
| 4 | **errors.Is vs errors.As** | `Is` answers "what category", `As` extracts the details; both must work here. |
| 5 | **Distinguishable failures** | Unknown kind and bad config are different problems with different fixes, so they must not collapse into one. |
| 6 | **Must-constructors** | `MustNew` is for start-up where a failure genuinely should stop the process; it wraps `New` rather than duplicating it. |

## Hint

Check the kind first, then that kind's configuration.

## Validate

```bash
make verify
```
