# Config Loader

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Request handlers call `Load` on the hot path. The configuration must be pulled from the control plane exactly once per process — one network call, one snapshot, shared by every goroutine forever after. `sync.Once` is the right tool and it is used correctly.

The code in [configloader.go](configloader.go) compiles, never fetches twice, and serves the wrong configuration to the entire fleet. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Load` so that:

1. The first call pulls from the control plane; later calls reuse that snapshot.
2. The control plane is called exactly once even under 32 concurrent callers.
3. A loader with no source still falls back to the compiled-in defaults.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewLoader(src).Load()   => Config{Region: "eu-west", Replicas: 3}
```

**Example 2:**

```
NewLoader(nil).Load()   => Config{Region: "unset", Replicas: 1}
```

**Example 3:**

```
32 concurrent Load() calls   => 1 control-plane fetch
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Once.Do` runs what you hand it** | It guarantees *once*, not *correct*; the argument is still an ordinary function value. |
| 2 | **Method values** | `l.loadDefaults` and `l.loadFromSource` have identical types, so the compiler cannot tell them apart for you. |
| 3 | **One-shot initialisation** | A wrong `Once` body is permanent — there is no second chance to get it right. |
| 4 | **Assert the effect, not the call** | The test checks the loaded snapshot *and* the fetch count; only both together pin the behaviour. |

## Hint

`sync.Once` is doing its job perfectly. Read what it is being asked to do once.

## Validate

```bash
make verify
go test -race ./...
```
