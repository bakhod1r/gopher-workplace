# Signature Adapters

**Level:** middle  
**Topic:** 12-design-patterns-in-go — adapter

## Context

The dispatcher wants `Handler` — one string in, one string out. What exists is a
`Store` taking `(bucket, key)`, and a pile of plain functions. Rather than change
either, three adapters bridge the gap: function to interface, two-argument
dependency to one-argument handler, and two handlers into one.

## Task

Implement the stub(s) in [adapterfuncsig.go](adapterfuncsig.go):

1. Implement `HandlerFunc.Handle`.
2. Implement `BucketHandler`: adapt a `Store` to a `Handler` bound to one bucket;
   a nil `Store` fails every request with `ErrNotFound`.
3. Implement `Fallback`: try `primary`, fall back to `secondary` **only** on
   `ErrNotFound`, and return any other error immediately without touching
   `secondary`. A nil handler behaves as one that reports `ErrNotFound`.

`Fallback` must nest.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  BucketHandler(store, "users").Handle("1")
Output: "ada", nil
```

**Example 2:**

```
Input:  Fallback(BucketHandler(store, "cache"), BucketHandler(store, "users")).Handle("2")
Output: "bob", nil      // missing in cache, found in users
```

**Example 3:**

```
Input:  Fallback(handlerThatFailsWithDiskError, secondary).Handle("1")
Output: "", the disk error      // secondary is never called
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | Changing a signature — dropping an argument, renaming a method — is adaptation, not new behaviour. |
| 2 | **Methods on func types** | `HandlerFunc` is the standard-library idiom for using a function where an interface is required. |
| 3 | **Closures binding arguments** | `BucketHandler` captures the bucket, turning a two-argument call into a one-argument one. |
| 4 | **errors.Is** | Only `ErrNotFound` means "ask someone else"; every other error is an answer. |
| 5 | **Nil handling** | A nil dependency has to behave like an empty one, or the adapter becomes a panic waiting for production. |
| 6 | **Interface composition** | `Fallback` returns a `Handler`, so it composes with itself. |

## Hint

`BucketHandler` can return a `HandlerFunc` — the adapter you just wrote.

## Validate

```bash
make verify
```
