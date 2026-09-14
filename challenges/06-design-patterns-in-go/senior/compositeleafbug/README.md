# The File That Accepted Children

**Level:** senior  
**Topic:** 06-design-patterns-in-go — composite

## Context

The composite interface gives every node the same methods, so callers can treat a
file and a directory alike. A leaf cannot hold children, but the interface makes
it implement `Add` anyway — the classic tension of the pattern.

The import job that files documents by path has started losing them. No error, no
log line, no panic: the job reports success, the counters agree, and the documents
are simply not there. They all have one thing in common — the parent path they
were filed under turned out to be a file, not a directory.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[compositeleafbug.go](compositeleafbug.go). Find it and fix it.

Required behaviour:

- `(*File).Add` refuses with `ErrNotAContainer` — always, and it stores nothing;
- a leaf stays a leaf: `Children()` empty, `Size()` unchanged;
- `Insert` under a leaf surfaces that refusal unchanged, and is distinguishable
  from `ErrNotFound` — the node exists, it just cannot hold children;
- directories keep working: `Add` appends, `nil` is `ErrNilChild`.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
f := &File{"a.txt", 1}; f.Add(&File{"b.txt", 2})
Output: ErrNotAContainer — len(f.Children()) == 0
```

**Example 2:**

```
Insert(root, "root/a.txt", &File{"c.txt", 4})
Output: ErrNotAContainer, and root.Size() is unchanged
```

**Example 3:**

```
Insert(root, "root/zzz", n)   vs   Insert(root, "root/a.txt", n)
Output: ErrNotFound vs ErrNotAContainer — two different problems
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite pattern** | The uniform interface is the point *and* the cost: leaves inherit methods they cannot honour. |
| 2 | **Refusal is behaviour** | A leaf's `Add` is not a stub. Refusing is the correct implementation, and the only one that keeps the caller honest. |
| 3 | **Silent success is the worst failure** | Losing data with a nil error beats every other failure mode for time-to-diagnosis, because nothing anywhere records that it happened. |
| 4 | **`error` as part of the contract** | `Add` returns an `error` precisely so a leaf has something to say. A signature that can express the failure and does not is worse than one that cannot. |
| 5 | **Distinguishable errors** | "No such node" and "that node cannot hold children" send the caller to different fixes; one sentinel each. |
| 6 | **Postconditions callers rely on** | `err == nil` from `Add` must mean the child is in the tree and findable. That equivalence is the invariant this bug breaks. |
| 7 | **Interface segregation** | The deeper fix is a separate `Container` interface so leaves never get an `Add` at all — worth knowing, even when the task is to make the existing one honest. |

## Hint

The method compiles, satisfies the interface, and never stores anything. Ask what
it tells the caller.

## Validate

```bash
make verify
```
