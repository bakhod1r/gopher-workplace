# Logger Options

**Level:** junior  
**Topic:** 12-design-patterns-in-go — functional options

## Context

Half the packages in the service log with `optlogger.Logger{}` and never
configure anything. The other half want a prefix and a severity floor. Both must
work, which means the zero value has to be a valid logger on its own — the
options only move it away from that baseline.

## Task

Implement the stub(s) in [optlogger.go](optlogger.go):

1. Implement `WithMin` and `WithPrefix`, each returning an `Option`.
2. Implement `New`, which starts from the **zero** `Logger` and applies options in order.
3. Implement `Log`, which returns `""` for lines below `Min`, and otherwise renders
   `"LEVEL: msg"`, or `"[prefix] LEVEL: msg"` when a prefix is set.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  var l Logger; l.Log(LevelInfo, "up")
Output: "INFO: up"
```

**Example 2:**

```
Input:  New(WithMin(LevelWarn)).Log(LevelInfo, "chatty")
Output: ""
```

**Example 3:**

```
Input:  New(WithPrefix("api")).Log(LevelError, "boom")
Output: "[api] ERROR: boom"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | Options move a value off its baseline; here the baseline is the zero value, so `New()` needs no defaults at all. |
| 2 | **Useful zero values** | Ordering `iota` so the most common setting is `0` is what makes `Logger{}` usable without a constructor. |
| 3 | **Closures** | `WithPrefix(p)` captures `p` and returns the mutation to run later. |
| 4 | **Value receivers** | `Log` does not modify the logger, so a value receiver keeps `Logger{}.Log(...)` legal. |
| 5 | **String formatting** | An empty prefix must add no brackets — the two cases differ in shape, not just content. |

## Hint

`New()` and `Logger{}` must be indistinguishable.

## Validate

```bash
make verify
```
