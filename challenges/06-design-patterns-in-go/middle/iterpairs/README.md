# Stopping Early

**Level:** middle  
**Topic:** 06-design-patterns-in-go — iterator

## Context

A diff tool walks a series of samples two at a time and stops at the first change it
cares about. With a slice-returning helper, "stop at the first" still built the whole
list. With iterators, `break` should mean *stop producing* — but only if every stage
of the pipeline honours the signal `break` sends: `yield` returning `false`.

## Task

Implement the stub(s) in [iterpairs.go](iterpairs.go):

1. `Pairs` — an `iter.Seq2[int, int]` over adjacent pairs `(s[i], s[i+1])`. A slice
   shorter than two elements yields nothing. It must return as soon as `yield`
   reports `false`.
2. `Limit` — wraps a sequence and forwards at most `n` pairs. It is lazy: it pulls
   exactly as many pairs as it yields. Once `n` are delivered it must **stop the
   upstream** by reporting `false` to it, and a `false` from its own consumer must be
   passed back upstream too. For `n <= 0` it yields nothing and never starts `seq`.
3. `Count` — how many pairs a sequence yields.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  for a, b := range Pairs([]int{1, 2, 3, 4})
Output: (1, 2), (2, 3), (3, 4)
```

**Example 2:**

```
Input:  Limit(source-of-4-pairs, 2)
Output: the first 2 pairs — and the source produced exactly 2, not 4
```

**Example 3:**

```
Input:  Limit(source, 0)
Output: nothing; the source is never called
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | The consumer, not the producer, decides when traversal ends. |
| 2 | **The `yield` protocol** | `false` means "the loop body is gone"; calling `yield` again after that panics. |
| 3 | **Propagating a stop** | A wrapper's inner `yield` result is the caller's answer — return it upstream rather than swallowing it. |
| 4 | **Laziness** | Work happens per `yield` call, so a limited pipeline does an amount of work proportional to what was consumed. |
| 5 | **Closure-local state** | `Limit`'s counter lives inside the returned function, keeping the sequence restartable. |
| 6 | **Boundary conditions** | Fewer than two elements, a limit of zero, and a limit past the end all have defined answers. |

## Hint

Inside `Limit`, the value your inner `yield` returns is exactly what you must hand
back to the upstream sequence — plus one extra `false` of your own when the count
runs out.

## Validate

```bash
make verify
```
