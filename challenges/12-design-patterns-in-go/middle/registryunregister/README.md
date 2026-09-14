# Taking a name back

**Level:** middle  
**Topic:** 12-design-patterns-in-go — registry

## Context

Most registries are written as if registration were permanent: a package-level map
filled by `init()` and never touched again. Then a test needs to install a fake
codec and remove it, a plug-in gets unloaded, a feature flag turns a backend off —
and the missing half of the API turns into a global that nobody can reset between
tests.

Removal has consequences the add-only version never faced: the name has to become
free again, `Names` has to forget it, and "remove something that is not there" has
to be a normal outcome rather than an error, because cleanup paths run twice.

## Task

Implement the stubs in [registryunregister.go](registryunregister.go):

1. `Register` — refuse an empty name (`ErrEmptyName`), a nil codec (`ErrNilCodec`)
   and a taken name (`ErrDuplicate`), otherwise store it. A duplicate must leave
   the original in place.
2. `Unregister` — remove the name, reporting whether it was there.
3. `Lookup` — the registered codec, or `nil, false`.
4. `Len` — how many are registered.
5. `Names` — sorted names; an empty *non-nil* slice when there are none.
6. `Encode` — resolve the name and encode with it; `ErrNotFound` for an unknown
   name, with an empty result.

All of it is called concurrently, so it must be `-race` clean.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
r.Register("gzip", c); r.Unregister("gzip"); r.Lookup("gzip")
Output: nil, false
```

**Example 2:**

```
r.Unregister("gzip")   // never registered
Output: false — not an error
```

**Example 3:**

```
r.Register("gzip", first); r.Unregister("gzip"); r.Register("gzip", second)
Output: nil — a freed name is registrable again
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry pattern** | Name-to-implementation indirection, resolved at run time, so callers depend on a string instead of a package. |
| 2 | **Symmetric lifecycle** | Whatever can be added must usually be removable; add-only registries become untestable globals. |
| 3 | **`delete` on maps** | Deleting a missing key is a no-op, so "was it there?" needs the comma-ok read *before* the delete. |
| 4 | **Errors vs. reports** | A duplicate is a programming mistake (`error`); removing something already gone is an expected state (`bool`). |
| 5 | **`sync.RWMutex`** | Lookups vastly outnumber changes; readers share, writers exclude. Every path must take the right one. |
| 6 | **Deterministic listing** | Map iteration order is randomised on purpose; sorting is what makes `Names` usable in output and tests. |
| 7 | **Failing loudly on a miss** | Returning the input unencoded on an unknown name hides a config typo until the data is already wrong. |

## Hint

`Unregister` needs the comma-ok read and the `delete` under the *same* write lock —
checking under `RLock` and deleting under `Lock` is two decisions about a map that
may have changed in between.

## Validate

```bash
make verify
```
