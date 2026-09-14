# Depth the Caller Chooses

**Level:** staff  
**Topic:** 12-design-patterns-in-go — composite

## Context

The tree mirrors whatever the client sends: one directory per path segment for a
sync client, one node per entry for an archive importer. Depth is therefore
chosen by whoever is on the other end of the connection.

A crafted upload — a few hundred kilobytes describing a hierarchy a hundred
thousand levels deep — takes the process down:

```
runtime: goroutine stack exceeds 1000000000-byte limit
fatal error: stack overflow
```

Not a panic. `recover` does not see it, the request cannot fail in isolation, and
every other in-flight request dies with it.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[compositedepthbug.go](compositedepthbug.go). Find it and fix it.

Required behaviour of `Walk`:

- pre-order: a directory before its children, children in order;
- **stack usage independent of depth** — the graded test measures the call depth
  at the deepest node on a 10-deep tree and a 20 000-deep one and compares them;
- a 100 000-deep chain is walked completely;
- a nil root visits nothing.

`Names` and `TotalSize` are built on `Walk` and must keep working.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
Names(NewDir("root", &File{"a",1}, NewDir("sub", &File{"b",2})))
Output: [root a sub b]
```

**Example 2:**

```
len(Names(chainOfDepth(100_000)))
Output: 100_001 — and the process survives
```

**Example 3:**

```
stack frames at the deepest node: 10-deep tree vs 20_000-deep tree
Output: the same number
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite depth is input** | Tree shape comes from data. Anything that scales with depth scales with what a caller can send. |
| 2 | **Stack overflow is fatal** | Unlike a panic it cannot be recovered; one request takes the process. That makes recursion depth a availability concern, not a style one. |
| 3 | **Recursion → explicit stack** | Any recursive traversal converts to a loop over a slice used as a stack; the memory moves to the heap, where it can grow. |
| 4 | **Pre-order with a stack** | Push children in *reverse* so the leftmost is popped first — the detail that keeps the order identical. |
| 5 | **Go's growable stacks** | They grow by copying, up to a hard limit. "It worked at depth 10 000" says nothing about depth 10 000 000. |
| 6 | **Heap vs stack failure modes** | A heap-allocated stack can be bounded, measured, and made to return an error. The goroutine stack can only die. |
| 7 | **Measuring stack depth** | `runtime.Callers` inside the visitor turns "is this recursive?" into an assertion no benchmark could make. |

## Hint

The function is correct. Ask what it costs per level of the tree, and where that
cost lives.

## Validate

```bash
make verify
```
