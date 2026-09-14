# Finding a node by path

## Intuition

Two shapes, and picking the right one for each function is most of the work.

`Find` never branches: from any node exactly one child can match the next segment,
so the walk is a straight line and a `for` loop over the segments is the natural
form — `cur` moves down, one hop per segment. `Paths` does branch, so it recurses,
carrying the parent's path down with it.

The other idea is that "can I descend?" is a type assertion. A `File` is not a
`*Dir`, the assertion fails, and that failure is the answer to `root/a.txt/x` —
no error type, no sentinel, just not found.

## Approach

1. `Child`: linear scan of `d.Children`, first name match wins.
2. `Find`: nil guard; split on `/` and keep the non-empty segments; no segments
   means root; the first segment must equal `root.Name()`; then for each remaining
   segment assert `cur.(*Dir)` and take `Child`, failing the moment either step
   does.
3. `Paths`: nil guard; a closure `walk(n Node, prefix string)` that computes
   `p := n.Name()` (or `prefix + "/" + n.Name()`), appends it, and — if `n` is a
   `*Dir` — recurses into each child with `p` as the new prefix.
4. `Exists`: `_, ok := Find(root, path); return ok`.

## Solution

```go
func (d *Dir) Child(name string) (Node, bool) {
	for _, c := range d.Children {
		if c.Name() == name {
			return c, true
		}
	}
	return nil, false
}

func Find(root Node, path string) (Node, bool) {
	if root == nil {
		return nil, false
	}
	var segs []string
	for _, s := range strings.Split(path, "/") {
		if s != "" {
			segs = append(segs, s)
		}
	}
	if len(segs) == 0 {
		return root, true
	}
	if segs[0] != root.Name() {
		return nil, false
	}
	cur := root
	for _, seg := range segs[1:] {
		d, isDir := cur.(*Dir)
		if !isDir {
			return nil, false
		}
		child, ok := d.Child(seg)
		if !ok {
			return nil, false
		}
		cur = child
	}
	return cur, true
}

func Paths(root Node) []string {
	if root == nil {
		return nil
	}
	var out []string
	var walk func(n Node, prefix string)
	walk = func(n Node, prefix string) {
		p := n.Name()
		if prefix != "" {
			p = prefix + "/" + n.Name()
		}
		out = append(out, p)
		if d, isDir := n.(*Dir); isDir {
			for _, c := range d.Children {
				walk(c, p)
			}
		}
	}
	walk(root, "")
	return out
}

func Exists(root Node, path string) bool {
	_, ok := Find(root, path)
	return ok
}
```

## Walkthrough

`/root//sub/` splits into `["", "root", "", "sub", ""]`. Dropping the empty
strings leaves `["root", "sub"]` — identical to what plain `root/sub` produces, so
the three "special" slash cases needed no special code at all. The empty path
splits into `[""]`, filters to nothing, and hits the `len(segs) == 0` branch that
returns root.

`root/a.txt/x`: the loop reaches segment `x` with `cur` holding a `File`. The
assertion `cur.(*Dir)` fails, and `Find` reports not found — which is the honest
answer, since no such node exists.

`TestEveryPathResolves` is the round-trip. `Paths` joins with `/` and starts from
the root's own name; `Find` splits on `/` and expects the root's own name first.
Change the convention on one side — say, `Paths` emitting a leading slash — and
this test fails immediately, which is exactly what it is for.

## Pitfalls

- `strings.Split` without filtering: `"root/sub/"` yields a trailing `""` segment
  that matches no child, so a perfectly ordinary path fails.
- Using `strings.TrimPrefix`/`TrimSuffix` instead: it handles one slash, not two.
- Skipping the root-name check, so `other/sub` resolves as if it said `root/sub`.
- Returning an error for a path through a file; missing and malformed are the same
  answer here, and the comma-ok says so.
- `Paths` joining unconditionally with `prefix + "/" + name`, which puts a leading
  slash on the root and breaks the round-trip.
- Recursing in `Find`: it works, but it hides that only one branch can ever match.
- Forgetting the nil root guard in either function — `root.Name()` on a nil
  interface panics.
- Assuming names are unique: `Child` documents first-match-wins, so a duplicate
  shadows rather than errors.
