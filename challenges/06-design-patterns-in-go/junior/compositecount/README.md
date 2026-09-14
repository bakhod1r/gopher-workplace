# Counting Leaves and Branches

**Level:** junior  
**Topic:** 12-design-patterns-in-go — composite

## Context

The indexer prints a one-line summary before it starts: "4 files in 4
directories". The tree it walks is a composite — files and directories are both
`Node` — but this report is one of the few places that genuinely needs to tell
them apart, so the traversal is uniform and only the tally branches.

## Task

Implement the stub(s) in [compositecount.go](compositecount.go):

1. `CountFiles(n)` — how many leaves sit at or below `n`.
2. `CountDirs(n)` — how many directories sit at or below `n`, counting `n`
   itself when it is one.
3. `Count(n)` — both numbers from a **single** traversal of the tree.

A `nil` node counts as zero everywhere. All three must agree with each other.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  CountFiles(File{"a"}), CountDirs(File{"a"})
Output: 1, 0
```

**Example 2:**

```
Input:  Count(NewDir("d", File{"a"}, NewDir("s")))
Output: 1, 2
```

_Explanation:_ one leaf; `d` and `s` are both directories, and `d` counts itself.

**Example 3:**

```
Input:  Count(NewDir("empty"))
Output: 0, 1
```

**Example 4:**

```
Input:  Count(nil)
Output: 0, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite pattern** | The traversal is uniform over `Node`; only the tally asks what kind of node it reached. |
| 2 | **Type switches** | `switch t := n.(type)` recovers the concrete type from the interface — and the `*Dir` case is what gives you `Children`. |
| 3 | **Interfaces and nil** | A `Node` holding nothing at all is `n == nil`; the traversal has to survive being handed one. |
| 4 | **Recursion** | Each function calls itself on the children and adds up what comes back; the leaf is the base case. |
| 5 | **Multiple return values** | `Count` returns two named results, so one walk answers both questions instead of two walks answering one each. |
| 6 | **Pointer vs value receivers** | `File` satisfies `Node` by value, `*Dir` by pointer — so the type switch case is `*Dir`, not `Dir`. |

## Hint

`Count` is not `CountFiles` plus `CountDirs` — it is one recursion that adds both
of its children's totals to its own.

## Validate

```bash
make verify
```
