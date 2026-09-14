# Query Builder

**Level:** junior  
**Topic:** 12-design-patterns-in-go — builder

## Context

Report code was concatenating SQL by hand, and every caller got the spacing,
commas and `AND`s slightly wrong. A builder moves that formatting into one place:
callers name clauses, `Build` renders them.

## Task

Implement the stub(s) in [builderquery.go](builderquery.go):

1. Implement `NewQuery`, and the chainable setters `Select`, `From`, `Where`, `Limit` —
   each returns the receiver so calls can be chained.
2. `Select` appends across calls; `From` and `Limit` keep the last value; `Where`
   conditions join with `" AND "` in call order.
3. Implement `Build`: `"SELECT <cols> FROM <table>[ WHERE …][ LIMIT n]"`, with `*`
   when no column was selected, no `LIMIT` clause when the limit is `0` or less,
   and `""` when no table was set.

`Build` must not consume the builder — calling it twice returns the same string.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewQuery().From("users").Build()
Output: "SELECT * FROM users"
```

**Example 2:**

```
Input:  NewQuery().Select("id").Select("name", "email").From("users").Build()
Output: "SELECT id, name, email FROM users"
```

**Example 3:**

```
Input:  NewQuery().From("users").Where("age > 18").Where("active").Limit(10).Build()
Output: "SELECT * FROM users WHERE age > 18 AND active LIMIT 10"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | Setters record intent; a single `Build` step turns the accumulated state into the product. |
| 2 | **Method chaining** | Returning `*Query` from every setter is what makes the fluent call work — a value receiver would break it. |
| 3 | **Pointer receivers** | The setters mutate the builder, so they must be declared on `*Query`. |
| 4 | **Slices as accumulators** | `append` in `Select`/`Where` preserves call order, which the rendered clause depends on. |
| 5 | **strings.Join** | Joining beats manual separator bookkeeping — no trailing comma to trim. |

## Hint

Build the statement clause by clause into a `[]string`, then join once.

## Validate

```bash
make verify
```
