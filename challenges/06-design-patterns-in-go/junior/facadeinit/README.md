# Booting In Dependency Order

**Level:** junior  
**Topic:** 12-design-patterns-in-go — facade

## Context

The service has four subsystems and each one needs the previous: the database
needs the configuration, the cache needs the database, the API needs the cache.
Every entry point — `main`, the integration tests, the migration tool — started
them by hand, and each got the order slightly different. Start-up now lives
behind one function.

## Task

Implement the stub(s) in [facadeinit.go](facadeinit.go):

1. Implement `Ready`, which reports whether all four subsystems (`config`,
   `database`, `cache`, `api`) have started.
2. Implement `Boot`, which builds a fresh `System` and starts every subsystem in
   dependency order, stopping at the first failure and returning the partially
   started system along with that error.

A subsystem started before its dependency refuses with `ErrNotReady`, so the
order is not a style preference — get it wrong and start-up fails.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  sys, err := Boot(); sys.Started()
Output: ["config", "database", "cache", "api"], err == nil
```

**Example 2:**

```
Input:  var sys System; sys.Ready()
Output: false
```

**Example 3:**

```
Input:  var sys System; sys.StartCache()
Output: ErrNotReady      // the database has not started
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | Start-up order is knowledge about the subsystems, so it belongs in the facade, not in every caller. |
| 2 | **Dependency ordering** | Each step's precondition is the previous step's effect; the sequence is what makes it hold. |
| 3 | **Error propagation** | Returning at the first failure stops later steps from running on a broken foundation. |
| 4 | **Partial results** | Returning the system *and* the error lets the caller see how far start-up got. |
| 5 | **Zero values** | `var sys System` is a usable, fully un-started system — `Ready` must say `false` for it. |
| 6 | **Slices as ordered logs** | `Started()` is the record the tests read; only successful starts append to it. |

## Hint

`Ready` does not need new state — the answer is already in `Started()`.

## Validate

```bash
make verify
```
