# The Iterator That Will Not Stop

**Level:** senior  
**Topic:** 06-design-patterns-in-go — iterator

## Context

A log buffer exposes its entries as an `iter.Seq[string]`. Every consumer that reads
the whole log is happy. Every consumer that stops early — the "find the first error"
search, a `break` in a handler — crashes the process with

```
runtime error: range function continued iteration after loop body exit
```

and the read counters show the log producing entries long after nobody was listening.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in [iterstopbug.go](iterstopbug.go). Find it
and fix it.

Required behaviour:

- yielding continues while `yield` reports `true`;
- once `yield` reports `false`, the iterator returns immediately — no further `yield`
  call, and no further entry read (so `Reads` stops climbing);
- a full traversal still visits every entry, oldest first, and the sequence stays
  restartable.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
yield reports false on the very first entry

Want: yield called once
Got:  yield called 5 times, and the 2nd call panics
```

**Example 2:**

```
l.FirstWithPrefix("err:")  on a 5-entry log whose 3rd entry matches

Want: "err: disk lost", true, with 3 entries read
Got:  panic — the range loop returned, the iterator kept going
```

**Example 3:**

```
for e := range l.Entries()   // consumed to the end
Output: every entry, oldest first      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | The consumer decides when traversal ends; the producer's job is to notice. |
| 2 | **The `yield` contract** | `yield` returns `false` exactly once, and calling it again is a runtime panic, not a no-op. |
| 3 | **How `break` is compiled** | `range` over a function turns the body into `yield`; `break`, `return`, and `goto` out of it all make `yield` report `false`. |
| 4 | **Ignored return values** | `yield(e)` compiles fine with its result discarded — the compiler cannot see the protocol you just broke. |
| 5 | **Work done per element** | Stopping matters beyond correctness: production past the stop is wasted (or, for a real source, unbounded) work. |
| 6 | **Testing an iterator directly** | Calling `seq(func(v) bool { return false })` by hand tests the protocol without relying on a panic. |

## Hint

`yield` has a return value. Nothing in this function looks at it.

## Validate

```bash
make verify
```
