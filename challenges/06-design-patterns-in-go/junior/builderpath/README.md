# Path Builder

**Level:** junior  
**Topic:** 06-design-patterns-in-go — builder

## Context

Client code kept producing `https://host//api//v1/users` because every caller had
its own opinion about whether a segment carries a leading slash. A builder settles
it: callers hand over segments in any shape, and one `Build` decides how they join.

## Task

Implement the stub(s) in [builderpath.go](builderpath.go):

1. Implement `NewPath` and `Add` — `Add` takes any number of segments, records them
   as given, and returns the builder for chaining.
2. Implement `Build`: strip surrounding `/` from each segment, skip segments that
   are then empty, join the rest with `/`, and prefix a single `/`.
3. A builder with nothing to render produces `"/"`; the result never ends with `/`.

Slashes **inside** a segment are content and stay (`"api/v1"` is two path elements
the caller wrote in one string).

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewPath().Add("api").Add("v1").Build()
Output: "/api/v1"
```

**Example 2:**

```
Input:  NewPath().Add("/api/", "//v1//").Build()
Output: "/api/v1"
```

**Example 3:**

```
Input:  NewPath().Add("/", "//").Build()
Output: "/"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | Recording raw input and normalising once in `Build` keeps every caller's shape acceptable. |
| 2 | **Method chaining** | Setters return `*Path`, so `Add(...).Add(...)` reads as one expression. |
| 3 | **strings.Trim** | `strings.Trim(s, "/")` removes *all* leading and trailing slashes, not just one. |
| 4 | **Filtering while building** | Skipping empties before the join is what prevents `//` in the output. |
| 5 | **Edge cases as spec** | "Nothing to render" is a real case with a defined answer (`"/"`), not an error. |

## Hint

Trim, drop the empties, join with `/`, then put the single leading `/` back.

## Validate

```bash
make verify
```
