# Ledger Posting

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The billing journal is append-only: workers post entries and the running balance moves with them. Both fields are guarded by one mutex, and a zero-amount posting is rejected outright because it always means a bug upstream.

The code in [ledgerposting.go](ledgerposting.go) compiles and looks carefully written — it even unlocks on the success path. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Post` so that:

1. A valid entry is appended and the balance updated.
2. A zero amount returns `ErrZeroAmount` and changes nothing.
3. The mutex is released exactly once per call, on every path.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
l.Post(Entry{"cash", 500}); l.Balance()   => 500
```

**Example 2:**

```
l.Post(Entry{"cash", 0})                  => ErrZeroAmount
```

**Example 3:**

```
l.Post(Entry{"cash", 100}); l.Post(Entry{"fees", -50}); l.Balance()   => 50
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`defer` already unlocks** | Adding an explicit `Unlock` next to a deferred one unlocks twice. |
| 2 | **Unlocking an unlocked mutex** | `fatal error: sync: unlock of unlocked mutex` — unrecoverable, the process dies. |
| 3 | **One release per acquire** | `sync.Mutex` is not reentrant and not counted; the pairing is exact. |
| 4 | **Where the damage lands** | The second unlock may also hand the lock to a goroutine that then races the current one. |

## Hint

Read the top of the function and the bottom of the function together, and count how many times the lock is given back.

## Validate

```bash
make verify
go test -race ./...
```
