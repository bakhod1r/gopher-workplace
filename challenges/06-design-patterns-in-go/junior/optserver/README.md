# Server Options

**Level:** junior  
**Topic:** 06-design-patterns-in-go — functional options

## Context

A server constructor grew five knobs. Positional parameters made every call site
read as `New("localhost", 8080, 100, false, nil)`, so the team moved to options:
`New` keeps its defaults and callers name only what they change.

## Task

Implement the stub(s) in [optserver.go](optserver.go):

1. Implement `WithHost`, `WithPort`, `WithMaxConns`, `WithTLS` — each returns an
   `Option` that mutates the `*Server` it is handed.
2. Implement `New`, which starts from the defaults (`localhost`, `8080`, `100`,
   TLS off) and applies every option in the order it was passed.

Each `New` call must build a fresh `Server`, and an `Option` value must be
reusable across calls.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New()
Output: &Server{Host: "localhost", Port: 8080, MaxConns: 100, TLS: false}
```

**Example 2:**

```
Input:  New(WithHost("db.internal"), WithPort(5432), WithTLS())
Output: &Server{Host: "db.internal", Port: 5432, MaxConns: 100, TLS: true}
```

**Example 3:**

```
Input:  New(WithPort(1), WithPort(2), WithPort(3))
Output: &Server{Host: "localhost", Port: 3, MaxConns: 100, TLS: false}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | An option is a function value that mutates the thing under construction; the constructor owns the defaults. |
| 2 | **Closures** | `WithPort(p)` captures `p` and returns a function that outlives the call, so the captured value must be a copy, not shared state. |
| 3 | **Variadic parameters** | `opts ...Option` is an ordinary slice inside the function; applying it in order is what makes "last option wins". |
| 4 | **Pointers and structs** | Options take `*Server` so their writes are visible to the caller; `New` must allocate one `Server` per call. |

## Hint

`WithPort` does not set anything itself — it *returns* the function that will.

## Validate

```bash
make verify
```
