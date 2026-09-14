# Reset Forgets a Field

**Level:** senior  
**Topic:** 06-design-patterns-in-go — builder

## Context

The report service keeps one builder per worker and recycles it:

```go
for _, spec := range specs {
	b.Reset().Title(spec.Title)
	for _, c := range spec.Columns {
		b.Column(c)
	}
	out = append(out, b.Build())
}
```

An export that once ran with `Limit(500)` now caps every later report in that
worker at 500 rows — including the ones that asked for no limit at all.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[builderreusebug.go](builderreusebug.go). Find it and fix it.

After `Reset`, the builder must be indistinguishable from `NewBuilder()`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b := NewBuilder().Limit(500)
_ = b.Build()
b.Reset().Title("t").Build()

Want: Limit == 0
Got:  Limit == 500
```

**Example 2:**

```
used := NewBuilder().Title("daily").Column("id").Limit(99)
_ = used.Build()
used.Reset().Title("weekly").Build()

Want: identical to NewBuilder().Title("weekly").Build()
Got:  same title and columns, but Limit 99
```

**Example 3:**

```
b := NewBuilder().Column("id")
r := b.Build()
b.Column("name")

Output: r.Columns == ["id"]      // already correct — Build copies its slices
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | A reusable builder needs `Reset` to be the exact inverse of construction — every field, not the interesting ones. |
| 2 | **Object lifecycle** | Reuse trades allocation for the risk of carried-over state; the reset step is where that risk is paid off. |
| 3 | **Struct zeroing** | `*b = Builder{}` resets the whole struct by construction and cannot fall behind a newly added field. |
| 4 | **Slice vs scalar clearing** | Slices are cleared to `nil`, scalars to their zero — one style of clearing does not cover the other. |
| 5 | **Test coverage of reuse** | Only a second build after a configured first one can catch this; a single-shot test never will. |

## Hint

Count the fields the builder has, then count the ones `Reset` touches.

## Validate

```bash
make verify
```
