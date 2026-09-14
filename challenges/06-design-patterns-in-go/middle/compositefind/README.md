# Finding a node by path

**Level:** middle  
**Topic:** 12-design-patterns-in-go — composite

## Context

A composite tree is easy to walk and awkward to address. Users, config files and
URLs all name a node with a path — `root/sub/a.txt` — and something has to turn
that string into a node, one segment at a time, without pretending that every
node can have children.

The edge cases are where the bugs live: doubled slashes, a trailing slash, a path
that walks *into* a leaf, and the empty path. Each one has to have an answer that
was chosen rather than one that fell out of the parser.

## Task

Implement the stubs in [compositefind.go](compositefind.go):

1. `(*Dir).Child` — the first direct child with that name.
2. `Find` — resolve a slash-separated path starting at root's own name. Empty
   segments are ignored; an all-slashes or empty path is root; descending into a
   file fails; a nil root fails.
3. `Paths` — the full path of every node, pre-order, root first. Every path it
   returns must resolve with `Find`.
4. `Exists` — whether the path resolves.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Find(root, "root/sub/deeper/c.txt")
Output: the file, true
```

**Example 2:**

```
Find(root, "/root//sub/")
Output: the sub dir, true — empty segments are ignored
```

**Example 3:**

```
Paths(NewDir("root", File{"a",1}, NewDir("sub", File{"b",2})))
Output: ["root", "root/a", "root/sub", "root/sub/b"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite pattern** | One interface over leaves and containers; only the code that *descends* needs to tell them apart. |
| 2 | **Type assertion as the descend test** | `n.(*Dir)` answers "can this have children?" — a failed assertion is a normal not-found, not an error. |
| 3 | **Path parsing decisions** | Empty-segment handling, the root-name convention and the empty path are contract, and belong in the doc comment. |
| 4 | **Iterative vs recursive walks** | `Find` follows a single line down the tree, so a loop over segments beats recursion; `Paths` branches, so it recurses. |
| 5 | **Building the prefix on the way down** | Passing the parent path into the recursion is what makes each node's own path available without a second pass. |
| 6 | **Comma-ok as the error style** | Lookups that can legitimately miss return `(T, bool)`; reserve `error` for things that went *wrong*. |
| 7 | **Round-tripping** | `Paths` and `Find` are inverses; a test that feeds one into the other catches separator bugs immediately. |

## Hint

Filter the empty segments out of `strings.Split(path, "/")` before you walk — then
leading, trailing and doubled slashes all stop being special cases.

## Validate

```bash
make verify
```
