# Configuration Singleton

**Level:** junior  
**Topic:** 12-design-patterns-in-go — singleton

## Context

Configuration is read from the environment once and shared by every package. Loading
it twice would be wasteful and, worse, could produce two configurations that disagree.
Go's answer is `sync.Once`: the first caller builds it, everyone else waits for that
build and then gets the same value.

## Task

Implement the stub(s) in [singletonconfig.go](singletonconfig.go):

1. Implement `Get`, which builds the configuration on first use with `load()` and
   returns the **same** pointer to every caller afterwards.
2. Implement `Env`, reading through the singleton without building a second one.

The loader must run exactly once, even when many goroutines call `Get` at the same
time.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a, b := Get(), Get()
Output: a == b, Loads() == 1
```

**Example 2:**

```
Input:  Env()
Output: "production", still Loads() == 1
```

**Example 3:**

```
32 goroutines calling Get concurrently
Output: all get the same pointer, Loads() == 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | One instance for the process, created lazily, shared by every caller. |
| 2 | **sync.Once** | `Do` runs the function once and blocks other callers until it has finished — the initialisation is complete before any `Get` returns. |
| 3 | **Package-level state** | The instance and the `Once` live at package scope, which is what makes the singleton process-wide. |
| 4 | **Lazy initialisation** | Building on first use, not at `init()`, keeps start-up cheap and ordering explicit. |
| 5 | **Shared mutable state** | Every caller holds the same pointer, so a write by one is visible to all — a cost of the pattern, not a bug. |

## Hint

`once.Do` takes a function with no arguments and no results; the instance is assigned
from inside it.

## Validate

```bash
make verify
```
