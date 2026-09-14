# Tree Size

**Level:** junior  
**Topic:** 12-design-patterns-in-go — composite

## Context

A backup tool reports how much space a path occupies. The reporting code kept
asking "is this a file or a folder?" and branching, which meant every new call
site had to know the difference. The composite pattern removes the question: a
file and a directory both answer `Size()`, so the caller just asks.

## Task

Implement the stub(s) in [compositesize.go](compositesize.go):

1. Implement `File.Size` — a leaf reports its own byte count.
2. Implement `Dir.Add` — append the given children to the directory and return
   the same `*Dir`, so calls chain.
3. Implement `Dir.Size` — the total bytes of everything below it, at any depth.
   A directory contributes nothing of its own; an empty directory is `0`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  File{"a.txt", 12}.Size()
Output: 12
```

**Example 2:**

```
Input:  NewDir("root").Add(File{"a", 3}, File{"b", 4}).Size()
Output: 7
```

_Explanation:_ the directory adds up its children and nothing else.

**Example 3:**

```
Input:  NewDir("root").Add(File{"top", 10}, NewDir("sub").Add(File{"a", 5})).Size()
Output: 15
```

_Explanation:_ `sub` is a `Node` like any other, so `root` treats it the same way
it treats `top` — it just asks for its size.

**Example 4:**

```
Input:  NewDir("empty").Size()
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite pattern** | Leaf and container implement one interface, so a client walks the tree without type checks. |
| 2 | **Interfaces** | `Node` is satisfied by `File` (value receiver) and `*Dir` (pointer receiver); the method set decides which one goes in the slice. |
| 3 | **Recursion** | `Dir.Size` calls `Size` on children, which may be dirs — the base case is a leaf, or an empty child list. |
| 4 | **Slices** | `Children` is a slice of interface values; `append` in `Add` grows it, and returning `d` is what makes chaining work. |
| 5 | **Pointers and receivers** | `Add` must use a pointer receiver, otherwise the append writes to a copy and is lost. |
| 6 | **Zero values** | A `Dir` with a nil `Children` slice ranges zero times and sums to `0` — no special case needed. |

## Hint

`Dir.Size` never asks what kind of child it is holding. It calls `Size()` and
adds the answer.

## Validate

```bash
make verify
```
