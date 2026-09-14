# Options on the Hot Path

**Level:** staff  
**Topic:** 12-design-patterns-in-go — functional options

## Context

`New` is called once per accepted connection. Under load, the profile shows it
near the top of the allocation graph, and the allocation count climbs with the
number of options each call site passes. The options themselves are trivial
closures; the cost is in how `New` assembles them.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in [optzeroallocbug.go](optzeroallocbug.go).
Find it and fix it.

The graded test asserts a flat ceiling: **at most one allocation per `New` call**,
regardless of how many options are passed. The result must stay identical —
defaults first, options in order, later options overriding earlier ones — and
repeated calls must not disturb the shared defaults.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New()
Output: Config{Host: "localhost", Port: 8080, MaxConns: 100, TLS: false}
```

**Example 2:**

```
Input:  New(WithPort(9000), WithTLS())
Output: Config{Host: "localhost", Port: 9000, MaxConns: 100, TLS: true}
```

**Example 3:**

```
testing.AllocsPerRun(200, func() { sink = New(WithHost("db"), WithPort(5432), WithMaxConns(20), WithTLS()) })

Want: <= 1
Got:  5      // and it keeps growing with the option count
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | Defaults do not have to be options; a struct literal expresses them with no indirection. |
| 2 | **append semantics** | `append(shared, xs...)` allocates a fresh array whenever capacity runs out — on a hot path, that is per call. |
| 3 | **Escape analysis** | A slice built from a package-level array escapes; the one unavoidable allocation here is `&c` reaching an opaque func value. |
| 4 | **Allocation-graded tests** | `testing.AllocsPerRun` turns a performance contract into a failing test instead of a comment. |
| 5 | **Shared package state** | Appending onto a package-level slice is also a correctness hazard the moment that slice has spare capacity. |

## Hint

The two option lists never need to become one list.

## Validate

```bash
make verify
```
