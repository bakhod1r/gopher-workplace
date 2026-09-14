# Builder and Options Together

**Level:** junior  
**Topic:** 12-design-patterns-in-go — functional options + builder

## Context

Two ways of configuring a value, and real code uses both. A builder's setters are
the fixed, well-known fields: chainable, discoverable, easy to read in one
expression. Functional options are open-ended values: a caller can store one, pass
a slice of them around, and hand them to a builder that has no idea what they do.

They meet at `Build`, and the only thing that needs deciding is the order.

## Task

Implement the stubs in [optbuildermix.go](optbuildermix.go):

1. `WithPort`, `WithTLS`, `WithTag` — options that set the port, turn TLS on, and
   append a tag.
2. `NewBuilder` — a builder for the host, with `DefaultPort` and `DefaultMaxConns`
   in place.
3. `Port`, `MaxConns`, `With` — fluent: each records its input and returns the
   builder.
4. `Build` — defaults, then the builder's setters, then the options in the order
   they were given. A nil option is skipped. Each `Build` produces a separate
   `Server`, and the builder stays reusable.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
NewBuilder("db").Build()
Output: &Server{Host: "db", Port: 8080, MaxConns: 100}
```

**Example 2:**

```
NewBuilder("db").Port(5432).With(WithPort(443)).Build().Port
Output: 443 — options are applied after the setters
```

**Example 3:**

```
NewBuilder("db").With(WithTag("a"), WithTag("b")).Build().Tags
Output: ["a", "b"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | An option is a function value — storable, passable, composable — that mutates the thing being built. |
| 2 | **Builder pattern** | Setters that return the receiver make a chain; the builder holds intent until `Build` turns it into a value. |
| 3 | **Ordering is the contract** | Defaults, setters, options: which layer wins is a decision to document, not an accident of the code. |
| 4 | **Closures capture arguments** | `WithPort(443)` returns a function that remembers 443; that capture is what makes options values. |
| 5 | **Reusable builders** | `Build` reads the builder rather than consuming it, so two builds are two independent servers. |
| 6 | **Appending vs setting** | `WithTag` appends, so several of them accumulate; `WithPort` sets, so the last one wins. |
| 7 | **Defensive nils** | Options come from callers and config; skipping a nil beats panicking inside `Build`. |

## Hint

`Build` allocates the `Server` from the defaults and the builder's fields, then
ranges the options calling each one on it.

## Validate

```bash
make verify
```
