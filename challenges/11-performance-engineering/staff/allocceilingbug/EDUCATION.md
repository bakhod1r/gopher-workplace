# The Render Path Copies The Whole Profile To Read One Row

## Intuition

A defensive copy earns its cost when the function is going to mutate or reorder what it was given, or when it must keep a reference after returning. This one does neither: it walks the slice once, compares values, and returns a copy of the winning element. The copy protects nothing and costs one allocation the size of the whole profile per call.

## Approach

1. Scan `entries` directly.

## Solution

```go
best := entries[0]
for _, e := range entries[1:] {
	if e.Value > best.Value || (e.Value == best.Value && e.Name < best.Name) {
		best = e
	}
}
return best, true
```

## Walkthrough

`best` is an `Entry` value, so returning it copies the struct rather than retaining anything from the input — the function is safe to call on a slice the caller keeps mutating afterwards. Nothing escapes, so the whole call allocates zero times, which is what `AllocsPerRun` pins down at 4096 entries.

The waste this removes is not a leak: the copy is collected almost immediately. It shows up as allocation *rate*, and its cost is the GC cycles it forces, not the heap it occupies.

## Pitfalls

- Copying "in case someone mutates it concurrently" — a copy is not synchronisation, and a racing writer corrupts the copy just the same.
- Returning `&entries[i]`, which does retain the caller's array and turns a cheap read into a lifetime problem.
- Keeping the copy but reusing one scratch slice across calls, which trades the allocation for a shared-state bug on a path that may be called concurrently.
