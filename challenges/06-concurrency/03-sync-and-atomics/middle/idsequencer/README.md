# Leased ID Range Sequencer

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Record ids are allocated from ranges leased out by a central id service. This process holds ids `start+1 .. limit`, and every other process holds a different range. Handing out an id past the ceiling does not produce a "slightly wrong" number — it produces a primary-key collision with another process, discovered days later in a foreign-key error nobody can explain.

So the counter must be able to *refuse*. That single requirement rules out `atomic.Add`: `Add` is unconditional, it cannot look at the value first and decline. The bounded version of increment is a compare-and-swap retry loop — read the current value, decide, attempt the swap, and start over if somebody moved it underneath you.

## Task

Implement the exported function(s) in [idsequencer.go](idsequencer.go) so that:

1. `NewSequencer` clamps `limit` up to `start` when the lease is inverted, and seeds `next` with `start`.
2. `Next` loops: `Load` the current value; return `0, false` if it has reached the limit; `CompareAndSwap(cur, cur+1)`; on success return `cur+1, true`, on failure loop again.
3. `Reserve` rejects `n == 0`, then loops: return `0, 0, false` unless at least `n` ids remain, otherwise CAS `cur` to `cur+n` and return the inclusive range `cur+1 .. cur+n`.
4. A partial block is never handed out — either the whole block or nothing.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  s := NewSequencer(0, 100); s.Next()
Output: 1, true
```

**Example 2:**

```
Input:  s := NewSequencer(0, 100); s.Reserve(10); s.Reserve(5)
Output: 1, 10, true — then 11, 15, true
```

**Example 3:**

```
Input:  s := NewSequencer(0, 3); s.Next(); s.Next(); s.Next(); s.Next()
Output: the fourth call returns 0, false — the lease is used up
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **CAS retry loop** | Read, decide, swap, retry — the standard shape for a *conditional* atomic update. |
| 2 | **Why not Add** | `Add` cannot decline, so it cannot enforce a ceiling; an overshoot is unrecoverable here. |
| 3 | **Re-read inside the loop** | A failed CAS means the value changed; the decision must be made again on the fresh value. |
| 4 | **Unsigned arithmetic** | Write the bound as `limit - cur < n`, never `cur + n > limit`, which can wrap around zero. |
| 5 | **All-or-nothing reservation** | Blocks tile the range without overlap only if each grant is a single atomic step. |

## Hint

The loop body is four lines and contains no lock. The subtle line is the bounds check: with `uint64`, `cur + n` can overflow and wrap to a small number, silently passing a `> limit` test. Since `cur <= limit` always holds, `limit - cur` is safe and says the same thing.

## Validate

```bash
make verify
go test -race ./...
```
