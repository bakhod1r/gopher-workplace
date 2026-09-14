# Sorting Strategies

**Level:** junior  
**Topic:** 12-design-patterns-in-go — strategy

## Context

Three screens list the same people in three different orders. Copying the sort
loop three times means three places to fix when the ordering rule changes. The
strategy pattern keeps one sorter and passes the comparison in.

## Task

Implement the stub(s) in [strategysort.go](strategysort.go):

1. Implement the strategies `ByName`, `ByAge`, `ByAgeDesc`.
2. Implement `Sort`, which returns a **sorted copy** — the input slice is never
   modified — using the given strategy.
3. Equal elements keep their input order, and a `nil` strategy means `ByName`.

Any `func(a, b Person) bool` must work as a strategy, not only the three provided.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Sort([{Bo 30} {Al 25} {Cy 30} {Di 25}], ByName)
Output: [{Al 25} {Bo 30} {Cy 30} {Di 25}]
```

**Example 2:**

```
Input:  Sort([{Bo 30} {Al 25} {Cy 30} {Di 25}], ByAge)
Output: [{Al 25} {Di 25} {Bo 30} {Cy 30}]      // Al before Di: input order kept
```

**Example 3:**

```
Input:  Sort([{Bo 30} {Al 25}], nil)
Output: [{Al 25} {Bo 30}]                      // nil means ByName
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | The algorithm that varies (the comparison) is passed in; the algorithm that does not (the sort) stays put. |
| 2 | **Function types** | `Less` is a named func type, so any matching function literal is a strategy without declaring anything. |
| 3 | **Stable sorting** | `sort.SliceStable` / `slices.SortStableFunc` preserve input order for equal elements; the unstable versions do not. |
| 4 | **Copying slices** | `slices.Clone` (or `append([]Person(nil), …)`) is what keeps the caller's slice untouched. |
| 5 | **Nil function values** | A `nil` func is a legal value that panics when called, so the default has to be substituted before the sort runs. |

## Hint

`slices.SortStableFunc` wants a comparison returning `int`; `Less` returns `bool`.
Bridging the two is one line.

## Validate

```bash
make verify
```
