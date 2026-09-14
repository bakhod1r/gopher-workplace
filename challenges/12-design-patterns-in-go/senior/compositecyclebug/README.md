# The Walk That Never Ended

**Level:** senior  
**Topic:** 12-design-patterns-in-go — composite

## Context

The composite is described as a tree, and for two years it was one. Then the
importer gained a "recently used" folder that links real directories in a second
time, and a mount got wired back to its own parent.

Now a size query on one particular customer's tree does not return a wrong
number. It kills the process:

```
runtime: goroutine stack exceeds 1000000000-byte limit
fatal error: stack overflow
```

Children are plain pointers. Nothing ever stopped the structure from being a
graph — the walk just assumed it was not.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[compositecyclebug.go](compositecyclebug.go). Find it and fix it.

Required behaviour of `Walk`:

- pre-order over a tree: a directory before its children, children in order;
- a node linked in from two places is reported **once**, at the first place the
  walk reaches it;
- a cycle — a directory that is its own ancestor, at any depth — terminates;
- a nil root yields nil.

`Size`, `Names` and `HasCycle` are built on `Walk` and must all become finite.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
loop := NewDir("loop", &File{"a",1}); loop.Add(loop)
Names(loop)
Output: ["loop", "a"] — and it returns
```

**Example 2:**

```
shared := NewDir("shared", &File{"s",5})
Names(NewDir("root", shared, NewDir("other", shared)))
Output: ["root", "shared", "s", "other"]
```

**Example 3:**

```
a, b := NewDir("a", &File{"x",2}), NewDir("b", &File{"y",3}); a.Add(b); b.Add(a)
a.Size()
Output: 5 — each file counted once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite is a graph** | Nothing in a pointer-linked composite enforces treeness. Code that assumes a tree is assuming an invariant nobody maintains. |
| 2 | **Visited sets** | Graph traversal needs identity-keyed memory of what it has already reported; without it, a cycle is unbounded recursion. |
| 3 | **Pointer identity as a key** | Interface values holding pointers compare by pointer, so `map[Node]bool` is the identity set — names would merge unrelated nodes. |
| 4 | **Sharing vs cycling** | A node reachable twice is legal and common; a node that is its own ancestor is the pathological case. A visited set handles both. |
| 5 | **Stack overflow is fatal** | Unlike a panic, it cannot be recovered and takes the process, so "eventually it errors" is not a defence. |
| 6 | **Idempotent aggregation** | Once nodes can repeat, sums must be defined over *distinct* nodes or the answer depends on the linking. |
| 7 | **Testing for termination** | Assert that a call finishes at all — run it in a goroutine, race it against a timer. |

## Hint

The walk remembers where it is going. It never remembers where it has been.

## Validate

```bash
make verify
```
