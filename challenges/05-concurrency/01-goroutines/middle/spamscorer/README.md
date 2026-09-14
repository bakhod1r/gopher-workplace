# Spam Scorer

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

The mail filter scores every queued message against a third-party spam model. The model occasionally panics on a malformed body. A panic that escapes a goroutine kills the entire process — there is no goroutine-level `try` that the parent can wrap around `go f()` — so the containment has to live inside the worker itself.

## Task

Implement the exported function(s) in [spamscorer.go](spamscorer.go) so that:

1. Score each message in its own goroutine, joined with a `sync.WaitGroup`.
2. Write the score into `scores[i]` — input order, no appends.
3. Install a deferred `recover()` inside every goroutine and record `-1` when it fires.
4. Register `defer wg.Done()` **before** the recovering defer, so the group is released even on the panic path.
5. Return an empty non-nil slice for no messages, and score every message exactly once.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  ScoreMessages([]string{"hello", "hi"}, score)
Output: [5 2]
```

**Example 2:**

```
Input:  ScoreMessages([]string{"hello", "", "hi"}, score)   // empty body panics
Output: [5 -1 2]
```

**Example 3:**

```
Input:  ScoreMessages(nil, score)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Panic isolation per goroutine** | `recover` only works in a deferred function *on the panicking goroutine's own stack*. |
| 2 | **Defer ordering (LIFO)** | Registered `wg.Done()` first means it runs last — after the recover has swallowed the panic. |
| 3 | **Per-index result slots** | The failing slot is written by the recovering defer, so order survives the failure. |
| 4 | **Blast radius** | An unrecovered panic in any goroutine takes the whole process with it, deadlocking nothing — just ending everything. |

## Hint

Try writing the two defers the other way round and reason about what `wg.Wait()` sees: the panic still propagates past `Done`, so the process dies before the group can matter.

## Validate

```bash
make verify
```
