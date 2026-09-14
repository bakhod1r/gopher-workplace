# Token Mint

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The mint keeps the currently valid session token for each slot and rotates them constantly. The audit job asks for a snapshot of the live tokens and then spends a while writing it to durable storage — while the mint keeps rotating underneath.

A snapshot is a record of one instant. Whatever the mint does afterwards, the audit record must still describe the state it was taken from; and the audit job reading its own snapshot must never race with a rotation.

The code in [tokenmint.go](tokenmint.go) compiles, locks on every access, and reports the right tokens. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Snapshot` so that:

1. A snapshot reports the tokens as they stood when it was taken.
2. Later rotations do not change an already-taken snapshot.
3. A later snapshot does reflect the rotations.
4. Reading a snapshot while 16 slots rotate 5_000 times each is race-free.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s := m.Snapshot(); m.Rotate(0, "new")  => s[0] unchanged
```

**Example 2:**

```
m.Rotate(1, "rotated"); m.Snapshot()[1]  => "rotated"
```

**Example 3:**

```
audit job holds a snapshot while every slot rotates  => snapshot stays frozen
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slices are headers** | Returning one hands the caller a window onto the same backing array. |
| 2 | **The lock ends; the alias does not** | Guarding the read is pointless if the guarded memory escapes. |
| 3 | **Copy at the boundary** | A snapshot is a value; make it one before releasing the lock. |
| 4 | **Ownership** | Data reachable from two owners has to be immutable, copied, or synchronised. |

## Hint

The lock is held for the duration of the return statement. How long does the caller hold what it received — and which memory does it point at?

## Validate

```bash
make verify
go test -race ./...
```
