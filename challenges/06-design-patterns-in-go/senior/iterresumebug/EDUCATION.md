# The Sequence That Runs Dry

## Intuition

`i := 0` sits in `All`'s frame, not in the closure's. It is therefore created **once
per call to `All`** and captured by reference — every traversal of the returned
sequence shares the same counter. The first range walks it to `len(f.items)`; the
second finds it already there and yields nothing.

That single line quietly turns a sequence into a cursor. The distinction matters
because `range seq` is defined to call `seq` from the top: a sequence is a recipe you
can replay, and consumers rely on that when they check a condition before looping,
range twice, or nest one loop inside another.

## Approach

1. Move the position variable inside the returned closure so each traversal gets
   its own.
2. Leave the read of `f.items` inside the closure too, so it reflects the feed at
   range time.

## Solution

```go
func (f *Feed) All() iter.Seq[string] {
	return func(yield func(string) bool) {
		for i := 0; i < len(f.items); i++ {
			if !yield(f.items[i]) {
				return
			}
		}
	}
}
```

Equivalently, and more idiomatically:

```go
func (f *Feed) All() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, it := range f.items {
			if !yield(it) {
				return
			}
		}
	}
}
```

## Walkthrough

`seq := f.All()` used to allocate one `i`. `collect(seq)` ran it to 4; `collect(seq)`
entered the loop with `i == 4`, failed the condition immediately, and returned an
empty result — no error, no panic, just silence.

`Contains(seq, "b")` is the nastier shape: it stops at index 1, leaving `i == 1`
(the buggy loop's `return` skips the post-statement), so the next traversal starts at
"b" and can never find "a" again. A read-only query mutated the sequence.

With `i` inside, each call gets a fresh `0`. The nested-range test then produces 4×4
pairs: the outer and inner traversals each hold their own index, which is impossible
with one shared variable — the inner loop would drive the shared `i` to the end and
the outer loop would stop after a single item.

## Pitfalls

- Declaring any per-traversal state (`i`, a `seen` map, a filter's counter, a
  `sync.Once`) beside the returned closure rather than inside it.
- Snapshotting `items := f.items` in `All`'s frame: harmless for order, but the
  sequence stops reflecting later `Add` calls.
- "Fixing" it by resetting `i = 0` at the top of the closure — nested and concurrent
  ranges still trample each other.
- Returning a `*Cursor` with a `Next()` method and adapting it to `iter.Seq`: the
  cursor is still one shared traversal.
- Assuming a sequence is single-use because `iter.Pull` exists — `Pull` is how you
  *make* a cursor from a sequence, deliberately and locally.
- Caching the returned closure in a struct field and handing it to several callers,
  which is fine for a correct sequence and fatal for this one.
