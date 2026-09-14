# The Sequence That Runs Dry

**Level:** senior  
**Topic:** 06-design-patterns-in-go — iterator

## Context

`Feed.All()` returns an `iter.Seq[string]`. Callers that hold on to one — a
validation pass followed by a render pass, a `Contains` check before a loop — report
that the second pass sees nothing. Worse, a `Contains` that matched early leaves the
feed apparently truncated at the match, and two "independent" sequences taken from
the same feed steal items from each other.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in [iterresumebug.go](iterresumebug.go).
Find it and fix it.

Required behaviour:

- every `range` over a returned sequence starts at the first item;
- breaking out of a range does not consume anything for the next range;
- two sequences from the same feed, and two nested ranges over *one* sequence, do
  not interfere;
- the items read are those present when the sequence is ranged, not when `All` was
  called.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
seq := f.All()          // feed holds a, b, c, d
first  := collect(seq)
second := collect(seq)

Want: [a b c d] and [a b c d]
Got:  [a b c d] and []
```

**Example 2:**

```
Contains(seq, "b"); Contains(seq, "a")

Want: true, true
Got:  true, false      // the first search ate a and b
```

**Example 3:**

```
for it := range f.All()
Output: a, b, c, d      // a single fresh range is already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | A *sequence* is a factory of traversals; a *cursor* is one traversal. `iter.Seq` is the former. |
| 2 | **Restartability** | `range seq` calls `seq` afresh every time, so a correct sequence has no memory between calls. |
| 3 | **Closure capture** | A variable declared beside the returned function is shared by every call to it; one declared inside is per-call. |
| 4 | **Where state lives** | Traversal position is per-traversal state, so its scope must be the function body, not the enclosing frame. |
| 5 | **Re-entrancy** | Nested ranges over one sequence run two traversals at once — impossible with a single shared index. |
| 6 | **Lazy reads** | Reading the backing slice inside the closure is what lets a late `Add` still be seen. |

## Hint

Count how many traversals share that one variable.

## Validate

```bash
make verify
```
