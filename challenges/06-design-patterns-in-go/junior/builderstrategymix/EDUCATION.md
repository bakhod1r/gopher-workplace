# What to Build, and How to Write It

## Intuition

The builder's job ends at a `Query` — a plain struct with no idea that SQL exists.
Everything about *text* lives in a `Formatter`. That split is what keeps `Build` a
two-line function forever: adding a JSON output, a pretty-printer, or a dialect
means writing a new formatter, not touching the assembly.

The default matters too. `New` installs `SQL`, so the common case reads
`New("users").Where(...).Build()` with no ceremony, and `Using` is only needed by
the caller who wants something else.

## Approach

1. `SQL`: start with `"SELECT * FROM " + q.Table`; if `len(q.Where) > 0`, append
   `" WHERE " + strings.Join(q.Where, " AND ")`; if `q.Limit > 0`, append
   `" LIMIT " + strconv.Itoa(q.Limit)`.
2. `Debug`: `fmt.Sprintf("table=%s where=%d limit=%d", q.Table, len(q.Where), q.Limit)`.
3. `New`: `&Builder{q: Query{Table: table}, f: SQL}`.
4. `Where`: ignore `""`, else append and `return b`. `Limit`, `Using`: assign
   (skipping a nil formatter) and `return b`.
5. `Query`: copy the struct *and* its slice — `slices.Clone(b.q.Where)`.
6. `Build`: `return b.f.Format(b.q)`.

## Solution

```go
var SQL Formatter = FormatterFunc(func(q Query) string {
	out := "SELECT * FROM " + q.Table
	if len(q.Where) > 0 {
		out += " WHERE " + strings.Join(q.Where, " AND ")
	}
	if q.Limit > 0 {
		out += " LIMIT " + strconv.Itoa(q.Limit)
	}
	return out
})

var Debug Formatter = FormatterFunc(func(q Query) string {
	return fmt.Sprintf("table=%s where=%d limit=%d", q.Table, len(q.Where), q.Limit)
})

func New(table string) *Builder {
	return &Builder{q: Query{Table: table}, f: SQL}
}

func (b *Builder) Where(cond string) *Builder {
	if cond != "" {
		b.q.Where = append(b.q.Where, cond)
	}
	return b
}

func (b *Builder) Limit(n int) *Builder {
	b.q.Limit = n
	return b
}

func (b *Builder) Using(f Formatter) *Builder {
	if f != nil {
		b.f = f
	}
	return b
}

func (b *Builder) Query() Query {
	q := b.q
	q.Where = slices.Clone(b.q.Where)
	return q
}

func (b *Builder) Build() string {
	return b.f.Format(b.q)
}
```

## Walkthrough

`TestStrategyCanBeSwappedAfterBuilding` is the point of the split: the same
builder renders SQL, then a debug line, with no rebuilding. `Build` reads state
rather than consuming it, so the strategy is just another field that can change
between calls.

`TestQueryIsACopy` catches the subtle half. `q := b.q` copies the struct, but the
`Where` slice header still points at the builder's array — so
`append(q.Where, "injected")` can write into it when there is spare capacity.
`slices.Clone` is what makes the copy real.

`TestCustomStrategy` shows why the interface earns its keep. A caller writes a
three-line `FormatterFunc` in a test and the builder renders through it, having
learned nothing new.

## Pitfalls

- Value receivers on the setters: each call mutates a copy and the chain loses
  everything.
- Building the string in `Build` with a `switch` on a format name — that is the
  strategy pattern turned back into the thing it replaces.
- Joining conditions with `" AND "` unconditionally, producing a dangling
  `WHERE` on an empty query.
- Emitting `LIMIT 0` for an unset limit: "no limit" and "limit zero" are different
  queries.
- Appending an empty condition, so the SQL ends up with `a AND  AND b`.
- `Using(nil)` overwriting the formatter, so the next `Build` panics on a nil
  interface.
- Returning `b.q` directly from `Query()` and treating it as safe because Go
  copies structs — the slice inside does not come along.
