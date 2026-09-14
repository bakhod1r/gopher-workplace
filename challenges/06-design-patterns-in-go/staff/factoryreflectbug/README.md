# Reflection on the Ingest Path

**Level:** staff  
**Topic:** 06-design-patterns-in-go — factory

## Context

The event factory dispatches through `reflect` so that plugins can register
constructors of any signature. Three plugin kinds were ever registered, all with the
same `func() Event` signature — and `New` now runs millions of times a minute on the
ingest path, allocating three times per event where one would do.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[factoryreflectbug.go](factoryreflectbug.go). Find it and fix it.

The graded test asserts **at most 1 allocation** per `New` — the event itself — and
**0** for an unknown kind. The returned value must still be a fresh, zero-valued
event of the right concrete type.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New("click")
Output: &Click{}, nil
```

**Example 2:**

```
testing.AllocsPerRun(100, func() { sink, _ = New("click") })

Want: <= 1
Got:  3
```

**Example 3:**

```
Input:  New("nope")
Output: nil, ErrUnknownKind      // and no allocation
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | Dynamic dispatch is a means, not a requirement: a fixed set of kinds needs no reflection. |
| 2 | **reflect.Value.Call** | It allocates the argument and result slices and boxes each result — several allocations per call. |
| 3 | **Static dispatch** | A `switch` (or a `map[string]func() Event`) resolves the same choice with no reflection at all. |
| 4 | **Allocation budgets** | "One allocation for the product" is a checkable contract on a hot path. |
| 5 | **Generality you do not use** | Reflection was there for signatures nobody registered; the cost was paid per event anyway. |
| 6 | **Zero-value products** | Whatever the mechanism, each call must return a fresh event, not a shared one. |

## Hint

Three kinds, one signature, known at compile time.

## Validate

```bash
make verify
```
