# Every Path From Scratch

## The bug

`Paths` throws away the ancestors the walk gives it and searches for each node
from the root:

```go
Walk(root, func(n Node, _ []*Dir) {
	out = append(out, pathTo(root, n))     // a full walk, per node
})
```

`pathTo` walks the entire tree looking for one node. Doing that once per node
makes `Paths` O(n²): 16 000 nodes means 256 million node visits, each with a
closure call and an interface comparison.

## Why it looks correct

Both halves are defensible in isolation. `pathTo(root, target)` is a reasonable
utility — "what is this node's path?" — and reads as a clean, self-contained
helper. `Paths` is a one-line visitor over the tree. Neither function contains
anything that looks slow.

The parameter list is where the tell is, and it is easy to miss: the visitor
signature offers `ancestors []*Dir`, and this one names it `_`. The information
needed to build the path in constant time is being handed over and dropped.

Test fixtures cement the mistake. A dozen nodes run in microseconds either way,
so the quadratic version ships, works in staging, and becomes a customer-specific
"performance issue" that correlates with tree size — which nobody measures.

## The fix

Build each path from the prefix the walk is already maintaining, into a buffer
that is reused:

```go
var out []string
prefix := make([]byte, 0, 256)
Walk(root, func(n Node, ancestors []*Dir) {
	prefix = prefix[:0]
	for _, a := range ancestors {
		prefix = append(prefix, a.Name()...)
		prefix = append(prefix, '/')
	}
	prefix = append(prefix, n.Name()...)
	out = append(out, string(prefix))
})
return out
```

Per node: one pass over its ancestors (depth, not n) and one string copy. On a
tree of any realistic shape that is linear overall, and the `prefix` buffer's
capacity is reused for every node instead of being re-allocated.

`string(prefix)` is the one deliberate copy — it has to be, or every path would
alias a buffer that is about to be overwritten.

## Walkthrough

`TestPathsAreLinearInTheNumberOfNodes` runs 16 000 nodes against a 500ms ceiling.
The quadratic version needs about a second here — and this is a *balanced* tree
built for the test; a real, deeper tree makes it far worse.

`TestDoublingTheTreeDoesNotQuadrupleTheWork` is the assertion that survives
running on someone else's laptop. Absolute timings vary by an order of magnitude
across machines; the *ratio* between 4 000 and 8 000 nodes does not. Linear work
doubles, quadratic work quadruples, and the test allows 3× before failing.

`TestDuplicateNamesGetDistinctPaths` guards a shortcut that would otherwise look
attractive: indexing nodes by name to avoid the re-walk. Names are not unique in a
tree; positions are.

## Pitfalls

- Keeping `pathTo` but memoising it in a `map[Node]string`: it removes the
  repeated searches for nodes already seen and still walks the tree for each new
  one — the map is populated in the wrong order to help.
- `strings.Join(names, "/")` per node: correct and linear, but it allocates a
  fresh `[]string` and a fresh string every node; the reused buffer avoids one of
  the two.
- Building the prefix with `+=` in a loop: quadratic *within* each path.
- Keeping a `[]byte` prefix and appending the child without truncating it first —
  paths accumulate their siblings.
- Returning `unsafe`-style views of the shared buffer instead of `string(prefix)`:
  every returned path would change as the walk continues.
- Storing the `ancestors` slice the walk hands you: it is reused between calls,
  so it must be read, not retained.
- Benchmarking only the small fixture. Asymptotic bugs are invisible below the
  size where they matter.
