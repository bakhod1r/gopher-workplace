# Quadratic Render

**Level:** staff  
**Topic:** 06-design-patterns-in-go — builder

## Context

`Render` is on the response path and documents run to tens of thousands of lines.
The profile shows almost all of the handler's allocations inside it, and the cost
grows faster than the document does: doubling the line count roughly quadruples the
bytes copied.

The builder already tracks the exact output size in `size` — nothing uses it.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[buildergrowbug.go](buildergrowbug.go). Find it and fix it.

The graded test asserts a flat ceiling: **at most 4 allocations per `Render`**, at
1024 and at 8192 lines. The rendered text must not change.

Everything outside the markers stays as it is, except that adding an import is
allowed if your fix needs one.

## Examples

**Example 1:**

```
Input:  NewDoc().Line("a").Line("b").Render()
Output: "a\nb\n"
```

**Example 2:**

```
Input:  NewDoc().Line("a").Line("").Line("b").Render()
Output: "a\n\nb\n"      // empty lines are preserved
```

**Example 3:**

```
testing.AllocsPerRun(20, func() { sink = d.Render() })   // 8192 lines

Want: <= 4
Got:  8192
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | The accumulating phase can record cheap facts — here the final size — that make the render phase trivial. |
| 2 | **String immutability** | `out += l` allocates a new string and copies everything written so far; N lines means N allocations and O(N²) bytes copied. |
| 3 | **strings.Builder** | It writes into a growable buffer and hands out the result without a final copy. |
| 4 | **Preallocation** | `Grow(d.size)` turns the amortised growth (several reallocations) into exactly one. |
| 5 | **Allocation-graded tests** | `AllocsPerRun` at two sizes distinguishes "constant" from "linear" — a single size cannot. |
| 6 | **Repeatability** | `Render` must stay callable twice with the same result, so it cannot consume the accumulated state. |

## Hint

`d.size` is already the exact length of the answer.

## Validate

```bash
make verify
```
