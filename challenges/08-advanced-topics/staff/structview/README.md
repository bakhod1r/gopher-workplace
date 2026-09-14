# Read A Field Through Its Offset

**Level:** staff
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A generated decoder writes fields by offset because the field is picked from a table at runtime. One offset in the table was computed as the size of the preceding field, and the resulting writes land inside another field's padding — corrupting a neighbour on some architectures and working by luck on others.

## Task

Fix the single planted bug in [structview.go](structview.go):

1. Return a pointer to `p.N` computed with pointer arithmetic.
2. The result must equal `&p.N` exactly.
3. Writing through it must not disturb `Tag` or `Name`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Counter(&r)
Output: &r.N
```

**Example 2:**

```
Input:  *Counter(&r) = 5
Output: r.N == 5
```

**Example 3:**

```
Input:  *Counter(&r) = ^uint64(0)
Output: Tag and Name unchanged
```

_Explanation:_ The write stays inside N.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **unsafe.Offsetof** | The field's actual byte offset, padding included — the only correct source for this. |
| 2 | **Sizeof is not an offset** | Summing preceding field sizes ignores the alignment padding between them. |
| 3 | **unsafe.Add** | Advances an unsafe.Pointer by a byte count in one supported step. |

## Hint

The distance from the struct's start to `N` is not the size of what comes before it.

## Validate

```bash
make verify
```
