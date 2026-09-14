# The Profile Shows One Function Doing Everyone's Work

## Intuition

An interner's contract is "equal names share one copy". The key must therefore be the name itself. Trimming to the part after the last dot makes `a.Foo` and `b.Foo` the same key, so the second symbol silently receives the first one's string.

## Approach

1. Key the map on the full name.

## Solution

```go
key := name
```

The surrounding `strings.TrimSpace` stays: normalising away stray whitespace is fine, because it cannot merge two symbols that differ in a meaningful character.

## Walkthrough

`Intern("a.Foo")` stores key `Foo`. `Intern("b.Foo")` computes the same key, finds a hit, and returns `"a.Foo"` — so every later report attributes `b.Foo`'s samples to `a.Foo`, and `Len` says one symbol where there are two. The interning still "works" in the sense of saving memory; it just merges call sites that have nothing to do with each other.

## Pitfalls

- Interning on a hash of the name without keeping the name to confirm the match — a collision does exactly what this bug does.
- Lowercasing or trimming keys "to be safe"; in Go, case is part of the identifier and of its visibility.
- Holding interned strings that were sliced out of a large buffer, which keeps the whole buffer alive.
