# Resolving Per Field

**Level:** staff  
**Topic:** 12-design-patterns-in-go — strategy

## Context

`Normalise` transforms every field of an imported row with the strategy named by
`Record.Kind`. Rows carry hundreds of fields, and the allocation count comes back
equal to the field count: 2048 fields, 2049 allocations. The transforms themselves
allocate nothing for these inputs.

`Kind` comes from a CSV header, so it is matched with surrounding space ignored and
case folded — and it is the same for every field in the record.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[strategylookupbug.go](strategylookupbug.go). Find it and fix it.

The graded test asserts a flat ceiling: **at most 2 allocations per `Normalise`
call**, at 256 and at 2048 fields. Behaviour must not change — loose kind matching
included.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Normalise(Record{"code", ["ab", "cd"]})
Output: ["AB", "CD"]
```

**Example 2:**

```
Input:  Normalise(Record{"  Email  ", ["A@B.C"]})
Output: ["a@b.c"]
```

**Example 3:**

```
testing.AllocsPerRun(20, func() { sink = Normalise(r) })   // 2048 fields

Want: <= 2
Got:  2049
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | Resolution and application are separate phases: one per record, one per field. |
| 2 | **Loop-invariant work** | `r.Kind` does not change inside the loop, so neither does anything derived from it. |
| 3 | **String allocation** | `strings.ToLower` returns the input unchanged when there is nothing to fold, and allocates when there is — which is why a mixed-case header costs per iteration. |
| 4 | **Map lookups** | The lookup itself is cheap; building the key is what is not. |
| 5 | **Allocation-graded tests** | Two sizes distinguish a constant cost from a linear one. |
| 6 | **Behaviour preservation** | The unknown-kind path must still pass fields through untouched after the hoist. |

## Hint

Everything the loop computes from `r.Kind` has the same answer every time round.

## Validate

```bash
make verify
```
