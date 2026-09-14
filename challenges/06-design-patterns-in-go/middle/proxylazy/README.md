# Lazy (Virtual) Proxy

**Level:** middle  
**Topic:** 12-design-patterns-in-go — proxy

## Context

The dashboard wires up eleven reports at start-up, and each one costs a full table
scan. Most requests touch two of them. Start-up takes a minute for work nobody
asked for. The fix is a **virtual proxy**: construct the *recipe* eagerly and the
*subject* only when somebody first reaches for it.

## Task

Implement the stub(s) in [proxylazy.go](proxylazy.go):

1. `NewLazy` stores the build function and must **not** call it.
2. `Get` builds the `Report` on the first successful call and returns the *same*
   `*Report` every time after that.
3. A failed build is not remembered — the error is returned and the next `Get`
   retries. `Built()` stays false until a build succeeds.
4. `Rows` goes through the same lazy path and reports the build error unchanged.
5. `Reset` drops the subject so the next `Get` builds a fresh one; resetting when
   nothing is built does nothing.

Efficiency is graded: once warm, `Get` must be a field read — **zero allocations
per call** (`testing.AllocsPerRun`).

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  l := NewLazy(build); l.Built()
Output: false      // build has not run
```

**Example 2:**

```
Input:  a := l.Get(); b := l.Get()
Output: a == b, build ran once
```

**Example 3:**

```
Input:  build fails; l.Get(); l.Get()
Output: errBuild twice, build ran twice, Built() == false
```

_Explanation:_ remembering a failure would make one bad moment permanent.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (virtual proxy)** | The proxy stands in for a subject that may never be created at all. |
| 2 | **Function values as recipes** | `build` is stored, passed around, and invoked later — construction becomes data. |
| 3 | **Nil pointer as "absent"** | A `*Report` field is its own presence flag; no separate bool is required. |
| 4 | **Memoization** | Cache the success, never the failure, and the retry story falls out for free. |
| 5 | **Pointer identity** | Returning the same pointer is what makes callers share one subject rather than N copies. |
| 6 | **Allocation on the warm path** | Returning a stored pointer allocates nothing; rebuilding, copying, or boxing does. |

## Hint

There is no separate "have I built it yet" flag to keep in sync. One field can
answer both questions, and `Reset` is one assignment.

## Validate

```bash
make verify
```
