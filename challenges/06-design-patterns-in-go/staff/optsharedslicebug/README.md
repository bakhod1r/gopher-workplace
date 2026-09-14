# Shared Option Slice

**Level:** staff  
**Topic:** 12-design-patterns-in-go — functional options

## Context

An earlier commit gave the package's default option slice spare capacity, so that
appending the caller's options "doesn't have to grow the slice". It worked: the
allocation disappeared from the profile. Then, under load, connections started
coming up with ports belonging to other connections, and `-race` lit up.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[optsharedslicebug.go](optsharedslicebug.go). Find it and fix it.

The graded tests run **under the race detector** (`make test` passes `-race`) with
16 goroutines calling `New` concurrently. Every call must produce exactly its own
configuration, and the package defaults must survive unchanged.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New(WithPort(9000))
Output: Config{Host: "localhost", Port: 9000, MaxConns: 100, TLS: false}
```

**Example 2:**

```
16 goroutines, each looping New(WithPort(9000+w))

Want: every result carries that goroutine's own port
Got:  New(WithPort(9000)) = localhost:9015     // another goroutine's option
```

**Example 3:**

```
go test -race

Want: ok
Got:  WARNING: DATA RACE — write at base[3] by goroutine 9, previous write by goroutine 12
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | Two option lists never need to be merged into one to be applied in order. |
| 2 | **append and capacity** | `append(s, …)` writes **in place** whenever `cap(s) > len(s)` — the "no allocation" win is exactly what makes the array shared. |
| 3 | **Aliasing package state** | Every `New` call gets a slice header over the same backing array, so every call writes to the same memory. |
| 4 | **Data races** | Two goroutines writing `base[3]` is a race even though neither ever touches `base`'s length. |
| 5 | **Race-graded tests** | `-race` turns "works on my machine" into a deterministic failure; the corrupted-value assertion catches it even without the detector. |
| 6 | **Full-slice expressions** | `base[:len(base):len(base)]` caps the slice so `append` must copy — a fix, but one that reintroduces the allocation. |

## Hint

Adding spare capacity did not make `append` cheaper. It made it destructive.

## Validate

```bash
make verify
```
