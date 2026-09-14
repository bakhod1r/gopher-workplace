# Grouped Options

**Level:** middle  
**Topic:** 12-design-patterns-in-go — functional options

## Context

Every service repeats the same four options for its "production" profile. Wrapping
them in one `Option` is easy; wrapping them **safely** is the exercise. A profile
that fails halfway is worse than one that fails at the start: the config is now a
mix of profile and defaults, and nothing in the error says which fields moved.

## Task

Implement the stub(s) in [optgroup.go](optgroup.go):

1. Implement `WithAddr`, `WithTimeout`, `WithRetries`, `WithTLS`.
2. Implement `Group`, which returns a single `Option` running its members in order
   and applying their writes **atomically** — on failure the `Config` is byte-for-byte
   what it was before, and no later member runs.
3. Implement `New`, which applies options in order and returns `(Config{}, err)` at
   the first failure.

`Group` must nest: a group inside a group rolls back both.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New(Group(WithRetries(7), WithTLS()))
Output: Config{Addr: "localhost:0", Timeout: 5s, Retries: 7, TLS: true}, nil
```

**Example 2:**

```
c := Config{Addr: "localhost:0", Timeout: 5s, Retries: 3}
err := Group(WithRetries(7), WithTLS(), WithTimeout(-1))(&c)

Output: err is ErrBadTimeout, and c still has Retries 3 and TLS false
```

**Example 3:**

```
Input:  New(Group())
Output: the defaults, unchanged, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | A group is just another `Option`, which is what lets it nest without special cases. |
| 2 | **Atomic application** | Mutating a scratch copy and committing on success is the cheap way to get all-or-nothing. |
| 3 | **Struct copy semantics** | `Config` holds no pointers, slice, or map, so `*c` is a complete snapshot — copying is enough. |
| 4 | **Error propagation** | Stopping at the first member keeps the reported error the first thing that was wrong. |
| 5 | **Sentinel errors** | `errors.Is` must still match through a group, so the member's error travels up untouched. |

## Hint

The group never writes to `*c` until it knows every member succeeded.

## Validate

```bash
make verify
```
