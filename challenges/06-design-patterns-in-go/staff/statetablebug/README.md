# The Table Rebuilt On Every Packet

**Level:** staff  
**Topic:** 12-design-patterns-in-go — state

## Context

The connection state machine is built once and fired at on every packet. It was
written against a flat `[]Transition` because a slice is easy to declare in a config
file, and the lookup "just scans it". Profiling a busy node puts a third of the CPU
inside `Fire`, all of it in map allocation, and the GC pressure tracks the *size of
the protocol table* rather than the packet rate.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[statetablebug.go](statetablebug.go). Find it and fix it.

`Fire` must resolve `(current state, event) → next state` with **zero allocations**
per successful call, and at a cost that does not grow with the number of arcs. The
observable behaviour is already correct and must stay so, including "the first of two
duplicate arcs wins". `New` may do whatever work it likes — it runs once.

The graded test measures `testing.AllocsPerRun` on a 16-state and a 512-state table
and requires 0 in both, so a per-call cost that scales with the table cannot hide
behind a small fixture.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
AllocsPerRun of a successful Fire

Want: 0 on a 16-state table and 0 on a 512-state table
Got:  3 and 5 — the count grows with the table
```

**Example 2:**

```
BenchmarkFire on a 512-state table

Want: ~24 ns/op, 0 B/op, 0 allocs/op
Got:  ~8284 ns/op, 82000 B/op, 5 allocs/op
```

**Example 3:**

```
arcs: {a -go-> first}, {a -go-> second}
m.Fire("go")
Output: State() == "first"      // already correct, and must stay correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern** | The transition table is immutable after construction, so it is derived data that belongs to the constructor. |
| 2 | **Precompute vs recompute** | Work whose inputs never change between calls has no business on the hot path. |
| 3 | **Allocation profiling** | `make(map...)` in a hot function allocates the header and, as it grows, its buckets — five allocations at 512 arcs. |
| 4 | **`testing.AllocsPerRun`** | Measured at two sizes it separates a constant per-call cost from one that scales with the input. |
| 5 | **Amortisation** | O(arcs) per event becomes O(1) per event plus O(arcs) once; the index is built exactly where it is paid for. |
| 6 | **Preserving semantics while optimising** | Duplicate-arc precedence and the nil-map lookup must survive the rewrite unchanged. |

## Hint

Everything `Fire` computes from `m.arcs` depends only on `m.arcs`. Look at what `New`
has already built and never used.

## Validate

```bash
make verify
```
