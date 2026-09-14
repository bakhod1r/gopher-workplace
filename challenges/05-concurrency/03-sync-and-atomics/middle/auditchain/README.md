# Tamper-Evident Audit Chain

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Compliance wants an audit trail that can prove nobody edited it after the fact. The standard trick is to chain the entries: each entry's hash folds in the hash of the entry before it, so changing entry 3 breaks entries 4, 5, 6 and every one after.

That construction is unforgiving under concurrency. The running head hash, the sequence number and the append are not three independent updates — they are one step. Let two handlers interleave *any* part of it and the chain no longer verifies, which in an audit trail is indistinguishable from tampering.

## Task

Implement the exported function(s) in [auditchain.go](auditchain.go) so that:

1. `NewChain` returns an empty chain (the zero value of every field is already correct).
2. `Append` holds the mutex across the whole step: fold `linkHash(c.head, action)` into `c.head`, take the next sequence number, build the `Entry`, and append it.
3. `Entries` returns a **copy** of the slice, so a caller cannot reach into the trail.
4. `Verify` walks a snapshot from an initial hash of zero, recomputing `linkHash` for each entry and checking both the hash and that sequence numbers run 1, 2, 3, … with no gaps.

`linkHash` is provided; do not change it.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  c := NewChain(); c.Append("login").Seq
Output: 1
```

**Example 2:**

```
Input:  c := NewChain(); c.Append("a"); c.Append("b"); c.Verify()
Output: true
```

**Example 3:**

```
Input:  c := NewChain(); c.Append("a"); snap := c.Entries(); snap[0].Action = "x"; c.Verify()
Output: true   // the snapshot is a copy; the trail is untouched
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Compound invariants** | When several fields must agree, they move together inside one critical section. |
| 2 | **Atomic ≠ atomic transaction** | `seq.Add(1)` is atomic on its own, yet ordering it outside the lock still corrupts the chain. |
| 3 | **Defensive copies** | Returning the internal slice hands the caller a live pointer into locked state. |
| 4 | **Snapshot then compute** | `Verify` copies under the lock, then does the slow hashing outside it. |
| 5 | **Append and reallocation** | `append` may move the backing array; readers must never hold the old header. |

## Hint

`Verify` should call `Entries()` rather than iterate `c.entries` under its own lock — the copy is the snapshot, and hashing a hundred entries is work you do not want to do while every handler waits to append.

## Validate

```bash
make verify
go test -race ./...
```
