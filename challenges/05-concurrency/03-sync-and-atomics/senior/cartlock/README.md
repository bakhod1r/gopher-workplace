# Cart Lock

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The storefront and the mobile app mutate the same basket concurrently. Once checkout starts, the basket is frozen and further additions are refused — which happens constantly, because customers keep tapping "add" while the payment sheet is loading.

The code in [cartlock.go](cartlock.go) compiles, and the first refusal after checkout takes the process down. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Add` so that:

1. A valid line is appended and `nil` returned.
2. A non-positive quantity returns `ErrBadQuantity` and changes nothing.
3. An addition to a checked-out basket returns `ErrCheckedOut` and changes nothing.
4. The mutex is released exactly once per call.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
c.Add(Item{"sku-1", 2}); c.Units()   => 2
```

**Example 2:**

```
c.Add(Item{"sku-1", 0})              => ErrBadQuantity
```

**Example 3:**

```
c.Checkout(); c.Add(Item{"sku-1", 1})   => ErrCheckedOut
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **One `Unlock` per `Lock`** | `sync.Mutex` holds one bit, not a count; releasing twice is a fatal error. |
| 2 | **`defer` already covers the branch** | An early `return` under a deferred unlock needs no manual unlock. |
| 3 | **Fatal, not recoverable** | `fatal error: sync: unlock of unlocked mutex` cannot be caught with `recover`. |
| 4 | **Branch symmetry** | Two error branches, one deferred unlock — treat them the same way. |

## Hint

Compare the two error branches in `Add`. Only one of them touches the mutex.

## Validate

```bash
make verify
go test -race ./...
```
