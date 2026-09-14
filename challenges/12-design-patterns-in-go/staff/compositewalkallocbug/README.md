# Every Path From Scratch

**Level:** staff  
**Topic:** 12-design-patterns-in-go — composite

## Context

`Paths` powers the admin tree view and the export job. On the test fixtures — a
dozen nodes — it is instant. On a real customer's tree it takes minutes, and the
time grows far faster than the tree does: doubling the number of nodes makes it
four times slower.

The walk hands every visitor the ancestors of the node it is visiting. `Paths`
ignores them and goes looking for each node from the root instead.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[compositewalkallocbug.go](compositewalkallocbug.go). Find it and fix it.

Required behaviour of `Paths`:

- the full slash-separated path of every node, in pre-order;
- **linear** in the number of nodes: the graded tests put a wall-clock ceiling on
  a 16 000-node tree and check that doubling the tree does not quadruple the time;
- nodes that share a name still get distinct paths;
- a nil root yields nil.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
Paths(NewDir("root", &File{"a",1}, NewDir("sub", &File{"b",2})))
Output: ["root", "root/a", "root/sub", "root/sub/b"]
```

**Example 2:**

```
Paths over a 16 000-node tree
Output: 16 000 paths, in well under half a second
```

**Example 3:**

```
time(8 000 nodes) ÷ time(4 000 nodes)
Output: about 2 — not about 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The walk already has the context** | A traversal knows the path to the current node. Recomputing it from the root discards the information the walk was maintaining. |
| 2 | **Accidentally quadratic** | O(n) work inside an O(n) loop. Each half looks reasonable; the product is what ships. |
| 3 | **Cost per element, not per call** | The question to ask about any per-node helper is what it costs *per node*, and whether that cost depends on n. |
| 4 | **Reused buffers** | A `[]byte` prefix rebuilt per node — reusing its capacity — turns path building into appends with no per-node growth. |
| 5 | **`string(bytes)` copies** | One deliberate copy per path is the cost of returning immutable strings; that is the constant you are allowed. |
| 6 | **Small fixtures hide asymptotics** | At n = 12, quadratic is invisible. Performance tests need sizes where the shape shows. |
| 7 | **Ratio assertions** | Comparing two sizes tests the growth *rate*, which is far more stable across machines than any absolute number. |

## Hint

The visitor's second parameter is named `_`.

## Validate

```bash
make verify
```
