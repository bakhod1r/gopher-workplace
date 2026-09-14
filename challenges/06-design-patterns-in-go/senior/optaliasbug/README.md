# Leaking Tags

**Level:** senior  
**Topic:** 06-design-patterns-in-go — functional options

## Context

A scheduler builds jobs from a reusable slice of tags:

```go
tags := make([]string, 0, 8)
for _, spec := range specs {
	tags = append(tags[:0], spec.Tags...)
	jobs = append(jobs, New(WithName(spec.Name), WithTags(tags...)))
}
```

Every job in that batch ends up with the *last* spec's tags. The loop is fine.
`WithTags` is not.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in [optaliasbug.go](optaliasbug.go).
Find it and fix it. Change nothing outside the markers — the fix needs no new
import.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
tags := []string{"ci", "linux"}
j := New(WithTags(tags...))
tags[0] = "MUTATED"

Want: j.Tags == ["ci", "linux"]
Got:  j.Tags == ["MUTATED", "linux"]
```

**Example 2:**

```
opt := WithTags("ci")
a, b := New(opt), New(opt)
a.Tags[0] = "changed-a"

Want: b.Tags[0] == "ci"
Got:  b.Tags[0] == "changed-a"
```

**Example 3:**

```
Input:  New(WithEnv("A", "1"), WithEnv("B", "2"))
Output: Env == map[A:1 B:2]      // already correct — the bug is not here
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | An option is stored and replayed, so whatever it captures outlives the call that made it. |
| 2 | **Slice aliasing** | A slice is a header over a shared array; assigning one copies the header, not the elements. |
| 3 | **Variadic parameters** | `f(s...)` passes the caller's own backing array — no copy is made at the call site. |
| 4 | **Closures capturing state** | A reusable `Option` value shares its captured slice with every construction it is passed to. |
| 5 | **Ownership boundaries** | A constructor that keeps a caller's slice must document it or copy it; copying is the safe default. |

## Hint

Two jobs built from one `Option` must not end up pointing at the same array —
and neither must the job and the caller.

## Validate

```bash
make verify
```
