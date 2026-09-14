# Query Builder

## Intuition

A builder splits "what do I want" from "how is it written". The setters do no
formatting at all — they only record. `Build` is the one place that knows a
projection is comma-separated, that conditions join with `AND`, and that an unset
limit prints nothing.

Because the setters record instead of render, `Build` can be called any number of
times, and clause order at the call site becomes irrelevant.

## Approach

1. Setters append or assign, then `return q`.
2. `Build` returns `""` early when `table` is empty.
3. Collect the parts in a `[]string`, appending clauses only when they apply.
4. `strings.Join(parts, " ")` once at the end.

## Solution

```go
func NewQuery() *Query { return &Query{} }

func (q *Query) Select(columns ...string) *Query {
	q.columns = append(q.columns, columns...)
	return q
}

func (q *Query) From(table string) *Query {
	q.table = table
	return q
}

func (q *Query) Where(condition string) *Query {
	q.where = append(q.where, condition)
	return q
}

func (q *Query) Limit(n int) *Query {
	q.limit = n
	return q
}

func (q *Query) Build() string {
	if q.table == "" {
		return ""
	}
	cols := "*"
	if len(q.columns) > 0 {
		cols = strings.Join(q.columns, ", ")
	}
	parts := []string{"SELECT", cols, "FROM", q.table}
	if len(q.where) > 0 {
		parts = append(parts, "WHERE", strings.Join(q.where, " AND "))
	}
	if q.limit > 0 {
		parts = append(parts, "LIMIT", strconv.Itoa(q.limit))
	}
	return strings.Join(parts, " ")
}
```

## Walkthrough

`NewQuery().From("users").Where("age > 18").Where("active").Limit(10)` leaves the
builder holding `table = "users"`, `where = ["age > 18", "active"]`, `limit = 10`.
`Build` assembles `["SELECT", "*", "FROM", "users", "WHERE", "age > 18 AND active",
"LIMIT", "10"]` and joins with single spaces.

## Pitfalls

- Value receivers (`func (q Query) From(...) Query`), which chain fine but discard
  every mutation.
- Formatting inside the setters, which makes `Select` twice produce `"id,, name"`
  and prevents `Build` from being repeatable.
- Appending `" AND "` manually and leaving a trailing separator.
- Treating `Limit(0)` as "set" and emitting `LIMIT 0`, which returns no rows.
- Rendering `WHERE` with an empty condition list, producing dangling SQL.
