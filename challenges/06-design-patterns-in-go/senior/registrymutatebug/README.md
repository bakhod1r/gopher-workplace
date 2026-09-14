# The Snapshot That Wasn't

**Level:** senior  
**Topic:** 06-design-patterns-in-go — registry

## Context

The backend registry is read from every request and written only by the config
reloader, so it is carefully locked: `RLock` on the read paths, `Lock` on the
writes, and `SetEnabled` as the one supported way to change a backend.

Then the admin page — which only ever *reads* — starts corrupting production. A
what-if calculation that flips a flag on the data it was handed leaves that flag
flipped for real traffic. The locking is right. The thing being handed out is not.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[registrymutatebug.go](registrymutatebug.go). Find it and fix it.

Required behaviour of `Snapshot`:

- it returns the registry's current contents, keyed by name;
- nothing the caller does to the returned map **or to what it points at** may
  reach the registry — deleting entries, editing fields, all of it;
- two snapshots are independent of each other;
- a snapshot taken later sees changes made in the meantime; one taken earlier does
  not;
- an empty registry yields an empty, non-nil map.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
snap := r.Snapshot(); snap["us"].Weight = 99
r.Lookup("us")
Output: the registered weight, 10
```

**Example 2:**

```
first, second := r.Snapshot(), r.Snapshot(); first["us"].Region = "moon"
second["us"].Region
Output: "us-east"
```

**Example 3:**

```
before := r.Snapshot(); r.Register(Backend{Name: "sa"})
before["sa"]
Output: missing — a snapshot is of a moment
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry pattern** | A registry is shared mutable state by definition; its API decides who is allowed to mutate it. |
| 2 | **Shallow vs deep copy** | Copying a `map[string]*T` duplicates the map header and the *pointers*. The values stay shared — the copy is a second door to the same rooms. |
| 3 | **Escaping references** | Locking protects the map, not what leaves through the return value. A pointer handed out is a permission granted. |
| 4 | **Snapshot semantics** | "A snapshot of a moment" means detached in both directions: later writes do not appear in it, and its edits do not appear anywhere. |
| 5 | **Value copies as a defence** | Dereferencing into a fresh value (`copied := *b`) makes the copy structural — the caller cannot reach the original at all. |
| 6 | **Pointers in APIs** | `map[string]*Backend` invites mutation; `map[string]Backend` would have made this bug impossible. The signature is part of the contract. |
| 7 | **Read locks and aliasing** | `RLock` guarantees a consistent read *during* the call. It says nothing about what the caller does after it returns. |

## Hint

The map is new. Ask what its values point at.

## Validate

```bash
make verify
```
