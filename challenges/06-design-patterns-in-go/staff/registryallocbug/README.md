# A Sorted Copy Per Request

**Level:** staff  
**Topic:** 06-design-patterns-in-go — registry

## Context

The registry holds a few dozen codecs and resolves one per request. Profiles from
the last release show a surprising amount of time in `runtime.mallocgc` and
`sort`, attributed to the request path — and the amount grows every time a team
adds a codec.

`Lookup` is a binary search. Binary search is the fast one. The problem is what it
searches.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[registryallocbug.go](registryallocbug.go). Find it and fix it.

Required behaviour of `Lookup`:

- returns the registered codec, or `nil, false`;
- **allocates nothing** per call, hit or miss;
- costs the same whether the registry holds 32 codecs or 512 — the graded test
  measures both and compares;
- stays safe under concurrent lookups.

`Names` keeps its current shape: sorted, human-facing, allowed to allocate.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
r.Lookup("gzip")
Output: the codec, true — with no allocation
```

**Example 2:**

```
testing.AllocsPerRun(2000, func(){ r.Lookup(name) })   // 32 codecs vs 512
Output: the same number, and that number is 0
```

**Example 3:**

```
r.Lookup("nothing-registered-under-this")
Output: nil, false — also allocation-free
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry pattern** | Writes are rare and reads are per-request; the two paths deserve completely different implementations. |
| 2 | **Maps are already O(1)** | A hash lookup needs no ordering. Sorting to search is a data structure fighting itself. |
| 3 | **Per-call allocation** | `make` inside a request path scales with request rate and feeds the GC; the object's lifetime being short does not make it free. |
| 4 | **Cost that scales with config** | An operation whose cost grows with the number of registered items turns "add a plug-in" into a latency regression. |
| 5 | **`testing.AllocsPerRun`** | Turns "should not allocate" into an assertion, and comparing two sizes turns "should not scale" into one too. |
| 6 | **Big-O of the wrong thing** | O(log n) search over an O(n log n) build per call is O(n log n) per call. The fast part is not the part being paid for. |
| 7 | **Read/write split** | `RWMutex` lets lookups run concurrently — which only helps if a lookup is cheap enough for the concurrency to matter. |

## Hint

The registry is a map. Ask what `Lookup` does before it uses it.

## Validate

```bash
make verify
```
