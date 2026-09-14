# The Copied Once

**Level:** staff  
**Topic:** 06-design-patterns-in-go — singleton

## Context

Each named pool opens one connection, lazily, guarded by a `sync.Once`. Connection
counts say otherwise: the database sees one connection per *lookup*, and under load
the pool churns through hundreds. `go vet` has something to say about it too.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[singletononcecopybug.go](singletononcecopybug.go). Find it and fix it.

Every lookup of a name must reach the same pool, so its connection is opened once and
shared. The graded test runs **under the race detector** (`make test` passes `-race`)
with 32 goroutines resolving one name simultaneously; `make verify` also runs
`go vet`, which flags this bug by name.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Register("b"); Lookup("b").Conn(); Lookup("b").Conn()

Want: the same connection, Opens() == 1
Got:  two connections, Opens() == 2
```

**Example 2:**

```
go vet ./...

Got: assignment copies lock value: Pool contains sync.Once contains sync.noCopy
```

**Example 3:**

```
Register("c"); Register("d"); Lookup("c").Conn(); Lookup("d").Conn()
Output: Opens() == 2      // different pools do open different connections
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | "One per name" only holds if every lookup returns the *same object*, not an equal one. |
| 2 | **sync types must not be copied** | `sync.Once`, `Mutex`, `WaitGroup` all embed `noCopy`; a copy carries a fresh, unrelated state. |
| 3 | **go vet copylocks** | The compiler allows the copy; `vet` is the tool that catches it, which is why `vet` belongs in the verify gate. |
| 4 | **Value vs pointer semantics** | Returning `*p` dereferenced and re-addressed produces a new object that merely looks like the original. |
| 5 | **Defensive copies** | Sound for plain data, wrong for anything holding synchronisation or identity. |
| 6 | **Symptom shape** | "Initialises once per caller instead of once per process" almost always means a copied `Once`. |

## Hint

Run `go vet` and read the line it points at.

## Validate

```bash
make verify
```
