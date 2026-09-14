# What to Build, and How to Write It

**Level:** junior  
**Topic:** 12-design-patterns-in-go — builder + strategy

## Context

Two questions that look like one. *What* is in the query — table, conditions,
limit — and *how* it is written down: SQL for the database, a one-line summary
for the log, something else for a test.

Keeping them apart means the builder never grows a `format` switch and a new
output never touches the assembly code. The builder collects parts; a `Formatter`
renders them; `Build` is where they meet.

## Task

Implement the stubs in [builderstrategymix.go](builderstrategymix.go):

1. `SQL` — `SELECT * FROM <table>`, plus ` WHERE a AND b` when there are
   conditions and ` LIMIT n` when the limit is positive.
2. `Debug` — `table=users where=2 limit=10`.
3. `New` — a builder for the table, formatting with `SQL` by default.
4. `Where`, `Limit`, `Using` — fluent: record and return the builder. An empty
   condition is ignored; a nil formatter is ignored.
5. `Query` — a copy the caller cannot use to reach back into the builder.
6. `Build` — render the assembled query with the current formatter; repeatable.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
New("users").Where("age > 18").Where("active").Limit(10).Build()
Output: "SELECT * FROM users WHERE age > 18 AND active LIMIT 10"
```

**Example 2:**

```
New("users").Where("active").Using(Debug).Build()
Output: "table=users where=1 limit=0"
```

**Example 3:**

```
New("users").Using(FormatterFunc(func(q Query) string { return q.Table })).Build()
Output: "users"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | Chainable setters that return the receiver, and a `Build` that turns accumulated intent into a result. |
| 2 | **Strategy pattern** | The varying behaviour lives behind an interface, so adding an output means adding a type — not editing `Build`. |
| 3 | **Separating data from rendering** | `Query` has no formatting logic and `Formatter` has no assembly logic; each can be tested alone. |
| 4 | **Func adapters** | `FormatterFunc` lets a plain function satisfy the interface, so a one-off strategy needs no new type. |
| 5 | **Default strategy** | `New` installs `SQL` so the common case needs no `Using` call, and `Using(nil)` must not undo it. |
| 6 | **Returning copies** | `Query()` hands out a value; copying the slice is what stops the caller mutating the builder's own. |
| 7 | **Conditional clauses** | Empty conditions and non-positive limits are omitted — string building is where "absent" and "zero" get confused. |

## Hint

`strings.Join(q.Where, " AND ")` is the whole `WHERE` clause once you have decided
whether there is one.

## Validate

```bash
make verify
```
