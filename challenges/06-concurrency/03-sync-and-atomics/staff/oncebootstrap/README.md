# Once Bootstrap

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The config-service client is built lazily on first use. During a deploy the config service is often still starting when the first request arrives, so an early bootstrap failure is expected and temporary: the next caller must try again. A *success*, in contrast, is final — the client is shared, and it is dialled exactly once.

A cached failure here is an outage that outlives its cause: the config service comes back, and this process keeps returning the same error until it is restarted.

The code in [oncebootstrap.go](oncebootstrap.go) compiles and shares a successful client correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Get` so that:

1. A failed bootstrap returns the dial error and is retried by the next caller.
2. Once a dial succeeds, every later caller gets that same client with no further dials.
3. Failures return a nil client, successes a non-nil one.
4. 128 callers during an outage, then 128 after recovery, produce exactly one successful dial and one shared client.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b.Get(failing) => (nil, err);  b.Get(working) => (client, nil)
```

**Example 2:**

```
b.Get(working); b.Get(working)  => same client, one dial
```

**Example 3:**

```
128 callers during an outage    => 128 dials, all failing, none cached
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What `sync.Once` guarantees** | The function runs once, ever — success and failure alike. |
| 2 | **Once is for infallible init** | Anything that can fail needs a policy for the failure, which `Once` cannot express. |
| 3 | **Mutex-guarded lazy init** | Lock, check, build, publish — the shape that supports retry. |
| 4 | **Cache successes, not errors** | Only the value that satisfies the contract may be remembered. |

## Hint

`Once.Do` runs the function once. What happens on the second call when the first one set `b.err` and left `b.client` nil?

## Validate

```bash
make verify
go test -race ./...
```
