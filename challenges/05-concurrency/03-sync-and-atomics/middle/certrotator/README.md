# Lazy TLS Certificate Rotator

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Every inbound TLS handshake reads the server's current certificate, and a renewal job replaces it every few weeks. Three different requirements collide in one small object:

- **the read is on the hottest path in the process** — it must not take a lock;
- **the first certificate is expensive to mint** and should be produced lazily, exactly once, however many connections arrive in the same millisecond at start-up;
- **overlapping renewals must not both publish**, or two certificates end up sharing a serial number.

Three requirements, three primitives: `atomic.Pointer` for the read, `sync.Once` for the lazy first issue, and a `Mutex` that only writers ever touch.

## Task

Implement the exported function(s) in [certrotator.go](certrotator.go) so that:

1. `NewRotator` stores `issue` and mints nothing.
2. `Current` runs `once.Do` to mint serial `nextSer.Add(1)` and `Store` it into the pointer, then returns a **copy** of the loaded certificate.
3. `Rotate` first calls `Current()` so the lazy first certificate exists, then takes the mutex, mints the next serial, publishes it, counts the rotation, and returns the new certificate.
4. Serial numbers are contiguous and never reused; the first issue is not counted as a rotation.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  r := NewRotator(mint); r.Issued()
Output: 0   // nothing is minted until it is needed
```

**Example 2:**

```
Input:  r.Current().Serial; r.Current().Serial; r.Issued()
Output: 1, 1, 1   // issue ran exactly once
```

**Example 3:**

```
Input:  r.Current(); r.Rotate().Serial; r.Rotations()
Output: 2, 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.Once** | Runs the body once *and* blocks every other caller until it finishes. |
| 2 | **atomic.Pointer for readers** | A lock-free read of a whole struct, published one pointer at a time. |
| 3 | **A writers-only mutex** | Serialising writers costs readers nothing — they never take it. |
| 4 | **Layering the three** | `Once` for the first value, mutex for subsequent ones, atomic for publication. |
| 5 | **Copy on read** | Returning `*ptr` hands the caller a snapshot, not shared mutable state. |

## Hint

`Rotate` calling `Current()` first is what keeps the serial numbers honest: without it, rotating on a cold rotator could publish serial 1 as a "rotation" and then have `Once` mint another certificate later that overwrites the newer one.

## Validate

```bash
make verify
go test -race ./...
```
