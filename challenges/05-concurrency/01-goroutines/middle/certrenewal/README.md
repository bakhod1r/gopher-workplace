# Cert Renewal

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

A nightly job renews the TLS certificates of every domain the platform serves. Each renewal is an ACME round trip, so they run concurrently. The dashboard plots remaining validity per domain — strictly aligned with the domain list — while the alert that pages the on-call needs just the names that failed, sorted.

## Task

Implement the exported function(s) in [certrenewal.go](certrenewal.go) so that:

1. Renew every domain in its own goroutine, joined with a `sync.WaitGroup`.
2. Write the remaining days into `days[i]`, and `-1` when the renewal returned an error.
3. Do not append to a shared failure slice from the goroutines — record the failure in a per-index slot.
4. After `Wait`, walk the slots in order to build the failure list, then sort it.
5. Return two empty non-nil slices for an empty domain list.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RenewCerts([]string{"a.com", "b.com"}, renew)   // both renewed
Output: [90 90], []
```

**Example 2:**

```
Input:  RenewCerts([]string{"z.com", "a.com", "m.com"}, renew)  // z and a fail
Output: [-1 -1 90], [a.com z.com]
```

**Example 3:**

```
Input:  RenewCerts(nil, renew)
Output: [], []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Per-index result slots** | Two parallel slices indexed by `i` remove every lock from the hot path. |
| 2 | **Sentinel values** | `-1` distinguishes "renewal failed" from a genuine `0` days remaining. |
| 3 | **Post-`Wait` assembly** | Building the sorted list after the join is simpler and cheaper than locking during it. |
| 4 | **Nil vs empty slice** | Both return values must be non-nil so callers can range and marshal them. |

## Hint

You do not need a mutex anywhere in this puzzle. If you reach for one, the design has drifted — go back to "which goroutine owns which memory".

## Validate

```bash
make verify
```
