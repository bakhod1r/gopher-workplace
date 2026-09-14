# Reference-Counted Per-Key Locking

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Two goroutines updating the same customer's order must not interleave. Two goroutines updating *different* customers have no reason to wait for each other — but a single global mutex makes them, turning an order service into a queue.

The fix is a mutex per key. The trap is memory: a service that has seen ten million order ids cannot keep ten million mutexes alive forever, and "just never delete them" is how a slow leak becomes a restart every fortnight. So each entry is reference-counted — created when the first caller wants it, removed when the last caller is done — and the counting itself happens under a short registry lock.

## Task

Implement the exported function(s) in [keyedmutex.go](keyedmutex.go) so that `Do`:

1. Takes the registry mutex, finds or creates the key's `*keyLock`, increments `refs`, and releases the registry mutex.
2. Locks the **key's** mutex, tracks the `held` gauge, and runs `f` — with the unlock deferred, so a panic in `f` cannot leave the key locked forever.
3. Retakes the registry mutex, decrements `refs`, and `delete`s the entry when it reaches zero.

`NewLocker` initialises the map.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  l := NewLocker(); l.Do("cust-1", func() { … }); l.Keys()
Output: 0   // the entry is released once nobody wants it
```

**Example 2:**

```
Input:  40 goroutines call l.Do("cust-1", inc) on the same counter
Output: the counter ends at exactly 40
```

**Example 3:**

```
Input:  one goroutine inside Do("key-a"), another inside Do("key-b")
Output: both run at the same time — the lock is per key, not global
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock striping by key** | Independent keys are independent critical sections; sharing one mutex is a false dependency. |
| 2 | **Two-level locking** | A short registry lock guards the *map*; the key's own mutex guards the *work*. |
| 3 | **Reference counting** | Increment before releasing the registry lock; delete only at zero, or the entry is freed under a live user. |
| 4 | **Never hold the registry lock across f** | `f` is arbitrary user code of arbitrary duration. |
| 5 | **`defer` for unlocking** | A panic inside `f` must still release the key's mutex. |

## Hint

Increment `refs` *while still holding the registry mutex you used to look the entry up*. If you release the registry lock before claiming your reference, another goroutine can finish, see `refs == 0`, and delete the entry you are about to lock — and then a third caller creates a *new* mutex for the same key, and two goroutines run the same key concurrently.

## Validate

```bash
make verify
go test -race ./...
```
