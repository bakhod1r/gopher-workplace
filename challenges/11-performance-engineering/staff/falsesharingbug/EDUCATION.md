# Eight Workers Counting Are Slower Than One

## Intuition

Caches are coherent at cache-line granularity, not at variable granularity. Eight `int64` counters packed adjacently occupy one 64-byte line, so eight cores writing "their own" counter are all writing the same line — and each write invalidates it everywhere else. The program has no shared state; the hardware sees nothing but shared state.

## Approach

1. Space the slots a full cache line apart.

## Solution

```go
stride := CacheLine / int(unsafe.Sizeof(int64(0)))
```

Writing `stride := 8` is the same number with less explanation. The structural alternative is a slice of a padded struct:

```go
type padded struct {
	v   int64
	_   [CacheLine - 8]byte
}
```

## Walkthrough

The stride test asserts the layout directly, which is the only part of this that can be checked deterministically — a timing comparison between the two layouts is real but far too machine-dependent to gate a build on. The correctness tests exist to make sure the fix does not break the indexing: with a stride, worker `i` lives at `i*stride`, which the accessors already do.

Note what this puzzle is *not*: there is no data race here, because each worker touches only its own slot. `-race` is clean both before and after. False sharing is a performance defect in correct code, which is exactly why it survives review.

## Pitfalls

- Padding the struct but then storing those structs in a slice whose element size the compiler rounds differently than you assumed — measure `unsafe.Sizeof`.
- Assuming 64 bytes everywhere: some architectures use 128-byte lines, and adjacent-line prefetching effectively doubles it on others.
- Padding a counter that is not actually hot; the memory cost is real and the benefit only exists under concurrent writes.
