# Summing A Slice Of Integers Allocates Once Per Element

## Intuition

An `any` is a two-word pair: a type and a pointer. Assigning an `int64` to one has to put that integer somewhere the pointer can point at, so each assignment allocates — the runtime calls this `convT64`. A loop that reassigns the accumulator every iteration therefore allocates once per element, and each read pays a type assertion as well.

## Approach

1. Give the accumulator the concrete type it holds.

## Solution

```go
var acc int64
for _, v := range values {
	acc += v
}
return acc
```

## Walkthrough

The results are identical either way, so only `AllocsPerRun` distinguishes them: zero for the typed version, one per element for the boxed one. Note that Go keeps a cache of small integer values (0–255), so a fixture of tiny numbers can allocate far less than expected and hide the problem — the test uses 4096 distinct values for that reason.

The general shape to recognise: `any`, `interface{}`, and generic code instantiated over an interface constraint all box. Generics over a type parameter do not.

## Pitfalls

- `[]any` as a "generic" container in a hot path; every element is boxed at insertion.
- Assuming a type assertion is free because it does not allocate — it is a branch on every access.
- Benchmarking with small values and concluding the boxing is cheap, thanks to the small-integer cache.
