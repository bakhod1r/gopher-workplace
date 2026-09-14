# One Lookup at a Time

**Level:** staff  
**Topic:** 06-design-patterns-in-go — registry

## Context

The registry is read on every request and written a few dozen times at start-up.
It uses a `sync.RWMutex`, which is exactly right for that shape — many readers at
once, a writer alone.

Under load the service does not saturate CPU; it queues. Profiles show goroutines
piled up in `sync.(*Mutex).lockSlow` under the registry, and throughput stops
scaling past a handful of cores no matter how many are added. The lock is the
right *type*. The read path asks it for the wrong thing.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[registryrwbug.go](registryrwbug.go). Find it and fix it.

Required behaviour of `Lookup`:

- returns the registered codec, or `nil, false`;
- **many goroutines must be able to be inside it at the same time** — the graded
  test holds eight lookups in the critical section simultaneously and fails if
  they are serialised;
- a writer still excludes readers: registrations remain safe and visible
  afterwards;
- the instrumentation hook keeps being called from inside the critical section.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
r.Lookup("gzip")
Output: the codec, true
```

**Example 2:**

```
8 goroutines call Lookup; each blocks inside until all 8 have arrived
Output: all 8 arrive — peak concurrency 8, not 1
```

**Example 3:**

```
r.Register("late", c) while lookups run; r.Lookup("late")
Output: the codec, true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`RWMutex` semantics** | `Lock` excludes everybody; `RLock` excludes only writers. The type does nothing on its own — the call site chooses. |
| 2 | **Contention, not work** | The read is nanoseconds. The queue in front of it is what shows up in the profile, and it grows with core count. |
| 3 | **Amdahl's law in practice** | A serialised section on every request caps total throughput regardless of how many cores you add. |
| 4 | **Reader/writer asymmetry** | Registries are read millions of times and written a handful; optimise for the path that runs. |
| 5 | **`lockSlow` in profiles** | Goroutines parked in the mutex's slow path are the signature of exclusion where sharing was intended. |
| 6 | **Testing concurrency properties** | "Can N of these run at once?" is testable: hold each one inside the critical section until all N have arrived. |
| 7 | **Correctness is not enough** | The buggy version returns perfect answers. Only a test that measures *concurrency* can tell the two apart. |

## Hint

Every other read path in the file takes one kind of lock. The request path takes
the other.

## Validate

```bash
make verify
```
