# Visiting a composite

**Level:** middle  
**Topic:** 12-design-patterns-in-go — composite

## Context

A composite tree mixes leaves and containers behind one interface. Every new
question about the tree — total size, names, deepest path, largest file — is a new
walk, and writing that walk by hand each time means re-deriving the recursion and
re-deriving the type switch. The visitor moves the recursion into the tree once:
nodes know how to report themselves, callers only say what to do per kind.

## Task

Implement the stubs in [compositevisit.go](compositevisit.go):

1. `File.Accept` — report the file to the visitor.
2. `(*Dir).Accept` — report the directory, then let each child report itself, in
   order. The traversal is pre-order: a directory is visited before anything under it.
3. `Names` — every node name at or below root, in visit order; nil root yields nil.
4. `TotalSize` — sum of file `Bytes` at or below root; directories contribute nothing.

`Names` and `TotalSize` must be written *as visitors*, not as a second hand-rolled
recursion — the traversal lives in `Accept`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Names(NewDir("d", File{"a", 1}, NewDir("s")))
Output: ["d", "a", "s"]
```

**Example 2:**

```
TotalSize(NewDir("d", File{"a", 3}, File{"b", 4}))
Output: 7
```

**Example 3:**

```
NewDir("root", File{"a",1}, NewDir("sub", File{"b",2}), File{"c",3}).Accept(v)
Output: v sees root, a, sub, b, c — in that order
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite pattern** | Leaf and container share one interface, so a caller treats "one file" and "a whole tree" alike. |
| 2 | **Visitor pattern** | Double dispatch: the node picks the visitor method, so the visitor never type-switches. |
| 3 | **Traversal ownership** | Recursion belongs in `Accept` once; every new question is then a new visitor, not a new walk. |
| 4 | **Pre-order vs post-order** | Where the self-report sits relative to the child loop *is* the order — it is a specified behaviour, not an accident. |
| 5 | **Closures as accumulators** | A visitor built from closures over a local `[]string` or `int` needs no visitor struct. |
| 6 | **Interfaces and nil** | A nil `Node` interface has no method to call, so the entry points guard before dispatching. |
| 7 | **Value vs pointer receivers** | `File` accepts by value (a copy is cheap and immutable); `*Dir` by pointer, so the visitor sees the real container. |

## Hint

`Names` and `TotalSize` are three lines each once `Accept` is right: declare the
accumulator, hand `Accept` a `FuncVisitor` closing over it, return it.

## Validate

```bash
make verify
```
